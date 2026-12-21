package server

// The usual bitrate and resolution, from the control panel (This laptop → Stream quality). They
// live in config.ini's [Stream] bitrate_kbps / output_resolution, which match day applies
// when it opens OBS (obs.SetupFromConfig, obs.ChooseVideo) and the pre-match check
// compares OBS against. Blank means "what the last upload test recommends".
//
// Why it's in the panel: at the club test (2026-12-16) the ground's line carried about
// 2 Mbps, the last upload test was 62 Mbps at home, and match day started OBS at 6000
// kbps. The fix was a line in config.ini that nobody at the ground would find.

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"

	"cricketstream/internal/ini"
	"cricketstream/internal/obs"
)

// streamUsual is what the panel's card shows.
func streamUsual() M {
	f, _ := ini.Load(ConfigFile)
	if f == nil {
		f = ini.New()
	}
	st := LoadState()
	kbps, why := targetBitrate(st)
	res := strings.ToLower(trim(f.Get("Stream", "output_resolution", "")))
	out := M{
		"bitrate_kbps":      trim(f.Get("Stream", "bitrate_kbps", "")),
		"output_resolution": res,
		"effective_kbps":    kbps,
		"from":              why, // config, test, manual, none
		"upload_mbps":       valOr(st, "network_test_mbps", nil),
		"upload_at":         valOr(st, "network_test_at", 0),
	}
	if mbps := gf(st, "network_test_mbps", 0); mbps > 0 {
		r := obs.RecommendStreamSettings(mbps)
		out["recommended_kbps"], out["recommended_resolution"] = r.BitrateKbps, r.Resolution
	}
	if where, here := gs(st, "network_test_lan", ""), uploadTestLAN(); where != "" && here != "" {
		out["upload_here"] = where == here
	}
	return out
}

// saveStreamUsual writes the two settings. kbps "" (or "auto") = from the upload test;
// resolution "" = from the upload test too.
func saveStreamUsual(body []byte) (M, int) {
	o := jsonObject(body)
	raw := strings.ToLower(trim(fmt.Sprint(valOr(o, "bitrate_kbps", ""))))
	if raw == "auto" || raw == "<nil>" {
		raw = ""
	}
	if raw == "off" || raw == "no" {
		raw = "manual"
	}
	if raw != "" && raw != "manual" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 500 || n > 20000 {
			return M{"ok": false, "error": "The bitrate is a number of kbps between 500 and 20000 (2000 is about right for a 2-3 Mbps line), or blank to use the upload test."}, 400
		}
		raw = strconv.Itoa(n)
	}
	res := strings.ToLower(trim(gs(o, "output_resolution", "")))
	if res == "off" || res == "no" {
		res = "manual"
	}
	if _, ok := obs.Resolutions[res]; res != "" && res != "manual" && !ok {
		return M{"ok": false, "error": "The resolution is 720p, 1080p, manual or blank."}, 400
	}
	// Only a config.ini that isn't there yet starts empty. One that can't be read or parsed
	// is left alone: saving over it would lose the club password, the keys and the role.
	f, err := ini.Load(ConfigFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return M{"ok": false, "error": "Couldn't read config.ini, so nothing was changed: " + err.Error()}, 500
	}
	if f == nil {
		f = ini.New()
	}
	f.Set("Stream", "bitrate_kbps", raw)
	f.Set("Stream", "output_resolution", res)
	if err := f.Save(ConfigFile); err != nil {
		return M{"ok": false, "error": "Couldn't save config.ini: " + err.Error()}, 500
	}
	say("  ✓  Usual stream settings: bitrate %s, resolution %s", orWord(raw, "from the upload test"), orWord(res, "from the upload test"))
	out := streamUsual()
	out["ok"] = true
	out["message"] = "Saved. Match day uses these the next time it opens OBS. To use them now, close OBS and start match day again."
	return out, 200
}

func orWord(s, blank string) string {
	if s == "" {
		return blank
	}
	return s
}
