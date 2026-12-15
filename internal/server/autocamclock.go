package server

// The AI camera operator's clock. A frame's time is when the camera took it, not when it
// reached us: RTSP over TCP, and most of all over wifi to a camera on a mast, stalls and
// then delivers several frames at once. Stamped by arrival, a burst of frames 5ms apart
// read as wild speeds and a stall as a long gap: with a 0.3s stall every second the cut
// to the batter came 1.4s before the ball, and with 0.5s the ball was missed altogether
// (review of 2026-12-14). FFmpeg's fps filter hands over frames evenly spaced on the
// stream's own clock, so the n-th frame of a run was taken n/fps after its first.
//
// The clock carries on across reconnects (a new run starts where the last left off, plus
// the time between), so the director kept for the match never sees time go backwards.

import (
	"sort"
	"time"
)

// acClockWindow is how long each half of the least-delay window lasts: the wall-clock
// mapping is the least-delayed frame of the last 30-60s.
const acClockWindow = 30 * time.Second

type acClock struct {
	fps int

	running bool          // a frame's been seen this run
	base    time.Duration // the frame time of this run's first frame
	n       int64         // frames this run
	any     bool          // a frame's ever been seen
	lastFT  time.Duration
	lastArr time.Time

	// zero is the wall-clock time of frame time 0: arrival less frame time, at its least
	// over the last 30-60s (the least-delayed frame is nearest the camera's own time).
	cur, prev     time.Time
	curOK, prevOK bool
	curFrom       time.Time

	gaps  []time.Duration // the last minute's gaps between arrivals, for the stutter check
	gapAt int
}

func newACClock(fps int) *acClock { return &acClock{fps: fps} }

// newRun: the stream's starting again (FFmpeg restarted); frame numbers start from 0.
func (c *acClock) newRun() { c.running, c.n = false, 0 }

// frame is the time of a frame that arrived at arr.
func (c *acClock) frame(arr time.Time) time.Duration {
	if !c.running {
		c.running = true
		if c.any {
			c.base = c.lastFT + max(arr.Sub(c.lastArr), time.Second/time.Duration(c.fps))
		}
	} else {
		c.gap(arr.Sub(c.lastArr))
	}
	ft := c.base + time.Duration(c.n)*time.Second/time.Duration(c.fps)
	c.n++
	c.any, c.lastFT, c.lastArr = true, ft, arr
	z := arr.Add(-ft)
	if !c.curOK || arr.Sub(c.curFrom) >= acClockWindow {
		c.prev, c.prevOK = c.cur, c.curOK
		c.cur, c.curOK, c.curFrom = z, true, arr
	} else if z.Before(c.cur) {
		c.cur = z
	}
	return ft
}

// now is the frame clock at wall time at: the last frame's time plus the time since it
// came, but never more than limit past it (0: no limit). Moving the camera between frames
// keeps easing, and during a stall doesn't run ahead of what's been seen.
func (c *acClock) now(at time.Time, limit time.Duration) time.Duration {
	if !c.any {
		return 0
	}
	since := max(at.Sub(c.lastArr), 0)
	if limit > 0 {
		since = min(since, limit)
	}
	return c.lastFT + since
}

// wall is when frame time ft happened by the wall clock (false before the first frame).
func (c *acClock) wall(ft time.Duration) (time.Time, bool) {
	if !c.curOK {
		return time.Time{}, false
	}
	z := c.cur
	if c.prevOK && c.prev.Before(z) {
		z = c.prev
	}
	return z.Add(ft), true
}

func (c *acClock) gap(g time.Duration) {
	n := 60 * c.fps
	if len(c.gaps) < n {
		c.gaps = append(c.gaps, g)
		return
	}
	c.gaps[c.gapAt] = g
	c.gapAt = (c.gapAt + 1) % n
}

// stutter is the 95th percentile of the last minute's gaps between frames arriving: a
// steady stream's is about 1/fps, one that stalls and bursts has long ones.
func (c *acClock) stutter() time.Duration {
	if len(c.gaps) < 2*c.fps {
		return 0
	}
	g := append([]time.Duration(nil), c.gaps...)
	sort.Slice(g, func(i, j int) bool { return g[i] < g[j] })
	return g[len(g)*95/100]
}
