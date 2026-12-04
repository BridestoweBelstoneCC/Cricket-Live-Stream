package server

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
func TestBadgeCutout(t *testing.T) {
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
	out := badgeCutout(p)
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
	if badgeCutout(q) != nil {
		t.Error("a picture with no plain background was changed")
	}
}
