package scoring

import (
	"path/filepath"
	"strings"
	"testing"
)

func reviseSession(t *testing.T, file string) *Session {
	t.Helper()
	return NewSession(Config{"home": "Home CC", "away": "Away CC", "batting_first": "home", "max_overs": 20}, file)
}

func do(t *testing.T, s *Session, evs ...Event) {
	t.Helper()
	for _, e := range evs {
		if err := s.Apply(e); err != nil {
			t.Fatalf("%v: %v", e, err)
		}
	}
}

func TestReviseOversAndTarget(t *testing.T) {
	file := filepath.Join(t.TempDir(), "s.json")
	s := reviseSession(t, file)
	six := Event{"event": "ball", "kind": "6", "runs": 0}
	do(t, s, six, six, six)
	for _, bad := range []Event{{"event": "revise"}, {"event": "revise", "target": 50}, {"event": "revise", "overs": 121},
		{"event": "revise", "overs": -1}, {"event": "revise", "overs": "ten"}} {
		if s.Apply(bad) == nil {
			t.Errorf("accepted %v", bad)
		}
	}
	// A first innings cut to 10 overs: the reply gets 10 too.
	do(t, s, Event{"event": "revise", "overs": 10}, Event{"event": "end_innings"}, Event{"event": "start_innings"})
	if s.Current().MaxOvers != 10 || *s.Current().Target != 19 {
		t.Fatalf("reply: %d overs, target %d", s.Current().MaxOvers, *s.Current().Target)
	}
	do(t, s, six, Event{"event": "revise", "overs": 5, "target": 12})
	if s.MatchOver() {
		t.Error("over at 6, needing 12")
	}
	// Kept through a restart, undone and redone, and a corrected ball.
	back, err := LoadSession(file)
	if err != nil || *back.Current().Target != 12 || back.Current().MaxOvers != 5 {
		t.Fatalf("after a restart: %v", err)
	}
	if _, err := s.Undo(); err != nil || *s.Current().Target != 19 || s.Current().MaxOvers != 10 {
		t.Error("undo didn't put the target back")
	}
	do(t, s, Event{"event": "revise", "target": 12})
	if err := s.EditBall(0, Event{"event": "ball", "kind": "4", "runs": 0}); err != nil || *s.Current().Target != 12 {
		t.Errorf("after correcting a ball: %v", err)
	}
	do(t, s, six)
	txt := s.ScorecardText()
	if !s.MatchOver() || !strings.Contains(txt, "Revised target: 12 to win from 10 overs") || !strings.Contains(txt, "Away CC won by 10 wickets") {
		t.Errorf("%s", txt)
	}
}

func TestReviseDecidesAMatchRainEnds(t *testing.T) {
	for _, c := range []struct {
		target int
		want   string
	}{{8, "Home CC won by 1 run"}, {7, "Match tied"}, {6, "Away CC won by 10 wickets"}} {
		s := reviseSession(t, "")
		six := Event{"event": "ball", "kind": "6", "runs": 0}
		do(t, s, six, six, Event{"event": "end_innings"}, Event{"event": "start_innings"}, six,
			Event{"event": "revise", "target": c.target}, Event{"event": "end_innings"})
		if txt := s.ScorecardText(); !strings.Contains(txt, "RESULT: "+c.want) {
			t.Errorf("target %d: %s", c.target, txt[strings.Index(txt, "RESULT"):])
		}
	}
}
