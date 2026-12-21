package server

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// The panel's tiles are packed into two columns (packTiles), and a tile's saved place is
// keyed on its heading's words: a saved order from before the emoji came off a few headings
// must still find those tiles, or they'd drop to the end of the tab.
func TestPanelTilesPackAndKeepTheirSavedPlace(t *testing.T) {
	page := talkAsset(t, "control.html")
	for _, want := range []string{"function packTiles()", "packTiles();", "window.repackTiles = all",
		"if (window.repackTiles) window.repackTiles();", ".tab-panel > .grid.packed",
		// Packing inside the resize watcher made Chrome report a loop, and the panel's error
		// banner said it hadn't loaded (seen on the Graphics tab, 2026-12-21).
		"requestAnimationFrame(function () { queued = false;", "if (/ResizeObserver loop/.test(String(message))) return true;"} {
		if !strings.Contains(page, want) {
			t.Errorf("control.html has no %q", want)
		}
	}
	bin, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	fn := regexp.MustCompile(`(?s)function tileKey\(t\) \{.*?\n  \}\n`).FindString(page)
	if fn == "" {
		t.Fatal("no tileKey in control.html")
	}
	test := fn + `
var cases = [['📈 Live data feed', 'live data feed'], ['🤖 AI Commentary Beta⠇⠇', 'ai commentary beta'],
  ['AI commentary Beta', 'ai commentary beta'], ["Today's match", "today's match"], ['📝 Match Report & Social Posts', 'match report & social posts']];
cases.forEach(function (c) { if (tileKey(c[0]) !== c[1]) throw new Error(c[0] + ' -> ' + tileKey(c[0])); });
`
	if out, err := exec.Command(bin, "-e", test).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
