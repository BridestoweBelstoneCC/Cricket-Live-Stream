package server

// Raw camera footage (raw_footage, off by default): each camera's full-quality stream kept
// on disk for the whole of match day, to train the AI camera operator and anything else
// that learns from a ground's own pictures. OBS only keeps what went on air, at the
// output's size and after its encoder; this keeps what the cameras saw, untouched.
//
// FFmpeg copies each camera's RTSP stream (no re-encode: next to nothing for the laptop,
// which is streaming) into ten-minute files in <replays>/raw-footage/<date>/, named by
// the wall-clock time each one started. MPEG-TS, because the recorder is killed whenever
// it's switched off or the server stops, and a killed .ts is whole up to its last packet
// (a killed .mkv/.mp4 loses its index). The camera's sound is kept: a bat on a ball is a
// label too.
//
// Beside them, scorer-feed.jsonl: every change in the scorer's frame (score, wickets,
// overs, the over's ticker) with the time this laptop first saw it. The ball table can't
// do that job: each write of an over re-stamps every ball in it with that write's time.
// The scorer enters a ball a few seconds after it happens, so a line's time is an upper
// bound on the delivery's, never the moment itself.
//
// Like the side-on recorder (sidecam.go): started tied to the server (proc.StartTied),
// never left running when the disk gets low, and never logging a URL (it holds the
// camera's password).

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"cricketstream/internal/proc"
)

const (
	rawSegment   = 600              // seconds a file aims at (it splits on keyframes)
	rawRun       = 60 * time.Minute // one FFmpeg run, then a fresh one (and a new day's folder)
	rawMinFreeGB = 20               // stop below this: the stream's own recording and replays matter more
)

// rawCams are the cameras it records, by the state key holding each one's address.
var rawCams = []struct {
	slot int
	key  string
}{{1, "camera_rtsp_url"}, {2, "camera2_rtsp_url"}}

var (
	rawMu      sync.Mutex
	rawRunning = map[int]bool{}
	rawStatus  = map[int]string{}
	rawStop    = make(chan struct{})
	rawOnce    sync.Once
)

func rawFootageOn(st M) bool { return gb(st, "raw_footage", false) }

// rawFootageDir is the day's folder: a subfolder of the replays, so the replay folder's
// own scan (listClips) never takes a camera's file for a replay.
func rawFootageDir(st M, at time.Time) string {
	return filepath.Join(replayFolder(st), "raw-footage", at.Format("2006-01-02"))
}

// rawCamArgs records one camera into the day's folder: every stream it sends (picture and
// sound), copied, in files named "camera1_2026-06-14_13-05-00.ts" by when they started.
func rawCamArgs(rtsp, dir string, slot int) []string {
	return []string{"-nostdin", "-hide_banner", "-loglevel", "error",
		"-rtsp_transport", "tcp", "-timeout", "10000000", "-i", rtsp,
		"-map", "0:v:0", "-map", "0:a?", "-c", "copy", "-t", strconv.Itoa(int(rawRun.Seconds())),
		"-f", "segment", "-segment_time", strconv.Itoa(rawSegment), "-reset_timestamps", "1",
		"-strftime", "1", "-segment_format", "mpegts",
		filepath.Join(dir, fmt.Sprintf("camera%d_%%Y-%%m-%%d_%%H-%%M-%%S.ts", slot))}
}

// startRawCam is the recorder's start (a test seam): FFmpeg, tied to this process.
var startRawCam = func(args []string) (*exec.Cmd, error) {
	cmd := exec.Command("ffmpeg", args...)
	return cmd, proc.StartTied(cmd)
}

// rawFreeGB is the free space where the footage goes (a test seam). A folder that isn't
// there yet is measured at its drive's root.
var rawFreeGB = func(dir string) float64 {
	b, err := diskFreeBytes(dir)
	if err != nil {
		b, err = diskFreeBytes(filepath.VolumeName(dir) + string(filepath.Separator))
	}
	if err != nil {
		return -1 // unknown: don't stop a recording on a guess
	}
	return float64(b) / (1 << 30)
}

func rawLowDisk(dir string) bool {
	gb := rawFreeGB(dir)
	return gb >= 0 && gb < rawMinFreeGB
}

func rawSleep(d time.Duration) bool {
	select {
	case <-rawStop:
		return false
	case <-time.After(d):
		return true
	}
}

func setRawStatus(slot int, running bool, status string) {
	rawMu.Lock()
	rawRunning[slot], rawStatus[slot] = running, status
	rawMu.Unlock()
}

// RawFootageStatus is each camera's recorder, and today's folder, for the panel.
func RawFootageStatus() M {
	rawMu.Lock()
	defer rawMu.Unlock()
	cams := []M{}
	for _, c := range rawCams {
		st := rawStatus[c.slot]
		if st == "" {
			st = "off"
		}
		cams = append(cams, M{"camera": c.slot, "running": rawRunning[c.slot], "status": st})
	}
	return M{"cameras": cams, "folder": rawFootageDir(LoadState(), time.Now())}
}

// StartRawFootage runs one recorder loop per camera for the server's life.
func StartRawFootage() {
	rawOnce.Do(func() {
		for _, c := range rawCams {
			background.Add(1)
			go func(slot int, key string) {
				defer background.Done()
				defer func() { recover() }()
				rawCamLoop(slot, key)
			}(c.slot, c.key)
		}
	})
}

// StopRawFootage ends the loops and the recordings (server shutdown).
func StopRawFootage() {
	rawMu.Lock()
	select {
	case <-rawStop:
	default:
		close(rawStop)
	}
	rawMu.Unlock()
}

func rawCamLoop(slot int, key string) {
	name := fmt.Sprintf("camera %d", slot)
	fails := 0
	for {
		st := LoadState()
		rtsp := trim(gs(st, key, ""))
		if !rawFootageOn(st) || rtsp == "" {
			msg := "off"
			if rawFootageOn(st) {
				msg = name + " isn't set up"
			}
			setRawStatus(slot, false, msg)
			if !rawSleep(10 * time.Second) {
				return
			}
			continue
		}
		if !ffmpegFound() {
			setRawStatus(slot, false, "FFmpeg isn't installed — keeping the footage needs it")
			if !rawSleep(time.Minute) {
				return
			}
			continue
		}
		dir := rawFootageDir(st, time.Now())
		if rawLowDisk(dir) {
			setRawStatus(slot, false, fmt.Sprintf("stopped: under %d GB free — move the footage off this laptop", rawMinFreeGB))
			if !rawSleep(time.Minute) {
				return
			}
			continue
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			setRawStatus(slot, false, "couldn't make the footage folder: "+err.Error())
			if !rawSleep(time.Minute) {
				return
			}
			continue
		}
		cmd, err := startRawCam(rawCamArgs(rtsp, dir, slot))
		if err != nil {
			setRawStatus(slot, false, "couldn't start FFmpeg: "+err.Error())
			if !rawSleep(time.Minute) {
				return
			}
			continue
		}
		setRawStatus(slot, true, "recording "+name)
		started := time.Now()
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		stopped, low := false, false
	watch:
		for {
			select {
			case err = <-done:
				break watch
			case <-rawStop:
				cmd.Process.Kill()
				<-done
				stopped = true
				break watch
			case <-time.After(5 * time.Second):
				// Switched off, the camera changed, or the disk is filling: stop, and the
				// loop decides again.
				now := LoadState()
				if !rawFootageOn(now) || trim(gs(now, key, "")) != rtsp {
					cmd.Process.Kill()
					<-done
					break watch
				}
				if rawLowDisk(dir) {
					cmd.Process.Kill()
					<-done
					low = true
					break watch
				}
			}
		}
		if stopped {
			setRawStatus(slot, false, "stopped")
			return
		}
		if low {
			say("  ⚠  Raw footage: under %d GB free — stopped recording %s", rawMinFreeGB, name)
			continue
		}
		if time.Since(started) > rawRun-time.Minute {
			fails = 0 // a full run: start the next at once
			continue
		}
		if !rawFootageOn(LoadState()) {
			continue
		}
		// It stopped early: the camera's unreachable, most likely. Wait, longer each time.
		fails++
		wait := min(time.Duration(5<<min(fails, 5))*time.Second, 2*time.Minute)
		msg := name + "'s stream stopped"
		if err != nil {
			msg += " (" + err.Error() + ")"
		}
		setRawStatus(slot, false, msg+fmt.Sprintf(" — trying again in %ds", int(wait.Seconds())))
		if fails == 1 || fails%10 == 0 {
			say("  ⚠  Raw footage: %s", msg) // never the URL: it holds the camera's password
		}
		if !rawSleep(wait) {
			return
		}
	}
}

// ── The scorer's feed, timed ──

var (
	rawFeedMu   sync.Mutex
	rawFeedLast string // the last frame's key, so only changes are written
)

// rawFeedLine is one change in the scorer's frame: what a model learning from the footage
// is told happened, and when this laptop first knew.
func rawFeedLine(pcs M, matchID string, at time.Time) (key string, line M) {
	name := func(k string) string { return gs(gm(pcs, k), "name", "") }
	line = M{
		"innings":   gi(pcs, "innings", 1),
		"overs":     fmt.Sprint(pcs["overs"]), // as the scorer sent it: "12.3", or a number
		"score":     gi(pcs, "score", 0),
		"wickets":   gi(pcs, "wickets", 0),
		"last_ball": gs(pcs, "last_ball", ""),
		"batting":   gs(pcs, "battingTeamName", ""),
		"batter1":   name("batter1"),
		"batter2":   name("batter2"),
		"bowler":    name("bowler"),
	}
	b, _ := json.Marshal(line)
	key = matchID + string(b)
	line["t"] = at.Format("2006-01-02T15:04:05.000Z07:00")
	line["match_id"] = matchID
	return key, line
}

// RawFootageNoteFrame adds the scorer's frame to today's scorer-feed.jsonl if anything in
// it changed. Called on the overlay's /live poll; like every logger there, it must never
// interrupt the stream.
func RawFootageNoteFrame(pcs M, st M) {
	defer func() { recover() }()
	// A practice match is made up: beside real footage it would teach a model wrong
	// balls, and a practice keeps nothing.
	if !rawFootageOn(st) || rehearsalMatchID() != "" {
		return
	}
	now := time.Now()
	key, line := rawFeedLine(pcs, CurrentMatchID(), now)
	rawFeedMu.Lock()
	defer rawFeedMu.Unlock()
	if key == rawFeedLast {
		return
	}
	dir := rawFootageDir(st, now)
	if os.MkdirAll(dir, 0o755) != nil {
		return
	}
	b, err := json.Marshal(line)
	if err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, "scorer-feed.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	if _, err := f.Write(append(b, '\n')); err == nil {
		rawFeedLast = key
	}
}
