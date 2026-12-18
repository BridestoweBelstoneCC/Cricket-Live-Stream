package server

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"cricketstream/internal/assets"
	"cricketstream/internal/ini"
	"cricketstream/internal/obs"
	"cricketstream/internal/obsws"
)

// replayclip.go against a real OBS (opt-in: CRICKETSTREAM_OBS_PORTABLE, a portable copy;
// needs ffmpeg and ffprobe). Clips of mixed sizes through loadClip, round and round, each
// one played on air as a replay is, with camera 2's 4K side-on clip through SideClip after
// some of them: what crashed OBS 33 at the 2026-12-16 game day. Also checks that what the
// club set on ReplayClip (a filter, its volume, its place under the Overlay) survives every
// re-make, and that ReplayClip is never left missing. CRICKETSTREAM_REPLAYCLIP_ROUNDS
// (default 10) is how many times round.
func TestReplayClipsOfMixedSizesOnARealOBS(t *testing.T) {
	root := os.Getenv(obs.PortableEnv)
	if root == "" || runtime.GOOS != "windows" {
		t.Skip("set " + obs.PortableEnv + " to a portable OBS copy (Windows) to run this")
	}
	if _, err := os.Stat(filepath.Join(root, "obs_portable_mode.txt")); err != nil {
		t.Fatalf("%s has no obs_portable_mode.txt — refusing", root)
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("needs ffmpeg")
	}
	if obs.Running() {
		t.Skip("an OBS is already open; close it first")
	}
	rounds := 10
	if n, err := strconv.Atoi(os.Getenv("CRICKETSTREAM_REPLAYCLIP_ROUNDS")); err == nil && n > 0 {
		rounds = n
	}
	own := map[string]time.Time{}
	walkOwn := func(into map[string]time.Time) {
		filepath.Walk(filepath.Join(os.Getenv("APPDATA"), "obs-studio"), func(p string, info os.FileInfo, err error) error {
			if err == nil && !info.IsDir() {
				into[p] = info.ModTime()
			}
			return nil
		})
	}
	walkOwn(own)
	t.Cleanup(func() {
		after := map[string]time.Time{}
		walkOwn(after)
		for p, m := range after {
			if b, ok := own[p]; !ok || !b.Equal(m) {
				t.Errorf("this machine's own OBS settings changed: %s", p)
			}
		}
	})

	dir := t.TempDir()
	savedAssets := assets.Dir()
	assets.SetDir(dir)
	SetAppDir(dir)
	t.Cleanup(func() { assets.SetDir(savedAssets) })
	t.Setenv("CRICKETSTREAM_HOME", dir)
	t.Setenv("CRICKETSTREAM_NO_PAUSE", "1")
	clipLoadMu.Lock()
	clipLoaded = map[string]string{}
	clipLoadMu.Unlock()

	clips := map[string]string{}
	for _, size := range []string{"1920x1080", "1280x720", "854x480", "3840x2160"} {
		p := filepath.Join(dir, "clip-"+size+".mp4")
		out, err := exec.Command("ffmpeg", "-v", "error", "-y", "-f", "lavfi", "-i", "testsrc2=size="+size+":rate=30",
			"-t", "6", "-c:v", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p", p).CombinedOutput()
		if err != nil {
			t.Fatalf("making %s: %v %s", size, err, out)
		}
		if got := clipSize(p); got != size {
			t.Fatalf("clipSize(%s) = %q", size, got)
		}
		clips[size] = p
	}

	example, err := os.ReadFile("../../config.example.ini")
	if err != nil {
		t.Fatal(err)
	}
	replays := filepath.Join(dir, "replays")
	os.MkdirAll(replays, 0o755)
	cfgPath := filepath.Join(dir, "config.ini")
	os.WriteFile(cfgPath, []byte(strings.Replace(string(example), "replay_folder =", "replay_folder = "+replays, 1)), 0o644)
	if err := SaveState(DefaultState()); err != nil {
		t.Fatal(err)
	}
	crashDir := filepath.Join(obs.ConfigDir(), "crashes")
	countCrashes := func() int { e, _ := os.ReadDir(crashDir); return len(e) }
	crashesBefore := countCrashes()

	if !obs.Prepare(cfgPath, nil, func(s string) { t.Log(s) }) {
		t.Fatal("OBS prep/launch failed")
	}
	t.Cleanup(func() {
		if !obs.Close(30 * time.Second) {
			obs.Kill()
		}
	})
	if ok, msgs := obs.SetupFromConfig(cfgPath, StateFile, false, true); !ok {
		t.Fatal("OBS setup failed:\n" + strings.Join(msgs, "\n"))
	}
	cfg, _ := ini.Load(cfgPath)
	c, err := obsws.Dial(obsws.Target{Host: "localhost", Port: obs.WSPort, Password: cfg.Get("OBS", "obs_password", "")}, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ask := func(typ string, d M) M {
		r, err := c.Request(typ, d)
		if err != nil || !r.OK {
			comment := ""
			if r != nil {
				comment = r.Comment
			}
			t.Fatalf("%s refused: %v %s", typ, err, comment)
		}
		return r.Data
	}
	crashed := func() bool { return !obs.Running() || countCrashes() > crashesBefore }

	// What a club might have set on ReplayClip.
	ask("CreateSourceFilter", M{"sourceName": "ReplayClip", "filterName": "Sharpen", "filterKind": "sharpness_filter_v2",
		"filterSettings": M{"sharpness": 0.12}})
	ask("SetInputVolume", M{"inputName": "ReplayClip", "inputVolumeMul": 0.5})
	if sideClipItem(c, "Replay") == nil {
		t.Fatal("no SideClip made")
	}
	order := func() string {
		var names []string
		for _, it := range toMs(gl(ask("GetSceneItemList", M{"sceneName": "Replay"}), "sceneItems")) {
			names = append(names, gs(it, "sourceName", ""))
		}
		return strings.Join(names, ",")
	}
	want := order()
	t.Logf("Replay scene, bottom to top: %s", want)

	mix := []string{"1920x1080", "1920x1080", "854x480", "1280x720", "854x480"}
	plays := 0
	for round := 1; round <= rounds; round++ {
		for i, size := range mix {
			where := fmt.Sprintf("round %d, %s", round, size)
			if !loadClip(c, "Replay", "ReplayClip", clips[size], programSceneOn(c) == "Replay") {
				t.Fatalf("%s: loadClip refused", where)
			}
			if got := order(); got != want {
				t.Fatalf("%s: scene order %s, want %s", where, got, want)
			}
			if f := gl(ask("GetSourceFilterList", M{"sourceName": "ReplayClip"}), "filters"); len(f) != 1 {
				t.Fatalf("%s: filters %v", where, f)
			}
			if v := gf(ask("GetInputVolume", M{"inputName": "ReplayClip"}), "inputVolumeMul", 0); v < 0.49 || v > 0.51 {
				t.Fatalf("%s: volume %v", where, v)
			}
			ask("SetCurrentProgramScene", M{"sceneName": "Replay"})
			time.Sleep(2500 * time.Millisecond)
			if i == 2 { // camera 2's side-on clip after the replay, in its own source
				if !loadClip(c, "Replay", sideClipSource, clips["3840x2160"], false) {
					t.Fatalf("%s: SideClip load refused", where)
				}
				showSideClip(c, "Replay", true)
				ask("TriggerMediaInputAction", M{"inputName": sideClipSource, "mediaAction": "OBS_WEBSOCKET_MEDIA_INPUT_ACTION_RESTART"})
				time.Sleep(2500 * time.Millisecond)
				showSideClip(c, "Replay", false)
			}
			if crashed() {
				t.Fatalf("OBS CRASHED at %s (%d plays before it)", where, plays)
			}
			ask("SetCurrentProgramScene", M{"sceneName": "Main"})
			time.Sleep(1200 * time.Millisecond)
			plays++
		}
	}
	if crashed() {
		t.Fatal("OBS CRASHED after the last play")
	}
	t.Logf("RESULT: no crash in %d plays (%d rounds), ReplayClip kept as set up throughout", plays, rounds)
}
