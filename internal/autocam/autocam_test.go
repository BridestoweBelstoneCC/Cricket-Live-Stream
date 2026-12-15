package autocam

import (
	"math"
	"testing"
	"time"
)

const tw, th = 320, 180

// A pitch across the middle of the picture: stumps at x 128 and 256 (analysis pixels),
// about 13px tall people.
var testStumps = Stumps{LX: 0.4, LY: 0.47, RX: 0.8, RY: 0.5}

// person is a dark figure standing on the pitch's line at x.
type person struct{ x float64 }

// frame draws the people on a plain field, with a little fixed grain so the background
// isn't perfectly flat.
func frame(d *Director, people []person) []byte {
	b := make([]byte, tw*th)
	for i := range b {
		b[i] = byte(110 + (i*7919)%5)
	}
	lx, ly, rx, ry := testStumps.LX*tw, testStumps.LY*th, testStumps.RX*tw, testStumps.RY*th
	L := math.Hypot(rx-lx, ry-ly)
	ph := 0.09 * L
	for _, p := range people {
		feet := ly + (ry-ly)*(p.x-lx)/(rx-lx)
		for y := int(feet - ph); y <= int(feet); y++ {
			for x := int(p.x - 2); x <= int(p.x+2); x++ {
				if x >= 0 && x < tw && y >= 0 && y < th {
					b[y*tw+x] = 30
				}
			}
		}
	}
	return b
}

// play feeds `secs` of frames at 10 a second, the people placed by where(t), and
// returns every shot seen in order (repeats dropped) and the narrowest window.
func play(d *Director, from, secs float64, where func(t float64) []person) ([]Shot, float64) {
	var shots []Shot
	narrowest := 1.0
	for i := 0; i < int(secs*10); i++ {
		t := from + float64(i)/10
		at := time.Duration(t * float64(time.Second))
		d.Feed(frame(d, where(t)), tw, th, at)
		w := d.Step(at)
		narrowest = math.Min(narrowest, w.W)
		if s := d.Shot(); len(shots) == 0 || shots[len(shots)-1] != s {
			shots = append(shots, s)
		}
	}
	return shots, narrowest
}

func still(t float64) []person { return []person{{150}, {200}} }

func warm(d *Director) { play(d, 0, 3, still) }

func TestRunUpThenStrikerThenWide(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	// The bowler runs in from well beyond the left stumps (x 128) at about 3 body
	// heights a second; two fielders stand still.
	shots, narrowest := play(d, 3, 12, func(t float64) []person {
		x := 20 + (t-3)*35
		return []person{{150}, {200}, {x}}
	})
	want := []Shot{ShotWide, ShotRunUp, ShotStriker, ShotWide}
	if len(shots) != len(want) {
		t.Fatalf("shots %v, want %v", shots, want)
	}
	for i := range want {
		if shots[i] != want[i] {
			t.Fatalf("shots %v, want %v", shots, want)
		}
	}
	ev := d.Events()
	if len(ev) != 1 || ev[0].FromEnd != "left" || ev[0].Release == 0 {
		t.Fatalf("events %+v, want one run-up from the left with a release", ev)
	}
	// The release is at the bowling crease, a little before the stumps: x 121.6 is
	// reached at about 5.9s.
	if r := ev[0].Release.Seconds(); r < 5.5 || r > 6.3 {
		t.Errorf("release at %.1fs, want about 5.9s", r)
	}
	if narrowest > 0.5 {
		t.Errorf("narrowest window %.2f: it never zoomed in", narrowest)
	}
	if w := d.Step(15 * time.Second); w.W < 0.99 {
		t.Errorf("after the shot the window is %.2f wide, want the whole picture", w.W)
	}
}

func TestBowlerFoundLateStaysWide(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	// From the right, entering the picture just short of the crease: found under a
	// second out, so no cut to them, only the cut to the batter at the release.
	shots, _ := play(d, 3, 8, func(t float64) []person { return []person{{200}, {310 - (t-3)*35}} })
	if len(shots) != 3 || shots[0] != ShotWide || shots[1] != ShotStriker || shots[2] != ShotWide {
		t.Fatalf("shots %v, want wide, striker, wide", shots)
	}
	if ev := d.Events(); len(ev) != 1 || ev[0].FromEnd != "right" || ev[0].Release == 0 {
		t.Fatalf("events %+v, want one run-up from the right with a release", ev)
	}
}

func TestNoRunUpJustAfterABall(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	play(d, 3, 8, func(t float64) []person { return []person{{150}, {20 + (t-3)*35}} })
	// A fielder sprints in from the same place five seconds after the release.
	play(d, 11, 6, func(t float64) []person { return []person{{150}, {20 + (t-11)*35}} })
	if ev := d.Events(); len(ev) != 1 {
		t.Fatalf("events %+v, want only the first: nobody bowls that soon after a ball", ev)
	}
}

func TestFidgetingIsNotARunUp(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	// Someone standing beyond the stumps, shifting about: never a steady run.
	play(d, 3, 15, func(t float64) []person {
		return []person{{150}, {300 + 4*math.Sin(t*9)}}
	})
	if ev := d.Events(); len(ev) != 0 {
		t.Fatalf("events %+v, want none", ev)
	}
}

func TestBattersRunningASingleIsNotARunUp(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	// Both batters run from beside their stumps to the other end, crossing.
	play(d, 3, 6, func(t float64) []person {
		s := math.Min((t-3)*35, 128)
		return []person{{130 + s}, {254 - s}}
	})
	if ev := d.Events(); len(ev) != 0 {
		t.Fatalf("events %+v, want none: batters start beside the stumps, not beyond them", ev)
	}
}

func TestWalkingToTheCreaseIsNotABowler(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	// Someone walking briskly in from beyond the left stumps, all the way to the crease
	// and on: about 1.2 heights a second, never a bowler's pace.
	shots, _ := play(d, 3, 12, func(t float64) []person { return []person{{200}, {30 + (t-3)*14}} })
	if len(shots) != 1 || shots[0] != ShotWide {
		t.Fatalf("shots %v: a walker should never move the picture", shots)
	}
	if ev := d.Events(); len(ev) != 0 {
		t.Fatalf("events %+v: a walker was taken for a delivery", ev)
	}
	if len(d.arrivals) != 1 {
		t.Fatalf("the walk to the crease should be remembered for the feed to judge, got %d", len(d.arrivals))
	}
	// No ball recorded after it: nothing learnt.
	if d.learnt[1].ok {
		t.Fatal("a mark was learnt without a ball")
	}
}

func TestSpinnerLearntFromTheFeed(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	// A spinner: from the same mark well beyond the left stumps, at a walker's pace.
	spin := func(from float64) func(t float64) []person {
		return func(t float64) []person {
			if t < from {
				return []person{{200}}
			}
			return []person{{200}, {40 + (t-from)*14}}
		}
	}
	first, _ := play(d, 3, 9, spin(3))
	if len(first) != 1 || first[0] != ShotWide {
		t.Fatalf("first ball %v: unknown, so it stays wide", first)
	}
	d.Ball(16*time.Second, "") // the scorer records it
	if !d.learnt[1].ok {
		t.Fatal("the feed's ball should teach the left end's mark")
	}
	// The next ball, from the same mark: the whole sequence. (Starts after the gap.)
	second, _ := play(d, 30, 10, spin(30))
	want := []Shot{ShotWide, ShotRunUp, ShotStriker, ShotWide}
	if len(second) != len(want) {
		t.Fatalf("second ball %v, want %v", second, want)
	}
	for i := range want {
		if second[i] != want[i] {
			t.Fatalf("second ball %v, want %v", second, want)
		}
	}
	// Someone walking in from somewhere else is still nobody.
	d2 := len(d.Events())
	play(d, 60, 10, func(t float64) []person { return []person{{200}, {90 + (t-60)*14}} })
	if len(d.Events()) != d2 {
		t.Fatalf("a walker from another spot was taken for the spinner: %+v", d.Events())
	}
}

// A spinner's mark is their own: another bowler at that end doesn't inherit it, and the
// spinner back for a second spell is followed from their first ball.
func TestSpinnerMarkKeptForTheirNextSpell(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	spin := func(from float64) func(t float64) []person {
		return func(t float64) []person {
			if t < from {
				return []person{{200}}
			}
			return []person{{200}, {40 + (t-from)*14}}
		}
	}
	play(d, 3, 9, spin(3))
	d.Ball(16*time.Second, "Smith")
	if !d.learnt[1].ok || d.marks["Smith"].end != 1 {
		t.Fatalf("Smith's mark should be learnt at the left end: %+v %+v", d.learnt, d.marks)
	}
	// Two overs on, Jones bowls from the left: Smith's mark is no use for him.
	d.OverEnd()
	d.OverEnd()
	d.Bowling("Jones")
	if d.learnt[1].ok {
		t.Fatal("Jones took over Smith's mark")
	}
	// Smith back for a second spell: known from his first ball, the whole sequence.
	d.OverEnd()
	d.OverEnd()
	d.Bowling("Smith")
	shots, _ := play(d, 40, 10, spin(40))
	want := []Shot{ShotWide, ShotRunUp, ShotStriker, ShotWide}
	if len(shots) != len(want) {
		t.Fatalf("Smith's first ball back: %v, want %v", shots, want)
	}
	for i := range want {
		if shots[i] != want[i] {
			t.Fatalf("Smith's first ball back: %v, want %v", shots, want)
		}
	}
	// A new innings: the other side bowls, nobody's marks carry over.
	d.NewInnings()
	if d.learnt[1].ok || len(d.marks) != 0 {
		t.Fatal("a new innings should forget the marks")
	}
}

// look() only judges; it doesn't change the speed of runners it didn't pick, which the
// tracker uses to find them in the next frame.
func TestLookChangesNobody(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	play(d, 3, 1.5, func(t float64) []person { return []person{{200}, {20 + (t-3)*35}} })
	before := map[*runner]float64{}
	for _, r := range d.runners {
		before[r] = r.vx
	}
	lx, _, rx, _, L, ph := d.geo()
	d.look(d.now, lx, rx, L, ph)
	for _, r := range d.runners {
		if r.vx != before[r] {
			t.Fatalf("look changed a runner's speed: %v → %v", before[r], r.vx)
		}
	}
}

func TestHoldIgnoresRunUps(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	d.Hold(20 * time.Second) // an over's just ended
	play(d, 3, 8, func(t float64) []person { return []person{{150}, {20 + (t-3)*35}} })
	if ev := d.Events(); len(ev) != 0 {
		t.Fatalf("events %+v, want none while held", ev)
	}
}

func TestStumpsValid(t *testing.T) {
	if !testStumps.Valid() {
		t.Error("test stumps should be valid")
	}
	for _, s := range []Stumps{{}, {0.5, 0.5, 0.52, 0.5}, {0.4, 0.5, 1.2, 0.5}} {
		if s.Valid() {
			t.Errorf("%+v should not be valid", s)
		}
	}
}

func TestStepEasesAndCutsJump(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	d.target, d.cut = Window{0.3, 0.4, 0.3}, true
	if w := d.Step(4 * time.Second); w != d.target {
		t.Fatalf("a cut should jump straight there, got %+v", w)
	}
	d.target = Full
	w := d.Step(4*time.Second + 100*time.Millisecond)
	if w.W >= 0.99 || w.W <= 0.3 {
		t.Fatalf("easing back should be part way after 0.1s, got %.2f", w.W)
	}
	for ms := 4200; ms <= 8000; ms += 66 { // the server's 15 a second
		w = d.Step(time.Duration(ms) * time.Millisecond)
	}
	if w.W < 0.98 {
		t.Fatalf("after 4s it should be back to the whole picture, got %.2f", w.W)
	}
}

// The live server feeds 640x360 ten times a second: this is the cost of one frame.
func BenchmarkFeed640(b *testing.B) {
	d := New(testStumps, Settings{})
	f := make([]byte, 640*360)
	for i := range f {
		f[i] = byte(110 + (i*7919)%5)
	}
	d.Feed(f, 640, 360, 0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f[(i*977)%len(f)] ^= 0x40
		d.Feed(f, 640, 360, time.Duration(i+1)*100*time.Millisecond)
	}
}

func TestZoomLoosensTheCloseShots(t *testing.T) {
	shots := func(z float64) (bowler, striker Window) {
		d := New(testStumps, Settings{Zoom: z})
		warm(d)
		d.end = 1
		return d.onBowler(40), d.onStriker()
	}
	b1, s1 := shots(1)
	b2, s2 := shots(1.7)
	if b2.W < 1.6*b1.W || s2.W < 1.6*s1.W {
		t.Fatalf("zoom 1.7 should show about 1.7 times the width: bowler %.2f→%.2f, striker %.2f→%.2f", b1.W, b2.W, s1.W, s2.W)
	}
	if b3, _ := shots(50); b3.W != 1 {
		t.Fatalf("a huge zoom is the whole picture, got %.2f", b3.W)
	}
}

// Every ball of an over comes from one end: once the feed has confirmed a ball from the
// left, someone running in from the right is a fielder, until the over ends.
func TestTheOverIsBowledFromOneEnd(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	fromLeft := func(from float64) func(t float64) []person {
		return func(t float64) []person { return []person{{200}, {20 + (t-from)*35}} }
	}
	fromRight := func(from float64) func(t float64) []person {
		return func(t float64) []person { return []person{{200}, {315 - (t-from)*20}} }
	}
	play(d, 3, 10, fromLeft(3))
	d.Ball(15*time.Second, "")
	if d.overEnd != -1 {
		t.Fatalf("the feed's ball should set the end to the left, got %d", d.overEnd)
	}
	n := len(d.Events())
	shots, _ := play(d, 30, 8, fromRight(30))
	if len(d.Events()) != n || len(shots) != 1 {
		t.Fatalf("a runner from the other end was followed: shots %v, events %+v", shots, d.Events())
	}
	d.OverEnd()
	shots, _ = play(d, 60, 8, fromRight(60))
	if len(d.Events()) != n+1 || d.Events()[n].Release == 0 || d.Events()[n].FromEnd != "right" {
		t.Fatalf("after the over, the right end's bowler should be followed: shots %v, events %+v", shots, d.Events())
	}
}

// Got the end wrong (an over's end missed): two balls from the other end put it right.
func TestTheEndPutsItselfRight(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	d.overEnd = -1 // wrong: they're bowling from the right
	for i, from := range []float64{3, 30} {
		play(d, from, 8, func(t float64) []person { return []person{{200}, {315 - (t-from)*20}} })
		d.Ball(time.Duration(from+12)*time.Second, "")
		if i == 0 && d.overEnd != -1 {
			t.Fatal("one ball shouldn't change the end")
		}
	}
	if d.overEnd != 1 {
		t.Fatalf("two balls from the right should change the end, got %d", d.overEnd)
	}
}

// The non-striker backs up slowly as the bowler runs in behind them: the bowler, not the
// walker, gets the run-up.
func TestBowlerBehindAWalker(t *testing.T) {
	d := New(testStumps, Settings{})
	warm(d)
	shots, _ := play(d, 3, 10, func(t float64) []person {
		walker := 100 + (t-3)*12 // slow, starts first
		ps := []person{{200}, {walker}}
		if t >= 4.5 {
			ps = append(ps, person{5 + (t-4.5)*40})
		}
		return ps
	})
	ev := d.Events()
	if len(ev) != 1 || ev[0].Release == 0 {
		t.Fatalf("shots %v, events %+v: the bowler behind the walker was missed", shots, ev)
	}
	if r := ev[0].Release.Seconds(); r < 7 {
		t.Fatalf("released at %.1fs: that was the walker reaching the crease, not the bowler", r)
	}
}
