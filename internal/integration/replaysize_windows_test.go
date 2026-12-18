package integration

// Replay clips of different sizes through the ReplayClip source, on a real (portable) OBS.
// Found at the 2026-12-16 club test: OBS 33.0.3 crashed twice playing the same 852x480
// replay (the quality ladder's old 480p rung) after 1080p ones, in gs_texture_set_image
// under the fade transition. It didn't happen every time, so this plays the clips round
// and round until OBS crashes or the rounds run out.
//
// Opt-in: CRICKETSTREAM_OBS_PORTABLE (as obs_portable_test.go) and
// CRICKETSTREAM_REPLAYSIZE_CLIPS, the clips in the order to play them, separated by ";".
// CRICKETSTREAM_REPLAYSIZE_ROUNDS (default 40) is how many times round.

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"cricketstream/internal/assets"
	"cricketstream/internal/ini"
	"cricketstream/internal/obs"
	"cricketstream/internal/obsws"
)

func TestReplayClipSizes(t *testing.T) {
	root := os.Getenv(obs.PortableEnv)
	list := os.Getenv("CRICKETSTREAM_REPLAYSIZE_CLIPS")
	if root == "" || list == "" {
		t.Skip("set " + obs.PortableEnv + " and CRICKETSTREAM_REPLAYSIZE_CLIPS to run this")
	}
	if _, err := os.Stat(filepath.Join(root, "obs_portable_mode.txt")); err != nil {
		t.Fatalf("%s has no obs_portable_mode.txt — refusing", root)
	}
	if obs.Running() {
		t.Skip("an OBS is already open; close it first (this must only ever drive the portable copy)")
	}
	var clips []string
	for _, c := range strings.Split(list, ";") {
		if c = strings.TrimSpace(c); c != "" {
			if _, err := os.Stat(c); err != nil {
				t.Fatalf("clip %s: %v", c, err)
			}
			clips = append(clips, c)
		}
	}
	rounds := 40
	if n, err := strconv.Atoi(os.Getenv("CRICKETSTREAM_REPLAYSIZE_ROUNDS")); err == nil && n > 0 {
		rounds = n
	}
	own := ownOBSFiles(t)
	t.Cleanup(func() {
		for p, m := range ownOBSFiles(t) {
			if before, ok := own[p]; !ok || !before.Equal(m) {
				t.Errorf("this machine's own OBS settings changed: %s", p)
			}
		}
	})

	app := t.TempDir()
	t.Setenv("CRICKETSTREAM_HOME", app)
	t.Setenv("CRICKETSTREAM_NO_PAUSE", "1")
	assets.SetDir(app)
	example, err := os.ReadFile("../../config.example.ini")
	if err != nil {
		t.Fatal(err)
	}
	replays := filepath.Join(app, "replays")
	os.MkdirAll(replays, 0o755)
	cfgPath := filepath.Join(app, "config.ini")
	os.WriteFile(cfgPath, []byte(strings.Replace(string(example), "replay_folder =", "replay_folder = "+replays, 1)), 0o644)
	statePath := filepath.Join(app, "match_state.json")

	crashDir := filepath.Join(obs.ConfigDir(), "crashes")
	crashesBefore := countFiles(crashDir)
	if !obs.Prepare(cfgPath, nil, func(s string) { t.Log(s) }) {
		t.Fatal("OBS prep/launch failed")
	}
	t.Cleanup(func() {
		if !obs.Close(30 * time.Second) {
			obs.Kill()
		}
	})
	cfg, _ := ini.Load(cfgPath)
	target := obsws.Target{Host: "localhost", Port: obs.WSPort, Password: cfg.Get("OBS", "obs_password", "")}
	if ok, msgs := obs.SetupFromConfig(cfgPath, statePath, true, true); !ok {
		t.Fatalf("OBS setup failed:\n%s", strings.Join(msgs, "\n"))
	}
	tr := call(t, target, "GetCurrentSceneTransition", nil)
	t.Logf("transition: %v %v ms", tr["transitionName"], tr["transitionDuration"])

	c, err := obsws.Dial(target, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	send := func(typ string, data map[string]any) bool {
		r, err := c.Request(typ, data)
		return err == nil && r.OK
	}
	// CRICKETSTREAM_REPLAYSIZE_MODE=clear empties the source (and waits) before each load.
	// =recreate removes ReplayClip and makes it again for each clip (new textures);
	// =cut uses OBS's Cut transition instead of the fade.
	mode := os.Getenv("CRICKETSTREAM_REPLAYSIZE_MODE")
	clear := mode == "clear"
	if mode == "cut" {
		send0 := func() {
			c0, err := obsws.Dial(target, 10*time.Second)
			if err == nil {
				c0.Request("SetCurrentSceneTransition", map[string]any{"transitionName": "Cut"})
				c0.Close()
			}
		}
		send0()
	}
	crashed := func() bool { return !obs.Running() || countFiles(crashDir) > crashesBefore }
	plays := 0
	for round := 1; round <= rounds; round++ {
		for _, clip := range clips {
			if clear {
				send("SetInputSettings", map[string]any{"inputName": "ReplayClip", "inputSettings": map[string]any{"local_file": ""}})
				time.Sleep(300 * time.Millisecond)
			}
			if mode == "recreate" {
				// Not RemoveInput: OBS 32.1.1 and 33.0.3 both answer it OK and keep the
				// input, so the CreateInput after it was refused and nothing was ever made
				// fresh (as the first runs of this did, unnoticed). Removing its scene item
				// frees it, as the server's removeClipSource does.
				r, err := c.Request("GetSceneItemId", map[string]any{"sceneName": "Replay", "sourceName": "ReplayClip"})
				if err != nil || !r.OK {
					t.Fatalf("no ReplayClip in Replay at round %d", round)
				}
				send("RemoveSceneItem", map[string]any{"sceneName": "Replay", "sceneItemId": r.Data["sceneItemId"]})
				time.Sleep(200 * time.Millisecond)
				if !send("CreateInput", map[string]any{"sceneName": "Replay", "inputName": "ReplayClip", "inputKind": "ffmpeg_source",
					"inputSettings": map[string]any{"local_file": clip, "is_local_file": true}}) {
					t.Fatalf("OBS wouldn't make ReplayClip again at round %d", round)
				}
			}
			if !send("SetInputSettings", map[string]any{"inputName": "ReplayClip", "inputSettings": map[string]any{"local_file": clip}}) ||
				!send("SetCurrentProgramScene", map[string]any{"sceneName": "Replay"}) {
				if crashed() {
					t.Fatalf("OBS CRASHED at round %d, about to play %s (%d plays before it)", round, filepath.Base(clip), plays)
				}
				t.Fatalf("OBS stopped answering at round %d (%s)", round, filepath.Base(clip))
			}
			time.Sleep(2500 * time.Millisecond)
			if crashed() {
				t.Fatalf("OBS CRASHED at round %d playing %s (%d plays before it)", round, filepath.Base(clip), plays)
			}
			send("SetCurrentProgramScene", map[string]any{"sceneName": "Main"})
			time.Sleep(1200 * time.Millisecond)
			plays++
		}
	}
	if crashed() {
		t.Fatalf("OBS CRASHED after the last play")
	}
	t.Logf("RESULT: no crash in %d plays (%d rounds of %d clips)", plays, rounds, len(clips))
}

func countFiles(dir string) int {
	e, _ := os.ReadDir(dir)
	return len(e)
}
