package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"cricketstream/internal/agent"
	"cricketstream/internal/logobg"
	"cricketstream/internal/obsws"
	"cricketstream/internal/passhash"
	"cricketstream/internal/pyval"
	"cricketstream/internal/scoring"
)

// The routes the overlay itself fires (/replay, /weather/show, /break/start...) are
// accLocal in routes.go: a loopback OBS browser source has no login flow of its own, so
// they trust loopback callers with no forwarding proxy in front of them (trustedLoopback),
// or a valid session either way. /commentary/over/generate also spends Anthropic credit.
// The checklist never belongs with them: it starts OBS and goes live.

// jsonObject is json.loads(body or "{}") required to be an object; anything else is
// an empty object, as the Python routes that tolerated bad bodies treated it.
func jsonObject(body []byte) M {
	if len(bytes.TrimSpace(body)) == 0 {
		return M{}
	}
	var d M
	if json.Unmarshal(body, &d) != nil || d == nil {
		return M{}
	}
	return d
}

// strictObject is json.loads(body) for the routes where a bad body is an error.
func strictObject(body []byte) (M, error) {
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return nil, err
	}
	d, ok := v.(M)
	if !ok {
		return nil, errNotObject
	}
	return d, nil
}

// str is Python's str(d.get(k) or def).
func str(d M, k, def string) string {
	if v := d[k]; pyval.Truthy(v) {
		return pyval.Str(v)
	}
	return def
}

// Time limits on reading a request's body. The server has none of its own beyond the
// headers (a reply may wait a minute for Claude), so a sender that opened a POST and then
// sent its body a byte at a time, or never, held a connection and a goroutine for as long
// as it liked. Vars so a test needn't wait.
var (
	bodyReadTimeout   = 20 * time.Second // small JSON
	uploadReadTimeout = 2 * time.Minute  // a picture of up to 8 MB, from a phone on poor wifi
)

// bodyDeadline gives the rest of this request's body d to arrive; the returned func lifts
// the limit again (the connection is kept for the next request, and the reply isn't timed).
func (c *ctx) bodyDeadline(d time.Duration) func() {
	rc := http.NewResponseController(c.w)
	if rc.SetReadDeadline(time.Now().Add(d)) != nil {
		return func() {}
	}
	return func() { rc.SetReadDeadline(time.Time{}) }
}

func (c *ctx) readBody() ([]byte, bool) {
	if c.r.ContentLength > MaxBodyBytes {
		c.w.Header().Set("Content-Length", "0")
		c.w.WriteHeader(413)
		return nil, false
	}
	defer c.bodyDeadline(bodyReadTimeout)()
	body, err := io.ReadAll(io.LimitReader(c.r.Body, MaxBodyBytes+1))
	if err != nil {
		// The body never arrived (or not in time): say so and drop the connection.
		c.w.Header().Set("Connection", "close")
		c.w.Header().Set("Content-Length", "0")
		c.w.WriteHeader(408)
		return nil, false
	}
	if len(body) > MaxBodyBytes {
		c.w.Header().Set("Content-Length", "0")
		c.w.WriteHeader(413)
		return nil, false
	}
	return body, true
}

func (c *ctx) sponsorUpload() {
	// Before the generic body read: an image is bigger than MaxBodyBytes, and whoever
	// sends one has to be logged in BEFORE we read megabytes of it.
	if !c.originOK() {
		c.json(M{"ok": false, "error": "Cross-origin request rejected"}, 403)
		return
	}
	if !c.checkToken() {
		return
	}
	n := c.r.ContentLength
	if n <= 0 || n > SponsorUploadMaxBytes {
		c.json(M{"ok": false, "error": fmt.Sprintf("Logo must be under %d MB.", SponsorUploadMaxBytes/(1024*1024))}, 413)
		return
	}
	data := make([]byte, n)
	done := c.bodyDeadline(uploadReadTimeout)
	_, err := io.ReadFull(c.r.Body, data)
	done()
	if err != nil {
		c.json(M{"ok": false, "error": "Upload interrupted: " + err.Error()}, 400)
		return
	}
	ok, result := saveSponsorLogo(data)
	if !ok {
		c.json(M{"ok": false, "error": result}, 400)
		return
	}
	plain := false
	if im, _, err := image.Decode(bytes.NewReader(data)); err == nil {
		plain = logobg.HasPlainBackground(im)
	}
	c.json(M{"ok": true, "sponsor_id": result, "plain_background": plain})
}

// libraryUpload is POST /library/upload?kind=&name=: a picture for the Pictures tab, as
// the raw image (like /sponsor/upload: logged in before megabytes are read).
func (c *ctx) libraryUpload() {
	if !c.originOK() {
		c.json(M{"ok": false, "error": "Cross-origin request rejected"}, 403)
		return
	}
	if !c.checkToken() {
		return
	}
	n := c.r.ContentLength
	if n <= 0 || n > SponsorUploadMaxBytes {
		c.json(M{"ok": false, "error": fmt.Sprintf("Pictures must be under %d MB.", SponsorUploadMaxBytes/(1024*1024))}, 413)
		return
	}
	data := make([]byte, n)
	done := c.bodyDeadline(uploadReadTimeout)
	_, err := io.ReadFull(c.r.Body, data)
	done()
	if err != nil {
		c.json(M{"ok": false, "error": "Upload interrupted: " + err.Error()}, 400)
		return
	}
	file, err := LibrarySave(c.q("kind"), c.q("name"), data)
	if err != nil {
		c.json(M{"ok": false, "error": capitalise(err.Error())}, 400)
		return
	}
	out := M{"ok": true, "file": file}
	if c.q("kind") == "badges" {
		// Saved either way: this is only how it'll look (logobg.BadgeAdvice).
		if a := logobg.BadgeAdvice(data); a != "" {
			out["advice"] = a
		}
	}
	c.json(out)
}

func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func (c *ctx) handleLogin(body []byte) {
	if ClubPassword == "" {
		// Auth disabled — issue a token so the browser can proceed normally
		tok := ""
		if ControlToken != "" {
			tok, _ = makeSessionToken()
		}
		c.json(M{"ok": true, "session_token": tok})
		return
	}
	ip := c.clientIP()
	t := now()
	loginAttemptsMu.Lock()
	rec := loginAttempts[ip]
	if rec == nil {
		rec = &loginRecord{}
		loginAttempts[ip] = rec
	}
	lockedUntil := rec.lockedUntil
	if loginLockAll > lockedUntil && !c.trustedLoopback() {
		lockedUntil = loginLockAll
	}
	loginAttemptsMu.Unlock()
	if lockedUntil > t {
		wait := int(lockedUntil-t) + 1
		say("  ✗  Login: %s is locked out (%ds remaining)", ip, wait)
		authLogAdd("locked_out", ip)
		c.json(M{"ok": false, "error": fmt.Sprintf("Too many attempts — try again in %ds", wait)}, 429)
		return
	}
	pw, localKey := "", ""
	if d, err := strictObject(body); err == nil {
		pw, _ = d["password"].(string)
		localKey, _ = d["local_key"].(string)
	}
	// local_key: a program on this laptop that can read config.ini (the launcher for the
	// window, the simulator, the quality test). The file holds only the password's hash, so
	// they prove themselves with its control_token instead. Never through a tunnel or the
	// clubhouse link, and never from another device: a copy of config.ini isn't a login.
	local := localKey != "" && ControlToken != "" && c.trustedLoopback() && constantTimeEqual(localKey, ControlToken)
	if local || passhash.Verify(ClubPassword, pw) {
		loginAttemptsMu.Lock()
		delete(loginAttempts, ip)
		loginAttemptsMu.Unlock()
		tok, err := makeSessionToken()
		if err != nil {
			c.json(M{"ok": false, "error": err.Error()}, 500)
			return
		}
		say("  ✓  Login: session issued [%s]", ip)
		authLogAdd("login_ok", ip)
		c.json(M{"ok": true, "session_token": tok})
		return
	}
	loginSleep(time.Second) // slow down brute-force attempts — never log the password itself
	loginAttemptsMu.Lock()
	rec = loginAttempts[ip]
	if rec == nil {
		rec = &loginRecord{}
		loginAttempts[ip] = rec
	}
	kept := rec.failures[:0]
	for _, f := range rec.failures {
		if t-f < LoginWindowSec {
			kept = append(kept, f)
		}
	}
	rec.failures = append(kept, t)
	count := len(rec.failures)
	if count >= LoginMaxFailures {
		rec.lockedUntil = t + LoginLockoutSec
	}
	keepAll := loginAllFails[:0]
	for _, f := range loginAllFails {
		if t-f < LoginWindowSec {
			keepAll = append(keepAll, f)
		}
	}
	loginAllFails = append(keepAll, t)
	if len(loginAllFails) >= LoginMaxFailuresGlobal {
		loginLockAll, loginAllFails = t+LoginGlobalLockoutSec, nil
		say("  ⚠  Login: many wrong passwords from several addresses — refusing sign-ins from other devices for 5 minutes")
	}
	// A stale record per address would otherwise pile up for the whole match day.
	for k, r := range loginAttempts {
		if r.lockedUntil < t && (len(r.failures) == 0 || t-r.failures[len(r.failures)-1] >= LoginWindowSec) {
			delete(loginAttempts, k)
		}
	}
	loginAttemptsMu.Unlock()
	say("  ✗  Login: bad password, %d failure(s) in window [%s]", count, ip)
	authLogAdd("login_fail", ip)
	c.json(M{"ok": false, "error": "Wrong password"}, 401)
}

func (c *ctx) doPOST() {
	path := c.path
	if path == "/sponsor/upload" {
		c.sponsorUpload()
		return
	}
	if path == "/badges/fetch" {
		// Every club in this season's fixtures with no badge yet, from PlayCricket.
		if !c.originOK() {
			c.json(M{"ok": false, "error": "Cross-origin request rejected"}, 403)
			return
		}
		if !c.checkToken() {
			return
		}
		c.json(M{"ok": true, "started": startSeasonBadges(), "status": seasonBadgesStatus()})
		return
	}
	if path == "/library/upload" {
		c.libraryUpload()
		return
	}
	body, ok := c.readBody()
	if !ok {
		return
	}
	if !c.originOK() {
		c.json(M{"ok": false, "error": "Cross-origin request rejected"}, 403)
		return
	}
	if path == "/login" {
		c.handleLogin(body)
		return
	}
	// Who may call it, from the one table (routes.go). A path that isn't a route still
	// needs a login before it's told so.
	acc, ok := routeAccess("POST", path)
	if !ok {
		acc = accSession
	}
	if !c.allowed(acc) {
		return
	}

	if settingUp() && matchDayOnly[path] {
		c.json(M{"ok": false, "error": settingUpRefusal}, 409)
		return
	}
	switch {
	case path == "/settings/save":
		c.settingsSave(body)

	case path == "/settings/check":
		c.settingsCheck(body)

	case path == "/settings/open_folder":
		c.settingsOpenFolder(body)

	case path == "/talk/control":
		d := jsonObject(body)
		talkNoteLocalIP(c.r.Header.Get(talkLocalIPHeader)) // before "on" makes its certificate
		if err := TalkControl(str(d, "action", ""), str(d, "id", ""), gi(d, "step", 0), d["muted"] == true); err != nil {
			c.json(M{"ok": false, "error": err.Error()}, 409)
			return
		}
		c.json(TalkStatus())

	case path == "/report/generate":
		// The AI match report (?type=social: the social post). Separate cooldowns: two
		// buttons, and making one shouldn't lock the other out.
		rtype := "report"
		if c.q("type") == "social" {
			rtype = "social"
		}
		if !c.rateLimit(path, path+":"+rtype) {
			return
		}
		c.json(GenerateMatchReport(rtype))

	case path == "/rehearsal":
		d := jsonObject(body)
		switch str(d, "action", "") {
		case "start":
			if err := StartRehearsal(str(d, "scenario", "full"), gi(d, "overs", 5)); err != nil {
				c.json(M{"ok": false, "error": err.Error()}, 409)
				return
			}
		case "stop":
			StopRehearsal()
		default:
			c.json(M{"ok": false, "error": "action must be start or stop"}, 400)
			return
		}
		out := RehearsalStatus()
		out["ok"] = true
		c.json(out)

	case path == "/cameras/label":
		out, status := CamerasLabel(jsonObject(body))
		c.json(out, status)

	case path == "/cameras/use":
		out, status := CamerasUse(jsonObject(body))
		c.json(out, status)

	case path == "/agent/pair":
		// The scorer's laptop's pairing code (shown in its window), for wifi where "Find
		// scorer laptop" finds nothing. Saved only once the laptop answers.
		addr, err := agent.ParsePairingCode(str(jsonObject(body), "code", ""))
		if err != nil {
			c.json(M{"ok": false, "error": capitalise(err.Error())}, 400)
			return
		}
		info, why := AgentPing(addr, 4*time.Second)
		if info == nil {
			c.json(M{"ok": false, "error": why + " — is CricketStream open on the scorer's laptop, on the same network?"}, 200)
			return
		}
		// Its name too: if the router later gives it a new address, it's found again by name.
		UpdateState(func(st M) {
			st["agent_host"], st["pcs_source"] = addr, "agent"
			st["agent_paired_name"] = valOr(info, "hostname", "")
		})
		ResetAgentClient()
		c.json(M{"ok": true, "address": addr, "hostname": valOr(info, "hostname", ""), "file": info["file"]})

	case path == "/library/delete":
		d := jsonObject(body)
		if err := LibraryDelete(str(d, "kind", ""), str(d, "file", "")); err != nil {
			c.json(M{"ok": false, "error": capitalise(err.Error())}, 400)
			return
		}
		c.json(M{"ok": true})

	case path == "/library/rename":
		d := jsonObject(body)
		file, err := LibraryRename(str(d, "kind", ""), str(d, "file", ""), str(d, "name", ""))
		if err != nil {
			c.json(M{"ok": false, "error": capitalise(err.Error())}, 400)
			return
		}
		c.json(M{"ok": true, "file": file})

	case path == "/sponsor/remove_background":
		d := jsonObject(body)
		ok, out := saveTransparentSponsor(str(d, "id", ""), str(d, "mode", ""))
		c.json(out, statusFor(ok))

	case path == "/camera/cut_test":
		// The panel's "Test the camera cut". Never the overlay's loopback carve-out: it
		// cuts the picture.
		status, out := StartCutTest()
		c.json(out, status)

	case path == "/checklist/action":
		status, out := ChecklistAction(str(jsonObject(body), "action", ""))
		c.json(out, status)

	case path == "/player/sponsor/airtime":
		// The overlay's beacon for a sponsored player card (playersponsor.go).
		d := jsonObject(body)
		event := str(d, "event", "")
		if event != "show" && event != "hide" {
			c.json(M{"ok": false, "error": "event must be show or hide"}, 400)
			return
		}
		PlayerSponsorAirtimeEvent(truncRunes(str(d, "player", ""), 100), event, now())
		c.json(M{"ok": true})

	case path == "/sponsor/airtime":
		// The overlay's show/hide beacon. Only the event is taken from the request: the
		// time comes from this clock and the sponsor's name from state.
		event, _ := jsonObject(body)["event"].(string)
		if event != "show" && event != "hide" {
			c.json(M{"ok": false, "error": "event must be show or hide"}, 400)
			return
		}
		SponsorAirtimeEvent(event, now())
		c.json(M{"ok": true})

	case path == "/state":
		incoming, err := strictObject(body)
		if err != nil {
			// A non-object body must be rejected outright: writing it to the state file
			// would break every later LoadState until the file is hand-fixed.
			msg := err.Error()
			if errors.Is(err, errNotObject) {
				msg = "state must be a JSON object"
			}
			c.json(M{"ok": false, "error": msg}, 400)
			return
		}
		// Drop sentinel-valued secrets: that's the control panel round-tripping the
		// redacted value from GET /state, meaning "leave the stored key unchanged".
		for _, k := range SecretKeys {
			if incoming[k] == SecretSentinel {
				delete(incoming, k)
			}
		}
		// Only settings, and only of the type each one is (checkPostedState). The rest of
		// the form is still saved: one bad field mustn't cost the operator the others.
		incoming, ignored := checkPostedState(incoming)
		if len(ignored) > 0 {
			say("  ⚠  Settings: ignored %s (not a setting, or the wrong kind of value)", strings.Join(ignored, ", "))
		}
		// MERGE into existing state rather than replacing the whole file. The panel form
		// only posts its own fields, so a plain replace would wipe keys that have no form
		// input (home_club_id / away_club_id badges, drinks_over...). One locked
		// load→merge→save, so a panel save can't write back a stale copy over a change
		// another thread made meanwhile (a logo upload setting sponsor_id, say).
		UpdateState(func(cur M) {
			// If the user retyped the scorer laptop's address or switched source, forget
			// where we thought the agent was so the next poll honours what they asked for.
			// Only a save that holds them: a one-field save (a badge, the "New in this
			// version" card) leaves them out, which isn't a change.
			changed := func(k string) bool {
				v, ok := incoming[k]
				return ok && !jsonEqual(v, cur[k])
			}
			if changed("agent_host") || changed("pcs_source") {
				agentMu.Lock()
				agentResolved, agentLastError, agentNextDiscover = "", "", 0
				agentMu.Unlock()
			}
			// A new address is a laptop of its own: the old one's name (kept by pairing, for
			// finding it again when its address moves) would make that search look for, and
			// switch back to, the laptop the club has stopped using. Pairing or the next
			// successful search names the new one.
			if changed("agent_host") {
				cur["agent_paired_name"] = ""
			}
			for k, v := range incoming {
				cur[k] = v
			}
		})
		if len(ignored) > 0 {
			c.json(M{"ok": true, "ignored": ignored})
		} else {
			c.json(M{"ok": true})
		}
		s := LoadState()
		replay := "off"
		if pyval.Truthy(s["replay_enabled"]) {
			replay = "on"
		}
		say("  ✓  %s  home=%v  away=%v  replay=%s", gsOr(s, "away_team", "?"), pyStr(s["home_colour"]),
			pyStr(s["away_colour"]), replay)

	case path == "/replay":
		state := LoadState()
		if !pyval.Truthy(state["replay_enabled"]) {
			c.json(M{"ok": false, "error": "Replay disabled in control panel"})
			return
		}
		data, err := strictObject(body)
		if err != nil {
			c.json(M{"ok": false, "error": err.Error()}, 500)
			return
		}
		reason := "Unknown"
		if v, ok := data["reason"]; ok {
			reason = pyval.Str(v)
		}
		// hold_ms: the overlay's four/six animation is still on, so the clip is saved now and
		// the cut waits for the animation to finish.
		hold := time.Duration(min(max(gi(data, "hold_ms", 0), 0), maxReplayHoldMs)) * time.Millisecond
		// In the background — don't block the overlay
		safeGo("replay", func() { obsTriggerReplayHeld(state, reason, hold) })
		c.json(M{"ok": true, "reason": reason})
		say("  ▶  Replay queued — reason: %s", reason)

	case path == "/weather/show":
		setCommand("show_weather", true)
		c.json(M{"ok": true})

	case path == "/obs/add_camera":
		d := jsonObject(body)
		ok, msg := AddCameraFromState(trim(str(d, "which", "1")), str(d, "url", ""), str(d, "name", ""), str(d, "scene", ""))
		c.json(M{"ok": ok, "message": msg})

	case path == "/camera/spotter":
		// "Check cameras now": works off-air too, for trying it out before a match.
		if !c.rateLimit(path) {
			return
		}
		st := LoadState()
		hasKey := trim(str(st, "anthropic_api_key", "")) != ""
		SpotCameras(st, hasKey)
		out := spotterStatus()
		out["used_ai"] = hasKey
		c.json(out)

	case path == "/precheck":
		if !c.rateLimit(path) {
			return
		}
		c.json(RunPrecheck())

	case path == "/camera/scene":
		// Hard-cut between camera scenes (bowler-end <-> wide). Called from the panel's
		// manual cut buttons (operator, needs a session) AND automatically by the overlay
		// at the over boundary when graphics_camera_auto_cut is on (loopback carve-out).
		// Optional: "hold" seconds then back to "back" (camhold.go: the over change, a walk-
		// out); "if_on" cuts only while OBS is on that scene (cutting back early).
		d := jsonObject(body)
		scene := trim(str(d, "scene", ""))
		if scene == "" {
			c.json(M{"ok": false, "error": "No scene given"}, 400)
			return
		}
		st := LoadState()
		var ok bool
		hold, _ := pyval.Float(d["hold"])
		switch back, ifOn := trim(str(d, "back", "")), trim(str(d, "if_on", "")); {
		case ifOn != "":
			var cut bool
			if ok, cut = cutIfOn(st, scene, ifOn); !cut {
				c.json(M{"ok": true, "scene": scene, "message": "Not on " + ifOn + " — left as it is"})
				return
			}
		case hold > 0 && back != "":
			ok = holdCut(st, scene, back, time.Duration(min(hold, 300)*float64(time.Second)))
		default:
			endCamHold()
			ok = cutToScene(st, scene)
		}
		msg := "Switched to " + scene
		if !ok {
			msg = fmt.Sprintf("Could not switch OBS to '%s' — check it exists and OBS is reachable", scene)
		}
		c.json(M{"ok": ok, "scene": scene, "message": msg})

	case path == "/data/reconcile":
		// Reconcile a match's aggregates against PlayCricket's published scorecard.
		mid := trim(str(jsonObject(body), "match_id", ""))
		if mid == "" {
			mid = CurrentMatchID()
		}
		c.json(ReconcileMatch(mid))

	case path == "/data/second_copy":
		// Copy now: made afresh first, so it's what's here now and not this morning's.
		backupDBQuietly(20 * time.Second)
		if err := CopyBackupsAway(); err != nil {
			c.json(M{"ok": false, "error": err.Error()})
			return
		}
		c.json(AwayBackupStatus())

	case path == "/replay/test":
		// The panel's "Test replay now": through the overlay, so it's what a real one looks
		// like — the REPLAY screen with the club's motto, then the cut. POSTing /replay
		// straight from the panel cut to the replay with no intro.
		if !pyval.Truthy(LoadState()["replay_enabled"]) {
			c.json(M{"ok": false, "error": "Replay disabled in control panel"})
			return
		}
		setCommand("test_replay", true)
		c.json(M{"ok": true})

	case path == "/scorecard/show":
		setCommand("show_scorecard", true)
		c.json(M{"ok": true})

	case path == "/break/start":
		// Drinks and the innings break come from the overlay; a rain delay or a break in
		// play from the panel. Either way the overlay is told (it shows the break graphics),
		// and a break already running just takes the new name.
		kind := trim(str(jsonObject(body), "kind", "break"))
		StartBreak(kind)
		setCommand("break", gs(BreakStatus(), "kind", "break"))
		c.json(BreakStatus())

	case path == "/screen/show":
		// Closing slate, QR code, player of the match (screen.go).
		c.json(screenShow(jsonObject(body)))

	case path == "/break/end":
		EndBreak()
		setCommand("break_end", true)
		c.json(M{"ok": true, "active": false})

	case path == "/sync/show":
		// A clock on the stream for a minute, to measure the camera's delay against.
		setCommand("sync_test", true)
		c.json(M{"ok": true})

	case path == "/h2h/show":
		setCommand("show_h2h", true)
		c.json(M{"ok": true})

	case path == "/cards/show":
		// Manually (re)show player cards for the current batters — handy for testing the
		// pipeline and for match-day "show them again" moments.
		setCommand("show_player_cards", true)
		c.json(M{"ok": true})

	case path == "/weather/hide":
		setCommand("hide_weather", true)
		c.json(M{"ok": true})

	case path == "/youtube/signin":
		// Google's login opens in a browser on this machine: no use to a phone or a tunnel.
		if !c.trustedLoopback() {
			c.json(M{"ok": false, "error": "Do this on the streaming laptop itself: Google's login opens in a browser there."}, 403)
			return
		}
		if err := SignInYouTube(); err != nil {
			c.json(M{"ok": false, "error": err.Error()})
			return
		}
		c.json(M{"ok": true})

	case path == "/youtube/update":
		c.youtubeUpdate(body)

	case path == "/youtube/chapters":
		ok, msg, text := AddChaptersToYouTube(CurrentMatchID(), false)
		c.json(M{"ok": ok, "message": msg, "chapters": text})

	case path == "/youtube/thumbnail":
		ok, msg := SetMatchThumbnail(CurrentMatchID())
		c.json(M{"ok": ok, "message": msg})

	case path == "/youtube/highlights":
		// {"force": true} uploads again even when this match's highlights are up already.
		var d M
		if len(body) > 0 {
			var err error
			if d, err = strictObject(body); err != nil {
				c.json(M{"ok": false, "error": err.Error()}, 400)
				return
			}
		}
		if !StartHighlightsUpload(CurrentMatchID(), pyval.Truthy(d["force"])) {
			c.json(M{"ok": false, "error": "An upload is already running"}, 409)
			return
		}
		c.json(M{"ok": true})

	case path == "/match/page":
		started := StartMatchPageBuild()
		if started {
			c.json(M{"ok": true, "error": nil})
		} else {
			c.json(M{"ok": false, "error": "Already building"}, 409)
		}

	case path == "/social/clips":
		socialClipsMu.Lock()
		busy := pyval.Truthy(socialClipsStatus["running"])
		if !busy {
			for k, v := range (M{"running": true, "ok": nil, "message": "", "done": 0, "total": 0}) {
				socialClipsStatus[k] = v
			}
		}
		socialClipsMu.Unlock()
		if busy {
			c.json(M{"ok": false, "error": "Already making clips"}, 409)
			return
		}
		go func() {
			ok, msg := false, ""
			func() {
				defer func() {
					if p := recover(); p != nil {
						ok, msg = false, fmt.Sprint(p)
					}
				}()
				ok, msg, _ = MakeSocialClips("")
			}()
			socialClipsMu.Lock()
			socialClipsStatus["running"], socialClipsStatus["ok"], socialClipsStatus["message"] = false, ok, msg
			socialClipsMu.Unlock()
			say("  %s  Social clips: %s", tick(ok), msg)
		}()
		c.json(M{"ok": true, "started": true})

	case path == "/highlights":
		var d M
		if len(body) > 0 {
			var err error
			if d, err = strictObject(body); err != nil {
				c.json(M{"ok": false, "error": err.Error()}, 500)
				return
			}
		}
		st := LoadState()
		folder := replayFolder(st)
		// A file NAME only, always in the replay folder: this goes to ffmpeg -y, and a path
		// let anyone signed in overwrite any file the account can write (config.ini).
		name := "highlights.mp4"
		if v, ok := d["output"]; ok {
			name = bareName(pyval.Str(v))
			if !strings.EqualFold(filepath.Ext(name), ".mp4") || strings.HasPrefix(name, ".") {
				c.json(M{"ok": false, "error": "output must be a file name ending .mp4"}, 400)
				return
			}
		}
		output := filepath.Join(folder, name)
		highlightsMu.Lock()
		if highlightsStatus["running"] == true {
			highlightsMu.Unlock()
			c.json(M{"ok": false, "error": "A highlights reel is already being made"}, 409)
			return
		}
		highlightsStatus["running"], highlightsStatus["ok"], highlightsStatus["message"] = true, nil, ""
		highlightsMu.Unlock()
		go func() {
			ok, msg := false, ""
			func() {
				defer func() { // belt and braces — the status must resolve
					if p := recover(); p != nil {
						ok, msg = false, fmt.Sprint(p)
					}
				}()
				ok, msg = CompileHighlights(folder, output)
			}()
			highlightsMu.Lock()
			highlightsStatus["running"], highlightsStatus["ok"], highlightsStatus["message"] = false, ok, msg
			highlightsMu.Unlock()
			say("  %s  Highlights: %s", tick(ok), msg)
		}()
		clips := replayClips(folder)
		c.json(M{"ok": true, "output": output, "clip_count": len(clips), "tagged": countTagged(clips)})

	case path == "/commentary/over/generate":
		d, err := strictObject(body)
		if err != nil {
			c.json(M{"ok": false, "error": err.Error()})
			return
		}
		st := LoadState()
		// Same precedence as /live: a live manual session outranks the scorer's file,
		// otherwise the AI narrates a stale (or absent) NV Play match.
		ps := ManualLiveState()
		if ps == nil {
			ps = ReadScoreSource(st)
		}
		if ps == nil {
			ps = M{}
		}
		GenerateOverCommentary(pyval.IntOr(d["over_num"], 0), pyval.IntOr(d["over_runs"], 0),
			str(d, "bowler_name", ""), str(d, "bowler_figs", ""), str(d, "balls", ""), ps)
		c.json(M{"ok": true})

	case path == "/commentary/test":
		if !c.rateLimit(path) {
			return
		}
		st := LoadState()
		demo := M{
			"battingTeamName": gsOr(st, "home_team", "Home CC"),
			"bowlingTeamName": gsOr(st, "away_team", "Opposition CC"),
			"score":           87, "wickets": 3, "overs": 18.2,
			"batter1": M{"name": "A. Richards", "runs": 34, "balls": 52},
			"batter2": M{"name": "T. Blake", "runs": 12, "balls": 21},
			"bowler":  M{"name": "J. Harrison", "wickets": 2, "runs": 28, "overs": "7"},
		}
		// Waits for the answer: returning whatever had arrived after a fixed few seconds
		// showed "Generating..." for good on a slow reply.
		text := GenerateCommentary(demo, []string{"FOUR — 87-3", "Wicket — 75-3"})
		var errMsg any
		if text == "" {
			errMsg = "No commentary came back — check the Anthropic API key (the server window says why)"
		}
		c.json(M{"ok": text != "", "text": text, "error": errMsg})

	case path == "/auth/logout_all":
		// Rotates the signing epoch mixed into every session's HMAC — every session issued
		// before this instant (including the caller's own) stops verifying, without
		// restarting the stream.
		rotateSessionEpoch()
		ip := c.clientIP()
		say("  ⚠  All sessions revoked by [%s]", ip)
		authLogAdd("logout_all", ip)
		c.json(M{"ok": true})

	case path == "/stream/usual":
		out, code := saveStreamUsual(body)
		c.json(out, code)

	case path == "/stream/dynamic":
		// One-click enable of OBS's Dynamic Bitrate — the same WebSocket write obs-setup
		// does. OBS reads it at stream START, so if already live it applies next stream.
		st := LoadState()
		r := obsCall(st, []obsws.Req{
			{Type: "SetProfileParameter", Data: M{"parameterCategory": "Output",
				"parameterName": "DynamicBitrate", "parameterValue": "true"}},
			{Type: "GetStreamStatus"}}, 4*time.Second)
		if len(r) == 0 || r[0] == nil {
			c.json(M{"ok": false, "error": "Could not reach OBS — is it running with the WebSocket server enabled?"})
			return
		}
		live := len(r) > 1 && r[1] != nil && pyval.Truthy(r[1]["outputActive"])
		streamMonMu.Lock()
		streamMon["dynamic_bitrate"] = true
		streamMonMu.Unlock()
		msg := "Dynamic bitrate enabled"
		if live {
			msg += " — takes effect when the stream next starts"
		}
		c.json(M{"ok": true, "message": msg})

	case path == "/stream/quality":
		// Manual quality control: step down, step back up, or restore. A
		// stop→reconfigure→start (~5-10s ingest gap; the broadcast survives).
		act, _ := jsonObject(body)["action"].(string)
		streamMonMu.Lock()
		step := gi(streamMon, "step", 0)
		streamMonMu.Unlock()
		var target int
		switch act {
		case "down":
			target = min(step+1, len(StreamLadder)-1)
		case "up":
			target = max(step-1, 0)
		case "restore":
			target = 0
		default:
			c.json(M{"ok": false, "error": "action must be down/up/restore"}, 400)
			return
		}
		if target == step {
			c.json(M{"ok": false, "error": "already at that quality step"})
			return
		}
		ok, msg := ApplyStreamQualityStep(target, "operator request", "manual")
		key := "message"
		if !ok {
			key = "error"
		}
		c.json(M{"ok": ok, key: msg, "state": streamMonitorStatus()})

	case path == "/scoring/setup":
		// Create (or replace) the manual scoring session. Exact match BEFORE the /scoring/
		// prefix below — see the route-ordering gotcha.
		c.scoringSetup(body)

	case strings.HasPrefix(path, "/scoring/"):
		c.scoringAction(path[len("/scoring/"):], body)

	default:
		c.notFound()
	}
}

var errNotObject = errors.New("expected a JSON object")

// loginSleep is swappable so tests needn't wait out the anti-brute-force delay.
var loginSleep = time.Sleep

func statusFor(ok bool) int {
	if ok {
		return 200
	}
	return 400
}

func tick(ok bool) string {
	if ok {
		return "✓"
	}
	return "✗"
}

// pyStr is str(v) for a console line (None for a missing value).
func pyStr(v any) string {
	if v == nil {
		return "None"
	}
	return pyval.Str(v)
}

func (c *ctx) youtubeUpdate(body []byte) {
	var data M
	if len(bytes.TrimSpace(body)) == 0 {
		data = M{}
	} else {
		var err error
		if data, err = strictObject(body); err != nil {
			c.json(M{"ok": false, "error": err.Error()}, 500)
			return
		}
	}
	s := LoadState()
	home, away := gsOr(s, "home_team", "Home CC"), gsOr(s, "away_team", "Opposition")
	fill := func(t string) string {
		return strings.ReplaceAll(strings.ReplaceAll(t, "{home}", home), "{away}", away)
	}
	title := fill(str(data, "title", gsOr(s, "youtube_title_template", "LIVE: {home} vs {away}")))
	var desc string
	if v, ok := data["description"]; ok && v != nil {
		desc = fill(pyval.Str(v))
	} else {
		desc = fill(gsOr(s, "youtube_description", ""))
	}
	privacy := str(data, "privacy", gsOr(s, "youtube_privacy", "unlisted"))
	category := str(data, "category", pyval.Str(valOr(s, "youtube_category", "17")))
	// First-run browser auth only for a real same-machine operator — a remote
	// (tunnelled) request must not pop a browser on the host.
	ok, msg := UpdateYouTubeBroadcast(&title, &desc, &privacy, &category, c.trustedLoopback())
	say("  %s  YouTube: %s", tick(ok), msg)
	out := M{"ok": ok, "title": title, "message": "", "error": ""}
	if ok {
		out["message"] = msg
	} else {
		out["error"] = msg
	}
	c.json(out)
}

// splitLines is Python's str.splitlines().
func splitLines(s string) []any {
	out := []any{}
	start := 0
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		switch rs[i] {
		case '\r':
			out = append(out, string(rs[start:i]))
			if i+1 < len(rs) && rs[i+1] == '\n' {
				i++
			}
			start = i + 1
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', ' ', ' ':
			out = append(out, string(rs[start:i]))
			start = i + 1
		}
	}
	if start < len(rs) {
		out = append(out, string(rs[start:]))
	}
	return out
}

func lines(v any) any {
	if l, ok := v.([]any); ok {
		return l
	}
	if !pyval.Truthy(v) {
		return []any{}
	}
	return splitLines(pyval.Str(v))
}

func (c *ctx) scoringSetup(body []byte) {
	var d M
	if len(bytes.TrimSpace(body)) == 0 {
		d = M{}
	} else {
		var err error
		if d, err = strictObject(body); err != nil {
			msg := err.Error()
			if errors.Is(err, errNotObject) {
				msg = "setup must be a JSON object"
			}
			c.json(M{"ok": false, "error": msg}, 400)
			return
		}
	}
	manualMu.Lock()
	sess := manualSessionLocked()
	if sess != nil && len(sess.Events) > 0 && !sess.MatchOver() && !pyval.Truthy(d["force"]) {
		manualMu.Unlock()
		c.json(M{"ok": false, "error": "a scoring session is already in progress — reset it (or pass force) first"}, 400)
		return
	}
	newSess, err := newManualSession(scoring.Config{
		"home": d["home"], "away": d["away"],
		"home_xi": lines(d["home_xi"]), "away_xi": lines(d["away_xi"]),
		"max_overs": d["max_overs"], "batting_first": d["batting_first"],
		"id": strconv.FormatInt(time.Now().UnixNano(), 36),
	})
	if err != nil {
		manualMu.Unlock()
		c.json(M{"ok": false, "error": err.Error()}, 400)
		return
	}
	manualSession = newSess
	newSess.Save()
	cfg := newSess.Config
	manualMu.Unlock()
	// Manual scoring implies: no demo data, no widget fallback, and the overlay's team
	// names/colour mapping should match what's being scored.
	UpdateState(func(st M) {
		st["demo_mode"], st["use_widget"] = false, false
		st["home_team"], st["away_team"], st["max_overs"] = cfg["home"], cfg["away"], cfg["max_overs"]
	})
	say("  ✓  Manual scoring: %s v %s, %s overs", pyStr(cfg["home"]), pyStr(cfg["away"]), pyStr(cfg["max_overs"]))
	c.json(M{"ok": true, "state": ManualUIState()})
}

// newManualSession builds a session, turning the engine's validation panics (Python's
// ValueError from the constructor) into an error.
func newManualSession(cfg scoring.Config) (s *scoring.Session, err error) {
	defer func() {
		if p := recover(); p != nil {
			s, err = nil, fmt.Errorf("%v", p)
		}
	}()
	return scoring.NewSession(cfg, ManualScoringFile), nil
}

func ballEvent(d M) scoring.Event {
	runs := d["runs"]
	if _, ok := d["runs"]; !ok {
		runs = 0
	}
	ev := scoring.Event{"event": "ball", "kind": valOr(d, "kind", ""), "runs": runs,
		"wicket_type": valOr(d, "wicket_type", "bowled"), "fielder": valOr(d, "fielder", ""),
		"out_non_striker": pyval.Truthy(d["out_non_striker"])}
	for _, k := range []string{"off", "out", "faces", "byes"} {
		if v, ok := d[k]; ok {
			ev[k] = v
		}
	}
	return ev
}

func (c *ctx) scoringAction(action string, body []byte) {
	d := jsonObject(body)
	manualMu.Lock()
	sess := manualSessionLocked()
	done, refused := checkPhoneAction(sess, d)
	if done || refused != nil {
		manualMu.Unlock()
		if done {
			c.json(M{"ok": true, "state": ManualUIState()})
		} else {
			c.json(refused, 409)
		}
		return
	}
	if id := gs(d, "id", ""); sess != nil && len(id) <= 64 {
		sess.Doing(id)
		defer func() { manualMu.Lock(); sess.Doing(""); manualMu.Unlock() }()
	}
	var err error
	switch {
	case action == "reset":
		manualSession, manualLoadAttempt = nil, true // don't resurrect from the file
		os.Remove(ManualScoringFile)
	case sess == nil:
		err = errors.New("no scoring session — set the match up first")
	case action == "ball":
		err = sess.Apply(ballEvent(d))
	case action == "undo":
		_, err = sess.Undo()
	case action == "edit":
		idx := -1
		if v, ok := d["index"]; ok {
			if idx, err = pyval.Int(v); err != nil {
				break
			}
		}
		err = sess.EditBall(idx, ballEvent(d))
	case action == "bowler":
		err = sess.Apply(scoring.Event{"event": "bowler", "name": valOr(d, "name", "")})
	case action == "batter":
		err = sess.Apply(scoring.Event{"event": "batter", "name": valOr(d, "name", "")})
	case action == "retire":
		err = sess.Apply(scoring.Event{"event": "retire", "name": valOr(d, "name", ""), "out": pyval.Truthy(d["out"])})
	case action == "strike":
		err = sess.Apply(scoring.Event{"event": "swap_strike"})
	case action == "revise":
		err = sess.Apply(scoring.Event{"event": "revise", "overs": valOr(d, "overs", 0), "target": valOr(d, "target", 0)})
	case action == "innings":
		ev := "end_innings"
		if d["action"] == "start_next" {
			ev = "start_innings"
		}
		err = sess.Apply(scoring.Event{"event": ev})
	default:
		manualMu.Unlock()
		c.notFound()
		return
	}
	if late := gf(d, "late", 0); err == nil && late > manualLate {
		manualLate = late
	}
	manualMu.Unlock()
	if err != nil {
		c.json(M{"ok": false, "error": err.Error()}, 400)
		return
	}
	c.json(M{"ok": true, "state": ManualUIState()})
}
