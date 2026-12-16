// Robustness of the director to real cameras: light changing, shade on the outfield, and
// frames arriving in bursts. Written for the review of 2026-12-14 (they failed on main then).
package autocam

import (
	"testing"
	"time"
)

// recordShots feeds 12s of the standard run-up (TestRunUpThenStrikerThenWide's), letting
// mutate change each frame and at choose its timestamp, and returns the shots seen.
func recordShots(t *testing.T, mutate func(f []byte, tt float64), at func(i int, tt float64) float64) ([]Shot, []Event) {
	t.Helper()
	d := New(testStumps, Settings{})
	warm(d)
	var shots []Shot
	for i := 0; i < 120; i++ {
		tt := 3 + float64(i)/10
		x := 20 + (tt-3)*35
		f := frame(d, []person{{150}, {200}, {x}})
		if mutate != nil {
			mutate(f, tt)
		}
		ts := tt
		if at != nil {
			ts = at(i, tt)
		}
		dt := time.Duration(ts * float64(time.Second))
		d.Feed(f, tw, th, dt)
		d.Step(dt)
		if s := d.Shot(); len(shots) == 0 || shots[len(shots)-1] != s {
			shots = append(shots, s)
		}
	}
	return shots, d.Events()
}

func wantShots(t *testing.T, got []Shot, want ...Shot) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("shots %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("shots %v, want %v", got, want)
		}
	}
}

// A cloud (or auto-exposure): the whole picture darkens by drop levels over 1s, as the
// bowler runs in. On main: fine at 10 and 20 levels; at 30 it zooms out and back in
// mid run-up (wide runup wide striker wide, two events).
func TestUniformDimming(t *testing.T) {
	for _, drop := range []float64{10, 20, 30, 40} {
		shots, ev := recordShots(t, func(f []byte, tt float64) {
			k := (tt - 3.2) / 1.0
			if k < 0 {
				k = 0
			}
			if k > 1 {
				k = 1
			}
			for j := range f {
				v := float64(f[j]) - drop*k*float64(f[j])/110
				if v < 0 {
					v = 0
				}
				f[j] = byte(v)
			}
		}, nil)
		t.Logf("dim %.0f: %v, %d events", drop, shots, len(ev))
		wantShots(t, shots, ShotWide, ShotRunUp, ShotStriker, ShotWide)
		if len(ev) != 1 {
			t.Errorf("dim %.0f: %d events, want 1", drop, len(ev))
		}
	}
}

// A patch of shade moving across the outfield, well away from the pitch's band
// (rows below 100, the pitch's line is at about row 85-90). On main: at 30 px/s the
// real delivery is missed entirely (shots: wide), because the whole-field busy gate
// goes over 3%.
func TestShadowPatchOffThePitch(t *testing.T) {
	for _, speed := range []float64{15, 30} {
		shots, _ := recordShots(t, func(f []byte, tt float64) {
			edge := 180 + (tt-3)*speed
			for y := 100; y < th; y++ {
				for x := 0; x < tw; x++ {
					if float64(x) < edge && float64(x) > edge-60 {
						f[y*tw+x] = byte(float64(f[y*tw+x]) - 30)
					}
				}
			}
		}, nil)
		t.Logf("shade at %.0f px/s: %v", speed, shots)
		wantShots(t, shots, ShotWide, ShotRunUp, ShotStriker, ShotWide)
	}
}

// Frames arriving in bursts, stamped with their arrival time (as autocamRun does
// today): every 10 frames the first `stall` are held back and arrive together. On main:
// stall 3 puts the release at 4.5s (truth about 5.9s); stall 5 and 8 miss the ball.
// After fix 2.1 the server stamps frames by index, so the director never sees this:
// keep this test as documentation of why (it is expected to fail if un-skipped).
func TestBurstyArrival(t *testing.T) {
	t.Skip("documents the director's sensitivity to arrival-time stamps; fixed in the server (frame-index clock)")
	for _, stall := range []int{3, 5, 8} {
		shots, ev := recordShots(t, nil, func(i int, tt float64) float64 {
			if k := i % 10; k < stall {
				return 3 + float64(i-k+stall)/10 + float64(k)*0.005
			}
			return tt
		})
		if len(ev) != 1 || ev[0].Release.Seconds() < 5.6 || ev[0].Release.Seconds() > 6.2 {
			t.Errorf("stall %d: shots %v, events %+v", stall, shots, ev)
		}
	}
}
