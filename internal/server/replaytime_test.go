package server

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"cricketstream/internal/autocam"
	"cricketstream/internal/obsws/obswstest"
)

func TestReplayWindow(t *testing.T) {
	// A 25s clip ending at 1000; the ball at 985: start at 981, 6s in, 13s shown.
	off, show := replayWindow(985, 1000, 25)
	if off != 6 || show != 13 {
		t.Fatalf("offset %v show %v", off, show)
	}
	// The ball near the clip's start: from the start, still the shot and after.
	if off, _ := replayWindow(976, 1000, 25); off != 0 {
		t.Fatalf("offset %v, want 0", off)
	}
	// The ball near its end: never past it, at least 3s shown.
	off, show = replayWindow(999, 1000, 25)
	if off > 22 || show < 3 {
		t.Fatalf("offset %v show %v", off, show)
	}
}

// seenAt makes the director's record of a delivery released at unix time rel.
func seenAt(t *testing.T, rel float64) {
	t.Helper()
	start := time.Unix(0, int64((rel-100)*1e9))
	clk := newACClock(acFPS)
	clk.frame(start) // frame time 0 came at start
	acMu.Lock()
	acClk = clk
	acEvents = []autocam.Event{{RunUp: 97 * time.Second, Release: 100 * time.Second, FromEnd: "left"}}
	acMu.Unlock()
	t.Cleanup(func() { acMu.Lock(); acClk, acEvents = nil, nil; acMu.Unlock() })
}

func TestAutocamLastRelease(t *testing.T) {
	seenAt(t, 5000)
	st := M{"autocam_delay": 0.5}
	if r, ok := autocamLastRelease(st, 5010); !ok || r != 5000.5 {
		t.Fatalf("got %v %v, want 5000.5 (OBS shows it half a second later)", r, ok)
	}
	if _, ok := autocamLastRelease(st, 4990); ok {
		t.Fatal("a delivery after the replay was asked for")
	}
	if _, ok := autocamLastRelease(st, 5060); ok {
		t.Fatal("a delivery a minute before is another ball")
	}
	if _, ok := replayTimed(M{}, 5010); ok {
		t.Fatal("timing is off by default")
	}
}

// Timed: a quick scorer's replay waits for the reaction, then the clip is moved to the
// ball (4s before it) and shown for 13s.
func TestTimedReplaySeeksToTheBall(t *testing.T) {
	_, folder := replayRig(t, true, true)
	var mu sync.Mutex
	cursor := -1.0
	srv := obswstest.New("", func(typ string, d map[string]any) (bool, map[string]any) {
		switch typ {
		case "SaveReplayBuffer":
			os.WriteFile(filepath.Join(folder, "Replay new.mp4"), []byte("y"), 0o644)
		case "GetMediaInputStatus":
			return true, map[string]any{"mediaDuration": 25000.0, "mediaState": "OBS_MEDIA_STATE_PLAYING"}
		case "SetMediaInputCursor":
			mu.Lock()
			cursor, _ = d["mediaCursor"].(float64)
			mu.Unlock()
		}
		return true, nil
	})
	t.Cleanup(srv.Close)
	var slept []time.Duration
	replaySleep = func(d time.Duration) { slept = append(slept, d) }
	seenAt(t, now()-3) // bowled 3s before the scorer's entry
	tg := srv.Target()
	UpdateState(func(s M) {
		s["obs_host"], s["obs_port"] = tg.Host, tg.Port
		s["autocam_replay_timing"], s["replay_archive"] = true, false
	})

	ObsTriggerReplay(LoadState(), "Six")
	if len(slept) == 0 || slept[0] < 5500*time.Millisecond || slept[0] > 6500*time.Millisecond {
		t.Fatalf("should wait about 6s for the reaction first, slept %v", slept)
	}
	// The clip ends when it's saved, 25s long. The wait is a stub here, so it's saved at
	// once: the ball 3s from its end, and 4s before that is 18s in.
	mu.Lock()
	defer mu.Unlock()
	if cursor < 17000 || cursor > 19000 {
		t.Fatalf("seeked to %vms, want about 18000", cursor)
	}
	// Shown to the clip's end (7s left after the seek): never past it. With a real wait,
	// the clip runs on 9s after the ball and 13s are shown.
	if last := slept[len(slept)-1]; last < 6500*time.Millisecond || last > 7500*time.Millisecond {
		t.Fatalf("should show the 7s left in the clip, slept %v", slept)
	}
}
