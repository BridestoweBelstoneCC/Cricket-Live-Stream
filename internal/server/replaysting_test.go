package server

import (
	"net/http/httptest"
	"testing"
	"time"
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
