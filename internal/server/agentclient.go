package server

// Two-laptop mode: the scoring laptop runs PCS Pro and the scorer agent and is otherwise
// left alone; this machine runs the overlay, OBS and the stream, and collects the
// scoreboard over the club wifi via UDP auto-discovery — no address to type, unlike the
// NV Play bridge's URL/token pair (built for reaching a scorer's machine off the local
// network entirely, e.g. over Tailscale).

import (
	"cricketstream/internal/scorerfile"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"cricketstream/internal/agent"
)

const (
	agentDefaultPort = agent.DefaultHTTPPort
	agentDiscovery   = agent.DefaultDiscoveryPort
	// How often the background loop asks the scorer's laptop (a few bytes when nothing's
	// changed). Not on the overlay's poll: a laptop gone off the wifi answers nothing, and
	// each ask waited 5s for it, 9.5s once the search for a moved laptop ran, holding up
	// /live and /live/view with it.
	agentPollSec = 1
	// The link back after this long out of touch: the overlay only brings the scorebar up
	// to date (it's the overlay's CATCH_UP_AFTER_MS), rather than replaying every wicket and
	// boundary from the gap over footage the replay buffer no longer holds.
	scoreGapCatchUp = 60.0
)

var (
	agentMu           sync.Mutex
	agentLastMtime    float64
	agentLastState    M
	agentResolved     string // host:port we are currently talking to
	agentLastError    string // human-readable, surfaced in the control panel
	agentLastOK       float64
	agentNextDiscover float64
	agentFailSince    float64 // the address in use stopped answering at (0: it's fine)
	agentSearchNote   string  // why a search for a moved laptop found nothing (panel)
	agentResumedGap   float64 // the link's back after this many seconds without it (for the overlay's next poll)
	agentRestored     bool    // the last score kept on disk has been looked for
)

// agentSyncOn: the background loop is asking the scorer's laptop, so a read only takes what
// it last got. Off (tests that call ReadAgentFile), a read asks the laptop itself.
var agentSyncOn atomic.Bool

// A paired (typed or pairing-code) address that's stopped answering this long is looked
// for again. The pairing code IS the laptop's address, so when the club's router was
// restarted and gave the scorer's laptop a new one, the streaming laptop asked the old
// address for the rest of the day (the club test, 2026-12-16).
const agentLookAgainAfter = 30.0

// ResetAgentClient forgets everything about the agent (tests).
func ResetAgentClient() {
	agentMu.Lock()
	agentLastMtime, agentLastState, agentResolved, agentLastError, agentLastOK, agentNextDiscover = 0, nil, "", "", 0, 0
	agentFailSince, agentSearchNote, agentTemplate = 0, "", ""
	agentResumedGap, agentRestored = 0, false
	leftoverFeedSaid, leftoverMtime, leftoverSince, leftoverWritten = false, 0, 0, false
	agentMu.Unlock()
}

// agentNormalise turns "192.168.1.40" or "192.168.1.40:8788" into "host:port".
func agentNormalise(addr string) string {
	addr = strings.TrimRight(strings.TrimSpace(addr), "/")
	if addr == "" {
		return ""
	}
	addr = strings.TrimPrefix(strings.TrimPrefix(addr, "http://"), "https://")
	addr = strings.SplitN(addr, "/", 2)[0]
	if strings.Contains(addr, ":") {
		return addr
	}
	return fmt.Sprintf("%s:%d", addr, agentDefaultPort)
}

// broadcastAddresses are worth shouting at: the global broadcast works on most club
// networks; the per-interface one is needed on some Windows setups that drop
// 255.255.255.255.
func broadcastAddresses() []string {
	addrs := []string{"255.255.255.255"}
	if ip := lanIP(); ip != "" {
		parts := strings.Split(ip, ".")
		if len(parts) == 4 {
			if subnet := strings.Join(parts[:3], ".") + ".255"; subnet != addrs[0] {
				addrs = append(addrs, subnet)
			}
		}
	}
	return addrs
}

// DiscoverAgents asks the network "is there a scorer agent out there?" and collects the
// replies. Never fails — on a locked-down network it simply returns none. Swappable.
var DiscoverAgents = func(timeout time.Duration) []M {
	found := map[string]M{}
	var order []string
	pc, err := net.ListenPacket("udp4", ":0")
	if err != nil {
		say("  ✗  Agent discovery failed: %v", err)
		return nil
	}
	defer pc.Close()
	setBroadcast(pc)
	for _, a := range broadcastAddresses() {
		dst := &net.UDPAddr{IP: net.ParseIP(a), Port: agentDiscovery}
		for i := 0; i < 2; i++ { // UDP; a lost packet shouldn't cost us the match
			if _, err := pc.WriteTo(agent.DiscoveryMagic, dst); err != nil {
				break
			}
		}
	}
	deadline := time.Now().Add(timeout)
	buf := make([]byte, 8192)
	for time.Now().Before(deadline) {
		pc.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
		n, peer, err := pc.ReadFrom(buf)
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			break
		}
		var info M
		if json.Unmarshal(buf[:n], &info) != nil || gs(info, "service", "") != agent.ServiceName {
			continue
		}
		host := peer.(*net.UDPAddr).IP.String()
		info["host"] = host
		info["address"] = fmt.Sprintf("%s:%s", host, anyStr(info, "port", strconv.Itoa(agentDefaultPort)))
		key := info["address"].(string)
		if _, seen := found[key]; !seen {
			order = append(order, key)
		}
		found[key] = info
	}
	out := []M{}
	for _, k := range order {
		out = append(out, found[k])
	}
	return out
}

var agentHTTP = &http.Client{}

func agentGet(u string, timeout time.Duration) (M, error) {
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "CricketStream-Overlay")
	c := *agentHTTP
	c.Timeout = timeout
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxFetchBytes))
	if err != nil {
		return nil, err
	}
	var out M
	if err := json.Unmarshal([]byte(strings.ToValidUTF8(string(b), "�")), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AgentPing asks one agent to identify itself: (info, "") or (nil, why).
func AgentPing(address string, timeout time.Duration) (M, string) {
	address = agentNormalise(address)
	if address == "" {
		return nil, "No address given"
	}
	info, err := agentGet("http://"+address+"/ping", timeout)
	if err != nil {
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return nil, fmt.Sprintf("No answer from %s (timed out)", address)
		}
		return nil, fmt.Sprintf("Could not reach %s: %v", address, err)
	}
	if gs(info, "service", "") != agent.ServiceName {
		return nil, fmt.Sprintf("Something is running at %s, but it is not the scorer agent", address)
	}
	info["address"] = address
	return info, ""
}

// resolveAgentAddress works out which address to collect the score from: whatever the
// user typed in the control panel, then the address we were last talking to, then a
// fresh broadcast. Re-resolution is rate-limited (once per 15s) so a genuine outage costs
// one blocking network call every ~15s, not one on every ~2.5s overlay poll.
func resolveAgentAddress(s M, force bool) string {
	if manual := agentNormalise(gs(s, "agent_host", "")); manual != "" {
		agentMu.Lock()
		failing := agentFailSince != 0 && now()-agentFailSince >= agentLookAgainAfter && now() >= agentNextDiscover
		if failing {
			agentNextDiscover = now() + 15
		}
		agentMu.Unlock()
		if failing {
			if moved := findMovedAgent(s, manual); moved != "" {
				manual = moved
			}
		}
		agentMu.Lock()
		agentResolved = manual
		agentMu.Unlock()
		return manual
	}
	agentMu.Lock()
	if agentResolved != "" && !force {
		r := agentResolved
		agentMu.Unlock()
		return r
	}
	if !force && now() < agentNextDiscover {
		agentMu.Unlock()
		return ""
	}
	agentNextDiscover = now() + 15
	agentMu.Unlock()

	if remembered := agentNormalise(gs(s, "agent_last_seen", "")); remembered != "" {
		if info, _ := AgentPing(remembered, 2*time.Second); info != nil {
			agentMu.Lock()
			agentResolved = remembered
			agentMu.Unlock()
			return remembered
		}
	}
	agents := DiscoverAgents(1500 * time.Millisecond)
	if len(agents) == 0 {
		agentMu.Lock()
		defer agentMu.Unlock()
		agentLastError = "No scorer agent found on the network. Is the scorer agent " +
			"running on the scoring laptop, and are both laptops on the same wifi?"
		return agentResolved
	}
	address := gs(agents[0], "address", "")
	if len(agents) > 1 {
		var names []string
		for _, a := range agents {
			names = append(names, fmt.Sprintf("%s (%s)", gs(a, "hostname", "?"), gs(a, "address", "")))
		}
		say("  ⚠  More than one scorer agent answered: %s. Using %s. Set the address by hand in "+
			"the control panel to pick a different one.", strings.Join(names, ", "), address)
	}
	agentMu.Lock()
	agentResolved = address
	agentMu.Unlock()
	// Remember it so a restart mid-match reconnects without another broadcast.
	if gs(s, "agent_last_seen", "") != address {
		UpdateState(func(st M) { st["agent_last_seen"] = address })
	}
	say("  ✓  Found scorer agent at %s (%s)", address, gs(agents[0], "hostname", "unknown host"))
	return address
}

// findMovedAgent looks for the paired scorer's laptop at a new address: the broadcast
// first, then every address on this network (broadcasts don't cross some mesh routers).
// Only the laptop it was paired with (its computer name), or the only one there if the
// name was never kept. On finding it, the new address is saved in place of the old.
func findMovedAgent(s M, old string) string {
	want := gs(s, "agent_paired_name", "")
	pick := func(found []M) M {
		var other []M
		for _, a := range found {
			if gs(a, "address", "") == old {
				continue
			}
			if want != "" && strings.EqualFold(gs(a, "hostname", ""), want) {
				return a
			}
			other = append(other, a)
		}
		if want == "" && len(other) == 1 {
			return other[0]
		}
		return nil
	}
	a := pick(DiscoverAgents(1500 * time.Millisecond))
	if a == nil {
		a = pick(ScanForAgents(3 * time.Second))
	}
	if a == nil {
		agentMu.Lock()
		agentSearchNote = fmt.Sprintf("The scorer's laptop isn't answering at %s, and it couldn't be found anywhere else "+
			"on this network. Is CricketStream open on it, and is it on the same wifi?", old)
		agentMu.Unlock()
		return ""
	}
	addr := gs(a, "address", "")
	UpdateState(func(st M) {
		st["agent_host"], st["agent_last_seen"] = addr, addr
		if gs(a, "hostname", "") != "" {
			st["agent_paired_name"] = gs(a, "hostname", "")
		}
	})
	agentMu.Lock()
	agentFailSince, agentSearchNote = 0, ""
	agentMu.Unlock()
	say("  ✓  The scorer's laptop (%s) has a new address: %s (it was %s). Collecting from there now.",
		gsOr(a, "hostname", "unknown name"), addr, old)
	return addr
}

// ScanForAgents knocks on the scorer agent's port at every address on this computer's
// network (its /24), then asks each one that answers who it is. For networks whose
// routers drop the discovery broadcast. Swappable.
var ScanForAgents = func(timeout time.Duration) []M {
	ip := net.ParseIP(lanIP()).To4()
	if ip == nil {
		return nil
	}
	var (
		mu    sync.Mutex
		found []M
		wg    sync.WaitGroup
	)
	sem := make(chan struct{}, 64)
	deadline := time.Now().Add(timeout)
	for i := 1; i < 255; i++ {
		host := fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], i)
		if host == ip.String() {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if time.Now().After(deadline) {
				return
			}
			addr := net.JoinHostPort(host, strconv.Itoa(agentDefaultPort))
			c, err := net.DialTimeout("tcp", addr, 400*time.Millisecond)
			if err != nil {
				return
			}
			c.Close()
			if info, _ := AgentPing(addr, 2*time.Second); info != nil {
				mu.Lock()
				found = append(found, info)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return found
}

// ReadAgentFile is the scorer's laptop's last scoreboard, parsed exactly as if it had been
// read from a local folder: nil only before one has ever come. However long the laptop's
// out of touch, the last score stays up: dropping it after two minutes put the pre-match
// graphics (countdown, line-ups) on air in the middle of the match. The window's "feed has
// gone quiet" alert and the panel's agent status tell the operator instead.
func ReadAgentFile(s M) M {
	agentMu.Lock()
	restoreAgentFrame()
	agentMu.Unlock()
	if !agentSyncOn.Load() {
		return fetchAgentFile(s)
	}
	agentMu.Lock()
	defer agentMu.Unlock()
	return agentLastState
}

// fetchAgentFile asks the scorer's laptop for its scoreboard (the background loop, or a
// test). Its last score whatever the answer.
func fetchAgentFile(s M) M {
	address := resolveAgentAddress(s, false)
	if address == "" {
		agentMu.Lock()
		defer agentMu.Unlock()
		return agentLastState
	}
	agentMu.Lock()
	since := agentLastMtime
	agentMu.Unlock()
	payload, err := agentGet(fmt.Sprintf("http://%s/pcs?since=%s", address, strconv.FormatFloat(since, 'f', -1, 64)), 5*time.Second)
	agentMu.Lock()
	defer agentMu.Unlock()
	if err != nil {
		lost := fmt.Sprintf("Lost contact with the scorer laptop at %s: %v", address, err)
		if agentFailSince == 0 {
			agentFailSince = now()
			say("  ✗  %s", lost) // once an outage: asked every second, it filled the activity log
		}
		agentLastError = lost
		if agentSearchNote != "" {
			agentLastError = agentSearchNote
		}
		// Drop the cached address so the next poll can re-discover it — the scoring
		// laptop may have picked up a new IP from the club router.
		if agentNormalise(gs(s, "agent_host", "")) == "" {
			agentResolved = ""
		}
		return agentLastState
	}
	if agentLastOK != 0 {
		if gap := now() - agentLastOK; gap >= scoreGapCatchUp {
			agentResumedGap = gap
		}
	}
	if agentFailSince != 0 {
		say("  ✓  In contact with the scorer's laptop again (out of touch for %ds).", int(now()-agentFailSince))
	}
	agentLastOK, agentFailSince, agentSearchNote = now(), 0, ""
	if !gb(payload, "ok", false) {
		agentLastError = gsOr(payload, "detail", gsOr(payload, "error", "Agent reported a problem"))
		return agentLastState
	}
	agentLastError = ""
	if gb(payload, "unchanged", false) {
		return agentLastState
	}
	agentTemplate = scoreboardTemplate(gs(payload, "content", ""))
	if state := parseScoreboardRaw(gs(payload, "content", ""), gs(payload, "name", "")); state != nil {
		agentLastMtime = gf(payload, "mtime", 0)
		agentLastState = state
		keepAgentFrame(gs(payload, "content", ""), gs(payload, "name", ""), agentLastMtime)
		logScore(state, "PCS(net)")
		return state
	}
	agentLastError = fmt.Sprintf("Received %s from the scorer laptop but could not read it — "+
		"is NV Play set to CricketStream's template? (on that laptop, NV Play: Tools → "+
		"Configuration → Scoreboard → Template File → scoreboard.template)", gsOr(payload, "name", "a file"))
	return agentLastState
}

// agentFrameFile keeps the scorer's laptop's last scoreboard, so a server restarted while
// that laptop's out of touch still has the score (in memory alone, the overlay went
// straight to the pre-match graphics). A local file's on disk anyway; this one isn't.
func agentFrameFile() string { return filepath.Join(appDir, "agent_last_frame.json") }

// keepAgentFrame saves it, atomically. Caller holds agentMu. Never fails a read.
func keepAgentFrame(content, name string, mt float64) {
	b, err := json.Marshal(M{"content": content, "name": name, "mtime": mt, "seen": now()})
	if err != nil {
		return
	}
	p := agentFrameFile()
	if os.WriteFile(p+".tmp", b, 0o644) == nil {
		os.Rename(p+".tmp", p)
	}
}

// restoreAgentFrame takes up the kept scoreboard once, before anything has come from the
// laptop. Its file time goes with it, so the laptop answers "unchanged" if it is, and last
// week's is still taken for the last match's (leftoverFeed). Caller holds agentMu.
func restoreAgentFrame() {
	if agentRestored {
		return
	}
	agentRestored = true
	if agentLastState != nil {
		return
	}
	b, err := os.ReadFile(agentFrameFile())
	if err != nil {
		return
	}
	var kept M
	if json.Unmarshal(b, &kept) != nil {
		return
	}
	if state := parseScoreboardRaw(gs(kept, "content", ""), gs(kept, "name", "")); state != nil {
		agentLastState, agentLastMtime = state, gf(kept, "mtime", 0)
		agentLastOK = gf(kept, "seen", 0) // the last contact, before the restart
	}
}

// takeScoreGap is how long the scorer's link (agent or bridge) was down, if it's just come
// back after at least scoreGapCatchUp; 0 otherwise. Taken once, by the overlay's poll.
func takeScoreGap() float64 {
	agentMu.Lock()
	g := agentResumedGap
	agentResumedGap = 0
	agentMu.Unlock()
	pcsBridgeMu.Lock()
	if bridgeResumedGap > g {
		g = bridgeResumedGap
	}
	bridgeResumedGap = 0
	pcsBridgeMu.Unlock()
	return g
}

// StartAgentSync asks the scorer's laptop every second while the score comes from it. The
// loop must never die: a dead one would freeze the score.
func StartAgentSync() {
	agentSyncOn.Store(true)
	go func() {
		for {
			func() {
				defer func() {
					if r := recover(); r != nil {
						say("  ✗  Scorer's laptop sync failed (will retry): %v", r)
					}
				}()
				if st := LoadState(); gs(st, "pcs_source", "local") == "agent" {
					fetchAgentFile(st)
				}
			}()
			time.Sleep(agentPollSec * time.Second)
		}
	}()
}

// AgentStatus is everything the control panel needs to explain the connection.
func AgentStatus(s M) M {
	agentMu.Lock()
	defer agentMu.Unlock()
	address := agentResolved
	if address == "" {
		address = agentNormalise(gs(s, "agent_host", ""))
	}
	if address == "" {
		address = agentNormalise(gs(s, "agent_last_seen", ""))
	}
	var ago any
	if agentLastOK != 0 {
		ago = now() - agentLastOK
	}
	return M{
		"source": gs(s, "pcs_source", "local"), "address": address,
		"manual":              agentNormalise(gs(s, "agent_host", "")) != "",
		"connected":           agentLastOK != 0 && now()-agentLastOK < 60,
		"last_ok_seconds_ago": ago, "error": agentLastError, "have_score": agentLastState != nil,
		"template": agentTemplate,
	}
}

// agentTemplate is scorerfile.Template of the scorer's laptop's last file: "ours",
// "other" or "". A laptop set up once never asks again (NV Play remembers the template),
// so this is the only way to see a laptop that was never set.
var agentTemplate string

func scoreboardTemplate(raw string) string { return scorerfile.Template(raw) }

// ReadScoreSource reads the ball-by-ball score from whichever source this club has
// configured. Every /live-adjacent call site must come through this door rather than
// ReadPCSFile, or it works in local/bridge mode and silently sees nothing in agent mode.
func ReadScoreSource(s M) M {
	if gs(s, "pcs_source", "local") == "agent" {
		return ReadAgentFile(s)
	}
	return ReadPCSFile(EffectivePCSFolder(s))
}

// leftoverFeedSec: a scoreboard nobody has written for this long is the last match's,
// still sitting in the scorer's folder (NV Play's file has a fixed name, and is read
// whatever its age). Found end to end on a VM: yesterday's final score went on air
// before the scorer started, and into TODAY's ball log and live_* figures — so the
// clubhouse scorecard, the report and the result card listed last week's batters. No
// innings break or rain delay comes near half a day, and a restart mid-match finds a
// file written minutes ago.
//
// The file's own time is only trusted for the file as this server first found it. In
// agent and bridge mode it's the scorer's laptop's clock, and one that's a day out (a
// flat clock battery, no internet at the ground to put it right) made every ball look
// old: no scorebar all match. After that, what counts is how long it has sat unchanged
// by this server's clock (a server left running overnight).
const leftoverFeedSec = 12 * 3600

var ( // under agentMu
	leftoverFeedSaid bool
	leftoverMtime    float64 // the file's time as last seen...
	leftoverSince    float64 // ...and since when, by this server's clock
	leftoverWritten  bool    // it has changed while this server watched
)

// leftoverFeed reports whether the frame /live just read is a previous match's: the
// scorer last wrote it more than leftoverFeedSec ago (bridge mode keeps NV Play's own
// file time on the mirror; agent mode carries it in the payload).
func leftoverFeed(s M) bool {
	var mt float64
	if gs(s, "pcs_source", "local") == "agent" {
		agentMu.Lock()
		mt = agentLastMtime
		agentMu.Unlock()
	} else if p := FindPCSOutputFile(EffectivePCSFolder(s)); p != "" {
		mt = mtime(p)
	}
	t := now()
	agentMu.Lock()
	if mt != leftoverMtime {
		leftoverWritten = leftoverWritten || leftoverMtime != 0
		leftoverMtime, leftoverSince = mt, t
	}
	old := mt != 0 && (t-leftoverSince > leftoverFeedSec || (!leftoverWritten && t-mt > leftoverFeedSec))
	say1 := old && !leftoverFeedSaid
	leftoverFeedSaid = old
	agentMu.Unlock()
	if say1 {
		say("  ⚠  The scorer's file is from %s — waiting for today's first ball before showing or recording it.",
			time.Unix(int64(mt), 0).Format("Mon 2 Jan 15:04"))
	}
	return old
}

// ── NV Play bridge sync (remote scorer machine) ────────────────
// Polls the bridge and mirrors the bytes into PCSBridgeCacheDir. Deliberately a dumb
// mirror rather than parsing the fetched bytes — reusing the local-file reader means
// bridge mode can't drift from local-file behaviour.
const pcsBridgePollSec = 2

var (
	pcsBridgeStatus  = M{"connected": nil, "last_sync": nil, "last_error": nil}
	pcsBridgeMu      sync.Mutex
	bridgeResumedGap float64 // under pcsBridgeMu: see takeScoreGap
)

func bridgeStatusUpdate(kv ...any) {
	pcsBridgeMu.Lock()
	defer pcsBridgeMu.Unlock()
	for i := 0; i+1 < len(kv); i += 2 {
		pcsBridgeStatus[kv[i].(string)] = kv[i+1]
	}
}

// bridgeSynced records a sync, noting a gap since the last one long enough for the overlay
// to catch up rather than replay what it missed.
func bridgeSynced() {
	pcsBridgeMu.Lock()
	t := now()
	if last := gf(pcsBridgeStatus, "last_sync", 0); last != 0 && t-last >= scoreGapCatchUp {
		bridgeResumedGap = t - last
	}
	pcsBridgeStatus["connected"], pcsBridgeStatus["last_sync"], pcsBridgeStatus["last_error"] = true, t, nil
	pcsBridgeMu.Unlock()
}

func pcsBridgeStatusCopy() M {
	pcsBridgeMu.Lock()
	defer pcsBridgeMu.Unlock()
	return shallow(pcsBridgeStatus)
}

func pcsBridgeTick(state M) {
	u := strings.TrimRight(trim(gs(state, "pcs_bridge_url", "")), "/")
	token := trim(gs(state, "pcs_bridge_token", ""))
	if u == "" {
		return
	}
	req, _ := http.NewRequest("GET", u+"/pcs/latest", nil)
	req.Header.Set("X-Bridge-Token", token)
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	var data M
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode >= 400 {
			err = fmt.Errorf("HTTP Error %d", resp.StatusCode)
		} else {
			err = json.NewDecoder(resp.Body).Decode(&data)
		}
	}
	if err != nil {
		bridgeStatusUpdate("connected", false, "last_error", truncRunes(err.Error(), 200))
		return
	}
	if !gb(data, "ok", false) || gs(data, "filename", "") == "" {
		// Reachable but no file found yet — not an error, just nothing to mirror. Hold
		// whatever was last mirrored.
		bridgeSynced()
		return
	}
	err = func() error {
		if err := os.MkdirAll(PCSBridgeCacheDir, 0o755); err != nil {
			return err
		}
		dest := filepath.Join(PCSBridgeCacheDir, filepath.Base(gs(data, "filename", "")))
		tmp := dest + ".tmp"
		if err := os.WriteFile(tmp, []byte(gs(data, "content", "")), 0o644); err != nil {
			return err
		}
		if err := os.Rename(tmp, dest); err != nil { // a reader must never see a half-written mirror
			return err
		}
		// Keep the remote mtime so staleness checks reflect when NV Play actually wrote
		// it, not merely when we last polled successfully.
		if mt := gf(data, "mtime", 0); mt != 0 {
			t := time.Unix(0, int64(mt*1e9))
			os.Chtimes(dest, t, t)
		}
		return nil
	}()
	if err != nil {
		bridgeStatusUpdate("connected", false, "last_error", truncRunes(err.Error(), 200))
		return
	}
	bridgeSynced()
}

// StartPCSBridgeSync mirrors the bridge every 2s. The loop must never die — a dead sync
// thread would silently freeze the mirror.
func StartPCSBridgeSync() {
	go func() {
		for {
			func() {
				defer func() {
					if r := recover(); r != nil {
						say("  ✗  PCS bridge sync failed (will retry): %v", r)
					}
				}()
				if st := LoadState(); trim(gs(st, "pcs_bridge_url", "")) != "" {
					pcsBridgeTick(st)
				}
			}()
			time.Sleep(pcsBridgePollSec * time.Second)
		}
	}()
}
