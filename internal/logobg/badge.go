package logobg

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif" // the setup page's preview decodes badges here too, not only the server
	_ "image/jpeg"
	"image/png"
	"os"
	"strings"
	"sync"
	"time"

	_ "golang.org/x/image/webp"
)

// Club badges, cut out for the scorebar (/logo/<id>?cut=1, asked for by the overlay only,
// from the server and from the setup page's preview). Go edition only.
// Most badges arrive on a plain white square, which on the bar shows as a box; the overlay
// draws a cut-out badge large with no circle behind it, and as the faint badges behind the
// bar. The cut is the sponsor logos' own (RemoveBackground), "outside" mode, so white inside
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

// BadgeMaxSide is the most a badge is sent at, either way.
const BadgeMaxSide = 400

const badgeCutMax = 64 // a season's opposition, and then some

// Badge is the cut-out PNG of the badge at path, or nil to send the original.
// Worked out once per file (and again if the file changes).
func Badge(path string) []byte {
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
	if HasPlainBackground(im) {
		cut, _, why := RemoveBackground(im, "outside")
		if cut == nil || why != "" {
			return nil
		}
		src = cut
	} else {
		src = im // already see-through, perhaps: trimmed below if so
	}
	trimmed, ok := trimClear(ToNRGBA(src))
	// The biggest a badge is ever drawn is the faint one behind the bar, ~220px tall: a
	// 3000px photo of a badge was a 1.3 MB picture for OBS to hold for every use.
	small := Thumbnail(trimmed, BadgeMaxSide, BadgeMaxSide)
	if !ok && src == im && small == trimmed {
		return nil // nothing cut, trimmed or shrunk: the file as it is
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if enc.Encode(&buf, small) != nil {
		return nil
	}
	return buf.Bytes()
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

// BadgeAdvice is a word for whoever just uploaded a club badge, when it won't look its
// best on the stream ("" when it will): too small, a wordmark, a background that can't be
// cut out, or squeezed hard as a JPEG. Every number here was tried on real club badges.
func BadgeAdvice(data []byte) (advice string) {
	defer func() {
		if recover() != nil {
			advice = ""
		}
	}()
	im, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	var notes []string
	if max(w, h) < 120 {
		notes = append(notes, fmt.Sprintf("It's only %dx%d pixels, so it'll look soft on the stream: "+
			"a copy 300 pixels or more across looks much better (the club's website or social media usually has one).", w, h))
	}
	if h > 0 && float64(w)/float64(h) > 2.2 {
		notes = append(notes, "It's much wider than it is tall (a name rather than a crest), so it shows smaller "+
			"on the scorebar and isn't used for the big faint badges. A square crest, if the club has one, works better.")
	}
	n := ToNRGBA(im)
	cuttable := partlyClear(n)
	if !cuttable && HasPlainBackground(n) {
		cut, _, why := RemoveBackground(n, "outside")
		cuttable = cut != nil && why == ""
	}
	if !cuttable {
		notes = append(notes, "Its background isn't one plain colour (a photo or shading), so it can't be cut out "+
			"and shows in a circle instead. A copy on plain white, or see-through, looks much better.")
	} else if format == "jpeg" && jpegCoarse(data) {
		notes = append(notes, "It's a heavily squeezed JPEG, so its edges may look speckled once the background "+
			"is cut away. A PNG, or a better-quality copy, looks cleaner.")
	}
	return strings.Join(notes, " ")
}

// partlyClear: some of the picture is already see-through (a cut-out badge).
func partlyClear(im *image.NRGBA) bool {
	clear, all := 0, 0
	for i := 3; i < len(im.Pix); i += 4 * 7 { // every 7th pixel is plenty
		all++
		if im.Pix[i] < 16 {
			clear++
		}
	}
	return all > 0 && clear*25 > all
}

// jpegCoarse: the JPEG was saved at low quality, read from its own quantisation table
// (the first, the brightness one): the average step is ~58 at quality 50, ~29 at 75 and
// ~9 at 92; over 45 is about quality 60 or lower, where a logo's edges go to mush.
func jpegCoarse(data []byte) bool {
	for i := 2; i+4 < len(data); {
		if data[i] != 0xFF {
			return false
		}
		marker := data[i+1]
		size := int(data[i+2])<<8 | int(data[i+3])
		if marker == 0xDA || size < 2 { // the picture itself starts: no table seen
			return false
		}
		if marker == 0xDB && i+4+size-2 <= len(data) && size >= 67 {
			t := data[i+4:]
			wide := t[0]>>4 == 1
			sum := 0
			for k := 0; k < 64; k++ {
				if wide {
					sum += int(t[1+2*k])<<8 | int(t[2+2*k])
				} else {
					sum += int(t[1+k])
				}
			}
			return sum/64 > 45
		}
		i += 2 + size
	}
	return false
}

var (
	adviceMu    sync.Mutex
	adviceCache = map[string]badgeAdvice{}
)

type badgeAdvice struct {
	mod  time.Time
	size int64
	text string
}

// AdviceFor is BadgeAdvice for a file, worked out once per file (and again if it
// changes): the Pictures tab shows it under every badge.
func AdviceFor(path string) string {
	st, err := os.Stat(path)
	if err != nil {
		return ""
	}
	adviceMu.Lock()
	if a, ok := adviceCache[path]; ok && a.mod.Equal(st.ModTime()) && a.size == st.Size() {
		adviceMu.Unlock()
		return a.text
	}
	adviceMu.Unlock()
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	text := BadgeAdvice(data)
	adviceMu.Lock()
	if len(adviceCache) >= 4*badgeCutMax {
		adviceCache = map[string]badgeAdvice{}
	}
	adviceCache[path] = badgeAdvice{mod: st.ModTime(), size: st.Size(), text: text}
	adviceMu.Unlock()
	return text
}
