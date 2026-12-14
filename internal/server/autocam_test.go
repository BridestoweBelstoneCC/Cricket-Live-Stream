package server

import (
	"encoding/json"
	"io"
	"math"
	"os"
	"sync"
	"testing"
	"time"

	"cricketstream/internal/autocam"
	"cricketstream/internal/obsws"
)

func TestAutocamSettings(t *testing.T) {
	s, ok := autocamStumps(M{"autocam_stumps": "0.4,0.47,0.8,0.5"})
	if !ok || s.LX != 0.4 || s.RY != 0.5 {
		t.Fatalf("got %+v %v", s, ok)
	}
	// Right stumps clicked first: put in order.
	s, ok = autocamStumps(M{"autocam_stumps": "0.8,0.5,0.4,0.47"})
	if !ok || s.LX != 0.4 || s.RX != 0.8 {
		t.Fatalf("swapped: got %+v %v", s, ok)
	}
	for _, bad := range []string{"", "1,2,3", "a,b,c,d", "0.5,0.5,0.51,0.5"} {
		if _, ok := autocamStumps(M{"autocam_stumps": bad}); ok {
			t.Errorf("%q should not be usable stumps", bad)
		}
	}
	if u := autocamStreamURL(M{"camera_rtsp_url": "rtsp://u:p@10.0.0.5:554/h264Preview_01_main"}); u != "rtsp://u:p@10.0.0.5:554/h264Preview_01_sub" {
		t.Errorf("Reolink main stream should become the sub-stream, got %q", u)
	}
	if u := autocamStreamURL(M{"camera_rtsp_url": "rtsp://cam/stream1"}); u != "rtsp://cam/stream1" {
		t.Errorf("other addresses are used as they are, got %q", u)
	}
	it := autocamItem{W: 3840, H: 2160}
	if l, r, tp, b := autocamCrop(it, autocam.Full); l != 0 || r != 0 || tp != 0 || b != 0 {
		t.Errorf("the whole picture is no crop, got %d %d %d %d", l, r, tp, b)
	}
	l, r, tp, b := autocamCrop(it, autocam.Window{X: 0.25, Y: 0.25, W: 0.5})
	if l != 0 || r != 1920 || tp != 0 || b != 1080 {
		t.Errorf("top-left quarter: got %d %d %d %d", l, r, tp, b)
	}
}

func TestAutocamOverChange(t *testing.T) {
	last := -1.0
	steps := []struct {
		overs float64
		want  int
	}{{10.4, 0}, {10.5, 0}, {11, 1}, {11, 0}, {11.1, 0},
		{11.5, 0}, {12.1, 1}, // 12.0 came and went between two checks: still the over's end
		{12.2, 0}, {0, -1}, {0.1, 0}, {1, 1}} // a new innings, then its first over
	for _, s := range steps {
		if got := acOverChange(M{"overs": s.overs}, &last); got != s.want {
			t.Errorf("overs %.1f: got %v, want %v", s.overs, got, s.want)
		}
	}
	if acOverChange(nil, &last) != 0 {
		t.Error("no feed is no change")
	}
}

func TestAutocamOutOfPlay(t *testing.T) {
	bat := M{"name": "Smith"}
	cases := []struct {
		feed M
		want bool
	}{
		{nil, false},            // no scorer's feed: it plays
		{M{"overs": 0.0}, true}, // openers not named: warm-ups
		{M{"batter1": bat, "overs": 0.0, "ballsRemaining": 300}, false}, // ready for the first ball
		{M{"batter1": bat, "overs": 31.3, "wickets": 10}, true},         // all out
		{M{"batter1": bat, "overs": 50.0, "ballsRemaining": 0}, true},   // overs done
		{M{"batter1": bat, "overs": 12.2, "wickets": 3}, false},
	}
	for i, c := range cases {
		if got := acOutOfPlay(c.feed); got != c.want {
			t.Errorf("case %d: got %v, want %v", i, got, c.want)
		}
	}
}

// fakeACProc is a frame reader that ends when its frames run out.
type fakeACProc struct{ w *io.PipeWriter }

func (f fakeACProc) Kill()       { f.w.Close() }
func (f fakeACProc) Wait() error { return nil }

// acFrame is a plain field with a dark figure at x on the pitch's line (stumps
// 0.4,0.47 to 0.8,0.5 of a 320x180 picture).
func acFrame(xs ...float64) []byte {
	b := make([]byte, acW*acH)
	for i := range b {
		b[i] = byte(110 + (i*7919)%5)
	}
	lx, ly, rx, ry := 0.4*acW, 0.47*acH, 0.8*acW, 0.5*acH
	ph := 0.09 * math.Hypot(rx-lx, ry-ly)
	for _, x := range xs {
		feet := ly + (ry-ly)*(x-lx)/(rx-lx)
		half := int(2 * acW / 320)
		for y := int(feet - ph); y <= int(feet); y++ {
			for xx := int(x) - half; xx <= int(x)+half; xx++ {
				if xx >= 0 && xx < acW && y >= 0 && y < acH {
					b[y*acW+xx] = 30
				}
			}
		}
	}
	return b
}

func TestAutocamRunFollowsAndPutsBack(t *testing.T) {
	sandbox(t, "")
	UpdateState(func(s M) {
		s["autocam_enabled"] = true
		s["autocam_stumps"] = "0.4,0.47,0.8,0.5"
		s["camera_rtsp_url"] = "rtsp://u:p@cam/h264Preview_01_main"
	})
	var mu sync.Mutex
	var moves [][4]int
	var obsReqs []obsws.Req
	savedMove, savedCall, savedStart := autocamMove, obsCall, startAutocamFFmpeg
	t.Cleanup(func() { autocamMove, obsCall, startAutocamFFmpeg = savedMove, savedCall, savedStart })
	autocamMove = func(st M, it autocamItem, l, r, tp, b int) (bool, bool) {
		mu.Lock()
		moves = append(moves, [4]int{l, r, tp, b})
		mu.Unlock()
		return true, true
	}
	obsCall = func(st M, reqs []obsws.Req, timeout time.Duration) []map[string]any {
		mu.Lock()
		obsReqs = append(obsReqs, reqs...)
		mu.Unlock()
		out := make([]map[string]any, len(reqs))
		for i := range out {
			out[i] = map[string]any{}
		}
		return out
	}
	var gotArgs []string
	startAutocamFFmpeg = func(args []string) (acProc, io.ReadCloser, error) {
		gotArgs = args
		pr, pw := io.Pipe()
		go func() {
			defer pw.Close()
			start := time.Now()
			// 2s of a still field, then a bowler from well beyond the left stumps.
			for i := 0; i < 100; i++ {
				at := float64(i) / acFPS
				k := float64(acW) / 320 // the picture's scale: positions below are for 320 wide
				xs := []float64{150 * k}
				if at >= 2 {
					xs = append(xs, (20+(at-2)*35)*k)
				}
				if _, err := pw.Write(acFrame(xs...)); err != nil {
					return
				}
				time.Sleep(time.Until(start.Add(time.Duration((at + 0.1) * float64(time.Second)))))
			}
		}()
		return fakeACProc{pw}, pr, nil
	}
	it := autocamItem{Scene: "Main", ID: 7, W: 1920, H: 1080, Left: 3, Right: 4, Top: 5, Bottom: 6}
	st := LoadState()
	stumps, _ := autocamStumps(st)
	stopped, _ := autocamRun(st, it, stumps)
	if stopped {
		t.Fatal("it ran out of frames; it wasn't stopped")
	}
	for _, a := range gotArgs {
		if a == "rtsp://u:p@cam/h264Preview_01_sub" {
			goto argsOK
		}
	}
	t.Fatalf("FFmpeg wasn't given the sub-stream: %v", gotArgs)
argsOK:
	mu.Lock()
	defer mu.Unlock()
	zoomed := false
	for _, m := range moves {
		if m[0]+m[1] > 1920/2 {
			zoomed = true
		}
	}
	if !zoomed {
		t.Fatalf("never zoomed in: %d moves %v", len(moves), moves)
	}
	if ev := AutocamStatus()["deliveries"]; ev != 1 {
		t.Errorf("deliveries %v, want 1", ev)
	}
	// The crop it found is put back at the end.
	if len(obsReqs) == 0 {
		t.Fatal("the crop was never put back")
	}
	last := obsReqs[len(obsReqs)-1]
	tr := gm(last.Data.(M), "sceneItemTransform")
	if last.Type != "SetSceneItemTransform" || tr["cropLeft"] != 3 || tr["cropBottom"] != 6 {
		t.Fatalf("last OBS request %+v, want the old crop put back", last)
	}
	if _, err := os.Stat(acRestorePath()); err == nil {
		t.Error("the restore file should be gone once the crop's back")
	}
}

func TestAutocamRestoresAfterACrash(t *testing.T) {
	sandbox(t, "")
	b, _ := json.Marshal(autocamItem{Scene: "Main", ID: 3, W: 1920, H: 1080, Left: 10})
	os.WriteFile(acRestorePath(), b, 0o644)
	var got []obsws.Req
	saved := obsCall
	t.Cleanup(func() { obsCall = saved })
	obsCall = func(st M, reqs []obsws.Req, timeout time.Duration) []map[string]any {
		got = append(got, reqs...)
		return []map[string]any{{}}
	}
	autocamRestoreLeftover()
	if len(got) != 1 || got[0].Type != "SetSceneItemTransform" || gi(got[0].Data.(M), "sceneItemId", 0) != 3 {
		t.Fatalf("requests %+v, want the crop put back on item 3", got)
	}
	if _, err := os.Stat(acRestorePath()); err == nil {
		t.Error("the restore file should be gone")
	}
	// OBS not there: the file stays for next time.
	os.WriteFile(acRestorePath(), b, 0o644)
	obsCall = func(st M, reqs []obsws.Req, timeout time.Duration) []map[string]any { return nil }
	autocamRestoreLeftover()
	if _, err := os.Stat(acRestorePath()); err != nil {
		t.Error("with OBS unreachable the restore file must stay")
	}
}

func TestAutocamZoom(t *testing.T) {
	for v, want := range map[string]float64{"close": 1, "medium": 1.7, "wide": 2.6, "": 1.7, "nonsense": 1.7} {
		st := M{}
		if v != "" {
			st["autocam_zoom"] = v
		}
		if got := autocamZoom(st); got != want {
			t.Errorf("autocam_zoom %q: %v, want %v", v, got, want)
		}
	}
}
