package server

import (
	"os"
	"strings"
	"testing"
)

// Saving the usual bitrate changes [Stream] and nothing else in config.ini; a config.ini
// that can't be parsed is never saved over (it holds the club password and every key);
// "manual" and its spellings are kept.
func TestStreamUsualSaveKeepsTheRestOfConfig(t *testing.T) {
	sandbox(t, "")
	os.WriteFile(ConfigFile, []byte("[Club]\nclub_password = hash\n\n[Stream]\nbitrate_kbps = 6000\n"), 0o644)
	out, code := saveStreamUsual([]byte(`{"bitrate_kbps":"2000","output_resolution":"720p"}`))
	mustEq(t, code, 200, out)
	b, _ := os.ReadFile(ConfigFile)
	if s := string(b); !strings.Contains(s, "club_password = hash") || !strings.Contains(s, "bitrate_kbps = 2000") ||
		!strings.Contains(s, "output_resolution = 720p") {
		t.Fatal(s)
	}

	bad := "[Club]\nclub_password = hash\nthis line is broken\n"
	os.WriteFile(ConfigFile, []byte(bad), 0o644)
	out, code = saveStreamUsual([]byte(`{"bitrate_kbps":"2000"}`))
	mustEq(t, code, 500, out)
	b, _ = os.ReadFile(ConfigFile)
	mustEq(t, string(b), bad)

	os.WriteFile(ConfigFile, []byte("[Stream]\n"), 0o644)
	for in, want := range map[string]string{`"manual"`: "manual", `"off"`: "manual", `"no"`: "manual", `""`: ""} {
		out, code = saveStreamUsual([]byte(`{"bitrate_kbps":` + in + `,"output_resolution":` + in + `}`))
		mustEq(t, code, 200, in, out)
		got := streamUsual()
		mustEq(t, got["bitrate_kbps"], any(want), in)
		mustEq(t, got["output_resolution"], any(want), in)
	}
}

// The panel keeps a "manual" bitrate when its box is left empty.
func TestPanelKeepsAManualBitrate(t *testing.T) {
	src := page(t, "control.html")
	for _, want := range []string{`b.dataset.manual ? 'manual' : ''`, `<option value="manual">`} {
		if !strings.Contains(src, want) {
			t.Errorf("control.html lost %q", want)
		}
	}
}
