package server

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"cricketstream/internal/assets"
	"cricketstream/internal/ini"
	"cricketstream/internal/obs"
	"cricketstream/internal/obsws"
)

// handcam.go against a real OBS (opt-in: CRICKETSTREAM_OBS_PORTABLE, a portable copy).
// A Video Capture Device is added to Main by hand, as a club adding DroidCam's webcam
// would: OBS drops it on top, at native size, in Main only. Not run with the sandbox: it
// points OBS's folders at a temp dir, and this needs the portable copy's.
func TestAHandAddedCameraOnARealOBS(t *testing.T) {
	root := os.Getenv(obs.PortableEnv)
	if root == "" || runtime.GOOS != "windows" {
		t.Skip("set " + obs.PortableEnv + " to a portable OBS copy (Windows) to run this")
	}
	if _, err := os.Stat(filepath.Join(root, "obs_portable_mode.txt")); err != nil {
		t.Fatalf("%s has no obs_portable_mode.txt — refusing", root)
	}
	if obs.Running() {
		t.Skip("an OBS is already open; close it first")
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
	UpdateState(func(s M) { s["obs_password"] = cfg.Get("OBS", "obs_password", "") })
	st := LoadState()
	c, err := obsws.Dial(obsTarget(st), 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// By hand, as in OBS's Sources → + → Video Capture Device.
	r, err := c.Request("CreateInput", M{"sceneName": "Main", "inputName": "DroidCam", "inputKind": "dshow_input",
		"inputSettings": M{}, "sceneItemEnabled": true})
	if !reqOK(r, err) {
		t.Fatalf("CreateInput: %v %+v", err, r)
	}
	order := func(scene string) []string {
		var out []string
		l := toMs(gl(reqData(c.Request("GetSceneItemList", M{"sceneName": scene})), "sceneItems"))
		for i := len(l) - 1; i >= 0; i-- {
			out = append(out, gs(l[i], "sourceName", ""))
		}
		return out
	}
	t.Logf("before: Main %v, Replay %v", order("Main"), order("Replay"))

	cam, did := lookAfterHandCamera(c, st)
	t.Logf("looked after %+v: %v", cam, did)
	t.Logf("after: Main %v, Replay %v", order("Main"), order("Replay"))
	if cam.Name != "DroidCam" || !cam.Phone {
		t.Fatalf("camera: %+v", cam)
	}
	if m := order("Main"); len(m) < 2 || m[0] != "Overlay" || m[1] != "DroidCam" {
		t.Errorf("Main, top first: %v (want Overlay above DroidCam)", m)
	}
	rp := order("Replay")
	if len(rp) == 0 || rp[len(rp)-1] != "DroidCam" || rp[0] != "ReplayClip" {
		t.Errorf("Replay, top first: %v (want ReplayClip on top, DroidCam at the bottom)", rp)
	}
	var id any
	for _, it := range toMs(gl(reqData(c.Request("GetSceneItemList", M{"sceneName": "Main"})), "sceneItems")) {
		if gs(it, "sourceName", "") == "DroidCam" {
			id = it["sceneItemId"]
		}
	}
	tr := gm(reqData(c.Request("GetSceneItemTransform", M{"sceneName": "Main", "sceneItemId": id})), "sceneItemTransform")
	if gs(tr, "boundsType", "") != "OBS_BOUNDS_SCALE_INNER" {
		t.Errorf("not fitted: %v", tr)
	}
	// No device behind it here: nothing coming in, said as a phone's problem.
	if p, fix := handCamProblem(cam); !strings.Contains(p, "isn't sending a picture") || !strings.Contains(fix, "phone") {
		t.Errorf("problem %q fix %q (size %dx%d)", p, fix, cam.Width, cam.Height)
	}
	// And again: nothing more to do.
	if _, again := lookAfterHandCamera(c, st); len(again) != 0 {
		t.Errorf("second pass did %v", again)
	}
}
