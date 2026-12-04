package logobg

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func writePNG(t *testing.T, path string, im image.Image) {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A badge on a white square comes back cut out and trimmed to the badge; a picture
// with no plain background (here, stripes to every edge) comes back as nil: the file
// as it is, which the overlay keeps in today's circle.
func TestBadge(t *testing.T) {
	dir := t.TempDir()
	sq := image.NewNRGBA(image.Rect(0, 0, 180, 180))
	for y := 0; y < 180; y++ {
		for x := 0; x < 180; x++ {
			c := color.NRGBA{255, 255, 255, 255}
			if x >= 40 && x < 140 && y >= 60 && y < 120 { // a wide navy badge
				c = color.NRGBA{20, 40, 100, 255}
			}
			sq.Set(x, y, c)
		}
	}
	p := filepath.Join(dir, "1.png")
	writePNG(t, p, sq)
	out := Badge(p)
	if out == nil {
		t.Fatal("a badge on white wasn't cut out")
	}
	im, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if w, h := im.Bounds().Dx(), im.Bounds().Dy(); w > 110 || h > 70 || w < 100 || h < 60 {
		t.Errorf("not trimmed to the badge: %dx%d", w, h)
	}
	if _, _, _, a := im.At(im.Bounds().Min.X, im.Bounds().Min.Y).RGBA(); a != 0 {
		t.Error("the white around the badge is still there")
	}

	busy := image.NewNRGBA(image.Rect(0, 0, 120, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 120; x++ {
			busy.Set(x, y, color.NRGBA{uint8(x * 2), uint8((x + y) % 256), uint8(y * 2), 255})
		}
	}
	q := filepath.Join(dir, "2.png")
	writePNG(t, q, busy)
	if Badge(q) != nil {
		t.Error("a picture with no plain background was changed")
	}

	// A huge photo of a badge is sent shrunk, even with nothing to cut.
	big := image.NewNRGBA(image.Rect(0, 0, 1500, 1000))
	for y := 0; y < 1000; y++ {
		for x := 0; x < 1500; x++ {
			big.Set(x, y, color.NRGBA{uint8(x % 256), uint8(y % 256), 90, 255})
		}
	}
	r := filepath.Join(dir, "3.png")
	writePNG(t, r, big)
	out = Badge(r)
	if out == nil {
		t.Fatal("a 1500px badge was sent at full size")
	}
	im, _ = png.Decode(bytes.NewReader(out))
	if w, h := im.Bounds().Dx(), im.Bounds().Dy(); w != BadgeMaxSide || h > BadgeMaxSide {
		t.Errorf("a 1500x1000 badge came back %dx%d", w, h)
	}
}

// plainBadge is a navy block on white, the commonest kind of upload.
func plainBadge(w, h int) *image.NRGBA {
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.NRGBA{255, 255, 255, 255}
			if x > w/5 && x < w*4/5 && y > h/5 && y < h*4/5 {
				c = color.NRGBA{20, 40, 100, 255}
			}
			im.Set(x, y, c)
		}
	}
	return im
}
