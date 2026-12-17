package server

// The AI camera operator (BETA, internal/autocam): camera 1, the wide camera, is cropped
// in OBS to follow each delivery: the bowler running in, the batter on strike from the
// moment the ball's bowled, then the whole picture again. Off by default and untested
// at a real match: tuned on last season's 720p streams only.
//
// FFmpeg reads the camera's sub-stream (a Reolink's "_sub": small, cheap to decode) as
// tiny greyscale frames ten times a second; the director decides; the crop of camera 1's
// item in the Main scene is moved over the WebSocket. Nothing else in OBS is touched, and
// only a camera fitted to the screen (bounds set) is cropped, or the picture would shrink
// instead of zoom.
//
// The crop must always come back. It's put back when the switch goes off, the stumps or
// camera change, the stream stops, the server stops, and, after a crash, at the next
// start: the crop it found is kept in autocam_restore.json until it's put back.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"cricketstream/internal/autocam"
	"cricketstream/internal/obsws"
	"cricketstream/internal/proc"
)

const (
	// The camera's sub-stream at its own size (a Reolink's is 640x360): players far off
	// are only a few pixels tall, and half that loses them. Tuned on last season's
	// matches at this size; the cost is a few percent of one core.
	acW, acH, acFPS = 640, 360, 10
	acMoveHz        = 30 // crop updates a second while it's moving: OBS draws 30 frames a second
)

// acCheckEvery is how often it looks at the settings and the scorer's feed (a test seam).
var acCheckEvery = 2 * time.Second

var (
	acMu      sync.Mutex
	acRunning bool
	acStatus  = "off"
	acShot    autocam.Shot
	acEvents  []autocam.Event
	acClk     *acClock   // the director's clock: an event's wall-clock time is acClk.wall(its own)
	acSource  acInput    // what FFmpeg says the camera's stream is
	acSess    *acSession // the director kept for the match (only the loop's goroutine changes it)
	acStop    = make(chan struct{})
	acOnce    sync.Once
)

// acSession is one match's director, kept across reconnects and settings changes: a new
// one forgot the spinners' marks, which end was bowling and the last delivery (which the
// replay timing needs) every time the camera's wifi dropped.
type acSession struct {
	key   string
	d     *autocam.Director
	clock *acClock
	// What the scorer's feed said last, so a reconnect doesn't miss an over's end.
	lastOvers  float64
	lastBall   string
	lastBowler string
}

// acSessionGap: stopped longer than this, it's not the same match any more.
const acSessionGap = 2 * time.Hour

// autocamSession is the director for these stumps today: the one kept from the last run,
// or a new one. Keyed on the stumps (marked each match) and the day, not the match id,
// which can change mid-innings (a late "Fetch today's match").
func autocamSession(st M, stumps autocam.Stumps) *acSession {
	key := fmt.Sprint(time.Now().Format("2006-01-02"), " ", gs(st, "autocam_stumps", ""))
	acMu.Lock()
	defer acMu.Unlock()
	if s := acSess; s != nil && s.key == key && (!s.clock.any || time.Since(s.clock.lastArr) < acSessionGap) {
		s.d.Rebase() // the picture may have jumped: learn the background again
		return s
	}
	acSess = &acSession{key: key, d: autocam.New(stumps, autocam.Settings{Zoom: autocamZoom(st)}),
		clock: newACClock(acFPS), lastOvers: -1}
	return acSess
}

// acInput is the stream FFmpeg opened: its size and frame rate (0: not known).
type acInput struct {
	W, H int
	FPS  float64
}

var (
	reACInput = regexp.MustCompile(`Stream #\d+:\d+.*: Video: .*?, (\d{2,5})x(\d{2,5})\b`)
	reACFPS   = regexp.MustCompile(`([\d.]+) (?:fps|tbr)\b`)
)

// acParseInput reads FFmpeg's description of the input stream (the lines before
// "Output #0", which describe what it sends us).
func acParseInput(r io.Reader) acInput {
	var in acInput
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(strings.TrimSpace(line), "Output #") {
			break
		}
		if m := reACInput.FindStringSubmatch(line); m != nil && in.W == 0 {
			in.W, _ = strconv.Atoi(m[1])
			in.H, _ = strconv.Atoi(m[2])
			if f := reACFPS.FindStringSubmatch(line); f != nil {
				in.FPS, _ = strconv.ParseFloat(f[1], 64)
			}
		}
	}
	return in
}

// autocamItem is camera 1 in the Main scene, as found in OBS.
type autocamItem struct {
	Scene  string  `json:"scene"`
	ID     int     `json:"id"`
	W      float64 `json:"w"` // the source's own size, pixels
	H      float64 `json:"h"`
	Left   float64 `json:"crop_left"` // the crop it had before (put back after)
	Right  float64 `json:"crop_right"`
	Top    float64 `json:"crop_top"`
	Bottom float64 `json:"crop_bottom"`
}

func autocamEnabled(st M) bool { return gb(st, "autocam_enabled", false) }

// autocamTiming: the replays are timed by the deliveries it sees (replaytime.go). It
// watches camera 1 for that even with the camera operator off, moving nothing.
func autocamTiming(st M) bool { return gb(st, "autocam_replay_timing", false) }

// autocamWanted: something wants the director running.
func autocamWanted(st M) bool { return autocamEnabled(st) || autocamTiming(st) }

// autocamStumps reads "lx,ly,rx,ry" (fractions of the picture).
func autocamStumps(st M) (autocam.Stumps, bool) {
	parts := strings.Split(gs(st, "autocam_stumps", ""), ",")
	if len(parts) != 4 {
		return autocam.Stumps{}, false
	}
	var v [4]float64
	for i, p := range parts {
		f, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return autocam.Stumps{}, false
		}
		v[i] = f
	}
	s := autocam.Stumps{LX: v[0], LY: v[1], RX: v[2], RY: v[3]}
	if s.LX > s.RX { // clicked right then left
		s = autocam.Stumps{LX: v[2], LY: v[3], RX: v[0], RY: v[1]}
	}
	return s, s.Valid()
}

// autocamStreamURL is what the director watches: the camera's sub-stream. Decoding the
// main one (4K, say) ten times a second takes a real share of the processor OBS needs.
// The sub-stream the camera itself named when it was found (ONVIF, camera_sub_rtsp_url)
// if it's still the same camera, else the main address with the usual makes' sub-stream
// in place of their main one, else the address itself (the panel warns if it's big).
func autocamStreamURL(st M) string {
	u := trim(gs(st, "camera_rtsp_url", ""))
	if sub := trim(gs(st, "camera_sub_rtsp_url", "")); sub != "" && sameCameraHost(sub, u) {
		return sub
	}
	return subStreamGuess(u)
}

func sameCameraHost(a, b string) bool {
	ua, err1 := url.Parse(a)
	ub, err2 := url.Parse(b)
	return err1 == nil && err2 == nil && ua.Hostname() != "" && strings.EqualFold(ua.Hostname(), ub.Hostname())
}

// The usual makes' main stream → their sub-stream.
var subStreamPatterns = []struct {
	re  *regexp.Regexp
	sub string
}{
	{regexp.MustCompile(`_main\b`), "_sub"},                              // Reolink: h264Preview_01_main, h265Preview_01_main
	{regexp.MustCompile(`(?i)(/Streaming/Channels/\d*?)01\b`), "${1}02"}, // Hikvision, HiWatch, ANNKE: 101 → 102
	{regexp.MustCompile(`(?i)([?&]subtype=)0\b`), "${1}1"},               // Dahua, Amcrest, Lorex
	{regexp.MustCompile(`(?i)(/unicast/c\d+/)s0(/live)`), "${1}s1${2}"},  // Uniview
	{regexp.MustCompile(`(?i)/stream1($|\?)`), "/stream2${1}"},           // TP-Link Tapo
}

func subStreamGuess(u string) string {
	for _, p := range subStreamPatterns {
		if p.re.MatchString(u) {
			return p.re.ReplaceAllString(u, p.sub)
		}
	}
	return u
}

// autocamArgs: -nostats with info logging, so FFmpeg says what the input stream is (its
// size and frame rate, for the panel) and then nothing more; nobuffer and low_delay so
// frames come as soon as they're decoded.
func autocamArgs(url string) []string {
	return []string{"-nostdin", "-hide_banner", "-nostats", "-loglevel", "info",
		"-fflags", "nobuffer", "-flags", "low_delay",
		"-rtsp_transport", "tcp", "-timeout", "10000000", "-i", url, "-an",
		"-vf", fmt.Sprintf("fps=%d,scale=%d:%d,format=gray", acFPS, acW, acH),
		"-f", "rawvideo", "-"}
}

// acProc is the running frame reader.
type acProc interface {
	Kill()
	Wait() error
}

type acCmd struct{ *exec.Cmd }

func (c acCmd) Kill() {
	if c.Process != nil {
		c.Process.Kill()
	}
}

// startAutocamFFmpeg starts the frame reader (a test seam): FFmpeg, tied to this process.
var startAutocamFFmpeg = func(args []string) (acProc, io.ReadCloser, error) {
	cmd := exec.Command("ffmpeg", args...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	errs, err := cmd.StderrPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := proc.StartTied(cmd); err != nil {
		return nil, nil, err
	}
	go func() {
		defer func() { recover() }()
		in := acParseInput(errs)
		acMu.Lock()
		acSource = in
		acMu.Unlock()
		io.Copy(io.Discard, errs) // the rest, so FFmpeg never blocks writing it
	}()
	return acCmd{cmd}, out, nil
}

// acOverHold is how long after an over's last ball run-ups are ignored: fielders
// change ends for a minute or more, and a new bowler marks out a run.
const acOverHold = 30 * time.Second // 40 cost the first ball of quick overs; the end rule covers the rest

// acOutOfPlay says whether the scorer's feed shows no innings under way: before the
// openers are named (warm-ups, bowlers trying their run-ups) or once an innings has
// finished (the break, when players bowl at a single stump). In last season's North
// Devon match the break alone gave 29 run-ups. No feed at all: it can't tell, so it plays.
func acOutOfPlay(feed M) bool {
	if feed == nil {
		return false
	}
	named := false
	for _, k := range []string{"batter1", "batter2"} {
		if n := strings.TrimSpace(gs(gm(feed, k), "name", "")); n != "" && n != "—" && n != "-" {
			named = true
		}
	}
	if !named {
		return true
	}
	if gi(feed, "wickets", 0) >= 10 {
		return true
	}
	_, hasRem := feed["ballsRemaining"]
	return hasRem && gi(feed, "ballsRemaining", 0) <= 0 && oversToBalls(feed["overs"]) > 0
}

// acBallKey is what changes in the feed when the scorer records a ball: the overs,
// the score or the wickets (a wide changes the score, not the overs).
func acBallKey(feed M) string {
	if feed == nil {
		return ""
	}
	return fmt.Sprint(gf(feed, "overs", -1), gi(feed, "score", 0), gi(feed, "wickets", 0))
}

// acOverChange is the overlay's end-of-over trigger (overlay.html's _oversIncreased): the
// feed's completed overs going up, given what they were last time. +1: an over's ended
// (the next is from the other end); -1: they went down, a new innings; 0: neither. Not
// "the overs are a whole number": checked every 2s, a quick scorer goes from 17.5 to 18.1
// in between.
func acOverChange(feed M, last *float64) int {
	if feed == nil {
		return 0
	}
	ov := gf(feed, "overs", -1)
	if ov < 0 {
		return 0
	}
	done := math.Floor(ov)
	prev := *last
	*last = done
	switch {
	case prev < 0 || done == prev:
		return 0
	case done > prev:
		return 1
	}
	return -1
}

// autocamMove sets the camera's crop over a held-open socket (a test seam). ok, reached.
var acFast = &obsws.Fast{}
var autocamMove = func(st M, it autocamItem, l, r, t, b int) (bool, bool) {
	return acFast.Call(obsTarget(st), "SetSceneItemTransform", M{"sceneName": it.Scene, "sceneItemId": it.ID,
		"sceneItemTransform": M{"cropLeft": l, "cropRight": r, "cropTop": t, "cropBottom": b}}, 2*time.Second)
}

func acRestorePath() string { return filepath.Join(appDir, "autocam_restore.json") }

func setAutocamStatus(running bool, status string) {
	acMu.Lock()
	acRunning, acStatus = running, status
	acMu.Unlock()
}

// AutocamStatus is what the panel shows.
func AutocamStatus() M {
	acMu.Lock()
	defer acMu.Unlock()
	ev := []M{}
	from := max(0, len(acEvents)-5)
	for _, e := range acEvents[from:] {
		ev = append(ev, M{"runup_at": e.RunUp.Seconds(), "release_at": e.Release.Seconds(), "from": e.FromEnd})
	}
	out := M{"running": acRunning, "status": acStatus, "shot": string(acShot), "deliveries": len(acEvents), "recent": ev}
	if w := autocamWarning(); w != "" {
		out["warning"] = w
	}
	return out
}

// acStutterWarn: the last minute's frames came this far apart (95th percentile) or more.
const acStutterWarn = 250 * time.Millisecond

// autocamWarning is what's wrong with the camera's stream, in words for the panel ("" if
// nothing). Called with acMu held.
func autocamWarning() string {
	if !acRunning {
		return ""
	}
	var w []string
	if acSource.W > 1280 {
		w = append(w, fmt.Sprintf("It's watching the camera's full-size stream (%dx%d), which uses a lot of the "+
			"processor: switch on the camera's sub-stream (Cameras & replays → Connect the cameras → Find cameras finds it for most cameras).", acSource.W, acSource.H))
	}
	if acSource.FPS > 0 && acSource.FPS < acFPS-0.5 {
		w = append(w, fmt.Sprintf("The camera's sub-stream sends %g frames a second: set it to %d or more in the camera's own settings.", acSource.FPS, acFPS))
	}
	if acClk != nil {
		if s := acClk.stutter(); s >= acStutterWarn {
			w = append(w, fmt.Sprintf("The camera's picture is arriving in fits and starts (gaps of %.1fs): moves may be late. "+
				"A cable to the camera, or a stronger wifi link, fixes it.", s.Seconds()))
		}
	}
	return strings.Join(w, " ")
}

// StartAutocam runs the operator's loop for the server's life.
func StartAutocam() {
	acOnce.Do(func() {
		autocamRestoreLeftover()
		background.Add(1)
		go func() {
			defer background.Done()
			defer func() { recover() }()
			autocamLoop()
		}()
	})
}

// StopAutocam ends it, crop put back (server shutdown).
func StopAutocam() {
	acMu.Lock()
	select {
	case <-acStop:
	default:
		close(acStop)
	}
	acMu.Unlock()
}

func acSleep(d time.Duration) bool {
	select {
	case <-acStop:
		return false
	case <-time.After(d):
		return true
	}
}

// autocamRestoreLeftover puts back a crop a crashed server left on the camera.
func autocamRestoreLeftover() {
	defer func() { recover() }()
	b, err := os.ReadFile(acRestorePath())
	if err != nil {
		return
	}
	var it autocamItem
	if json.Unmarshal(b, &it) != nil || it.Scene == "" {
		os.Remove(acRestorePath())
		return
	}
	if autocamPutBack(LoadState(), it) {
		say("  ✓  AI camera operator: put camera 1's picture back as it was (the last run didn't stop cleanly)")
	}
}

// autocamPutBack restores the crop the camera had; the file goes once OBS has it.
func autocamPutBack(st M, it autocamItem) bool {
	r := obsCall(st, []obsws.Req{{Type: "SetSceneItemTransform", Data: M{"sceneName": it.Scene, "sceneItemId": it.ID,
		"sceneItemTransform": M{"cropLeft": int(it.Left), "cropRight": int(it.Right), "cropTop": int(it.Top), "cropBottom": int(it.Bottom)}}}}, 5*time.Second)
	ok := len(r) > 0 && r[0] != nil
	if ok {
		os.Remove(acRestorePath())
	}
	return ok
}

// autocamFind is camera 1 in the Main scene: (item, "" ) or why not.
var autocamFind = func(st M) (autocamItem, string) {
	cams := spotterCameras(st)
	if len(cams) == 0 {
		return autocamItem{}, "no camera 1 set up"
	}
	main := gs(st, "obs_main_scene", "Main")
	r := obsCall(st, []obsws.Req{{Type: "GetSceneItemId", Data: M{"sceneName": main, "sourceName": cams[0][1]}}}, 5*time.Second)
	if len(r) == 0 {
		return autocamItem{}, "OBS isn't reachable"
	}
	if r[0] == nil {
		return autocamItem{}, fmt.Sprintf("camera 1 (%s) isn't in the %s scene", cams[0][1], main)
	}
	id := gi(r[0], "sceneItemId", 0)
	t := obsCall(st, []obsws.Req{{Type: "GetSceneItemTransform", Data: M{"sceneName": main, "sceneItemId": id}}}, 5*time.Second)
	if len(t) == 0 || t[0] == nil {
		return autocamItem{}, "OBS didn't say where camera 1 is"
	}
	tr := gm(t[0], "sceneItemTransform")
	if bt := gs(tr, "boundsType", "OBS_BOUNDS_NONE"); bt == "OBS_BOUNDS_NONE" {
		// Without bounds, a crop makes the picture smaller instead of zooming in.
		return autocamItem{}, "camera 1 isn't fitted to the screen in OBS (add it from Cameras & replays → Connect the cameras)"
	}
	f := func(k string) float64 { v, _ := tr[k].(float64); return v }
	it := autocamItem{Scene: main, ID: id, W: f("sourceWidth"), H: f("sourceHeight"),
		Left: f("cropLeft"), Right: f("cropRight"), Top: f("cropTop"), Bottom: f("cropBottom")}
	if it.W < 16 || it.H < 9 {
		return autocamItem{}, "camera 1 has no picture in OBS yet"
	}
	return it, ""
}

// autocamCrop turns a window into the crop for the camera's own size.
func autocamCrop(it autocamItem, w autocam.Window) (l, r, t, b int) {
	l = int(math.Round((w.X - w.W/2) * it.W))
	r = int(math.Round(it.W - (w.X+w.W/2)*it.W))
	t = int(math.Round((w.Y - w.W/2) * it.H))
	b = int(math.Round(it.H - (w.Y+w.W/2)*it.H))
	return max(l, 0), max(r, 0), max(t, 0), max(b, 0)
}

// autocamZoom is the panel's "How close" as the director's Zoom: close is as tight as
// the picture allows, which on a 720p camera is soft and loses the ball's line.
func autocamZoom(st M) float64 {
	switch gs(st, "autocam_zoom", "medium") {
	case "close":
		return 1
	case "wide":
		return 2.6
	}
	return 1.7
}

// autocamKey is everything that, changed, means starting again. Not the zoom or the
// delay: they're read as it runs (a restart used to forget the bowlers' marks).
func autocamKey(st M) string {
	return fmt.Sprint(autocamEnabled(st), autocamTiming(st), gs(st, "autocam_stumps", ""), autocamStreamURL(st),
		gs(st, "obs_main_scene", ""), gs(st, "obs_camera_name", ""))
}

// autocamDelay is how far OBS's picture is behind the sub-stream watched here.
func autocamDelay(st M) time.Duration {
	return time.Duration(math.Max(0, math.Min(5, gf(st, "autocam_delay", 0))) * float64(time.Second))
}

func autocamLoop() {
	fails := 0
	for {
		st := LoadState()
		why := ""
		stumps, ok := autocamStumps(st)
		switch {
		case !autocamWanted(st):
			why = "off"
		case !ok:
			why = "the stumps aren't marked yet (Set the stumps)"
		case trim(gs(st, "camera_rtsp_url", "")) == "":
			why = "needs camera 1's address (Cameras & replays → Connect the cameras): it watches the camera itself"
		case !ffmpegFound():
			why = "FFmpeg isn't installed — the AI camera operator needs it"
		}
		if why != "" {
			setAutocamStatus(false, why)
			if !acSleep(10 * time.Second) {
				return
			}
			continue
		}
		var it autocamItem
		if autocamEnabled(st) { // only moving the camera needs it in OBS
			it, why = autocamFind(st)
		}
		if why != "" {
			setAutocamStatus(false, why)
			if !acSleep(20 * time.Second) {
				return
			}
			continue
		}
		stopped, ranFor := autocamRun(st, it, stumps)
		if stopped {
			setAutocamStatus(false, "stopped")
			return
		}
		if ranFor > 5*time.Minute {
			fails = 0
		}
		fails++
		wait := min(time.Duration(5<<min(fails, 4))*time.Second, 2*time.Minute)
		if !autocamWanted(LoadState()) || autocamKey(LoadState()) != autocamKey(st) {
			wait = time.Second // a settings change, not a failure
		}
		if !acSleep(wait) {
			return
		}
	}
}

// autocamRun follows one stream until it ends or the settings change: (server stopping,
// how long it ran). The crop is put back on every way out. The director and its clock
// are the match's (autocamSession), so a reconnect carries on where it left off.
func autocamRun(st M, it autocamItem, stumps autocam.Stumps) (stopped bool, ran time.Duration) {
	started := time.Now()
	moving := autocamEnabled(st) // else only watching, to time the replays
	if moving {
		if b, err := json.Marshal(it); err == nil {
			os.WriteFile(acRestorePath(), b, 0o644)
		}
		defer autocamPutBack(LoadState(), it)
	}
	sess := autocamSession(st, stumps)
	d, clk := sess.d, sess.clock
	d.SetZoom(autocamZoom(st))
	acMu.Lock()
	clk.newRun()
	acClk, acEvents, acSource = clk, d.Events(), acInput{}
	acMu.Unlock()
	cmd, out, err := startAutocamFFmpeg(autocamArgs(autocamStreamURL(st)))
	if err != nil {
		setAutocamStatus(false, "couldn't start FFmpeg: "+err.Error())
		return false, 0
	}
	// now is the director's clock at this moment (limit: see acClock.now).
	now := func(limit time.Duration) time.Duration {
		acMu.Lock()
		defer acMu.Unlock()
		return clk.now(time.Now(), limit)
	}
	var dmu sync.Mutex
	done := make(chan struct{})
	frames := make(chan struct{}, 1)
	go func() {
		defer close(done)
		defer func() { recover() }()
		rd := bufio.NewReaderSize(out, acW*acH*2)
		buf := make([]byte, acW*acH)
		seen, last := 0, autocam.Event{}
		for {
			if _, err := io.ReadFull(rd, buf); err != nil {
				return
			}
			acMu.Lock()
			ft := clk.frame(time.Now())
			acMu.Unlock()
			dmu.Lock()
			d.Feed(buf, acW, acH, ft)
			shot := d.Shot()
			var ev []autocam.Event
			if n, e := d.Latest(); n != seen || e != last {
				seen, last, ev = n, e, d.Events()
			}
			dmu.Unlock()
			// Not logged per ball (six hundred lines a match): the panel shows the count.
			acMu.Lock()
			acShot = shot
			if ev != nil {
				acEvents = ev
			}
			acMu.Unlock()
			select {
			case frames <- struct{}{}:
			default:
			}
		}
	}()
	setAutocamStatus(true, "connecting to the camera…")
	key := autocamKey(st)
	tick := time.NewTicker(time.Second / acMoveHz)
	defer tick.Stop()
	check := time.NewTicker(acCheckEvery)
	defer check.Stop()
	last := [4]int{-1, -1, -1, -1}
	live := false
	var stepAt time.Duration // the last Step's time: it never goes back
	// OBS buffers the camera, so its picture is usually a little behind the sub-stream
	// watched here: each move waits autocam_delay seconds, or the cut to the batter
	// lands before viewers see the bowler reach the crease. Read as it runs: changing it
	// mid-match doesn't start again.
	delay := autocamDelay(st)
	type move struct {
		at time.Time
		c  [4]int
	}
	var queue []move
	for {
		select {
		case <-acStop:
			cmd.Kill()
			<-done
			cmd.Wait()
			return true, time.Since(started)
		case <-done:
			cmd.Wait()
			setAutocamStatus(false, "the camera's stream stopped — trying again shortly")
			return false, time.Since(started)
		case <-frames:
			if !live {
				live = true
				if moving {
					setAutocamStatus(true, "watching for the bowler")
				} else {
					setAutocamStatus(true, "watching the deliveries to time the replays (not moving the camera)")
				}
			}
		case <-check.C:
			cur := LoadState()
			feed := replayFeed(cur)
			bowler := strings.TrimSpace(gs(gm(feed, "bowler"), "name", ""))
			// Worked out first: on the write that finishes an over, the feed's bowler is
			// already the next over's, and the ball was the last one's.
			oc := acOverChange(feed, &sess.lastOvers)
			t := now(0)
			dmu.Lock()
			if k := acBallKey(feed); k != sess.lastBall {
				if sess.lastBall != "" && k != "" {
					// A ball's just been recorded: it teaches a spinner's mark (Ball).
					who := bowler
					if oc == 1 {
						who = sess.lastBowler
					}
					d.Ball(t, who)
				}
				sess.lastBall = k
			}
			d.SetZoom(autocamZoom(cur)) // no restart: it'd forget the bowlers' marks
			switch oc {
			case 1:
				d.Hold(t + acOverHold)
				d.OverEnd() // the next over's from the other end
			case -1:
				d.NewInnings() // other bowlers, the end not known
			}
			d.Bowling(bowler)
			if acOutOfPlay(feed) {
				d.Hold(t + acCheckEvery + time.Second)
			}
			dmu.Unlock()
			sess.lastBowler = bowler
			if nd := autocamDelay(cur); nd != delay {
				delay, queue = nd, nil // the moves waiting were for the old delay
			}
			if autocamKey(cur) != key {
				cmd.Kill()
				<-done
				cmd.Wait()
				return false, time.Since(started)
			}
		case <-tick.C:
			if !live || !moving {
				continue
			}
			// Between frames it keeps easing, but no more than 0.2s past the last one
			// (a stall), and never back in time (frames that arrive in a burst).
			stepAt = max(stepAt, now(200*time.Millisecond))
			dmu.Lock()
			w := d.Step(stepAt)
			dmu.Unlock()
			l, r, t, b := autocamCrop(it, w)
			wallNow := time.Now()
			// The move belongs to the moment its frame was taken, by the wall clock.
			acMu.Lock()
			at, ok := clk.wall(stepAt)
			acMu.Unlock()
			if !ok || at.After(wallNow) {
				at = wallNow
			}
			queue = append(queue, move{at, [4]int{l, r, t, b}})
			var c [4]int
			due := false
			for len(queue) > 0 && wallNow.Sub(queue[0].at) >= delay {
				c, due = queue[0].c, true
				queue = queue[1:]
			}
			if !due || c == last {
				continue
			}
			if ok, _ := autocamMove(st, it, c[0], c[1], c[2], c[3]); ok {
				last = c
			}
		}
	}
}
