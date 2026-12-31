package server

// Pre-match check: one button, run days before a match — does every credential and
// connection actually work? Each check makes the real call (a configured key isn't a
// working key; a silently expired YouTube login is what this exists to catch), runs in
// parallel with its own time limit, and answers ok / warn / bad with what to do. Nothing
// is changed anywhere: every call is a read. Keep ✗ for things wrong NOW: it re-runs
// every 6 hours and a ✗ puts a red badge in the panel, so "expected days before" states
// (cameras away from the ground, OBS closed) must be ⚠.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"cricketstream/internal/ai"
	"cricketstream/internal/clubhouse"
	"cricketstream/internal/discord"
	"cricketstream/internal/ini"
	"cricketstream/internal/obs"
	"cricketstream/internal/obsws"
	"cricketstream/internal/pyfmt"
	"cricketstream/internal/pyval"
)

// Swappable for tests: everything that reaches outside the process.
var (
	precheckTimeout    = 20 * time.Second
	precheckYT         = ytService
	precheckDiskFree   = diskFreeBytes
	precheckPortOpen   = func(port int) bool { return obs.PortOpen(port, "", time.Second) }
	precheckDial       = func(addr string) (net.Conn, error) { return net.DialTimeout("tcp", addr, 3*time.Second) }
	precheckProfileINI = func() string { return obs.ActiveProfileINI(obs.ConfigDir()) }
)

const (
	ytTestingWarnDays  = 5 // Testing-mode Google apps' logins last 7 days
	precheckAutoEvery  = 6 * time.Hour
	precheckDiskWarnGB = 10
	precheckDiskBadGB  = 2
)

// Version is this build's version ("" when unknown); set by the binary at link time.
var Version = ""

// CheckResult is (status, detail, fix); status is ok | warn | bad | skip.
// CheckResult is one check's answer. Group sorts a warning (⚠) for the reader: "" is one to
// sort out now, "ground" one that's only settled at the ground on the day (OBS open, the
// cameras, the line), "extra" an optional feature that isn't set up. A fresh install showed
// seven warnings, mostly the last two kinds, and a list that's always yellow stops being read.
type CheckResult struct{ Status, Detail, Fix, Group string }

func chk(s, d, f string) CheckResult { return CheckResult{Status: s, Detail: d, Fix: f} }

// atGround is a warning that's expected away from the ground.
func atGround(d, f string) CheckResult {
	return CheckResult{Status: "warn", Detail: d, Fix: f, Group: "ground"}
}

// extra is an optional feature that isn't set up: a warning, folded away.
func extra(d, f string) CheckResult {
	return CheckResult{Status: "warn", Detail: d, Fix: f, Group: "extra"}
}

func pcYouTube(st M) CheckResult {
	if !fileExists(YTCredsFile) {
		return extra("YouTube isn't set up.", "Optional: without it the stream title won't update itself and there are "+
			"no sponsor viewer-minutes. See the YouTube section of the setup guide.")
	}
	yt, msg := precheckYT(false)
	if yt == nil {
		return chk("bad", msg, "Renew the login on the streaming laptop, with the club's Google account.")
	}
	r, err := yt.Get("channels", url.Values{"part": {"snippet"}, "mine": {"true"}})
	if err != nil {
		panic(err)
	}
	it := items(r)
	if len(it) == 0 {
		return chk("bad", "Signed in, but that Google account has no YouTube channel.", "Sign in again with the club's Google account.")
	}
	title := gs(gm(it[0], "snippet"), "title", "")
	if !strings.Contains(strings.ToLower(title), clubFragment(st)) {
		return chk("warn", fmt.Sprintf("Signed in as the channel “%s”.", title),
			"Is that the club's channel? If not, sign in again with the club's account.")
	}
	signed := gf(st, "youtube_signed_in_at", 0) // where it was kept up to beta 32
	if _, f := readYTToken(); f != nil && f.SignedInAt != 0 {
		signed = f.SignedInAt
	}
	if signed != 0 {
		days := (now() - signed) / 86400
		if days >= ytTestingWarnDays {
			renew := time.Unix(int64(signed+7*86400), 0).Format("Mon 02 Jan")
			return chk("warn", fmt.Sprintf("Signed in as “%s”, %d days ago.", title, int(days)),
				fmt.Sprintf("If the club's Google app is in Testing mode this login stops working "+
					"about %s — sign in again before a match after that. Publishing "+
					"the app (Google Cloud → OAuth consent screen) stops the weekly expiry.", renew))
		}
		return chk("ok", fmt.Sprintf("Signed in as “%s” (%d %s ago).", title, int(days), plural(int(days), "day")), "")
	}
	return chk("ok", fmt.Sprintf("Signed in as “%s”.", title), "")
}

func pcPlayCricket(st M) CheckResult {
	key := trim(gs(st, "playcricket_api_key", ""))
	site := trim(gsOr(st, "home_club_id", ""))
	if key == "" {
		return extra("No PlayCricket API key.", "Fetch today's match, season stats and result cards need one (This laptop).")
	}
	if !isDigits(site) {
		return chk("warn", "Key set, but no club ID.", "Enter the club's PlayCricket ID (This laptop).")
	}
	d, err := pcGetJSON(fmt.Sprintf("https://play-cricket.com/api/v2/matches.json?api_token=%s&site_id=%s&season=%d", key, site, time.Now().Year()), 15*time.Second)
	var he *httpError
	if errors.As(err, &he) {
		if he.Code == 401 || he.Code == 403 {
			return chk("bad", "PlayCricket rejected the API key.", "Check the key in Setup, or ask PlayCricket for a new one.")
		}
		return chk("bad", fmt.Sprintf("PlayCricket answered HTTP %d.", he.Code), "Try again later.")
	}
	if err != nil {
		panic(err)
	}
	if _, ok := d["matches"]; !ok {
		return chk("bad", "PlayCricket's answer wasn't a fixture list.", "Check the key and club ID in Setup.")
	}
	return chk("ok", fmt.Sprintf("Key works — %d fixtures this season.", len(gl(d, "matches"))), "")
}

func pcAnthropic(st M) CheckResult {
	key := anthropicKey(st)
	if key == "" {
		return extra("No Anthropic API key.", "Optional: AI commentary, match reports and captions need one (This laptop).")
	}
	err := ai.CheckKey(context.Background(), key) // free: no tokens used
	switch ai.StatusCode(err) {
	case 0:
		if err != nil {
			panic(err)
		}
	case 401:
		return chk("bad", "Anthropic rejected the API key.", "Check the key in Setup.")
	case 403:
		return chk("bad", "The Anthropic key isn't allowed to use the API.",
			"Check the account's billing and key settings at console.anthropic.com.")
	default:
		panic(err)
	}
	return chk("ok", "Key works.", "")
}

func obsIsLocal(st M) bool {
	h := trim(gs(st, "obs_host", "localhost"))
	return h == "localhost" || h == "127.0.0.1" || h == ""
}

func pcOBS(st M) CheckResult {
	port := gi(st, "obs_port", 4455)
	if port == 0 {
		port = 4455
	}
	if obsIsLocal(st) && !precheckPortOpen(port) {
		return atGround("OBS isn't open.", "Fine before match day — on the day, the checklist's Start OBS opens it.")
	}
	res := obsCall(st, []obsws.Req{{Type: "GetVersion"}}, 6*time.Second)
	if res == nil || res[0] == nil {
		return chk("bad", "OBS didn't accept the connection.", "Check the WebSocket password and port in Setup match OBS "+
			"(Tools → WebSocket Server Settings).")
	}
	return chk("ok", strings.ReplaceAll(fmt.Sprintf("Connected to OBS %s.", gs(res[0], "obsVersion", "")), " .", "."), "")
}

func pcScorer(st M) CheckResult {
	fresh, detail := scoreFeedStatus(st, 0)
	if fresh {
		return chk("ok", detail, "")
	}
	if strings.Contains(detail, "No scoreboard folder set") {
		// Not a ✗: setup says to leave it blank when the scorer's on another laptop (set up
		// later in the panel), and a match scored by hand or a practice needs none.
		return chk("warn", detail, "Set where the scorer's file comes from (the Scoring page) — or ignore this if today's match is scored by hand.")
	}
	return atGround(detail, "Expected before the match — the scorer's software writes it once they start.")
}

func pcDisk(st M) CheckResult {
	folder := trim(gs(st, "replay_folder", ""))
	if folder == "" {
		folder = defaultReplayFolder()
	}
	probe := folder
	for probe != "" && !isDir(probe) {
		parent := filepath.Dir(probe)
		if parent == probe {
			break
		}
		probe = parent
	}
	free, err := precheckDiskFree(probe)
	if err != nil {
		panic(err)
	}
	gb := float64(free) / 1e9
	where := folder
	if !isDir(folder) {
		where = folder + " (doesn't exist yet — OBS creates it)"
	}
	switch {
	case gb < precheckDiskBadGB:
		return chk("bad", fmt.Sprintf("Only %s GB free for replays in %s.", pyfmt.Fixed(gb, 1), where),
			"Free up space: replays and the highlights reel need several GB a match.")
	case gb < precheckDiskWarnGB:
		return chk("warn", fmt.Sprintf("%s GB free for replays in %s.", pyfmt.Fixed(gb, 1), where),
			"Probably enough for one match; worth clearing old clips.")
	}
	return chk("ok", fmt.Sprintf("%s GB free for replays in %s.", pyfmt.Fixed(gb, 0), where), "")
}

// targetBitrate is the bitrate the launcher will put OBS on, by OBS setup's rule:
// config.ini [Stream] bitrate_kbps if a number, nothing if "manual", else the last upload
// test's recommendation. (kbps or 0, why).
func targetBitrate(st M) (int, string) {
	f, _ := ini.Load(ConfigFile)
	raw := trim(f.Get("Stream", "bitrate_kbps", ""))
	switch strings.ToLower(raw) {
	case "manual", "off", "no":
		return 0, "manual"
	}
	if n, err := strconv.Atoi(raw); err == nil && isDigits(raw) && n != 0 {
		return n, "config"
	}
	if mbps := gf(st, "network_test_mbps", 0); mbps != 0 {
		return obs.RecommendStreamSettings(mbps).BitrateKbps, "test"
	}
	return 0, "none"
}

// pcOBSBitrate catches a leftover quality-ladder downshift: the ladder writes the lower
// bitrate into OBS's profile, where it survives the match (it bit twice). Read from OBS's
// own settings file, so it works days before with OBS closed; the live monitor's view is
// used instead when OBS is open (OBS rewrites the file on exit).
func pcOBSBitrate(st M) CheckResult {
	want, why := targetBitrate(st)
	if why == "manual" {
		return chk("skip", "Bitrate is set by hand (config.ini: bitrate_kbps = manual).", "")
	}
	streamMonMu.Lock()
	configured := 0
	if gb(streamMon, "reachable", false) {
		configured = gi(streamMon, "configured_kbps", 0)
	}
	streamMonMu.Unlock()
	if configured == 0 {
		p := precheckProfileINI()
		if p == "" {
			return chk("skip", "OBS hasn't been set up on this laptop yet.", "")
		}
		if mode, _ := obs.ReadINIValue(p, "Output", "Mode"); mode != "" && mode != "Simple" {
			return chk("skip", "OBS is in Advanced output mode — bitrate is managed there.", "")
		}
		if raw, ok := obs.ReadINIValue(p, "SimpleOutput", "VBitrate"); ok && isDigits(raw) {
			configured, _ = strconv.Atoi(raw)
		}
	}
	if configured == 0 || want == 0 {
		return chk("skip", "No bitrate to compare against yet.", "")
	}
	if float64(configured) < float64(want)*0.8 {
		// ⚠, not ✗: a lower bitrate is often on purpose (a slow line at the ground), and
		// this re-runs every six hours, so ✗ was a red badge in the panel all match day at
		// the club test (2026-12-16) for a bitrate chosen deliberately.
		return chk("warn", fmt.Sprintf("OBS is set to %d kbps, not the usual %d.", configured, want),
			"If that's left over from a quality step down, match day puts it back when it starts OBS. "+
				"If it's on purpose (a slow line), make it the usual: This laptop → Stream quality → Usual bitrate.")
	}
	if mbps := gf(st, "network_test_mbps", 0); mbps != 0 && float64(configured) > mbps*1000*0.8 {
		return chk("warn", fmt.Sprintf("OBS is set to %d kbps — more than your last upload test (%s Mbps) can carry.", configured, pyfmt.Fixed(mbps, 1)),
			fmt.Sprintf("Quickstart sets it to %d kbps when it starts OBS for a match; if you "+
				"start OBS yourself, set it in OBS → Settings → Output.", want))
	}
	return chk("ok", fmt.Sprintf("OBS is set to %d kbps.", configured), "")
}

// pcCameras: can this laptop reach each camera? A TCP connect to its RTSP port — the
// address and password stay out of the report (they're in the URL).
func pcCameras(st M) CheckResult {
	type cam struct{ name, url string }
	var cams []cam
	for _, c := range []cam{{"Camera", gs(st, "camera_rtsp_url", "")}, {"Camera 2", gs(st, "camera2_rtsp_url", "")}} {
		if trim(c.url) != "" {
			cams = append(cams, cam{c.name, trim(c.url)})
		}
	}
	if len(cams) == 0 {
		// A camera added in OBS by hand (handcam.go), as last seen: what it's sending.
		// ⚠ at worst: away from the ground a phone is rightly not connected.
		if h := handCamera(); h.Name != "" {
			if p, fix := handCamProblem(h); p != "" {
				return chk("warn", p, fix)
			}
			return chk("ok", fmt.Sprintf("%s (added in OBS): %dx%d.", h.Name, h.Width, h.Height), "")
		}
		return chk("skip", "No camera addresses set.", "Fine if the cameras were added in OBS directly.")
	}
	var down []string
	for _, c := range cams {
		u, err := url.Parse(c.url)
		if err != nil || u.Hostname() == "" {
			down = append(down, c.name)
			continue
		}
		port := u.Port()
		if port == "" {
			port = "554"
		}
		conn, err := precheckDial(net.JoinHostPort(u.Hostname(), port))
		if err != nil {
			down = append(down, c.name)
			continue
		}
		conn.Close()
	}
	if len(down) > 0 {
		// ⚠, not ✗: days before a match the cameras are at the ground and this laptop
		// usually isn't — a ✗ would keep the panel's badge red all week.
		return atGround(strings.Join(down, " and ")+" not answering.",
			"Expected away from the ground. On match day: is it powered on and on the same network as this laptop?")
	}
	s := ""
	if len(cams) > 1 {
		s = "s"
	}
	return chk("ok", fmt.Sprintf("%d camera%s answering.", len(cams), s), "")
}

// pcSurnames: two players sharing a surname. The scorer's feed only gives surnames, so
// season stats are withheld for both unless the roster's shirt numbers tell them apart.
func pcSurnames(st M) CheckResult {
	seasonStatsMu.Lock()
	lookup := gm(seasonStats, "lookup")
	seasonStatsMu.Unlock()
	if len(lookup) == 0 {
		return chk("skip", "Season stats aren't loaded yet.", "Before the match → Refresh season stats from PlayCricket, then run this again.")
	}
	names := map[string]bool{}
	for _, v := range lookup {
		if r, ok := v.(map[string]any); ok {
			names[gs(r, "name", "")] = true
		}
	}
	letters := regexp.MustCompile(`[^A-Za-z ]`)
	bySurname := map[string]map[string]bool{}
	for n := range names {
		toks := strings.Fields(letters.ReplaceAllString(n, " "))
		if len(toks) >= 2 {
			k := strings.ToLower(toks[len(toks)-1])
			if bySurname[k] == nil {
				bySurname[k] = map[string]bool{}
			}
			bySurname[k][n] = true
		}
	}
	rostered := map[string]bool{}
	for num, v := range gm(st, "roster") {
		if rosterNumbered(num) { // only a shirt number tells them apart
			rostered[strings.ToLower(trim(pyval.Str(v)))] = true
		}
	}
	var clashes []string
	keys := make([]string, 0, len(bySurname))
	for k := range bySurname {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		set := bySurname[k]
		if len(set) < 2 {
			continue
		}
		all := true
		var ns []string
		for n := range set {
			ns = append(ns, n)
			all = all && rostered[strings.ToLower(n)]
		}
		if !all {
			sort.Strings(ns)
			clashes = append(clashes, strings.Join(ns, ", "))
		}
	}
	if len(clashes) == 0 {
		return chk("ok", "No unresolved surname clashes.", "")
	}
	shown := clashes
	more := ""
	if len(shown) > 3 {
		shown, more = shown[:3], " …"
	}
	return chk("warn", "Players sharing a surname: "+strings.Join(shown, "; ")+more+".",
		"Their season stats won't show on player cards until each is in the Squad "+
			"Roster (Players & sponsors page) with a shirt number. Only matters for your own players.")
}

func pcFixture(st M) CheckResult {
	key := trim(gs(st, "playcricket_api_key", ""))
	site := trim(gsOr(st, "home_club_id", ""))
	if key == "" || !isDigits(site) {
		return chk("skip", "Needs the PlayCricket key and club ID.", "")
	}
	r := FetchTodaysMatch(key, site)
	if e := gs(r, "error", ""); e != "" {
		return chk("skip", e+".", "On match morning this checks today's fixture is found.")
	}
	opp := gsOr(r, "away_club", gsOr(r, "away_team", "the opposition"))
	comp := ""
	if c := gs(r, "competition", ""); c != "" {
		comp = " (" + c + ")"
	}
	return chk("ok", "Today: v "+opp+comp+".", "")
}

func pcBadge(st M) CheckResult {
	cid := trim(gsOr(st, "away_club_id", ""))
	opp := gsOr(st, "away_team", "the opposition")
	if !isDigits(cid) {
		return chk("skip", "No opposition club ID yet.", "Fetch today's match fills it in on match morning.")
	}
	if badgeFile(logosFolder(st), cid) != "" {
		return chk("ok", fmt.Sprintf("Badge found for %s.", opp), "")
	}
	return chk("warn", fmt.Sprintf("No badge for %s (logos/%s.png).", opp, cid),
		"The scorebar and result card will show initials instead. See CLUB_LOGOS.md.")
}

// slowLineGuide is where a club with a slow line at the ground is sent: what CricketStream
// does about it and what they can, cheapest first.
const slowLineGuide = "https://github.com/BridestoweBelstoneCC/Cricket-Live-Stream/blob/main/SLOW_INTERNET.md"

// Below slowestLineMbps nothing streams reliably; below tightLineMbps it streams, softly,
// and a dip buffers. A club ground's line is often a 4G router or a long copper line,
// so this is the check most clubs will see something in.
const (
	slowestLineMbps = 1.0
	tightLineMbps   = 2.5
)

func pcUpload(st M) CheckResult {
	mbps, at := gf(st, "network_test_mbps", 0), gf(st, "network_test_at", 0)
	if mbps == 0 {
		return atGround("No upload-speed test yet — it's what decides the stream's quality.",
			"Run one at the ground, at about the time of a match: This laptop → Stream quality → Test the upload now.")
	}
	days := (now() - at) / 86400
	want, _ := targetBitrate(st)
	if want == 0 {
		want = obs.RecommendStreamSettings(mbps).BitrateKbps
	}
	fits := obs.RecommendStreamSettings(mbps).BitrateKbps
	if mbps < slowestLineMbps {
		return chk("bad", fmt.Sprintf("Last upload test: %s Mbps — too slow to stream reliably, even at the lowest quality.", pyfmt.Fixed(mbps, 1)),
			"Try, in order: a network cable from the laptop to the router; nobody else on the wifi during the match; "+
				"test again (a mobile line changes through the day); a phone's 4G/5G hotspot as a stand-in. More: "+slowLineGuide)
	}
	if float64(want) > mbps*1000*0.8 {
		return chk("bad", fmt.Sprintf("Last upload test: %s Mbps — too slow for the stream's %d kbps.", pyfmt.Fixed(mbps, 1), want),
			fmt.Sprintf("Make the usual bitrate %d kbps, what this line can carry (This laptop → Stream quality → Usual bitrate), "+
				"or test again at the ground if this test was taken somewhere slower.", fits))
	}
	note := fmt.Sprintf("%s Mbps upload, %d %s ago — enough for %d kbps.", pyfmt.Fixed(mbps, 1), int(days), plural(int(days), "day"), want)
	// A test taken somewhere else says nothing about the ground's line: the club test's
	// stream started at 6000 kbps from a 62 Mbps test at home three days before, on a line
	// that carried about 2.
	if where, here := gs(st, "network_test_lan", ""), uploadTestLAN(); where != "" && here != "" && where != here {
		return atGround(fmt.Sprintf("Last upload test: %s Mbps, taken on a different network from this one.", pyfmt.Fixed(mbps, 1)),
			"Run one here: This laptop → Stream quality → Test the upload now.")
	}
	if days > 7 {
		return atGround(note, "That test is old — run a fresh one at the ground on the day.")
	}
	if mbps < tightLineMbps {
		fix := "Switch on Auto quality (This laptop → Stream quality), keep the wifi to the streaming laptop if you can, " +
			"and test again at the time of a match. More: " + slowLineGuide
		if gb(st, "stream_auto_downshift", false) {
			fix = "Auto quality is on, which helps. Keep the wifi to the streaming laptop if you can, and test again " +
				"at the time of a match. More: " + slowLineGuide
		}
		return chk("warn", fmt.Sprintf("%s Mbps upload: it streams, at %d kbps, but with little to spare — a dip in the line "+
			"will make viewers' video pause.", pyfmt.Fixed(mbps, 1), want), fix)
	}
	return chk("ok", note, "")
}

// pcConnection: does this laptop reach the router by wifi or a cable? Wifi between the
// laptop and the router drops and resends under a stream's steady load, which looks just
// like a slow line. ⚠ only when the line is tight too (or untested): plenty of clubs
// stream on wifi happily with room to spare.
func pcConnection(st M) CheckResult {
	switch connectionKind() {
	case "cable":
		return chk("ok", "A network cable to the router.", "")
	case "wifi":
		if mbps := gf(st, "network_test_mbps", 0); mbps > 0 && mbps >= 5 {
			return chk("ok", "Wifi to the router, with plenty of upload to spare.", "")
		}
		return chk("warn", "This laptop reaches the router over wifi, on a line without much to spare.",
			"A network cable from the laptop to the router is steadier (a long cable, or a pair of powerline adapters, "+
				"if the router's in another room). More: "+slowLineGuide)
	}
	return chk("skip", "Couldn't tell whether it's wifi or a cable.", "")
}

// connectionKind is "wifi" or "cable" for the network card this computer reaches the
// internet through, by its name ("Wi-Fi", "Ethernet"; wlan0, eth0); "" when the name
// doesn't say (a Mac's en0 is either). Nothing is sent: a UDP "connection" only picks the
// route. A test seam.
var connectionKind = func() string {
	c, err := net.Dial("udp", "192.0.2.1:9")
	if err != nil {
		return ""
	}
	defer c.Close()
	local, _ := c.LocalAddr().(*net.UDPAddr)
	if local == nil {
		return ""
	}
	ifs, _ := net.Interfaces()
	for _, ifc := range ifs {
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.Equal(local.IP) {
				return connectionKindOf(ifc.Name)
			}
		}
	}
	return ""
}

func connectionKindOf(name string) string {
	n := strings.ToLower(name)
	switch {
	case strings.Contains(n, "wi-fi"), strings.Contains(n, "wifi"), strings.Contains(n, "wlan"),
		strings.Contains(n, "wireless"), strings.HasPrefix(n, "wl"):
		return "wifi"
	case strings.Contains(n, "ethernet"), strings.Contains(n, "local area connection"),
		strings.HasPrefix(n, "eth"), strings.HasPrefix(n, "enp"), strings.HasPrefix(n, "eno"):
		return "cable"
	}
	return ""
}

// obsSignedInToYouTube: OBS is streaming through "Connect account" rather than a stream
// key. OBS records the sign-in in the profile's basic.ini ([Auth] Type=YouTube - RTMPS).
func obsSignedInToYouTube() bool {
	p := obs.ActiveProfileINI(obs.ConfigDir())
	if p == "" {
		return false
	}
	v, _ := obs.ReadINIValue(p, "Auth", "Type")
	return strings.Contains(strings.ToLower(v), "youtube")
}

// obsProfileValue reads the active OBS profile's basic.ini (a test seam).
var obsProfileValue = func(section, key string) string {
	p := obs.ActiveProfileINI(obs.ConfigDir())
	if p == "" {
		return ""
	}
	v, _ := obs.ReadINIValue(p, section, key)
	return strings.TrimSpace(v)
}

// pcBackupRecording: the recording of the whole match (streamdrop.go). It's meant to cost
// disk only, which holds while it shares the stream's encoder; and a recording OBS can't
// finish (plain MP4, when OBS crashes) is lost whole. ⚠ at worst: none of it stops a match.
func pcBackupRecording(st M) CheckResult {
	if !backupRecordingOn(st) {
		return chk("skip", "Off — nothing is recorded on this laptop if the internet drops.", "")
	}
	if !obsIsLocal(st) {
		return chk("skip", "OBS is on another computer, so CricketStream doesn't record: start a recording in OBS there if you want one.", "")
	}
	var warns, fixes []string
	adv := obsProfileValue("Output", "Mode") == "Advanced"
	sec := "SimpleOutput"
	if adv {
		sec = "AdvOut"
		if t := obsProfileValue("AdvOut", "RecType"); t != "" && t != "Standard" {
			warns = append(warns, "OBS's recording is a custom output, so it won't be started.")
			fixes = append(fixes, "OBS Settings → Output → Recording → Type: Standard.")
		}
		if e := obsProfileValue("AdvOut", "RecEncoder"); e != "" && e != "none" {
			warns = append(warns, "OBS records with an encoder of its own, which doubles the encoding work.")
			fixes = append(fixes, "OBS Settings → Output → Recording → Video Encoder: (Use stream encoder).")
		}
	} else if q := obsProfileValue("SimpleOutput", "RecQuality"); q != "" && q != "Stream" {
		warns = append(warns, "OBS records at a quality of its own, which doubles the encoding work.")
		fixes = append(fixes, "OBS Settings → Output → Recording Quality: Same as stream.")
	}
	if f := strings.ToLower(obsProfileValue(sec, "RecFormat2")); f == "mp4" || f == "mov" {
		warns = append(warns, "Recordings are plain "+strings.ToUpper(f)+": if OBS crashes, the whole recording is lost.")
		fixes = append(fixes, "OBS Settings → Output → Recording Format: Hybrid MP4 (or MKV).")
	}
	dir := backupRecordingDir(st)
	probe := dir
	for probe != "" && !isDir(probe) {
		parent := filepath.Dir(probe)
		if parent == probe {
			break
		}
		probe = parent
	}
	kbps, _ := targetBitrate(st)
	if kbps <= 0 {
		kbps = 6000
	}
	gbHour := float64(kbps) * 1000 * 3600 / 8 / 1e9
	hours := ""
	if free, err := precheckDiskFree(probe); err == nil {
		h := float64(free) / 1e9 / gbHour
		hours = fmt.Sprintf(" Room for about %s hours.", pyfmt.Fixed(h, 0))
		if h < 6 {
			warns = append(warns, fmt.Sprintf("Only room for about %s hours of recording.", pyfmt.Fixed(h, 1)))
			fixes = append(fixes, "Free up space on that drive (old recordings in "+dir+" can go once they're on YouTube).")
		}
	}
	if len(warns) > 0 {
		return chk("warn", strings.Join(warns, " "), strings.Join(fixes, " "))
	}
	return chk("ok", fmt.Sprintf("On — the whole match is recorded in %s too (about %s GB an hour).%s",
		dir, pyfmt.Fixed(gbHour, 1), hours), "")
}

// pcAutoQuality: auto quality scaling is off by default, because a quality step stops
// and restarts the stream, and with OBS signed in to YouTube ("Connect account") that
// ENDS the broadcast. So rather than switching it on for everyone, this says when a club
// should (an upload with little room over the stream's bitrate, streaming with a key),
// and warns a club that has it on in the mode where it would end their broadcast.
func pcAutoQuality(st M) CheckResult {
	auto, signedIn := gb(st, "stream_auto_downshift", false), obsSignedInToYouTube()
	keyFix := "Stream with a stream key instead (YouTube Studio → copy the stream key → OBS Settings → Stream), " +
		"or switch Auto quality scaling off (This laptop → Stream quality)."
	if auto && signedIn {
		return chk("warn", "Auto quality scaling is on, but OBS is signed in to YouTube (\"Connect account\"): "+
			"a quality step stops the stream, and in that mode stopping it ends the broadcast.", keyFix)
	}
	if auto {
		return chk("ok", "On — steps the stream down when the line struggles, and back up when it recovers.", "")
	}
	mbps := gf(st, "network_test_mbps", 0)
	want, _ := targetBitrate(st)
	if want == 0 && mbps > 0 {
		want = obs.RecommendStreamSettings(mbps).BitrateKbps
	}
	if mbps > 0 && want > 0 && mbps*1000 < 2*float64(want) && !signedIn {
		return chk("warn", fmt.Sprintf("Off, and the last upload test (%s Mbps) leaves little room over the stream's %d kbps.",
			pyfmt.Fixed(mbps, 1), want), "Switch on Auto quality scaling (This laptop → Stream quality). More: "+slowLineGuide)
	}
	return chk("skip", "Off.", "")
}

var versionNums = regexp.MustCompile(`\d+`)

func versionTuple(v string) []int {
	var out []int
	for _, m := range versionNums.FindAllString(v, -1) {
		n, _ := strconv.Atoi(m)
		out = append(out, n)
	}
	return out
}

func versionNewer(a, b string) bool {
	// A pre-release ("3.0.0-beta.1") comes BEFORE its release: read as one run of numbers
	// it was 3.0.0.1, newer than 3.0.0, so a beta tester was never told the release was
	// out. The Python original never tagged pre-releases, so its tuple compare didn't care.
	ac, ap, _ := strings.Cut(a, "-")
	bc, bp, _ := strings.Cut(b, "-")
	if newer, same := tupleNewer(versionTuple(ac), versionTuple(bc)); !same {
		return newer
	}
	switch {
	case ap == "" || bp == "":
		return ap == "" && bp != "" // the release beats its pre-releases
	}
	// The label first: alpha, then beta, then rc. Read as numbers alone, rc.1 was older than
	// beta.23, and nobody on a beta would have been told the release candidate was out.
	if al, bl := preLabel(ap), preLabel(bp); al != bl {
		ar, aok := preRank[al]
		br, bok := preRank[bl]
		if aok && bok {
			return ar > br
		}
		return al > bl
	}
	newer, _ := tupleNewer(versionTuple(ap), versionTuple(bp))
	return newer
}

var preRank = map[string]int{"alpha": 0, "beta": 1, "rc": 2}

// preLabel is a pre-release's word: "beta" of "beta.23", "rc" of "rc1".
func preLabel(p string) string {
	return strings.ToLower(strings.TrimRight(strings.SplitN(p, ".", 2)[0], "0123456789"))
}

// tupleNewer compares number runs; same reports a tie (3.0 and 3.0.0 count as one).
func tupleNewer(x, y []int) (newer, same bool) {
	for i := 0; i < len(x) || i < len(y); i++ {
		var p, q int
		if i < len(x) {
			p = x[i]
		}
		if i < len(y) {
			q = y[i]
		}
		if p != q {
			return p > q, false
		}
	}
	return false, true
}

// releasesURL is where the newest release is announced.
var releasesURL = "https://api.github.com/repos/BridestoweBelstoneCC/Cricket-Live-Stream/releases/latest"

func pcUpdate(st M) CheckResult {
	have := Version
	if have == "" {
		return chk("skip", "Couldn't tell which version this is.", "")
	}
	d, err := httpGetJSON(releasesURL, 8*time.Second, map[string]string{"User-Agent": "CricketStream-precheck"})
	if err != nil {
		panic(err)
	}
	latest := strings.TrimPrefix(gs(d, "tag_name", ""), "v")
	if strings.Contains(have, "-") {
		// A beta: releases/latest is never a pre-release, so the next beta is in the list.
		latest = newestListed(have, latest)
	}
	if latest != "" && versionNewer(latest, have) {
		return chk("warn", fmt.Sprintf("Version %s is out — this laptop has %s.", latest, have),
			"Press Update now in the CricketStream window (Windows), or download it from the GitHub Releases page.")
	}
	return chk("ok", fmt.Sprintf("Up to date (v%s).", have), "")
}

// newestListed is the newest of the recent releases (betas included, drafts not) and
// latest, as long as it's newer than have.
func newestListed(have, latest string) string {
	req, _ := http.NewRequest("GET", strings.TrimSuffix(releasesURL, "/latest")+"?per_page=20", nil)
	req.Header.Set("User-Agent", "CricketStream-precheck")
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		return latest
	}
	defer resp.Body.Close()
	var rels []struct {
		Tag   string `json:"tag_name"`
		Draft bool   `json:"draft"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&rels) != nil {
		return latest
	}
	best := latest
	if best == "" || !versionNewer(best, have) {
		best = have
	}
	for _, r := range rels {
		if v := strings.TrimPrefix(r.Tag, "v"); !r.Draft && v != "" && versionNewer(v, best) {
			best = v
		}
	}
	return best
}

// pcScorerLink: two-laptop setups — is the scorer's machine reachable?
func pcScorerLink(st M) CheckResult {
	if gs(st, "pcs_source", "local") == "agent" {
		state := ReadAgentFile(st)
		a := AgentStatus(st)
		if state != nil || gb(a, "connected", false) {
			return chk("ok", fmt.Sprintf("Scorer's laptop answering at %s.", orStr(gs(a, "address", ""), "its address")), "")
		}
		return chk("bad", "Can't reach the scorer's laptop.", "Is the scorer agent running on it, on the same wifi? "+
			"Scoring → Find the scorer's laptop, or type its pairing code.")
	}
	if u := strings.TrimRight(trim(gs(st, "pcs_bridge_url", "")), "/"); u != "" {
		resp, err := (&http.Client{Timeout: 5 * time.Second}).Get(u + "/pcs/ping")
		if err == nil {
			resp.Body.Close()
		}
		if err != nil || resp.StatusCode >= 400 {
			return chk("bad", "The NV Play bridge isn't answering.", "Is the bridge running on the scorer's machine, and Tailscale "+
				"connected on both? See BRIDGE.md.")
		}
		return chk("ok", "NV Play bridge answering.", "")
	}
	return chk("skip", "Scoring on this laptop (no second laptop to check).", "")
}

// pcClubhouse: can the clubhouse screen switch this laptop on? Only when the screen is
// switched on ([Clubhouse] enabled); ⚠ at worst — a laptop on wifi at home days before
// the match isn't wrong, and this runs every six hours (a ✗ would sit red all week).
func pcClubhouse(M) CheckResult {
	cfg, err := ini.Load(ConfigFile)
	if err != nil || !cfg.GetBool("Clubhouse", "enabled", false) {
		return chk("skip", "No clubhouse screen.", "")
	}
	return chk(clubhouse.WakeAdvice(clubhouse.CheckWake()))
}

// pcScreenVersion: is a clubhouse screen older than this laptop? It updates itself at
// every start, but one left on for weeks, or one whose wifi was slow at boot, didn't (the
// club's Pi sat on beta 9 the morning after beta 10). The link keeps what each screen
// last said in clubhouse_screen.json. ⚠ at worst: the screen still works.
func pcScreenVersion(M) CheckResult {
	cfg, err := ini.Load(ConfigFile)
	if err != nil || (!cfg.GetBool("Clubhouse", "enabled", false) && !cfg.GetBool("Clubhouse", "view_enabled", false)) {
		return chk("skip", "No clubhouse screen.", "")
	}
	have := strings.TrimPrefix(Version, "v")
	rec := clubhouse.LastScreenVersions()
	if have == "" || rec == nil || (rec.Control == "" && rec.View == "") {
		return chk("skip", "No screen has said which version it is yet.", "")
	}
	var behind []string
	for _, s := range []struct{ what, v string }{{"The clubhouse screen", rec.Control}, {"A score-only screen", rec.View}} {
		if s.v != "" && versionNewer(have, s.v) {
			behind = append(behind, fmt.Sprintf("%s is on %s", s.what, s.v))
		}
	}
	if len(behind) == 0 {
		return chk("ok", "The clubhouse screen is up to date ("+orStr(rec.Control, rec.View)+").", "")
	}
	return chk("warn", strings.Join(behind, "; ")+" — this laptop is on "+have+".",
		"On the laptop: match-day screen → Clubhouse screen → Update the screen. Or on the screen: "+
			"its settings → Check for an update.")
}

// pcDiscord: is the alerts webhook still there? Asked without posting anything (this runs
// every six hours). ✗ only when Discord says it's gone; offline is ⚠.
func pcDiscord(M) CheckResult {
	cfg, err := ini.Load(ConfigFile)
	hook := ""
	if err == nil {
		hook = strings.TrimSpace(cfg.Get("Alerts", "discord_webhook", ""))
	}
	if hook == "" {
		return chk("skip", "No Discord alerts.", "")
	}
	name, err := discordCheck(hook)
	switch {
	case errors.Is(err, discord.Gone):
		return chk("bad", "The Discord webhook doesn't exist any more.", "Make a new one in Discord and paste it in Settings → Alerts on Discord.")
	case err != nil:
		return chk("warn", "Couldn't ask Discord about the alerts webhook: "+err.Error()+".", "")
	case name != "":
		return chk("ok", "Alerts go to Discord (webhook “"+name+"”).", "")
	}
	return chk("ok", "Alerts go to Discord.", "")
}

// discordCheck is discord.Check (a test seam).
var discordCheck = discord.Check

// Prechecks is the list, in display order. Add new external dependencies here; a check
// may panic — that's reported as "bad", never a crash.
var Prechecks = []struct {
	ID, Name string
	Fn       func(M) CheckResult
}{
	{"youtube", "YouTube", pcYouTube},
	{"playcricket", "PlayCricket", pcPlayCricket},
	{"anthropic", "AI (Anthropic)", pcAnthropic},
	{"obs", "OBS", pcOBS},
	{"scorer", "Scorer feed", pcScorer},
	{"scorer_link", "Scorer's laptop", pcScorerLink},
	{"disk", "Disk space", pcDisk},
	{"second_copy", "Second copy of the backups", pcSecondCopy},
	{"obs_bitrate", "Stream bitrate", pcOBSBitrate},
	{"upload", "Upload speed", pcUpload},
	{"connection", "Wifi or cable", pcConnection},
	{"auto_quality", "Auto quality", pcAutoQuality},
	{"backup_recording", "Backup recording", pcBackupRecording},
	{"cameras", "Cameras", pcCameras},
	{"fixture", "Today's fixture", pcFixture},
	{"badge", "Opposition badge", pcBadge},
	{"surnames", "Player names", pcSurnames},
	{"update", "Software version", pcUpdate},
	{"clubhouse", "Clubhouse screen", pcClubhouse},
	{"clubhouse_version", "Clubhouse screen's version", pcScreenVersion},
	{"discord", "Discord alerts", pcDiscord},
}

var (
	precheckLast   M
	precheckLastMu sync.Mutex
)

// RunPrecheck runs every check in parallel. A check that fails or runs past its time
// limit becomes "bad" — one broken service never hides the others' answers.
func RunPrecheck() M {
	st := LoadState()
	type res struct {
		i int
		r CheckResult
	}
	ch := make(chan res, len(Prechecks))
	for i, c := range Prechecks {
		go func(i int, fn func(M) CheckResult) {
			var r CheckResult
			func() {
				defer func() {
					if p := recover(); p != nil {
						r = chk("bad", "Check failed: "+truncRunes(fmt.Sprint(p), 200), "")
					}
				}()
				r = fn(st)
			}()
			ch <- res{i, r}
		}(i, c.Fn)
	}
	results := make([]*CheckResult, len(Prechecks))
	deadline := time.After(precheckTimeout)
collect:
	for got := 0; got < len(Prechecks); got++ {
		select {
		case r := <-ch:
			rr := r.r
			results[r.i] = &rr
		case <-deadline:
			break collect // a hung call can finish in the background
		}
	}
	out := []any{}
	ok := true
	for i, c := range Prechecks {
		r := results[i]
		if r == nil {
			r = &CheckResult{Status: "bad", Detail: fmt.Sprintf("No answer within %ss.", strconv.FormatFloat(precheckTimeout.Seconds(), 'f', -1, 64)),
				Fix: "Check the internet connection, then run it again."}
		}
		if r.Status == "bad" {
			ok = false
		}
		group := r.Group
		if r.Status != "warn" {
			group = ""
		}
		out = append(out, M{"id": c.ID, "name": c.Name, "status": r.Status, "detail": r.Detail, "fix": r.Fix, "group": group})
	}
	result := M{"ok": ok, "checks": out, "ran_at": nowISO()}
	precheckLastMu.Lock()
	precheckLast = result
	precheckLastMu.Unlock()
	return result
}

// StartPrecheckLoop runs the check shortly after start and every 6 hours, so the panel
// can flag problems without anyone pressing the button.
func StartPrecheckLoop() {
	go func() {
		time.Sleep(30 * time.Second) // let the server and OBS settle first
		loop("Pre-match check", precheckAutoEvery, func() { RunPrecheck() })
	}()
}

// VersionNewer reports whether version a is newer than b (numeric parts compared).
func VersionNewer(a, b string) bool { return versionNewer(a, b) }
