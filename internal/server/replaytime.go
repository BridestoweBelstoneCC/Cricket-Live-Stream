package server

// Replays timed by the delivery (beta, "autocam_replay_timing"). A replay is asked for
// when the scorer enters the four, six or wicket, anything from a few seconds to half a
// minute after the ball. OBS's buffer holds the last 25s before that and the replay
// showed the first replay_duration of it: a quick scorer cut the shot off, a slow one lost
// the run-up. The AI camera operator's director (autocam.go) sees each delivery on camera
// 1, so the replay finds the last one before the scorer's entry, waits (if the scorer was
// quick) until the reaction's been recorded too, and plays from replayBefore before the
// ball to replayAfter after it: the run-up, the shot, the celebration.

import (
	"math"
	"time"

	"cricketstream/internal/obsws"
)

const (
	replayBefore   = 4 * time.Second  // of the run-up
	replayAfter    = 9 * time.Second  // the shot, the chase or the celebration
	replayLookBack = 40 * time.Second // the scorer can take this long; past it, it's another ball
)

// replayClock is the wall clock as unix seconds (now(), swappable in tests).
var replayClock = func() float64 { return now() }

// autocamLastRelease is the newest delivery the director saw before at (unix seconds),
// within replayLookBack, as a unix time on OBS's picture: OBS shows camera 1 autocam_delay
// seconds after the sub-stream the director watches. ok is false if it saw none.
func autocamLastRelease(st M, at float64) (float64, bool) {
	acMu.Lock()
	defer acMu.Unlock()
	if acClk == nil {
		return 0, false
	}
	delay := autocamDelay(st).Seconds()
	best, ok := 0.0, false
	for _, e := range acEvents {
		if e.Release <= 0 {
			continue
		}
		// The release by the wall clock: when the camera took that frame (acClock), not
		// when it reached us, so a stream that stalls doesn't make the replay late.
		w, known := acClk.wall(e.Release)
		if !known {
			continue
		}
		r := float64(w.UnixNano())/1e9 + delay
		if r <= at && r >= at-replayLookBack.Seconds() && r > best {
			best, ok = r, true
		}
	}
	return best, ok
}

// replayTimed is the delivery a replay asked for at `at` should be timed by: on with the
// director running and a delivery seen. ok false: the replay plays as it always has.
func replayTimed(st M, at float64) (float64, bool) {
	if !autocamTiming(st) {
		return 0, false
	}
	return autocamLastRelease(st, at)
}

// replayWindow is where to start a clip that ends at clipEnd and is dur seconds long, and
// how long to show it, for a delivery at rel (all unix seconds). Never before the clip's
// start or past its end; at least 3s shown.
func replayWindow(rel, clipEnd, dur float64) (offset, show float64) {
	offset = rel - replayBefore.Seconds() - (clipEnd - dur)
	offset = math.Max(0, math.Min(offset, dur-3))
	show = math.Min((replayBefore + replayAfter).Seconds(), dur-offset)
	return offset, show
}

// replaySeek moves the Replay scene's clip (just loaded, and on air) to the delivery at rel,
// the clip having ended at clipEnd, and returns how long to show it. If OBS won't say how
// long the clip is, it's left playing from its start for fallback seconds, as before.
func replaySeek(c *obsws.Conn, rel, clipEnd, fallback float64) float64 {
	return replaySeekIn(c, "ReplayClip", rel, clipEnd, fallback)
}

// replaySeekIn is replaySeek for a given media source (SideClip for camera 2's clip).
func replaySeekIn(c *obsws.Conn, source string, rel, clipEnd, fallback float64) float64 {
	dur := 0.0
	for i := 0; i < 10 && dur <= 0; i++ {
		dur = gf(reqData(c.Request("GetMediaInputStatus", M{"inputName": source})), "mediaDuration", 0) / 1000
		if dur <= 0 {
			replaySleep(100 * time.Millisecond)
		}
	}
	if dur <= 0 {
		return fallback
	}
	offset, show := replayWindow(rel, clipEnd, dur)
	if offset > 0.2 {
		c.Request("SetMediaInputCursor", M{"inputName": source, "mediaCursor": int(offset * 1000)})
	}
	return show
}
