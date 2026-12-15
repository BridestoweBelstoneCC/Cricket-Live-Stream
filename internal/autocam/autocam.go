// Package autocam is the AI camera operator (BETA): from one fixed wide camera it
// decides where a virtual camera points, delivery by delivery:
//
//	run-up  -> close on the bowler, following them in
//	bowl    -> at the bowling crease, cut to the batter on strike, who plays the shot
//	wide    -> after the shot, the whole picture, until the next run-up
//
// It doesn't use a neural network. The camera doesn't move, so the bowler running in is
// movement along the line of the pitch, from well beyond one set of stumps toward the
// other, while the rest of the field waits. Small greyscale frames (the camera's
// sub-stream) a few times a second are plenty, on any computer's processor. The
// striker needs no finding at all: they're at the crease at the far end.
//
// Everything here is pure: frames and times in, a window to show out. internal/server
// feeds it from FFmpeg and moves OBS's crop. The rules were worked out on last season's
// streams (autocam/ on the autocam-research branch), where a YOLO detector found the
// same run-ups; this is the same director with movement in place of the detector.
package autocam

import (
	"math"
	"time"
)

// Trace, when set, is told why each run-up was taken (tuning, and the server's log).
var Trace func(format string, args ...any)

// Stumps is the base of each set of stumps, as fractions of the picture (0-1), left
// set first. Drawn once per match: the strip moves from match to match.
type Stumps struct{ LX, LY, RX, RY float64 }

// Valid: two points far enough apart to be a pitch.
func (s Stumps) Valid() bool {
	in := func(v float64) bool { return v > 0 && v < 1 }
	return in(s.LX) && in(s.LY) && in(s.RX) && in(s.RY) && s.RX-s.LX > 0.05
}

// Window is what to show: centre and width as fractions of the picture's width and
// height (a 16:9 window of a 16:9 picture: its height is W of the height).
type Window struct{ X, Y, W float64 }

// Full is the whole picture.
var Full = Window{0.5, 0.5, 1}

// Shot is what the director is doing.
type Shot string

const (
	ShotWide    Shot = "wide"
	ShotRunUp   Shot = "runup"
	ShotStriker Shot = "striker"
)

// Event is a delivery as the director saw it, for the panel and the log.
type Event struct {
	RunUp   time.Duration // since the director started
	Release time.Duration // 0: not seen (the run-up was given up)
	FromEnd string        // "left" or "right": where the bowler ran in from
}

// mark is where an end's bowler has been starting their run-up.
type mark struct {
	x  float64
	ok bool
}

// bowlerMark is a bowler's own mark, at the end (0 the right, 1 the left) they bowl from.
type bowlerMark struct {
	mark
	end int
}

// arrival is a slow mover reaching the crease: maybe a spinner's delivery.
type arrival struct {
	t      time.Duration
	end    int
	startX float64
}

func endIndex(end int) int {
	if end < 0 {
		return 1
	}
	return 0
}

// Settings are the tunables; zero values take the defaults below.
type Settings struct {
	StrikerHold time.Duration // how long on the batter after release
	MaxRunUp    time.Duration // a "run-up" longer than this wasn't one
	MinZoomW    float64       // tightest window, as a fraction of the picture's width
	Zoom        float64       // how loose the close shots are: 1 is as close as it goes, 2 shows twice the width
	MinBowler   time.Duration // a bowler found closer to the crease than this stays wide (two cuts in a blink)
	MaxBusy     float64       // more of the field moving than this, and it's not a run-up
	MinSpeed    float64       // anyone this fast toward the stumps is followed (quietly, staying wide): body heights a second
	FastSpeed   float64       // this fast, and it's a run-up straight away: a pace bowler
	PeakSpeed   float64       // and gets this fast before the crease, or it was someone walking (heights a second)
	Beyond      float64       // a run-up starts at least this far beyond the stumps (pitch lengths)
	FgThreshold float64       // how different from the background a pixel is to count as moving
	PersonH     float64       // a person's height, in pitch lengths (side on, about 0.09)
	ReleaseAt   float64       // the ball's let go this far before the stumps (pitch lengths)
	Gap         time.Duration // no run-up this soon after a ball's bowled: fielders chase and throw, nobody bowls
	EndSwitch   int           // balls in a row from the other end before it believes the end has changed (-1: never learn the end)
}

func (s Settings) withDefaults() Settings {
	if s.StrikerHold == 0 {
		s.StrikerHold = 3 * time.Second
	}
	if s.MaxRunUp == 0 {
		s.MaxRunUp = 8 * time.Second // a spinner from a long way back
	}
	if s.Zoom < 1 {
		s.Zoom = 1
	}
	if s.MinZoomW == 0 {
		s.MinZoomW = 0.2
	}
	if s.MaxBusy == 0 {
		s.MaxBusy = 0.03
	}
	if s.MinSpeed == 0 {
		s.MinSpeed = 0.9
	}
	if s.EndSwitch == 0 {
		s.EndSwitch = 2
	}
	if s.FastSpeed == 0 {
		s.FastSpeed = 1.5
	}
	if s.PeakSpeed == 0 {
		s.PeakSpeed = 1.5
	}
	if s.Beyond == 0 {
		s.Beyond = 0.02
	}
	if s.FgThreshold == 0 {
		s.FgThreshold = 18
	}
	if s.PersonH == 0 {
		s.PersonH = 0.09
	}
	if s.ReleaseAt == 0 {
		s.ReleaseAt = 0.05
	}
	if s.Gap == 0 {
		s.Gap = 12 * time.Second
	}
	if s.MinBowler == 0 {
		s.MinBowler = 1200 * time.Millisecond
	}
	return s
}

// runner is a moving blob along the pitch's line, followed frame to frame by position
// and speed (no ids to lose: a blurred bowler is found in some frames and not others).
type runner struct {
	x, vx float64 // analysis pixels, pixels a second
	from  float64 // where they last stood still (or came into view): a bowler's mark
	born  time.Duration
	seen  time.Duration
	mass  float64
	hits  int
	past  []sample // where they've been, the last couple of seconds
}

type sample struct {
	t time.Duration
	x float64
}

// peak is the fastest they've moved in direction dir over any 0.6s of what's been seen
// of them (the last two seconds): from before the run-up was spotted too, which is
// usually the fastest part when they're spotted late.
func (r *runner) peak(dir float64) float64 {
	best := 0.0
	j := 0
	for i := range r.past {
		for j < i && r.past[i].t-r.past[j].t > 600*time.Millisecond {
			j++
		}
		if j < i && r.past[i].t-r.past[j].t >= 500*time.Millisecond {
			if v := (r.past[i].x - r.past[j].x) * dir / (r.past[i].t - r.past[j].t).Seconds(); v > best {
				best = v
			}
		}
	}
	return best
}

// at is where the runner was at t (the nearest sample at or before it), and whether
// they were seen that long ago at all.
func (r *runner) at(t time.Duration) (float64, bool) {
	for i := len(r.past) - 1; i >= 0; i-- {
		if r.past[i].t <= t {
			return r.past[i].x, true
		}
	}
	return 0, false
}

// Director decides the shot. Feed it frames in time order; ask it for the window as
// often as the picture should move (it eases between its decisions).
type Director struct {
	st  Stumps
	set Settings

	w, h  int       // analysis frame size
	bg    []float32 // the background: what the camera sees when nothing moves
	fg    []bool
	prev  []byte  // the last frame
	still []uint8 // frames each pixel has been "moving" without changing

	shot    Shot
	since   time.Duration // when the shot began
	now     time.Duration
	end     int // the bowler's end: +1 from the right (running left), -1 from the left
	bowler  *runner
	runners []*runner
	target  Window
	cut     bool    // the next window jumps instead of easing
	quiet   bool    // following a bowler found too late to show: stay wide till the release
	runV    float64 // the bowler's speed when the run-up was found (pixels a second)
	peak    float64 // the fastest they've gone since, over 0.6s (pixels a second)
	trial   bool    // following a slow mover quietly: a spinner, or someone walking
	known   bool    // this run-up starts where this end's bowler has been starting
	startX  float64 // where this run-up began

	// A spinner runs in no faster than a fielder walks in, so speed can't tell them
	// apart. What a bowler does that a walker doesn't is start from the same mark every
	// ball. learnt is each end's mark ([0] the right, [1] the left), learnt when the
	// scorer's feed records a ball just after a slow mover reached the crease.
	learnt   [2]mark
	arrivals []arrival
	// Each bowler's own mark, by the name the scorer's feed gives: a spinner back for a
	// second spell is known from their first ball. endBowler is who's at each end.
	marks     map[string]bowlerMark
	endBowler [2]string
	arrived   time.Duration
	walker    *runner // who arrived: still walking, and not a bowler for 3s

	// Every ball of an over is bowled from the same end. overEnd is that end (1 from the
	// right, -1 from the left, 0 not known yet), learnt from the balls the feed records
	// and swapped at each over's end (OverEnd); a run-up from the other end is someone
	// else (a fielder walking in) and isn't followed, only noted (otherSeen). endMiss
	// counts balls in a row that seem to have come from the other end: EndSwitch of them,
	// and it was wrong (an over's end missed).
	overEnd   int
	endMiss   int
	otherSeen time.Duration
	busy      float64 // how much of the corridor around the pitch is moving (0-1)
	corridor  []int   // where busy is measured (setCorridor)

	holdUntil time.Duration // no run-ups before this (the change of ends)

	cur        Window
	vx, vy, vw float64
	lastStep   time.Duration
	stepped    bool
	events     []Event
}

// New makes a director for one match's stumps.
func New(st Stumps, set Settings) *Director {
	return &Director{st: st, set: set.withDefaults(), shot: ShotWide, target: Full, cur: Full}
}

// NewInnings forgets each end's bowlers and which end is bowling: the other side bowls now.
func (d *Director) NewInnings() {
	d.overEnd, d.endMiss = 0, 0
	d.learnt = [2]mark{}
	d.endBowler = [2]string{}
	d.marks = nil
}

// OverEnd says the feed has an over finished: the next comes from the other end.
func (d *Director) OverEnd() {
	d.overEnd, d.endMiss = -d.overEnd, 0
}

// Bowling says the scorer's feed names this over's bowler. A bowler whose mark it learnt
// in an earlier spell from this end is followed from their first ball back; a new bowler
// at an end means the last one's mark is no use there. "" says nothing.
func (d *Director) Bowling(name string) {
	if name != "" && d.overEnd != 0 {
		d.setBowler(endIndex(d.overEnd), name)
	}
}

// setBowler puts name at end i (0 the right, 1 the left), with their mark if they have
// one from that end.
func (d *Director) setBowler(i int, name string) {
	if d.endBowler[i] == name {
		return
	}
	old := d.endBowler[i]
	d.endBowler[i] = name
	if old == "" && d.learnt[i].ok {
		// Learnt before anyone was named at this end: it was this bowler's.
		d.keepMark(i)
		return
	}
	if m, ok := d.marks[name]; ok && m.end == i {
		d.learnt[i] = m.mark
	} else {
		d.learnt[i] = mark{}
	}
}

// keepMark remembers end i's mark as its bowler's own.
func (d *Director) keepMark(i int) {
	if n := d.endBowler[i]; n != "" && d.learnt[i].ok {
		if d.marks == nil {
			d.marks = map[string]bowlerMark{}
		}
		d.marks[n] = bowlerMark{d.learnt[i], i}
	}
}

// Hold ignores run-ups until t. The server calls it when the scorer's feed says an over
// has just finished: at the change of ends fielders jog across along the pitch's line,
// which is the commonest thing taken for a bowler.
func (d *Director) Hold(until time.Duration) {
	if until > d.holdUntil {
		d.holdUntil = until
	}
}

// Ball says the scorer's feed has just recorded a ball (a few seconds after it was
// bowled) by bowler ("" if the feed doesn't say). If a slow mover reached the crease
// just before and no run-up explains the ball, that was the bowler: where they started
// is this end's mark (and the bowler's own) from now on.
func (d *Director) Ball(t time.Duration, bowler string) {
	// Which end it came from: the delivery it showed, else someone reaching the crease.
	end := 0
	for i := len(d.events) - 1; i >= 0; i-- { // the newest that fits; older ones can stop the look
		e := d.events[i]
		if e.RunUp < t-time.Minute {
			break
		}
		if e.Release > 0 && e.Release >= t-25*time.Second && e.Release <= t-time.Second {
			end = 1
			if e.FromEnd == "left" {
				end = -1
			}
			break
		}
	}
	if end == 0 && d.overEnd != 0 && d.otherSeen >= t-25*time.Second && d.otherSeen <= t-time.Second {
		end = -d.overEnd
	}
	if end == 0 {
		for _, a := range d.arrivals {
			if a.t >= t-25*time.Second && a.t <= t-time.Second {
				end = a.end
			}
		}
	}
	switch {
	case end == 0 || d.set.EndSwitch < 0: // -1: no end rule (for comparing)
	case d.overEnd == 0 || end == d.overEnd:
		d.overEnd, d.endMiss = end, 0
	default:
		if d.endMiss++; d.endMiss >= d.set.EndSwitch {
			if Trace != nil {
				Trace("  bowling from the %s end now (%.1fs)", endName(end), t.Seconds())
			}
			d.overEnd, d.endMiss = end, 0
		}
	}
	// The ball came from this over's end (or can't be told): that's where the bowler is.
	if (end == 0 || end == d.overEnd) && d.endMiss == 0 {
		d.Bowling(bowler)
	}
	var got *arrival
	for i := range d.arrivals {
		a := &d.arrivals[i]
		if a.t >= t-25*time.Second && a.t <= t-time.Second {
			got = a
		}
	}
	if got != nil {
		for i := len(d.events) - 1; i >= 0 && d.events[i].RunUp >= got.t-time.Minute; i-- {
			if e := d.events[i]; e.Release > 0 && e.Release >= got.t-3*time.Second && e.Release <= t {
				got = nil // a run-up it saw explains the ball
				break
			}
		}
	}
	if got != nil && got.end == d.overEnd {
		d.learnt[endIndex(got.end)] = mark{got.startX, true}
		d.keepMark(endIndex(got.end))
		if Trace != nil {
			Trace("  learnt the %s end's mark at x %.0f (%.1fs)", map[int]string{1: "right", -1: "left"}[got.end], got.startX, t.Seconds())
		}
	}
	d.arrivals = d.arrivals[:0]
}

// Rebase forgets the background, which is learnt again from the next frame: for when
// the picture jumped (a stream reconnecting, or a recording with cut-aways in it).
func (d *Director) Rebase() { d.bg = nil }

func endName(end int) string {
	if end < 0 {
		return "left"
	}
	return "right"
}

// Shot is what it's doing now.
func (d *Director) Shot() Shot {
	if d.shot == ShotRunUp && d.quiet {
		return ShotWide
	}
	return d.shot
}

// Events are the deliveries seen so far, oldest first.
func (d *Director) Events() []Event { return append([]Event(nil), d.events...) }

// Latest is how many deliveries it's seen and the newest (to tell when Events changed
// without copying them every frame).
func (d *Director) Latest() (int, Event) {
	if len(d.events) == 0 {
		return 0, Event{}
	}
	return len(d.events), d.events[len(d.events)-1]
}

// geometry, in analysis pixels.
func (d *Director) geo() (lx, ly, rx, ry, L, ph float64) {
	lx, ly = d.st.LX*float64(d.w), d.st.LY*float64(d.h)
	rx, ry = d.st.RX*float64(d.w), d.st.RY*float64(d.h)
	L = math.Hypot(rx-lx, ry-ly)
	// A person is about 0.09 of the pitch's length tall (1.8m against 20.1m), seen from
	// the side. A camera far down the line of the pitch would need this measured.
	ph = d.set.PersonH * L
	return
}

func (d *Director) lineY(x float64) float64 {
	lx, ly, rx, ry, _, _ := d.geo()
	return ly + (ry-ly)*(x-lx)/(rx-lx)
}

// Feed takes one greyscale frame (w*h bytes, row by row) taken at t.
func (d *Director) Feed(gray []byte, w, h int, t time.Duration) {
	if len(gray) < w*h || w < 16 || h < 9 {
		return
	}
	if w != d.w || h != d.h || d.bg == nil {
		d.w, d.h = w, h
		d.bg = make([]float32, w*h)
		for i := range d.bg {
			d.bg[i] = float32(gray[i])
		}
		d.fg = make([]bool, w*h)
		d.prev = append([]byte(nil), gray[:w*h]...)
		d.still = make([]uint8, w*h)
		d.setCorridor()
		d.now = t
		return
	}
	dt := (t - d.now).Seconds()
	if dt <= 0 {
		return
	}
	d.now = t
	d.foreground(gray)
	blobs := d.blobs()
	d.track(blobs, t)
	d.decide(t)
}

// corridor is the strip around the pitch where "busy" is measured: each column's rows
// from corridor[2x] to corridor[2x+1] (empty where lo > hi). The change of ends, which
// is what the busy rule is for, crosses it; a cloud's shadow on the outfield, spectators
// near the camera or cars on a road don't, and they once blocked real deliveries.
func (d *Director) setCorridor() {
	lx, _, rx, _, L, ph := d.geo()
	d.corridor = make([]int, 2*d.w)
	for x := 0; x < d.w; x++ {
		lo, hi := 1, 0
		if fx := float64(x); fx >= lx-1.2*L && fx <= rx+1.2*L {
			ly := d.lineY(fx)
			lo = int(math.Max(0, ly-3*ph))
			hi = int(math.Min(float64(d.h-1), ly+2*ph))
		}
		d.corridor[2*x], d.corridor[2*x+1] = lo, hi
	}
}

// brightness is how much lighter (or darker) the picture is than the background, over
// the corridor: the median difference of every 4th pixel each way. A cloud or the
// camera's exposure moves every pixel together, which isn't anyone moving; the median
// isn't moved by a few players.
func (d *Director) brightness(gray []byte) float32 {
	var hist [511]int
	n := 0
	for x := 0; x < d.w; x += 4 {
		for y := d.corridor[2*x]; y <= d.corridor[2*x+1]; y += 4 {
			i := y*d.w + x
			hist[int(float32(gray[i])-d.bg[i])+255]++
			n++
		}
	}
	if n == 0 {
		return 0
	}
	seen := 0
	for v, c := range hist {
		if seen += c; seen*2 >= n {
			return float32(v - 255)
		}
	}
	return 0
}

// foreground marks what's moving: far from the background, which follows the picture
// slowly (a fielder who stops is soon part of it; so is a cloud's shadow, in a while).
func (d *Director) foreground(gray []byte) {
	thr := float32(d.set.FgThreshold)
	moving, total := 0, 0
	// The whole picture getting lighter or darker isn't movement: measured against the
	// background less that change. The background still follows the real picture, so
	// the change shrinks to nothing as it catches up.
	off := d.brightness(gray)
	for i, v := range gray[:d.w*d.h] {
		b := d.bg[i]
		diff := float32(v) - b
		f := diff-off > thr || diff-off < -thr
		a := float32(0.04)
		if f {
			a = 0.01
			// Different from the background but not changing: a ghost, where someone
			// who'd stood long enough to become background was (the bowler at the top
			// of their mark, the moment they set off), or someone stood still. Half a
			// second of that and it's background: a runner never covers a pixel that long.
			if pd := int(v) - int(d.prev[i]); pd < 6 && pd > -6 {
				if d.still[i] < 255 {
					d.still[i]++
				}
			} else {
				d.still[i] = 0
			}
			if d.still[i] >= 5 {
				a, f = 1, false
			}
		} else {
			d.still[i] = 0
		}
		d.fg[i] = f
		d.bg[i] = b + a*diff
		if x, y := i%d.w, i/d.w; y >= d.corridor[2*x] && y <= d.corridor[2*x+1] {
			total++
			if f {
				moving++
			}
		}
	}
	copy(d.prev, gray[:d.w*d.h])
	if total > 0 {
		d.busy = float64(moving) / float64(total)
	}
}

// blob is a stretch of the pitch's line with something moving in it.
type blob struct{ x, mass float64 }

// blobs looks along the line of the pitch, from beyond the left stumps to beyond the
// right, at a band a person tall: a column with enough moving pixels is part of
// someone moving.
func (d *Director) blobs() []blob {
	lx, _, rx, _, L, ph := d.geo()
	x0 := int(math.Max(0, lx-0.95*L))
	x1 := int(math.Min(float64(d.w-1), rx+0.95*L))
	prof := make([]float64, d.w)
	for x := x0; x <= x1; x++ {
		ly := d.lineY(float64(x))
		ya := int(math.Max(0, ly-1.4*ph))
		yb := int(math.Min(float64(d.h-1), ly+0.6*ph))
		n := 0
		for y := ya; y <= yb; y++ {
			if d.fg[y*d.w+x] {
				n++
			}
		}
		prof[x] = float64(n)
	}
	// A column counts with a fifth of a person's height moving; gaps under half a
	// person's width join up (arms and legs split a runner into pieces).
	thr := math.Max(2, 0.2*ph)
	gap := int(math.Max(1, 0.25*ph))
	var out []blob
	in, last := false, -100
	var sx, sm float64
	for x := x0; x <= x1+gap+1; x++ {
		v := 0.0
		if x <= x1 {
			v = prof[x]
		}
		if v >= thr {
			if !in && x-last > gap {
				if sm > 0 {
					out = append(out, blob{sx / sm, sm})
				}
				sx, sm = 0, 0
			}
			in, last = true, x
			sx += float64(x) * v
			sm += v
		} else {
			in = false
		}
	}
	if sm > 0 {
		out = append(out, blob{sx / sm, sm})
	}
	// Big enough to be a person: a tenth of their outline moving.
	minMass := 0.1 * ph * ph
	keep := out[:0]
	for _, b := range out {
		if b.mass >= minMass {
			keep = append(keep, b)
		}
	}
	return keep
}

// track follows blobs from frame to frame, by where each should be at the speed it was
// going; the nearest pairs first, so someone standing still keeps their own blob and
// the bowler running past them keeps theirs.
func (d *Director) track(blobs []blob, t time.Duration) {
	_, _, _, _, _, ph := d.geo()
	type pair struct {
		r *runner
		b int
		e float64
	}
	var pairs []pair
	for _, r := range d.runners {
		dt := (t - r.seen).Seconds()
		px := r.x + r.vx*dt
		gate := math.Max(0.8*ph, math.Abs(r.vx)*dt*0.6+0.6*ph)
		for i, b := range blobs {
			if e := math.Abs(b.x - px); e < gate {
				pairs = append(pairs, pair{r, i, e})
			}
		}
	}
	// nearest first
	for i := 1; i < len(pairs); i++ {
		for j := i; j > 0 && pairs[j].e < pairs[j-1].e; j-- {
			pairs[j], pairs[j-1] = pairs[j-1], pairs[j]
		}
	}
	usedR := map[*runner]bool{}
	usedB := map[int]bool{}
	for _, p := range pairs {
		if usedR[p.r] || usedB[p.b] {
			continue
		}
		usedR[p.r], usedB[p.b] = true, true
		dt := (t - p.r.seen).Seconds()
		v := (blobs[p.b].x - p.r.x) / dt
		if p.r.hits == 0 {
			p.r.vx = v
		} else {
			p.r.vx = 0.5*p.r.vx + 0.5*v
		}
		if math.Abs(p.r.vx) < 0.3*ph {
			p.r.from = blobs[p.b].x
		}
		p.r.x, p.r.seen, p.r.mass = blobs[p.b].x, t, blobs[p.b].mass
		p.r.hits++
		p.r.past = append(p.r.past, sample{t, p.r.x})
		for len(p.r.past) > 0 && t-p.r.past[0].t > 2*time.Second {
			p.r.past = p.r.past[1:]
		}
	}
	for i, b := range blobs {
		if !usedB[i] {
			d.runners = append(d.runners, &runner{x: b.x, from: b.x, born: t, seen: t, mass: b.mass,
				past: []sample{{t, b.x}}})
		}
	}
	// Forget anyone unseen for half a second, unless they're the bowler (hidden behind
	// the umpire, usually, just as they bowl: decide() carries them on).
	keep := d.runners[:0]
	for _, r := range d.runners {
		if t-r.seen < 500*time.Millisecond || r == d.bowler {
			keep = append(keep, r)
		}
	}
	d.runners = keep
}

// decide moves between the shots.
func (d *Director) decide(t time.Duration) {
	lx, _, rx, _, L, ph := d.geo()
	switch d.shot {
	case ShotWide:
		if t < d.holdUntil {
			d.target = Full
			return
		}
		if n := len(d.events); n > 0 && d.events[n-1].Release > 0 && t-d.events[n-1].Release < d.set.Gap {
			d.target = Full
			return
		}
		if best, bestV, vx := d.look(t, lx, rx, L, ph); best != nil {
			d.start(t, best, bestV, vx, lx, rx, L, ph)
		}
		d.target = Full
	case ShotRunUp:
		if d.trial {
			// Following a slow mover quietly (the non-striker backing up, a fielder
			// walking in): the real bowler may be running in behind them.
			nb, v, nvx := d.look(t, lx, rx, L, ph)
			if nb != nil && nb != d.bowler && v/0.6 >= d.set.FastSpeed*ph {
				if Trace != nil {
					Trace("  someone faster at %.1fs: following them instead", t.Seconds())
				}
				d.trial = false
				d.start(t, nb, v, nvx, lx, rx, L, ph)
				d.target = Full
				return
			}
		}
		b := d.bowler
		x := b.x
		if t-b.seen > 0 {
			// Hidden: carry them on at the speed they were running.
			x = b.x + b.vx*(t-b.seen).Seconds()
		}
		// The ball's let go at the bowling crease, a stride before the stumps.
		release := rx + d.set.ReleaseAt*L
		if d.end < 0 {
			release = lx - d.set.ReleaseAt*L
		}
		// Stopped dead: a bowler doesn't stop short of the crease. Close to it, they've
		// merged with the umpire or the non-striker as they bowl (the blob is the pair of
		// them, which stands still): that's the release. Further out it was never a bowler.
		if t-b.seen == 0 {
			d.peak = math.Max(d.peak, b.peak(float64(-d.end)))
		}
		if d.trial && d.peak >= d.set.FastSpeed*ph {
			// A slow start, then a bowler's pace: a run-up after all.
			d.trial = false
			eta := math.Abs(x-release) / math.Max(1, math.Abs(b.vx))
			d.quiet = eta < d.set.MinBowler.Seconds()
			d.cut = !d.quiet
			d.events = append(d.events, Event{RunUp: t, FromEnd: endName(d.end)})
		}
		togo := (x - release) * float64(-d.end)
		stalled := t-b.seen < 200*time.Millisecond && t-d.since > 400*time.Millisecond &&
			math.Abs(b.vx) < 0.3*d.runV
		atCrease := (release-x)*float64(d.end) >= 0 || (stalled && togo < 0.3*L)
		if atCrease && d.trial {
			// Got there at a walk: a fielder, the non-striker backing up, or a spinner.
			// The feed will say which (Ball).
			if Trace != nil {
				Trace("  reached the crease at a walk (%.1f heights/s) at %.1fs", d.peak/ph, t.Seconds())
			}
			d.arrivals = append(d.arrivals, arrival{t, d.end, d.startX})
			d.arrived, d.walker = t, b
			if len(d.arrivals) > 20 {
				d.arrivals = d.arrivals[1:]
			}
			d.shot, d.since, d.bowler, d.trial = ShotWide, t, nil, false
			d.target = Full
		} else if atCrease && !d.known && d.peak < d.set.PeakSpeed*ph {
			// Looked like a run-up, got there at a walk: not a bowler.
			if Trace != nil {
				Trace("  reached the crease at a walk (%.1f heights/s) at %.1fs", d.peak/ph, t.Seconds())
			}
			d.shot, d.since, d.bowler = ShotWide, t, nil
			d.target, d.cut = Full, !d.quiet
		} else if atCrease {
			d.shot, d.since, d.cut = ShotStriker, t, true
			d.events[len(d.events)-1].Release = t
			d.bowler = nil
			if d.known {
				d.learnt[endIndex(d.end)].x = d.startX // follow the mark as it drifts
				d.keepMark(endIndex(d.end))
			}
		} else if stalled {
			if Trace != nil {
				Trace("  stopped %.2fL out at %.1fs: not a bowler", togo/L, t.Seconds())
			}
			d.shot, d.since, d.bowler, d.trial = ShotWide, t, nil, false
			d.target = Full
		} else if t-d.since > d.set.MaxRunUp || t-b.seen > time.Second {
			if Trace != nil {
				Trace("  given up at %.1fs: x %.0f, unseen %.1fs", t.Seconds(), x, (t - b.seen).Seconds())
			}
			d.shot, d.since, d.bowler, d.trial = ShotWide, t, nil, false
			d.target = Full
		} else if d.quiet {
			d.target = Full
		} else {
			d.target = d.onBowler(x)
		}
	case ShotStriker:
		if t-d.since > d.set.StrikerHold {
			d.shot, d.since = ShotWide, t
			d.target = Full
		} else {
			d.target = d.onStriker()
		}
	}
}

// onBowler is tight on the bowler, a little ahead of them: they run into the space.
func (d *Director) onBowler(x float64) Window {
	_, _, _, _, _, ph := d.geo()
	w := math.Max(7*ph, d.set.MinZoomW*float64(d.w)) * d.set.Zoom
	cx := x - float64(d.end)*w*0.17
	cy := d.lineY(x) - 0.5*ph
	return d.norm(cx, cy, w)
}

// onStriker frames the batter at the crease at the far end, the keeper behind and a
// little room on the side the ball comes from.
func (d *Director) onStriker() Window {
	lx, _, rx, _, L, ph := d.geo()
	endX, toward := lx, 1.0
	if d.end < 0 {
		endX, toward = rx, -1.0
	}
	cx := endX + toward*(0.04*L+0.6*ph)
	cy := d.lineY(endX) - 0.5*ph
	w := math.Max(0.38*L, 6*ph) * d.set.Zoom
	// Wider, and the batter moves toward the middle: the bowler's end comes into it.
	cx += toward * 0.25 * (w - math.Max(0.38*L, 6*ph))
	return d.norm(cx, cy, w)
}

// norm turns an analysis-pixel window into fractions of the picture, kept inside it.
func (d *Director) norm(cx, cy, w float64) Window {
	return clamp(Window{cx / float64(d.w), cy / float64(d.h), w / float64(d.w)}, d.set.MinZoomW)
}

func clamp(win Window, minW float64) Window {
	win.W = math.Min(1, math.Max(win.W, minW))
	half := win.W / 2
	win.X = math.Min(1-half, math.Max(half, win.X))
	win.Y = math.Min(1-half, math.Max(half, win.Y))
	return win
}

// look finds the best run-up under way: the runner going fastest toward this over's
// bowling end from well beyond its stumps (nil if nobody is), how far they went in the
// last 0.6s, and their speed over it. It changes nobody: only the runner start() takes
// is given that speed (the tracker predicts everyone else from their own).
func (d *Director) look(t time.Duration, lx, rx, L, ph float64) (*runner, float64, float64) {
	var best *runner
	bestV, bestVX := 0.0, 0.0
	for _, r := range d.runners {
		if t-r.seen > 200*time.Millisecond || (r == d.walker && t-d.arrived < 3*time.Second) {
			continue
		}
		// Net movement over the last 0.6s, and steady through it: someone standing
		// and waving their arms jitters about, a bowler doesn't.
		x0, ok0 := r.at(t - 600*time.Millisecond)
		x1, ok1 := r.at(t - 300*time.Millisecond)
		if !ok0 || !ok1 {
			continue
		}
		for _, dir := range []float64{-1, 1} { // -1: running left, from the right
			d1, d2 := (x1-x0)*dir, (r.x-x1)*dir
			// MinSpeed over the 0.6s, and two thirds of it in each half.
			need := d.set.MinSpeed * 0.6 * ph
			if d1 < need/3 || d2 < need/3 || d1+d2 < need {
				continue
			}
			// From well beyond the stumps (batters running a single start beside
			// them), and not past the crease yet.
			var ok bool
			if dir < 0 {
				ok = x0 > rx+d.set.Beyond*L && x0 < rx+0.95*L && r.x > rx-0.02*L
			} else {
				ok = x0 < lx-d.set.Beyond*L && x0 > lx-0.95*L && r.x < lx+0.02*L
			}
			// A run-up is one person running while the field waits: at the change
			// of ends half the side jogs across along the same line.
			if ok && d.busy < d.set.MaxBusy && d.overEnd != 0 && d.overEnd != int(-dir) {
				d.otherSeen = t // not this over's bowling end
				continue
			}
			if ok && d.busy < d.set.MaxBusy && (d1+d2) > bestV {
				best, bestV, bestVX = r, d1+d2, (r.x-x0)/0.6
			}
		}
	}
	return best, bestV, bestVX
}

// start begins following best (found by look), going at vx.
func (d *Director) start(t time.Duration, best *runner, bestV, vx, lx, rx, L, ph float64) {
	best.vx = vx
	if Trace != nil {
		Trace("run-up at %.1fs: x %.0f (pitch %.0f-%.0f, length %.0f), %.1f heights/s, seen %.1fs, mass %.0f, field busy %.3f",
			t.Seconds(), best.x, lx, rx, L, math.Abs(best.vx)/ph, (best.seen - best.born).Seconds(), best.mass, d.busy)
	}
	d.bowler, d.end = best, 1
	if best.vx > 0 {
		d.end = -1
	}
	// How long till they reach the crease, at this speed: too soon, and the bowler
	// would be on screen for a blink before the cut to the batter.
	release := rx + d.set.ReleaseAt*L
	if d.end < 0 {
		release = lx - d.set.ReleaseAt*L
	}
	eta := math.Abs(best.x-release) / math.Max(1, math.Abs(best.vx))
	d.quiet = eta < d.set.MinBowler.Seconds()
	d.runV = math.Abs(best.vx)
	d.peak = math.Max(bestV/0.6, best.peak(float64(-d.end)))
	d.startX = best.from
	m := d.learnt[endIndex(d.end)]
	d.known = m.ok && math.Abs(best.from-m.x) < 0.1*L
	d.trial = !d.known && bestV/0.6 < d.set.FastSpeed*ph
	if d.trial {
		d.quiet = true // follow them without showing it till they prove a bowler
	}
	d.shot, d.since, d.cut = ShotRunUp, t, !d.quiet
	if !d.trial {
		d.events = append(d.events, Event{RunUp: t, FromEnd: endName(d.end)})
	}
}

// Step eases the camera toward the director's choice, like a person on a fluid head,
// and returns the window to show at t. A cut jumps. Call it as often as the picture
// should move (every frame OBS draws is ideal; ten times a second is fine).
func (d *Director) Step(t time.Duration) Window {
	if !d.stepped {
		d.stepped, d.lastStep = true, t
	}
	dt := (t - d.lastStep).Seconds()
	d.lastStep = t
	tg := d.target
	if d.cut {
		d.cut = false
		d.cur, d.vx, d.vy, d.vw = tg, 0, 0, 0
		return d.cur
	}
	if dt <= 0 || dt > 1 {
		return d.cur
	}
	// Small steps, so a slow caller still eases rather than overshoots.
	for dt > 0 {
		h := math.Min(dt, 1.0/60)
		dt -= h
		wn, wz, vmax := 5.0, 4.0, 1.0
		if d.shot == ShotRunUp {
			wn, vmax = 8.0, 1.5
		}
		ax := wn*wn*(tg.X-d.cur.X) - 2*wn*d.vx
		ay := wn*wn*(tg.Y-d.cur.Y) - 2*wn*d.vy
		aw := wz*wz*(tg.W-d.cur.W) - 2*wz*d.vw
		d.vx += ax * h
		d.vy += ay * h
		d.vw += aw * h
		if s := math.Hypot(d.vx, d.vy); s > vmax {
			d.vx, d.vy = d.vx*vmax/s, d.vy*vmax/s
		}
		d.cur = clamp(Window{d.cur.X + d.vx*h, d.cur.Y + d.vy*h, d.cur.W + d.vw*h}, d.set.MinZoomW)
	}
	return d.cur
}

// SetZoom changes how loose the close shots are (Settings.Zoom), from the next move.
func (d *Director) SetZoom(z float64) { d.set.Zoom = math.Max(1, z) }

// Busy is how much of the field is moving (0-1), for the panel's status.
func (d *Director) Busy() float64 { return d.busy }
