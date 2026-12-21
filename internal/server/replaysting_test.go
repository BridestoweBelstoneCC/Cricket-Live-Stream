package server

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"cricketstream/internal/obsws/obswstest"
)

// The overlay's open request is answered the moment a sting comes; a fresh page (no
// after) only learns where the count is, so it never plays an old one; a quiet wait ends
// with nothing.
func TestReplayStingWakesTheWaitingOverlay(t *testing.T) {
	sandbox(t, "")
	r := httptest.NewRequest("GET", "/replay/sting", nil)
	start := gi(stingAfter(r, -1, 0), "seq", 0)

	got := make(chan M, 1)
	go func() { got <- stingAfter(r, int64(start), 5*time.Second) }()
	time.Sleep(50 * time.Millisecond)
	replaySting("in", "SIX · Smith 45*")
	select {
	case m := <-got:
		mustEq(t, gs(m, "kind", ""), "in")
		mustEq(t, gs(m, "caption", ""), "SIX · Smith 45*")
		mustEq(t, gi(m, "seq", 0), start+1)
	case <-time.After(2 * time.Second):
		t.Fatal("the waiting request wasn't answered")
	}
	// Just missed (it came between two requests): still given it.
	mustEq(t, gs(stingAfter(r, int64(start), time.Second), "kind", ""), "in")
	// Nothing new: an empty answer at the end of the wait.
	m := stingAfter(r, int64(start+1), 30*time.Millisecond)
	if _, has := m["kind"]; has {
		t.Fatal("a sting from nowhere:", m)
	}
}

// Every replay cut is told first: in, the side-on clip, out.
func TestReplayCutsAreStung(t *testing.T) {
	replayRig(t, true, true)
	var kinds []string
	saved := stingSleep
	stingSleep = func(time.Duration) {
		stingMu.Lock()
		kinds = append(kinds, gs(stingLast, "kind", ""))
		stingMu.Unlock()
	}
	t.Cleanup(func() { stingSleep = saved })
	ObsTriggerReplay(LoadState(), "Six")
	eqv(t, kinds, []string{"in", "out"})
}

// A replay that comes while another is on air takes the way back the moment it changes the
// clip. Left with the old one, its end wiped "Back to Live" and cut to the match over the
// new clip, which then wiped back in (seen in the fault test, 2026-12-21).
func TestANewReplayOnAirTakesTheWayBack(t *testing.T) {
	_, folder := replayRig(t, true, true)
	older := replayLatest.Add(1) // a replay on air, still playing
	var ownedAtLoad bool
	srv := obswstest.New("", func(typ string, d map[string]any) (bool, map[string]any) {
		switch typ {
		case "GetCurrentProgramScene":
			return true, map[string]any{"currentProgramSceneName": "Replay", "sceneName": "Replay"}
		case "SaveReplayBuffer":
			os.WriteFile(filepath.Join(folder, "Replay newer.mp4"), []byte("y"), 0o644)
		case "SetInputSettings":
			ownedAtLoad = replayLatest.Load() == older
		}
		return true, nil
	})
	t.Cleanup(srv.Close)
	tg := srv.Target()
	setState(t, M{"obs_host": tg.Host, "obs_port": tg.Port})
	var kinds []string
	saved := stingSleep
	stingSleep = func(time.Duration) {
		stingMu.Lock()
		kinds = append(kinds, gs(stingLast, "kind", ""))
		stingMu.Unlock()
	}
	t.Cleanup(func() { stingSleep = saved })

	ObsTriggerReplay(LoadState(), "Six")
	if ownedAtLoad {
		t.Fatal("the replay on air still owned the way back once its clip was replaced")
	}
	// The older one's end now does nothing: no wipe, no cut.
	cuts := 0
	replayBack(LoadState(), older, "Main", func(string, any) bool { cuts++; return true })
	mustEq(t, cuts, 0)
	eqv(t, kinds, []string{"in", "out"})
}
