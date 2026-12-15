package server

import (
	"encoding/json"
	"io"
	"math"
	"os"
	"strings"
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
	freshAutocam(t)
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

// The director watches the camera's sub-stream: the usual makes' main address has theirs
// swapped in; the one the camera named itself (ONVIF) wins while it's the same camera.
func TestAutocamSubStream(t *testing.T) {
	cases := []struct{ main, want string }{
		{"rtsp://u:p@10.0.0.5:554/h264Preview_01_main", "rtsp://u:p@10.0.0.5:554/h264Preview_01_sub"},
		{"rtsp://u:p@10.0.0.5/h265Preview_01_main", "rtsp://u:p@10.0.0.5/h265Preview_01_sub"},
		{"rtsp://u:p@10.0.0.6:554/Streaming/Channels/101", "rtsp://u:p@10.0.0.6:554/Streaming/Channels/102"},
		{"rtsp://u:p@10.0.0.6/Streaming/channels/201?transportmode=unicast", "rtsp://u:p@10.0.0.6/Streaming/channels/202?transportmode=unicast"},
		{"rtsp://u:p@10.0.0.7:554/cam/realmonitor?channel=1&subtype=0", "rtsp://u:p@10.0.0.7:554/cam/realmonitor?channel=1&subtype=1"},
		{"rtsp://u:p@10.0.0.8:554/stream1", "rtsp://u:p@10.0.0.8:554/stream2"},
		{"rtsp://u:p@10.0.0.9:554/unicast/c1/s0/live", "rtsp://u:p@10.0.0.9:554/unicast/c1/s1/live"},
		{"rtsp://cam/live", "rtsp://cam/live"},                                                       // unknown: as it is
		{"rtsp://u:p@10.0.0.6/Streaming/Channels/102", "rtsp://u:p@10.0.0.6/Streaming/Channels/102"}, // already the sub-stream
		{"", ""},
	}
	for _, c := range cases {
		if got := autocamStreamURL(M{"camera_rtsp_url": c.main}); got != c.want {
			t.Errorf("%q: got %q, want %q", c.main, got, c.want)
		}
	}
	st := M{"camera_rtsp_url": "rtsp://u:p@10.0.0.5:554/Main", "camera_sub_rtsp_url": "rtsp://u:p@10.0.0.5:554/Sub"}
	if got := autocamStreamURL(st); got != "rtsp://u:p@10.0.0.5:554/Sub" {
		t.Errorf("the camera's own sub-stream should be used, got %q", got)
	}
	st["camera_rtsp_url"] = "rtsp://u:p@10.0.0.99:554/h264Preview_01_main" // a different camera typed in since
	if got := autocamStreamURL(st); got != "rtsp://u:p@10.0.0.99:554/h264Preview_01_sub" {
		t.Errorf("another camera's sub-stream must not be used, got %q", got)
	}
}

// FFmpeg's description of the camera's stream: its size and frame rate, not the output's.
func TestAutocamParseInput(t *testing.T) {
	log := `Input #0, rtsp, from 'rtsp://cam/h264Preview_01_sub':
  Metadata:
    title           : Session streamed by "preview"
  Duration: N/A, start: 0.000000, bitrate: N/A
  Stream #0:0: Video: h264 (High), yuv420p(progressive), 640x360, 7 fps, 7 tbr, 90k tbn
Stream mapping:
  Stream #0:0 -> #0:0 (h264 (native) -> rawvideo (native))
Output #0, rawvideo, to 'pipe:':
  Stream #0:0: Video: rawvideo (Y800 / 0x30303859), gray(progressive), 640x360, q=2-31, 2304 kb/s, 10 fps, 10 tbn
`
	if in := acParseInput(strings.NewReader(log)); in.W != 640 || in.H != 360 || in.FPS != 7 {
		t.Fatalf("got %+v", in)
	}
	big := "  Stream #0:0: Video: hevc (Main), yuv420p(tv), 3840x2160, 25 tbr, 90k tbn\nOutput #0, rawvideo\n"
	if in := acParseInput(strings.NewReader(big)); in.W != 3840 || in.FPS != 25 {
		t.Fatalf("got %+v", in)
	}
	acMu.Lock()
	acRunning, acSource, acClk = true, acInput{3840, 2160, 7}, nil
	w := autocamWarning()
	acRunning, acSource = false, acInput{}
	acMu.Unlock()
	if !strings.Contains(w, "full-size stream") || !strings.Contains(w, "7 frames a second") {
		t.Fatalf("warning %q", w)
	}
}

// The clock: frames are timed by their number, however they arrive; a reconnect carries
// on from where the last run left off; the wall-clock mapping is the least-delayed frame.
func TestAutocamClock(t *testing.T) {
	c := newACClock(10)
	t0 := time.Unix(1000, 0)
	// A burst: five frames held back 0.4s, then all at once.
	arrive := []float64{0, 0.1, 0.2, 0.3, 0.4, 0.9, 0.9, 0.9, 0.9, 0.9, 1.0}
	for i, a := range arrive {
		if ft := c.frame(t0.Add(time.Duration(a * float64(time.Second)))); ft != time.Duration(i)*100*time.Millisecond {
			t.Fatalf("frame %d at %.1fs: time %v", i, a, ft)
		}
	}
	if w, ok := c.wall(500 * time.Millisecond); !ok || !w.Equal(t0.Add(500*time.Millisecond)) {
		t.Fatalf("frame 5 was taken at 0.5s by the least-delayed frames, got %v", w.Sub(t0))
	}
	// Between frames it runs on, but only so far past the last one.
	if n := c.now(t0.Add(1050*time.Millisecond), 0); n != 1050*time.Millisecond {
		t.Fatalf("now %v", n)
	}
	if n := c.now(t0.Add(3*time.Second), 200*time.Millisecond); n != 1200*time.Millisecond {
		t.Fatalf("limited now %v", n)
	}
	// The stream drops for 5s and comes back: time carries on.
	c.newRun()
	if ft := c.frame(t0.Add(6 * time.Second)); ft != 6*time.Second {
		t.Fatalf("after the reconnect: %v, want 6s", ft)
	}
	// Stutter: steady frames, then a minute of bursts.
	s := newACClock(10)
	for i := 0; i < 600; i++ {
		s.frame(t0.Add(time.Duration(i) * 100 * time.Millisecond))
	}
	if s.stutter() > 150*time.Millisecond {
		t.Fatalf("a steady stream stutters: %v", s.stutter())
	}
	for i := 0; i < 600; i++ {
		k := i % 10
		at := float64(i-k+5) / 10 // frames 0-4 of each second arrive with frame 5
		if k >= 5 {
			at = float64(i) / 10
		}
		s.frame(t0.Add(time.Minute + time.Duration(at*float64(time.Second))))
	}
	if s.stutter() < acStutterWarn {
		t.Fatalf("bursts every second should read as stuttering: %v", s.stutter())
	}
}

// freshAutocam starts a test with no director kept from another.
func freshAutocam(t *testing.T) {
	t.Helper()
	reset := func() {
		acMu.Lock()
		acSess, acClk, acEvents, acSource = nil, nil, nil, acInput{}
		acMu.Unlock()
	}
	reset()
	t.Cleanup(reset)
	saved, savedEvery := startAutocamFFmpeg, acCheckEvery
	t.Cleanup(func() { startAutocamFFmpeg, acCheckEvery = saved, savedEvery })
}

// runUpFrames: a still field for `still` seconds, then a bowler from well beyond the
// left stumps, n frames in all.
func runUpFrames(n int, still float64) [][]byte {
	k := float64(acW) / 320
	var out [][]byte
	for i := 0; i < n; i++ {
		at := float64(i) / acFPS
		xs := []float64{150 * k}
		if at >= still {
			xs = append(xs, (20+(at-still)*35)*k)
		}
		out = append(out, acFrame(xs...))
	}
	return out
}

// fakeStream is a frame reader: frame i is written at pace(i) after it starts (0: as
// fast as it can), and it ends after the last.
func fakeStream(frames [][]byte, pace func(i int) time.Duration) (acProc, io.ReadCloser, error) {
	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		start := time.Now()
		for i, f := range frames {
			if pace != nil {
				time.Sleep(time.Until(start.Add(pace(i))))
			}
			if _, err := pw.Write(f); err != nil {
				return
			}
		}
	}()
	return fakeACProc{pw}, pr, nil
}

// A camera on wifi: every second, half the frames are held back and come in a burst.
// The delivery is timed as if they'd come steadily (it was 1.4s early, or missed).
func TestAutocamBurstyStream(t *testing.T) {
	sandbox(t, "")
	freshAutocam(t)
	UpdateState(func(s M) {
		s["autocam_replay_timing"] = true // watching only: nothing in OBS
		s["autocam_stumps"] = "0.4,0.47,0.8,0.5"
		s["camera_rtsp_url"] = "rtsp://cam/h264Preview_01_main"
	})
	frames := runUpFrames(70, 1)
	// The truth: the same frames, steadily.
	ref := autocam.New(autocam.Stumps{LX: 0.4, LY: 0.47, RX: 0.8, RY: 0.5}, autocam.Settings{})
	for i, f := range frames {
		ref.Feed(f, acW, acH, time.Duration(i)*time.Second/acFPS)
	}
	want := ref.Events()
	if len(want) != 1 || want[0].Release == 0 {
		t.Fatalf("the reference run saw %+v", want)
	}
	startAutocamFFmpeg = func(args []string) (acProc, io.ReadCloser, error) {
		return fakeStream(frames, func(i int) time.Duration {
			k := i % 10
			if k < 5 {
				i += 5 - k // held back till frame 5 of its second
			}
			return time.Duration(i) * time.Second / acFPS
		})
	}
	st := LoadState()
	stumps, _ := autocamStumps(st)
	autocamRun(st, autocamItem{}, stumps)
	acMu.Lock()
	got := acEvents
	acMu.Unlock()
	if len(got) != 1 || got[0].Release == 0 {
		t.Fatalf("bursty: saw %+v, want one delivery like %+v", got, want)
	}
	if d := got[0].Release - want[0].Release; d > 200*time.Millisecond || d < -200*time.Millisecond {
		t.Fatalf("release at %v, steadily %v", got[0].Release, want[0].Release)
	}
}

// The camera's stream drops and comes back: the same director carries on, with what it
// learnt and the deliveries it saw (the replay timing needs the last one).
func TestAutocamKeepsTheDirectorThroughAReconnect(t *testing.T) {
	sandbox(t, "")
	freshAutocam(t)
	UpdateState(func(s M) {
		s["autocam_replay_timing"] = true
		s["autocam_stumps"] = "0.4,0.47,0.8,0.5"
		s["camera_rtsp_url"] = "rtsp://cam/h264Preview_01_main"
	})
	startAutocamFFmpeg = func(args []string) (acProc, io.ReadCloser, error) {
		return fakeStream(runUpFrames(70, 1), nil)
	}
	st := LoadState()
	stumps, _ := autocamStumps(st)
	autocamRun(st, autocamItem{}, stumps)
	first := acSess
	if first == nil || len(AutocamStatus()["recent"].([]M)) != 1 {
		t.Fatalf("the first run should have seen a delivery: %v", AutocamStatus())
	}
	rel := acEvents[0].Release
	// The stream comes back: a still field, nobody bowling.
	startAutocamFFmpeg = func(args []string) (acProc, io.ReadCloser, error) {
		return fakeStream(runUpFrames(20, 99), nil)
	}
	autocamRun(LoadState(), autocamItem{}, stumps)
	if acSess != first {
		t.Fatal("a reconnect made a new director: it forgets the bowlers' marks")
	}
	if ev := acEvents; len(ev) != 1 || ev[0].Release != rel {
		t.Fatalf("the first run's delivery was lost: %+v", ev)
	}
	if acClk.lastFT <= rel {
		t.Fatalf("the clock went back after the reconnect: %v", acClk.lastFT)
	}
	// Other stumps (the next match): a new director.
	UpdateState(func(s M) { s["autocam_stumps"] = "0.3,0.47,0.8,0.5" })
	st = LoadState()
	stumps, _ = autocamStumps(st)
	autocamRun(st, autocamItem{}, stumps)
	if acSess == first {
		t.Fatal("new stumps should be a new director")
	}
}

// Changing the delay mid-match doesn't start it again (that forgot the bowlers' marks).
func TestAutocamDelayChangeDoesNotRestart(t *testing.T) {
	sandbox(t, "")
	freshAutocam(t)
	acCheckEvery = 20 * time.Millisecond
	UpdateState(func(s M) {
		s["autocam_replay_timing"] = true
		s["autocam_stumps"] = "0.4,0.47,0.8,0.5"
		s["camera_rtsp_url"] = "rtsp://cam/h264Preview_01_main"
		s["autocam_delay"] = 0.5
	})
	var mu sync.Mutex
	starts := 0
	startAutocamFFmpeg = func(args []string) (acProc, io.ReadCloser, error) {
		mu.Lock()
		starts++
		mu.Unlock()
		pr, pw := io.Pipe()
		go func() { // a still field, until it's killed
			f := acFrame(150)
			for {
				if _, err := pw.Write(f); err != nil {
					return
				}
				time.Sleep(time.Second / acFPS)
			}
		}()
		return fakeACProc{pw}, pr, nil
	}
	st := LoadState()
	stumps, _ := autocamStumps(st)
	ended := make(chan struct{})
	go func() { autocamRun(st, autocamItem{}, stumps); close(ended) }()
	time.Sleep(200 * time.Millisecond)
	UpdateState(func(s M) { s["autocam_delay"] = 1.5 })
	select {
	case <-ended:
		t.Fatal("a new delay restarted it")
	case <-time.After(300 * time.Millisecond):
	}
	// The stumps changing does start again.
	UpdateState(func(s M) { s["autocam_stumps"] = "0.3,0.47,0.8,0.5" })
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("new stumps should start it again")
	}
	if starts != 1 {
		t.Fatalf("FFmpeg started %d times", starts)
	}
}
