package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"cricketstream/internal/ini"
)

const (
	MaxClips              = 100
	MaxBodyBytes          = 1024 * 1024     // every POST body is small JSON; a cheap guard against junk
	SponsorUploadMaxBytes = 8 * 1024 * 1024 // a logo exported from a phone; see /sponsor/upload
)

// DefaultState is everything the control panel edits, at its defaults. Club-agnostic by
// design: this is used by clubs other than the original maintainer's.
func DefaultState() M {
	return M{
		"home_team":                    "Home CC",
		"home_abbrev":                  "HOME",
		"away_abbrev":                  "",
		"away_team":                    "Opposition CC",
		"home_colour":                  "#1a3a5c",
		"away_colour":                  "#7b2d2d",
		"demo_mode":                    true,
		"api_token":                    "",
		"match_id":                     "",
		"match_url":                    "",
		"rv_match_id":                  "",
		"site_id":                      "",
		"max_overs":                    50,
		"drinks_over":                  25,
		"poll_interval":                20,
		"match_notes":                  "",
		"replay_motto":                 "",
		"graphics_fow":                 true,
		"graphics_partnership":         true,
		"graphics_lineup":              true,
		"graphics_boundary_flash":      true,
		"graphics_milestones":          true,
		"graphics_innings_summary":     true,
		"graphics_commentary_over":     false,
		"graphics_over_summary":        true,
		"graphics_partnership_display": true,
		"graphics_runrate_trend":       true,
		"graphics_league_table":        true, // /league/table context panel
		"graphics_h2h":                 true, // head to head in the pre-match show
		"graphics_rain_radar":          true, // the rain radar in rain delays, and a warning before rain (radar.go)
		"graphics_club_milestones":     true, // "passes 1,000 runs for the club" (career.go)
		"graphics_season_leaders":      true, // the club's top run-scorers and wicket-takers, pre-match and at breaks
		"graphics_result":              true, // the full-screen result at the end (screen.go for the rest)
		"graphics_closing":             true, // thanks for watching, after the result
		"graphics_new_bowler":          true, // a card for a bowler's first over
		"graphics_over_bars":           true, // runs in each over, at the innings break
		"qr_link":                      "",   // a QR code at breaks and on the closing slate; "" = none
		"qr_label":                     "",
		"break_reel":                   true, // replays in breaks (breakshow.go)
		"graphics_player_card":         false,
		"graphics_player_card_events":  true,
		// Junior match mode (junior.go): first name + initial everywhere, no player cards,
		// headshots, club records or AI. Today's fixture switches it on for an age-group side.
		"junior_mode": false,
		// "classic" | "modern" | "impact" | "minimal" | "franchise" | "neon" | "block" | "scoreboard" | "tv" — overlay.html's body.style-* CSS
		// blocks and its SCOREBAR_STYLES list. "classic" is the base stylesheet, so an
		// unknown value renders as classic rather than breaking the bar.
		"scorebar_style": "classic",
		// "small" | "medium" | "large" — overlay.html's body.size-* and SCOREBAR_SIZES. Medium is
		// the bar as it always was, so an unknown value renders at that size.
		"scorebar_size": "medium",
		// "everything" | "simple" — how much the control panel shows (control.html's
		// body.view-simple hides the .adv cards and settings). Everything is the default, so
		// an update never hides a setting someone was using.
		"panel_view": "everything",
		// The bar's colour and its highlight, as #rrggbb; "" is the style's own. The overlay
		// keeps whatever's picked readable (applyScorebarColours). The text colour is the
		// club's pick as it is; "" is white or near-black, whichever reads.
		"scorebar_colour":    "",
		"scorebar_highlight": "",
		"scorebar_text":      "",
		"replay_enabled":     true,
		"replay_on_fifty":    false,
		"obs_host":           "localhost",
		"obs_port":           4455,
		"obs_password":       "", // match day writes OBS's own password here; see oldOBSPasswordDefault
		"obs_main_scene":     "Main",
		"camera_rtsp_url":    "",
		"obs_camera_name":    "Cricket Camera",
		"obs_replay_scene":   "Replay",
		// Optional second (bowler-end) camera for a hard cut between two angles. Blank
		// camera2_rtsp_url means "not configured": the whole feature is a no-op.
		"camera2_rtsp_url": "",
		"obs_camera2_name": "Bowler End Camera",
		"obs_bowler_scene": "Main-Bowler",
		// What the clubhouse screen's cut buttons call each camera ("Pavilion end"). Blank
		// is "Wide" / "Bowler's end". Only a label: OBS's source names stay as they are,
		// since the scenes, the replay cut and the commentary ducking all find them by name.
		"camera_label":  "",
		"camera2_label": "",
		// Automatic over-boundary cut to obs_bowler_scene and back ~8s later. Opt-in: a
		// camera cut is a real, visible on-air action.
		"graphics_camera_auto_cut": false,
		// Hold every graphic back by this long, so the score doesn't change before the
		// camera's (late) picture shows the ball. Off by default; the overlay does it.
		"graphics_delay":         false,
		"graphics_delay_seconds": 2,
		"camera_over_hold":       8, // seconds on camera 2 at the over change
		// After a wicket (once its replay's done), camera 2 while the new batter walks out;
		// and the teams walking off at the end of an innings (camhold.go). Opt-in, like
		// the auto-cut; a no-op without camera 2.
		"camera_walkout":      false,
		"camera_walkout_hold": 35,
		// A wicket replays side-on from camera 2 too (sidecam.go): FFmpeg records camera 2
		// while this is on. Opt-in; a no-op without camera 2.
		"replay_side_on":         false,
		"replay_archive":         true, // keep every replay, both cameras (replayarchive.go)
		"replay_side_on_seconds": 25,
		// Keep each camera's full-quality stream all match day, with the scorer's feed
		// timed beside it (rawcam.go), for training on the ground's own pictures. Opt-in:
		// two 4K cameras are about 7 GB an hour.
		"raw_footage": false,
		// The AI camera operator (BETA, autocam.go): crops camera 1 to follow each delivery.
		// Off by default: untested at a real match. The stumps ("lx,ly,rx,ry", fractions of
		// camera 1's picture) are marked on the panel each match: the strip moves.
		"autocam_enabled":           false,
		"autocam_stumps":            "",
		"autocam_delay":             0.0,      // seconds each move waits, to line up with OBS's picture
		"autocam_replay_timing":     false,    // time replays by the delivery it saw (replaytime.go, beta)
		"autocam_zoom":              "medium", // close, medium or wide
		"youtube_chapters":          true,
		"youtube_thumbnail":         true, // the match video's thumbnail, after the stream (ytafter.go)
		"youtube_highlights":        true, // a highlights video, once the match has a result
		"graphics_win_predictor":    true,
		"graphics_voice_commentary": false, // read the end-of-over line aloud (computer voice)
		"camera_spotter":            false, // AI camera checks while live — spends AI credit
		"camera_spotter_minutes":    5,
		"replay_folder":             "",
		"backup_folder":             "", // a second copy of the backups goes here (awaybackup.go)
		"replay_duration":           18,
		"max_clips":                 500,
		"network_test_mbps":         nil,
		"network_test_at":           0,
		"stream_auto_downshift":     false, // the sentinel may auto-reduce bitrate on sustained congestion
		"backup_recording":          true,  // record the whole match on this laptop too (streamdrop.go)
		"stream_av_watch":           true,  // warn when the stream goes silent or a camera freezes (avwatch.go)
		"youtube_title_template":    "LIVE: {home} vs {away}",
		"youtube_description":       "Live grassroots cricket. {home} v {away}.",
		"youtube_privacy":           "unlisted",
		"youtube_category":          "17",
		"weather_api_key":           "",
		"logos_folder":              "",
		"headshots_folder":          "",
		"roster":                    M{},
		"socials_folder":            "",
		"sponsor_name":              "",
		"social_handle":             "", // shown on vertical social clips, e.g. @YourClubCC
		"sponsor_id":                "",
		"home_club_id":              "",
		"ground_filter":             "",
		"away_club_id":              "",
		// PlayCricket's numeric competition id for TODAY's match (league_table.json takes an
		// id, not a name). Auto-filled by the fixture fetch; may be wrong or blank on
		// cup/friendly days, so the league table is fetched defensively.
		"competition_id":   "",
		"pcs_bridge_url":   "", // NV Play on separate hardware — see the bridge
		"pcs_bridge_token": "",
		// Two-laptop mode. "local" covers both a plain folder and a bridge-mirrored cache
		// dir; "agent" reads over the network from the scorer agent on the scoring laptop.
		"pcs_source":      "local",
		"agent_host":      "", // manual override, "host" or "host:port"; blank = auto
		"agent_last_seen": "", // remembered so a restart mid-match reconnects instantly
	}
}

// SecretKeys must never be sent to a browser. GET /state replaces a stored value with
// SecretSentinel; POST /state ignores fields whose value IS the sentinel, so the panel can
// round-trip its form without wiping stored secrets ("" still clears). Keep any new
// secret field in this list.
var SecretKeys = []string{"anthropic_api_key", "playcricket_api_key", "api_token",
	"weather_api_key", "obs_password", "camera_rtsp_url", "camera2_rtsp_url",
	"camera_sub_rtsp_url",
	"control_token", "club_password", "youtube_stream_key", "pcs_bridge_token"}

const SecretSentinel = "••••••••"

// oldOBSPasswordDefault was obs_password's default until 2026-11: a made-up password that
// the panel showed as "a password is saved" and every OBS call tried first. A state file
// saved back then still holds it; it reads as no password, which is what it always meant
// (and what lets config.ini's real one be seeded over it).
const oldOBSPasswordDefault = "CHANGE_ME"

func isSecret(k string) bool {
	for _, s := range SecretKeys {
		if s == k {
			return true
		}
	}
	return false
}

// redactState replaces stored secrets with the sentinel.
func redactState(s M) M {
	out := M{}
	for k, v := range s {
		if isSecret(k) && v != nil && v != "" {
			out[k] = SecretSentinel
		} else {
			out[k] = v
		}
	}
	return out
}

// postedStateExtras are the settings POST /state takes that DefaultState doesn't list (it
// only lists the ones with a default worth having), with a value of the type each must be.
var postedStateExtras = M{
	"pcs_output_folder": "", "anthropic_api_key": "", "playcricket_api_key": "",
	"umpire1_name": "", "umpire2_name": "", "competition_name": "", "pc_match_id": "",
	"use_widget": false,
	// The last version whose "New in this version" card was put away (the panel's
	// WHATS_NEW): "" until the first, which then shows only the running version's.
	"whats_new_seen": "",
	// Each player's sponsor (playersponsor.go): {"Peter Smith": {"sponsor": ..., "logo": ...}}.
	"player_sponsors": M{},
}

// postedStateKind is the JSON type POST /state accepts for key ("string", "bool", "number"
// or "object"), and whether the key is a setting at all. Everything else the state file
// holds (the quality ladder's place, the last network test, what a rehearsal put aside)
// is the server's own and not for a request to write.
func postedStateKind(key string) (string, bool) {
	def, ok := DefaultState()[key]
	if !ok {
		if def, ok = postedStateExtras[key]; !ok {
			return "", false
		}
	}
	switch def.(type) {
	case string:
		return "string", true
	case bool:
		return "bool", true
	case int, float64:
		return "number", true
	case M:
		return "object", true
	}
	return "", false // a default of nil: measured by the server, never posted
}

// checkPostedState keeps the settings in incoming that are known and of the right type,
// and names the rest. Before this POST /state merged any key of any type: a number where
// the server reads a string, or a key that's the server's own, went straight into
// match_state.json (the code review's "typed keys on POST /state").
func checkPostedState(incoming M) (keep M, ignored []string) {
	keep = M{}
	for k, v := range incoming {
		kind, known := postedStateKind(k)
		ok := false
		switch v.(type) {
		case string:
			ok = kind == "string"
		case bool:
			ok = kind == "bool"
		case float64, int:
			ok = kind == "number"
		case M:
			ok = kind == "object"
		}
		if known && ok {
			keep[k] = v
		} else {
			ignored = append(ignored, k)
		}
	}
	sort.Strings(ignored)
	return keep, ignored
}

// The mtime-keyed cache: LoadState is called several times per overlay poll, but the
// file only changes on a panel save, so re-reading it every time is pure waste on an old
// laptop that's also encoding video. Keyed on (path, mtime, size): SaveState always bumps
// it, and tests that repoint StateFile miss the cache naturally.
type stateKey struct {
	path  string
	mtime int64
	size  int64
}

var (
	stateCacheMu  sync.Mutex
	stateCacheKey stateKey
	stateCache    M
	lastGoodState M
	stateWriteMu  sync.Mutex // every writer shares the one .tmp name
	stateRMWMu    sync.Mutex // load→change→save as one step
)

func shallow(m M) M {
	out := make(M, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// LoadState reads match_state.json over the defaults. A file caught mid-write or
// corrupt never crashes anything: the last good copy (else defaults) is used.
func LoadState() M {
	st, err := os.Stat(StateFile)
	if err != nil {
		return DefaultState()
	}
	key := stateKey{StateFile, st.ModTime().UnixNano(), st.Size()}
	stateCacheMu.Lock()
	if stateCache != nil && stateCacheKey == key {
		// Shallow copy: callers mutate the top level before saving.
		out := shallow(stateCache)
		stateCacheMu.Unlock()
		return out
	}
	stateCacheMu.Unlock()
	b, err := os.ReadFile(StateFile)
	var loaded M
	if err == nil {
		dec := json.NewDecoder(bytes.NewReader(b))
		err = dec.Decode(&loaded)
		if err == nil && loaded == nil {
			err = errors.New("state file holds a non-object, expected object")
		}
	}
	if err != nil {
		stateCacheMu.Lock()
		defer stateCacheMu.Unlock()
		if lastGoodState == nil {
			// Damaged before this server ever read it: the last day's copy, not the defaults,
			// which the next save would put in its place for good.
			if s, day := settingsFromBackup(); s != nil {
				say("  ⚠  The panel's settings file is damaged (%v). Using the copy from %s; the damaged one is kept as %s",
					err, day, filepath.Base(keepDamaged(StateFile, b)))
				lastGoodState = DefaultState()
				for k, v := range s {
					lastGoodState[k] = v
				}
			}
		} else {
			say("  ⚠  state read failed (%v); using last-good", err)
		}
		if lastGoodState != nil {
			return shallow(lastGoodState)
		}
		say("  ⚠  state read failed (%v); using the defaults", err)
		return DefaultState()
	}
	state := DefaultState()
	for k, v := range loaded {
		state[k] = v
	}
	if state["obs_password"] == oldOBSPasswordDefault {
		state["obs_password"] = ""
	}
	stateCacheMu.Lock()
	lastGoodState, stateCacheKey, stateCache = state, key, state
	stateCacheMu.Unlock()
	return shallow(state)
}

// UpdateState loads, changes and saves the state as one step; change mutates in place.
// SaveState's own lock only covers the file write, so two threads doing load→modify→save
// at once could each write back a stale copy of the other's keys.
func UpdateState(change func(M)) M {
	stateRMWMu.Lock()
	defer stateRMWMu.Unlock()
	s := LoadState()
	change(s)
	SaveState(s)
	return s
}

// SaveState writes the state atomically: a reader (the overlay polling /state) must
// never see a half-written file. Serialised, because every writer shares the one .tmp
// name and two at once gave "Permission denied" on Windows; the rename is retried for
// ~2s because Windows refuses to replace a file another thread has open for reading.
func SaveState(s M) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(s); err != nil {
		return err
	}
	tmp := StateFile + ".tmp"
	stateWriteMu.Lock()
	err := func() error {
		f, err := os.Create(tmp)
		if err != nil {
			return err
		}
		if _, err = f.Write(bytes.TrimRight(buf.Bytes(), "\n")); err == nil {
			err = f.Sync()
		}
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
		for attempt := 0; attempt < 20; attempt++ { // backs off to ~2s in all
			if err = os.Rename(tmp, StateFile); err == nil {
				return nil
			}
			time.Sleep(time.Duration(min(10*(attempt+1), 200)) * time.Millisecond)
		}
		return err
	}()
	stateWriteMu.Unlock()
	if err != nil {
		return err
	}
	cp := shallow(s)
	if st, serr := os.Stat(StateFile); serr == nil {
		stateCacheMu.Lock()
		lastGoodState = cp
		stateCacheKey = stateKey{StateFile, st.ModTime().UnixNano(), st.Size()}
		stateCache = cp
		stateCacheMu.Unlock()
	}
	return nil
}

// jsonEqual compares two values as JSON (50 == 50.0, like Python's ==).
func jsonEqual(a, b any) bool { return reflect.DeepEqual(normalise(a), normalise(b)) }

// configMapping is one config.ini key and the match_state.json field the panel shows it
// in (startup seeding and the settings page both use the list).
type configMapping struct {
	section, key, field string
	isInt               bool
}

var configStateMap = []configMapping{
	{"Club", "name", "home_team", false},
	{"Club", "abbreviation", "home_abbrev", false},
	{"Club", "home_colour", "home_colour", false},
	{"Club", "playcricket_id", "home_club_id", false},
	{"Club", "former_ids", "former_club_ids", false},
	{"Club", "same_players", "same_players", false},
	{"Club", "motto", "replay_motto", false},
	{"API", "playcricket_key", "playcricket_api_key", false},
	{"API", "anthropic_key", "anthropic_api_key", false},
	{"Scoring", "pcs_output_folder", "pcs_output_folder", false},
	{"Scoring", "pcs_bridge_url", "pcs_bridge_url", false},
	{"Scoring", "pcs_bridge_token", "pcs_bridge_token", false},
	{"Scoring", "pcs_source", "pcs_source", false},
	{"Scoring", "agent_host", "agent_host", false},
	{"Scoring", "logos_folder", "logos_folder", false},
	{"Scoring", "ground_filter", "ground_filter", false},
	{"OBS", "obs_password", "obs_password", false},
	{"OBS", "replay_folder", "replay_folder", false},
	{"Graphics", "scorebar_style", "scorebar_style", false},
	{"Graphics", "scorebar_size", "scorebar_size", false},
	{"Graphics", "scorebar_colour", "scorebar_colour", false},
	{"Graphics", "scorebar_highlight", "scorebar_highlight", false},
	{"Graphics", "scorebar_text", "scorebar_text", false},
	{"Stream", "youtube_title", "youtube_title_template", false},
	{"Stream", "max_overs", "max_overs", true},
}

// SeedStateFromConfig copies config.ini values into match_state.json for fields still at
// empty/default, so operators who filled in config.ini don't re-enter everything in the
// panel. Panel edits win: once a field has changed from its default, config.ini no
// longer overwrites it. Runs once at startup.
func SeedStateFromConfig() {
	if !fileExists(ConfigFile) {
		return
	}
	cp, err := ini.Load(ConfigFile)
	if err != nil {
		return
	}
	maps := configStateMap
	// Held across load→seed→save: the window's pre-match check seeds while the panel (or
	// the launcher, in the same process) may be saving.
	stateRMWMu.Lock()
	defer stateRMWMu.Unlock()
	state := LoadState()
	defaults := DefaultState()
	var seeded []string
	for _, m := range maps {
		raw, ok := cp.Lookup(m.section, m.key)
		raw = strings.TrimSpace(raw)
		if !ok || raw == "" {
			continue
		}
		cur, has := state[m.field]
		if !has || cur == nil || cur == "" || jsonEqual(cur, defaults[m.field]) {
			if m.isInt {
				n, err := strconv.Atoi(raw)
				if err != nil {
					continue
				}
				state[m.field] = n
			} else {
				state[m.field] = raw
			}
			seeded = append(seeded, m.field)
		}
	}
	if len(seeded) == 0 {
		return
	}
	SaveState(state)
	var visible []string
	for _, f := range seeded {
		if !isSecret(f) {
			visible = append(visible, f)
		}
	}
	if n := len(seeded) - len(visible); n > 0 {
		visible = append(visible, fmt.Sprintf("%d secret key(s)", n))
	}
	say("  ✔  Seeded from config.ini: %s", strings.Join(visible, ", "))
}

// ReplaceState is the launcher's write: build gets match_state.json as it is on disk (see
// LoadExistingState) and returns the whole new state, as one step under the same lock as
// UpdateState, so a save made meanwhile in this process isn't lost. Unlike UpdateState it
// reports a failed save: the launcher can't carry on without the file.
func ReplaceState(build func(existing M) M) error {
	stateRMWMu.Lock()
	defer stateRMWMu.Unlock()
	return SaveState(build(LoadExistingState()))
}

// LoadExistingState is match_state.json exactly as it is on disk — no defaults filled in
// — or, damaged, the last day's copy; an empty object if it's missing. The launcher merges
// over it, so keys the panel owns ride through untouched.
func LoadExistingState() M {
	b, err := os.ReadFile(StateFile)
	if err != nil {
		return M{}
	}
	var m M
	if json.Unmarshal(b, &m) != nil || m == nil {
		// Damaged: match day writes this file whole, so starting from nothing would lose
		// everything set in the panel. The last day's copy, if there is one.
		if s, day := settingsFromBackup(); s != nil {
			say("  ⚠  The panel's settings file is damaged. Using the copy from %s", day)
			keepDamaged(StateFile, b)
			return s
		}
		return M{}
	}
	return m
}
