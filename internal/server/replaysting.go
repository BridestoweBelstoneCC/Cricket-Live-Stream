package server

// The replay's wipe, timed by the cut. The overlay used to play its REPLAY transition when
// it asked for the replay, on the live picture, seconds before OBS cut to the Replay scene
// (the clip has to be saved and written first): it blacked out the celebration and covered
// nothing. Now the server says when it's about to cut, the overlay (in both scenes: OBS
// setup puts it in Replay too) starts its wipe, and the cut comes stingLead later, under
// the wipe's middle. The same going back, and for the side-on clip.
//
// GET /replay/sting?after=<seq> answers the next one. The overlay asks every stingPoll and
// doesn't wait (wait=0): an open request (a long poll) stops a headless Chrome's virtual clock,
// so a page holding one never finished rendering in the browser tests. ?wait=<seconds> (at
// most 25) still holds the request until one comes, for a tool that wants it.

import (
	"net/http"
	"strconv"
	"sync"
	"time"
)

// stingLead is from telling the overlay to the cut. The overlay hears within its poll
// (250ms) and starts its wipe 280ms after the sting's "at" (STING_START_MS in overlay.html),
// so the screen is covered from 0.63s to 1.13s: OBS's 0.3s fade, from 0.7s plus a frame, is
// under it. Change one, change the other.
const stingLead = 700 * time.Millisecond

// stingSleep waits stingLead. Swappable: tests don't wait.
var stingSleep = time.Sleep

var (
	stingMu   sync.Mutex
	stingSeq  int64
	stingLast M
	stingCh   = make(chan struct{}) // closed and replaced at each sting
)

// replaySting tells the overlay a cut is coming: kind "in" (to the Replay scene), "out"
// (back to the match) or "side" (camera 2's clip next), with the caption to show. Then it
// waits stingLead, so the caller cuts under the wipe.
func replaySting(kind, caption string) {
	stingMu.Lock()
	stingSeq++
	stingLast = M{"seq": stingSeq, "kind": kind, "caption": caption, "at": now()}
	close(stingCh)
	stingCh = make(chan struct{})
	stingMu.Unlock()
	stingSleep(stingLead)
}

// stingAfter is the next sting after seq, waiting up to wait for one; nil if none came.
// after < 0 just reports where the count is, so a fresh page doesn't replay an old one.
func stingAfter(r *http.Request, after int64, wait time.Duration) M {
	stingMu.Lock()
	if after < 0 || stingSeq < after {
		out := M{"seq": stingSeq}
		stingMu.Unlock()
		return out
	}
	if stingSeq > after && stingLast != nil && now()-gf(stingLast, "at", 0) < 10 {
		out := stingLast
		stingMu.Unlock()
		return out
	}
	ch := stingCh
	stingMu.Unlock()
	select {
	case <-ch:
	case <-time.After(wait):
		return M{"seq": after}
	case <-r.Context().Done():
		return M{"seq": after}
	}
	stingMu.Lock()
	defer stingMu.Unlock()
	return stingLast
}

func (c *ctx) replayStingRoute() {
	after, err := strconv.ParseInt(c.q("after"), 10, 64)
	if err != nil {
		after = -1
	}
	wait := time.Duration(atoiOr0(c.q("wait"))) * time.Second
	if c.q("wait") == "" || wait > 25*time.Second {
		wait = 25 * time.Second
	}
	if wait <= 0 {
		wait = time.Millisecond
	}
	c.json(stingAfter(c.r, after, wait))
}
