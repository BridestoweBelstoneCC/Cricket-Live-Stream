package server

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRawCamArgsCopyEveryStreamIntoTimedFiles(t *testing.T) {
	a := strings.Join(rawCamArgs("rtsp://u:p@cam/1", "D", 2), " ")
	for _, want := range []string{"-rtsp_transport tcp", "-i rtsp://u:p@cam/1", "-map 0:v:0", "-map 0:a?",
		"-c copy", "-f segment", "-segment_time 600", "-strftime 1", "-segment_format mpegts", "-t 3600",
		filepath.Join("D", "camera2_%Y-%m-%d_%H-%M-%S.ts")} {
		if !strings.Contains(a, want) {
			t.Errorf("missing %q in %s", want, a)
		}
	}
	if strings.Contains(a, "-c:v") || strings.Contains(a, "libx") {
		t.Fatalf("the footage must be copied, never re-encoded: %s", a)
	}
}

// The footage is a subfolder of the replays, so it's never taken for a replay.
func TestRawFootageIsNeverAReplay(t *testing.T) {
	sandbox(t, "")
	folder := t.TempDir()
	UpdateState(func(s M) { s["replay_folder"] = folder })
	at := time.Date(2026, 6, 14, 13, 5, 0, 0, time.Local)
	dir := rawFootageDir(LoadState(), at)
	if dir != filepath.Join(folder, "raw-footage", "2026-06-14") {
		t.Fatalf("dir %s", dir)
	}
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "camera1_2026-06-14_13-05-00.ts"), []byte("x"), 0o644)
	if n := len(listClips(folder)); n != 0 {
		t.Fatalf("%d raw files counted as replays", n)
	}
}

func TestRawFootageOffByDefault(t *testing.T) {
	if gb(DefaultState(), "raw_footage", true) {
		t.Fatal("two 4K cameras are ~7 GB an hour: a club must choose it")
	}
}

// A stand-in recorder for the loop tests: this test binary, sleeping.
func TestRawCamSleeperProcess(t *testing.T) {
	if os.Getenv("RAWCAM_SLEEPER") != "1" {
		t.Skip("helper process")
	}
	time.Sleep(time.Minute)
}

func fakeRawCams(t *testing.T, freeGB *float64) (got func() map[int]string) {
	savedStart, savedFound, savedStop, savedFree := startRawCam, ffmpegFound, rawStop, rawFreeGB
	var mu sync.Mutex
	args := map[int]string{}
	startRawCam = func(a []string) (*exec.Cmd, error) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRawCamSleeperProcess$")
		cmd.Env = append(os.Environ(), "RAWCAM_SLEEPER=1")
		mu.Lock()
		for _, c := range rawCams { // the output file's name says which camera it is
			if strings.HasPrefix(filepath.Base(a[len(a)-1]), "camera"+strconv.Itoa(c.slot)+"_") {
				args[c.slot] = strings.Join(a, " ")
			}
		}
		mu.Unlock()
		return cmd, cmd.Start()
	}
	ffmpegFound = func() bool { return true }
	rawFreeGB = func(string) float64 { freeMu.Lock(); defer freeMu.Unlock(); return *freeGB }
	rawStop = make(chan struct{})
	var wg sync.WaitGroup
	for _, c := range rawCams {
		wg.Add(1)
		go func(slot int, key string) { defer wg.Done(); rawCamLoop(slot, key) }(c.slot, c.key)
	}
	t.Cleanup(func() {
		StopRawFootage()
		wg.Wait()
		startRawCam, ffmpegFound, rawStop, rawFreeGB = savedStart, savedFound, savedStop, savedFree
		rawMu.Lock()
		rawRunning, rawStatus = map[int]bool{}, map[int]string{}
		rawMu.Unlock()
	})
	return func() map[int]string {
		mu.Lock()
		defer mu.Unlock()
		out := map[int]string{}
		for k, v := range args {
			out[k] = v
		}
		return out
	}
}

func rawRunningFor(slot int) bool {
	for _, c := range RawFootageStatus()["cameras"].([]M) {
		if gi(c, "camera", 0) == slot {
			return gb(c, "running", false)
		}
	}
	return false
}

// Both cameras record while it's on, each from its own address, and stop when it's off.
func TestRawCamLoopRecordsBothCamerasAndStops(t *testing.T) {
	sandbox(t, "")
	setState(t, M{"raw_footage": true, "camera_rtsp_url": "rtsp://cam1", "camera2_rtsp_url": "rtsp://cam2",
		"replay_folder": t.TempDir()})
	free := 500.0
	got := fakeRawCams(t, &free)
	waitFor(t, "both recording", func() bool { return rawRunningFor(1) && rawRunningFor(2) })
	a := got()
	if !strings.Contains(a[1], "rtsp://cam1") || !strings.Contains(a[2], "rtsp://cam2") {
		t.Fatalf("args %v", a)
	}
	UpdateState(func(s M) { s["raw_footage"] = false })
	waitLong(t, "both stopped", func() bool { return !rawRunningFor(1) && !rawRunningFor(2) })
}

// A camera that isn't set up records nothing, and says so.
func TestRawCamOnlyCamerasThatAreSetUp(t *testing.T) {
	sandbox(t, "")
	setState(t, M{"raw_footage": true, "camera_rtsp_url": "rtsp://cam1", "camera2_rtsp_url": "",
		"replay_folder": t.TempDir()})
	free := 500.0
	fakeRawCams(t, &free)
	waitFor(t, "camera 1 recording", func() bool { return rawRunningFor(1) })
	waitFor(t, "camera 2 reported", func() bool {
		for _, c := range RawFootageStatus()["cameras"].([]M) {
			if gi(c, "camera", 0) == 2 {
				return strings.Contains(gs(c, "status", ""), "isn't set up")
			}
		}
		return false
	})
	if rawRunningFor(2) {
		t.Fatal("recording a camera with no address")
	}
}

// It stops before the disk fills: the stream's recording and replays matter more.
func TestRawCamStopsWhenTheDiskRunsLow(t *testing.T) {
	sandbox(t, "")
	setState(t, M{"raw_footage": true, "camera_rtsp_url": "rtsp://cam1", "replay_folder": t.TempDir()})
	free := 500.0
	fakeRawCams(t, &free)
	waitFor(t, "recording", func() bool { return rawRunningFor(1) })
	setFree(&free, 5)
	waitLong(t, "stopped for space", func() bool {
		return !rawRunningFor(1) && strings.Contains(gs(RawFootageStatus()["cameras"].([]M)[0], "status", ""), "GB free")
	})
}

var freeMu sync.Mutex

func setFree(p *float64, v float64) { freeMu.Lock(); *p = v; freeMu.Unlock() }

func readFeed(t *testing.T, dir string) []M {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, "scorer-feed.jsonl"))
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []M
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var m M
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("bad line %q: %v", sc.Text(), err)
		}
		out = append(out, m)
	}
	return out
}

// The scorer's feed is written once per change, timed, and only with the footage on.
func TestRawFootageFeedWritesEachChangeOnce(t *testing.T) {
	sandbox(t, "")
	folder := t.TempDir()
	setState(t, M{"replay_folder": folder})
	rawFeedMu.Lock()
	rawFeedLast = ""
	rawFeedMu.Unlock()
	frame := func(overs string, score int, ticker string) M {
		return M{"innings": 1, "overs": overs, "score": score, "wickets": 0, "last_ball": ticker,
			"battingTeamName": "Home CC", "batter1": M{"name": "Smith"}, "batter2": M{"name": "Jones"},
			"bowler": M{"name": "Brown"}}
	}
	dir := rawFootageDir(LoadState(), time.Now())

	RawFootageNoteFrame(frame("0.1", 1, "1"), LoadState())
	if readFeed(t, dir) != nil {
		t.Fatal("wrote the feed with the footage off")
	}
	UpdateState(func(s M) { s["raw_footage"] = true })
	st := LoadState()
	RawFootageNoteFrame(frame("0.1", 1, "1"), st)
	RawFootageNoteFrame(frame("0.1", 1, "1"), st) // the overlay polls every 2.5s: no change
	RawFootageNoteFrame(frame("0.2", 5, "1 4"), st)
	lines := readFeed(t, dir)
	if len(lines) != 2 {
		t.Fatalf("%d lines, want 2: %v", len(lines), lines)
	}
	if gs(lines[1], "overs", "") != "0.2" || gi(lines[1], "score", 0) != 5 || gs(lines[1], "last_ball", "") != "1 4" ||
		gs(lines[1], "bowler", "") != "Brown" || gs(lines[1], "batter1", "") != "Smith" {
		t.Fatalf("line %v", lines[1])
	}
	if _, err := time.Parse("2006-01-02T15:04:05.000Z07:00", gs(lines[0], "t", "")); err != nil {
		t.Fatalf("time %q: %v", gs(lines[0], "t", ""), err)
	}
	// A practice match's made-up balls never go beside real footage.
	pretendPractice(t)
	RawFootageNoteFrame(frame("0.3", 9, "1 4 4"), st)
	if n := len(readFeed(t, dir)); n != 2 {
		t.Fatalf("a practice's frame was written: %d lines", n)
	}
}

// The real thing, with FFmpeg: a test pattern with sound standing in for a camera,
// written as the recorder writes it, makes a playable file named by its start time.
func TestRawCamArgsWithRealFFmpeg(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("no ffmpeg")
	}
	dir := t.TempDir()
	args := rawCamArgs("rtsp://camera", dir, 1)
	i := indexOf(args, "-rtsp_transport")
	j := indexOf(args, "-map")
	src := []string{"-f", "lavfi", "-i", "testsrc=size=320x240:rate=25:duration=3",
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=16000:duration=3",
		"-c:v", "libx264", "-g", "25", "-preset", "ultrafast", "-c:a", "aac"}
	out := append(append([]string{}, args[:i]...), src...)
	out = append(out, "-map", "0:v:0", "-map", "1:a?")
	out = append(out, args[j+4:]...) // past both -map pairs
	out = removePair(out, "-c", "copy")
	if b, err := exec.Command("ffmpeg", out...).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v\n%s", err, b)
	}
	m, _ := filepath.Glob(filepath.Join(dir, "camera1_*.ts"))
	if len(m) != 1 {
		t.Fatalf("files %v", m)
	}
	if _, err := time.ParseInLocation("camera1_2006-01-02_15-04-05.ts", filepath.Base(m[0]), time.Local); err != nil {
		t.Fatalf("name %s isn't its start time: %v", filepath.Base(m[0]), err)
	}
	b, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=codec_type", "-of", "csv=p=0", m[0]).Output()
	if err != nil {
		t.Skipf("no ffprobe: %v", err)
	}
	if s := string(b); !strings.Contains(s, "video") || !strings.Contains(s, "audio") {
		t.Fatalf("streams kept: %q", s)
	}
}

// waitLong is waitFor for the recorder's own pace: it looks at the settings every 5s.
func waitLong(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for i := 0; i < 150; i++ {
		if ok() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}
