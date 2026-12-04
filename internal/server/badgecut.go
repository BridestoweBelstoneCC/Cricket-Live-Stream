package server

import (
	"bytes"
	"image"
	"os"
	"sync"
	"time"

	"cricketstream/internal/logobg"
)

// Club badges, cut out for the scorebar (/logo/<id>?cut=1, asked for by the overlay only).
// Most badges arrive on a plain white square, which on the bar shows as a box; the overlay
// draws a cut-out badge large with no circle behind it, and as the faint badges behind the
// bar. The cut is the sponsor logos' own (internal/logobg), "outside" mode, so white inside
// the badge stays. A badge that's already transparent, or has no plain background to cut
// (a photo, a gradient), goes out as it is: the overlay looks at the corners and keeps
// such a badge in today's circle. Either way, a see-through badge is trimmed to its edges.
// The original file is never changed.

type badgeCut struct {
	mod  time.Time
	size int64
	png  []byte // nil: nothing to cut, send the original
}

var (
	badgeCutMu    sync.Mutex
	badgeCutCache = map[string]badgeCut{}
)

const badgeCutMax = 64 // a season's opposition, and then some

// badgeCutout is the cut-out PNG of the badge at path, or nil to send the original.
// Worked out once per file (and again if the file changes).
func badgeCutout(path string) []byte {
	st, err := os.Stat(path)
	if err != nil {
		return nil
	}
	badgeCutMu.Lock()
	if c, ok := badgeCutCache[path]; ok && c.mod.Equal(st.ModTime()) && c.size == st.Size() {
		badgeCutMu.Unlock()
		return c.png
	}
	badgeCutMu.Unlock()
	out := cutBadge(path)
	badgeCutMu.Lock()
	if len(badgeCutCache) >= badgeCutMax {
		badgeCutCache = map[string]badgeCut{}
	}
	badgeCutCache[path] = badgeCut{mod: st.ModTime(), size: st.Size(), png: out}
	badgeCutMu.Unlock()
	return out
}

func cutBadge(path string) (out []byte) {
	// A picture the cut can't cope with is sent as it is, never an error on the bar.
	defer func() {
		if recover() != nil {
			out = nil
		}
	}()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	im, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	var src image.Image
	if logobg.HasPlainBackground(im) {
		cut, _, why := logobg.RemoveBackground(im, "outside")
		if cut == nil || why != "" {
			return nil
		}
		src = cut
	} else {
		src = im // already see-through, perhaps: trimmed below if so
	}
	trimmed, ok := trimClear(logobg.ToNRGBA(src))
	if !ok && src == im {
		return nil // nothing cut, nothing trimmed: the file as it is
	}
	b, err := pngBytes(trimmed)
	if err != nil {
		return nil
	}
	return b
}

// trimClear crops a picture to what isn't see-through, plus a pixel or two: a badge cut
// out of a white square keeps the square's size, so a wide wordmark came out tiny on the
// bar. ok is false when there was nothing to trim.
func trimClear(im *image.NRGBA) (*image.NRGBA, bool) {
	r := im.Bounds()
	minX, minY, maxX, maxY := r.Max.X, r.Max.Y, r.Min.X-1, r.Min.Y-1
	for y := r.Min.Y; y < r.Max.Y; y++ {
		row := im.Pix[(y-r.Min.Y)*im.Stride:]
		for x := r.Min.X; x < r.Max.X; x++ {
			if row[(x-r.Min.X)*4+3] > 8 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < minX { // all see-through
		return im, false
	}
	const pad = 2
	box := image.Rect(minX-pad, minY-pad, maxX+1+pad, maxY+1+pad).Intersect(r)
	if box == r {
		return im, false
	}
	return im.SubImage(box).(*image.NRGBA), true
}
