package scoring

import (
	"encoding/json"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"
)

func out(t *testing.T, e *Innings, o Outcome) string {
	t.Helper()
	o.Kind = "W"
	tok, err := e.ApplyOutcome(o)
	if err != nil {
		t.Fatalf("%+v: %v", o, err)
	}
	return tok
}

// Run out going for the second: the first one counts, to the batter and against the bowler,
// and the scorer says who's facing.
func TestRunOutKeepsTheRunsCompleted(t *testing.T) {
	e := engine()
	eq(t, out(t, e, Outcome{WicketType: "run out", Runs: 1, Fielder: "Bob Beta4", Faces: "other"}), "1W")
	eq(t, e.Total, 1)
	eq(t, e.Batters[0].Runs, 1)
	eq(t, e.Batters[0].HowOut, "RUN OUT (BETA4)")
	eq(t, e.LastWicket.Batter, "ALPHA1 1")
	eq(t, e.BowlerForOver(0).Runs, 1)
	eq(t, e.BowlerForOver(0).Wkts, 0)
	eq(t, e.PRuns, 0) // the new pair's
	eq(t, e.Striker.Name, "Alan Alpha2")
	eq(t, e.NonStriker.Name, "Alan Alpha3")

	// The non-striker out, going for a second leg bye: nobody's runs, and the new one faces.
	eq(t, out(t, e, Outcome{WicketType: "run out", Runs: 1, Off: "legbye", OutNonStriker: true, Faces: "new"}), "1lbW")
	eq(t, e.Total, 2)
	eq(t, e.Extras, 1)
	eq(t, e.Batters[1].Runs, 0)
	eq(t, e.Batters[2].HowOut, "RUN OUT")
	eq(t, e.Striker.Name, "Alan Alpha4")
	eq(t, e.BowlerForOver(0).Runs, 1)
}

// Who faces is said of the next ball, so it holds over the end of an over too.
func TestRunOutOffTheLastBallOfAnOver(t *testing.T) {
	for _, faces := range []string{"new", "other"} {
		e := engine()
		for i := 0; i < 5; i++ {
			must(t, e, "dot")
		}
		out(t, e, Outcome{WicketType: "run out", Runs: 1, Faces: faces})
		eq(t, e.OversStr(), "1.0")
		want := "Alan Alpha2"
		if faces == "new" {
			want = "Alan Alpha3"
		}
		eq(t, e.Striker.Name, want)
	}
}

func TestWicketsOffExtras(t *testing.T) {
	e := engine()
	e.SetBowler("Bob Beta7")
	eq(t, out(t, e, Outcome{WicketType: "stumped", Off: "wide", Fielder: "Bob Beta1"}), "wW")
	eq(t, e.Total, 1)
	eq(t, e.LegalBalls, 0)
	eq(t, e.Batters[0].Balls, 0) // a wide isn't faced
	eq(t, e.Batters[0].HowOut, "ST BETA1 B BETA7")
	eq(t, e.GetBowler("Bob Beta7").Wkts, 1)

	eq(t, out(t, e, Outcome{WicketType: "run out", Off: "noball", Runs: 2, Faces: "new"}), "2nbW")
	eq(t, e.Total, 4)
	eq(t, e.Extras, 2)
	eq(t, e.LegalBalls, 0)
	eq(t, e.Batters[2].Runs, 2)

	eq(t, out(t, e, Outcome{WicketType: "hit wicket"}), "W")
	eq(t, e.LastWicket.HowOut, "HIT WICKET B BETA7")
	eq(t, e.LastWicket.Type, "HIT WICKET")
	eq(t, e.GetBowler("Bob Beta7").Wkts, 2)

	before := *e
	for _, o := range []Outcome{
		{WicketType: "bowled", Off: "wide"}, {WicketType: "stumped", Off: "noball"}, {WicketType: "caught", Runs: 1},
		{WicketType: "run out", Runs: 4}, {WicketType: "run out", Off: "sideways"}, {WicketType: "run out", Faces: "me"},
	} {
		o.Kind = "W"
		if _, err := e.ApplyOutcome(o); err == nil {
			t.Errorf("%+v was let through", o)
		}
	}
	if e.Total != before.Total || e.Wkts != before.Wkts || e.LegalBalls != before.LegalBalls {
		t.Error("a refused wicket changed the book")
	}
}

func TestByesOffANoBallAndFives(t *testing.T) {
	e := engine()
	tok, err := e.ApplyOutcome(Outcome{Kind: "noball", Runs: 3, Byes: true})
	if err != nil {
		t.Fatal(err)
	}
	eq(t, tok, "nb+3")
	eq(t, e.Total, 4)
	eq(t, e.Extras, 4)
	eq(t, e.Batters[0].Runs, 0)
	eq(t, e.BowlerForOver(0).Runs, 1)
	eq(t, e.Striker.Name, "Alan Alpha2") // they ran three
	must(t, e, "5")
	eq(t, e.Batters[1].Runs, 5)
	eq(t, e.Batters[1].Fours, 0)
	eq(t, e.Striker.Name, "Alan Alpha1")
	must(t, e, "bye", 3)
	eq(t, e.Total, 12)
}

func TestRetiring(t *testing.T) {
	e := engine()
	must(t, e, "4")
	if err := e.Retire("Alan Alpha1", false); err != nil {
		t.Fatal(err)
	}
	eq(t, e.Wkts, 0)
	eq(t, e.Striker.Name, "Alan Alpha3")
	eq(t, e.Frame(1)["card_b1_out"], "RETIRED NOT OUT")
	if err := e.Retire("Alan Alpha1", false); err == nil {
		t.Error("retired somebody who isn't in")
	}
	// Back in at the next wicket, in place of the one who'd come in, and carries on from 4.
	out(t, e, Outcome{WicketType: "bowled"})
	eq(t, e.Striker.Name, "Alan Alpha4")
	if err := e.ChooseNextBatter("Alan Alpha1"); err != nil {
		t.Fatal(err)
	}
	must(t, e, "2")
	eq(t, e.Batters[0].Runs, 6)
	eq(t, e.Frame(1)["card_b1_out"], "")
	eq(t, e.Frame(1)["card_b4_name"], "") // waiting again
	out(t, e, Outcome{WicketType: "bowled"})
	eq(t, e.Striker.Name, "Alan Alpha4")

	// Retired out is a wicket, and nobody's.
	if err := e.Retire("Alan Alpha2", true); err != nil {
		t.Fatal(err)
	}
	eq(t, e.Wkts, 3)
	eq(t, e.LastWicket.Type, "RETIRED OUT")
	eq(t, e.LastWicket.Bowler, "")
}

// Everyone retired comes back before the innings can end, and the last pair can't retire.
func TestRetiredBattersComeBackAtTheEnd(t *testing.T) {
	e := engine()
	if err := e.Retire("Alan Alpha1", false); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 9; i++ {
		must(t, e, "W")
	}
	eq(t, e.Wkts, 9)
	eq(t, e.Complete(), false)
	if e.Striker.Name != "Alan Alpha1" && e.NonStriker.Name != "Alan Alpha1" {
		t.Fatalf("%s and %s are in", e.Striker.Name, e.NonStriker.Name)
	}
	if err := e.Retire("Alan Alpha1", false); err == nil {
		t.Error("retired with nobody to come in")
	}
	must(t, e, "W")
	eq(t, e.Complete(), true)
}

func TestBowlerChoices(t *testing.T) {
	e := engine()
	for _, b := range []string{"Bob Beta2", "Bob Beta9", "Bob Beta2", "Bob Beta5"} {
		e.SetBowler(b)
		for i := 0; i < 6; i++ {
			must(t, e, "1")
		}
	}
	c := e.BowlerChoices()
	eq(t, len(c), 11)
	eq(t, c[0], BowlerChoice{Name: "Bob Beta2", Figs: "2-0-12-0"})
	eq(t, c[1].Name, "Bob Beta9")
	eq(t, c[2], BowlerChoice{Name: "Bob Beta1"})
	eq(t, c[10], BowlerChoice{Name: "Bob Beta5", Figs: "1-0-6-0", Last: true})
}

// A phone with no signal names who's out: it can't know who's on strike by then.
func TestRunOutByName(t *testing.T) {
	s := session(t)
	apply(t, s, ball("1"), Event{"event": "ball", "kind": "W", "wicket_type": "run out", "out": "Alan Alpha1", "runs": 1, "faces": "new"})
	eq(t, s.Current().Batters[0].HowOut, "RUN OUT")
	eq(t, s.LastAction(), "WICKET, Alan Alpha1 run out")
	if s.Apply(Event{"event": "ball", "kind": "W", "wicket_type": "run out", "out": "Nobody"}) == nil {
		t.Error("ran out somebody who isn't in")
	}
}

func TestLastActionWords(t *testing.T) {
	s := session(t)
	eq(t, s.LastAction(), "")
	for _, c := range []struct {
		ev   Event
		want string
	}{
		{ball("4"), "4 by Alan Alpha1"}, {ball("dot"), "dot ball"},
		{Event{"event": "ball", "kind": "wide", "runs": 2}, "wide + 2"},
		{Event{"event": "ball", "kind": "legbye", "runs": 1}, "1 leg bye"},
		{Event{"event": "ball", "kind": "bye", "runs": 3}, "3 byes"},
		{Event{"event": "swap_strike"}, "swapped strike"},
		{Event{"event": "retire", "name": "Alan Alpha1"}, "Alan Alpha1 retired"},
		{Event{"event": "bowler", "name": "Bob Beta3"}, "bowler Bob Beta3"},
		{ball("W"), "WICKET, " + "Alan Alpha2" + " bowled"},
	} {
		if c.ev.Str("kind") == "W" {
			c.want = "WICKET, " + s.Current().Striker.Name + " bowled"
		}
		apply(t, s, c.ev)
		eq(t, s.LastAction(), c.want)
	}
}

// Thousands of random balls of every kind: the book balances after each, undo is exactly
// never having pressed it, and a restart finds the same match.
func TestEveryKindOfBallBalances(t *testing.T) {
	rng := rand.New(rand.NewSource(37))
	pick := func(s ...string) string { return s[rng.Intn(len(s))] }
	frame := func(s *Session) string {
		b, _ := json.Marshal([]any{s.InningsNo(), s.Current().Frame(s.InningsNo()), s.ScorecardText()})
		return string(b)
	}
	kinds := map[string]int{}
	for match := 0; match < 40; match++ {
		s := session(t)
		s.File = "" // saved once at the end: 40 matches of fsync is a minute
		for i := 0; i < 130 && !s.MatchOver(); i++ {
			inn := s.Current()
			if inn.Complete() {
				apply(t, s, Event{"event": "start_innings"})
				continue
			}
			ev := ball(pick("dot", "1", "1", "2", "3", "4", "5", "6"))
			pair := []string{inn.Striker.Name, inn.NonStriker.Name}
			switch rng.Intn(9) {
			case 0:
				ev = Event{"event": "ball", "kind": pick("wide", "noball", "bye", "legbye"), "runs": rng.Intn(4), "byes": rng.Intn(2) == 0}
			case 1:
				ev = Event{"event": "ball", "kind": "W", "wicket_type": "run out", "runs": rng.Intn(4), "out": pick(pair...),
					"off": pick("", "", "wide", "noball", "bye", "legbye"), "faces": pick("new", "other", "")}
			case 2:
				ev = Event{"event": "ball", "kind": "W", "wicket_type": pick("bowled", "caught", "lbw", "stumped", "hit wicket")}
			case 3:
				ev = Event{"event": "ball", "kind": "W", "wicket_type": pick("stumped", "hit wicket"), "off": "wide"}
			case 4:
				ev = Event{"event": "retire", "name": pick(pair...), "out": rng.Intn(3) == 0}
			case 5:
				ev = Event{"event": "bowler", "name": inn.Fielders[rng.Intn(11)]}
			}
			before := frame(s)
			if s.Apply(ev) != nil {
				eq(t, frame(s), before) // refused: nothing may have moved
				continue
			}
			kinds[ev.Str("event")+" "+ev.Str("kind")+" "+ev.Str("off")]++
			after := frame(s)
			if _, err := s.Undo(); err != nil {
				t.Fatal(err)
			}
			eq(t, frame(s), before)
			apply(t, s, ev)
			eq(t, frame(s), after)

			inn = s.Current() // the undo made a new one
			bat, bowl, legal, wkts, credited := 0, 0, 0, 0, 0
			for _, b := range inn.Batters {
				bat += b.Runs
				if b.HowOut != "" {
					wkts++
					if !strings.HasPrefix(b.HowOut, "R") {
						credited++
					}
				}
			}
			taken := 0
			for _, w := range inn.AllBowlers() {
				bowl += w.Runs
				legal += w.Legal
				taken += w.Wkts
			}
			if bat+inn.Extras != inn.Total || wkts != inn.Wkts || taken != credited || legal != inn.LegalBalls || bowl > inn.Total {
				t.Fatalf("after %v: %d off the bat + %d extras for %d; %d out of %d; bowlers have %d of %d, %d balls of %d",
					ev, bat, inn.Extras, inn.Total, wkts, inn.Wkts, taken, credited, legal, inn.LegalBalls)
			}
			if !inn.Complete() && (inn.Striker == inn.NonStriker || inn.Striker.HowOut != "" || inn.NonStriker.HowOut != "" ||
				inn.Striker.Retired || inn.NonStriker.Retired) {
				t.Fatalf("after %v: %+v and %+v are in", ev, inn.Striker, inn.NonStriker)
			}
		}
		s.File = filepath.Join(t.TempDir(), "m.json")
		s.Save()
		back, err := LoadSession(s.File)
		if err != nil {
			t.Fatal(err)
		}
		eq(t, frame(back), frame(s))
	}
	for _, k := range []string{"ball W wide", "ball W noball", "ball W legbye", "retire  ", "ball noball "} {
		if kinds[k] < 5 {
			t.Errorf("%q came up only %d times", k, kinds[k])
		}
	}
}
