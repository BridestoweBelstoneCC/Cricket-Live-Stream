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
	"os"
	"os/exec"
	"path/filepath"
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
	acStarted time.Time // the director's time 0: an event's wall-clock time is this plus its own
	acStop    = make(chan struct{})
	acOnce    sync.Once
)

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

// autocamStreamURL is what the director watches: the camera's sub-stream when its address
// names the main one (Reolink: h264Preview_01_main / _sub), else the address itself.
func autocamStreamURL(st M) string {
	u := trim(gs(st, "camera_rtsp_url", ""))
	if strings.Contains(u, "_main") {
		return strings.Replace(u, "_main", "_sub", 1)
	}
	return u
}

func autocamArgs(url string) []string {
	return []string{"-nostdin", "-hide_banner", "-loglevel", "error",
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
	return acCmd{cmd}, out, proc.StartTied(cmd)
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
	return M{"running": acRunning, "status": acStatus, "shot": string(acShot), "deliveries": len(acEvents), "recent": ev}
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
		return autocamItem{}, "camera 1 isn't fitted to the screen in OBS (add it from Setup → Cameras)"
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

// autocamKey is everything that, changed, means starting again.
func autocamKey(st M) string {
	return fmt.Sprint(autocamEnabled(st), autocamTiming(st), gs(st, "autocam_stumps", ""), autocamStreamURL(st),
		gs(st, "obs_main_scene", ""), gs(st, "obs_camera_name", ""), gf(st, "autocam_delay", 0))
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
			why = "needs camera 1's address (Setup → Cameras): it watches the camera itself"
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
// how long it ran). The crop is put back on every way out.
func autocamRun(st M, it autocamItem, stumps autocam.Stumps) (stopped bool, ran time.Duration) {
	started := time.Now()
	moving := autocamEnabled(st) // else only watching, to time the replays
	if moving {
		if b, err := json.Marshal(it); err == nil {
			os.WriteFile(acRestorePath(), b, 0o644)
		}
		defer autocamPutBack(LoadState(), it)
	}
	acMu.Lock()
	acStarted, acEvents = started, nil
	acMu.Unlock()
	cmd, out, err := startAutocamFFmpeg(autocamArgs(autocamStreamURL(st)))
	if err != nil {
		setAutocamStatus(false, "couldn't start FFmpeg: "+err.Error())
		return false, 0
	}
	d := autocam.New(stumps, autocam.Settings{Zoom: autocamZoom(st)})
	var dmu sync.Mutex
	done := make(chan struct{})
	frames := make(chan struct{}, 1)
	go func() {
		defer close(done)
		defer func() { recover() }()
		rd := bufio.NewReaderSize(out, acW*acH*2)
		buf := make([]byte, acW*acH)
		for {
			if _, err := io.ReadFull(rd, buf); err != nil {
				return
			}
			dmu.Lock()
			d.Feed(buf, acW, acH, time.Since(started))
			shot, ev := d.Shot(), d.Events()
			dmu.Unlock()
			// Not logged per ball (six hundred lines a match): the panel shows the count.
			acMu.Lock()
			acShot, acEvents = shot, ev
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
	lastOvers := -1.0
	lastBall := ""
	// OBS buffers the camera, so its picture is usually a little behind the sub-stream
	// watched here: each move waits autocam_delay seconds, or the cut to the batter
	// lands before viewers see the bowler reach the crease.
	delay := time.Duration(math.Max(0, math.Min(5, gf(st, "autocam_delay", 0))) * float64(time.Second))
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
			now := LoadState()
			feed := replayFeed(now)
			if k := acBallKey(feed); k != lastBall {
				if lastBall != "" && k != "" {
					// A ball's just been recorded: it teaches a spinner's mark (Ball).
					dmu.Lock()
					d.Ball(time.Since(started))
					dmu.Unlock()
				}
				lastBall = k
			}
			dmu.Lock()
			d.SetZoom(autocamZoom(now)) // no restart: it'd forget the bowlers' marks
			dmu.Unlock()
			switch acOverChange(feed, &lastOvers) {
			case 1:
				dmu.Lock()
				d.Hold(time.Since(started) + acOverHold)
				d.OverEnd() // the next over's from the other end
				dmu.Unlock()
			case -1:
				dmu.Lock()
				d.NewInnings() // other bowlers, the end not known
				dmu.Unlock()
			}
			if acOutOfPlay(feed) {
				dmu.Lock()
				d.Hold(time.Since(started) + acCheckEvery + time.Second)
				dmu.Unlock()
			}
			if autocamKey(now) != key {
				cmd.Kill()
				<-done
				cmd.Wait()
				return false, time.Since(started)
			}
		case <-tick.C:
			if !live || !moving {
				continue
			}
			dmu.Lock()
			w := d.Step(time.Since(started))
			dmu.Unlock()
			l, r, t, b := autocamCrop(it, w)
			now := time.Now()
			queue = append(queue, move{now, [4]int{l, r, t, b}})
			var c [4]int
			due := false
			for len(queue) > 0 && now.Sub(queue[0].at) >= delay {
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
