package logobg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Upload advice on real club badges and awkward copies of them, when they're present
// (CRICKETSTREAM_BADGE_DIR: a folder of club badges, never in the repo).
func TestBadgeAdviceOnRealBadges(t *testing.T) {
	dir := os.Getenv("CRICKETSTREAM_BADGE_DIR")
	if dir == "" {
		t.Skip("CRICKETSTREAM_BADGE_DIR not set")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.*"))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		t.Logf("%s: %q", filepath.Base(f), BadgeAdvice(data))
	}
}

func TestBadgeAdvice(t *testing.T) {
	dir := t.TempDir()
	for name, want := range map[string]string{"tiny": "only 40x40", "wide": "much wider", "good": ""} {
		w, h := 300, 300
		switch name {
		case "tiny":
			w, h = 40, 40
		case "wide":
			w, h = 900, 150
		}
		im := plainBadge(w, h)
		p := filepath.Join(dir, name+".png")
		writePNG(t, p, im)
		data, _ := os.ReadFile(p)
		got := BadgeAdvice(data)
		if want == "" && got != "" || want != "" && !strings.Contains(got, want) {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}
