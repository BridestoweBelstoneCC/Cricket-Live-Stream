package integration

// How much of a computer match day uses, and how much is left over. The real app runs match day
// (a simulated match, replays, the graphics) against a portable OBS streaming to a local
// receiver, with two 1080p cameras, the replay buffer and the backup recording on. Then the
// load is stepped up: four cameras, then four cameras with half and then all of the
// processor kept busy by something else (a scorer's VM, a browser, a weaker processor). Each
// stage reports what viewers would notice (frames OBS couldn't draw or encode in time, what
// reached the receiver) next to how busy the processor and graphics were.
//
// The cameras are looping 1080p30 H.264 files at a camera-like bitrate with moving detail,
// decoded on the graphics chip as CricketStream's own camera sources are (hw_decode). Nothing
// here can serve RTSP, so the network side of a real camera isn't measured.
//
// Opt-in, about 15 minutes, with no OBS open (TESTED_COMPUTERS.md has the results so far):
//
//	set CRICKETSTREAM_OBS_PORTABLE=C:\obs-portable
//	set CRICKETSTREAM_BENCH=1
//	set CRICKETSTREAM_BENCH_OUT=C:\somewhere   (the results as JSON; optional)
//	set CRICKETSTREAM_BENCH_STAGE=3m           (each stage's length; optional)
//	go test ./internal/integration/ -run MatchDayBenchmark -v -count=1 -timeout 60m

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"cricketstream/internal/ini"
	"cricketstream/internal/obs"
	"cricketstream/internal/obsws"
)

// benchCounters samples the processor and each kind of graphics engine for d (PowerShell's
// Get-Counter: the GPU engine counters have no simpler door), as averages in percent.
const benchCountersPS = `$ErrorActionPreference='SilentlyContinue'
$n=[math]::Max(1,[int]([int]$args[0]/5))
$c=Get-Counter '\Processor(_Total)\% Processor Time','\GPU Engine(*)\Utilization Percentage' -SampleInterval 5 -MaxSamples $n
$cpu=@(); $eng=@{}
foreach($s in $c){ $g=@{}
  foreach($x in $s.CounterSamples){
    if($x.Path -like '*processor(_total)*'){ $cpu+=$x.CookedValue; continue }
    if($x.InstanceName -match 'engtype_(.+)$'){ $k=$Matches[1]; $g[$k]=[double]$g[$k]+$x.CookedValue } }
  foreach($k in $g.Keys){ if(-not $eng[$k]){ $eng[$k]=@() }; $eng[$k]+=[math]::Min(100,$g[$k]) } }
$o=@{cpu=($cpu|Measure-Object -Average).Average; gpu=@{}}
foreach($k in $eng.Keys){ $o.gpu[$k]=($eng[$k]|Measure-Object -Average).Average }
$o|ConvertTo-Json -Compress`

type benchStage struct {
	Name          string             `json:"name"`
	Seconds       float64            `json:"seconds"`
	ReceivedKbps  float64            `json:"received_kbps"`
	ActiveFPS     float64            `json:"obs_fps"`
	FrameRenderMs float64            `json:"frame_render_ms"`
	RenderMissed  float64            `json:"render_missed_pct"`
	EncodeMissed  float64            `json:"encode_missed_pct"`
	StreamDropped float64            `json:"stream_dropped_pct"`
	OBSCPU        float64            `json:"obs_cpu_pct"`
	SystemCPU     float64            `json:"system_cpu_pct"`
	GPU           map[string]float64 `json:"gpu_pct"`
	SpeedLimit    float64            `json:"cpu_speed_limit_pct"`
}

func TestMatchDayBenchmark(t *testing.T) {
	if os.Getenv("CRICKETSTREAM_BENCH") != "1" {
		t.Skip("set CRICKETSTREAM_BENCH=1 (and " + obs.PortableEnv + ") to run this; it takes about 20 minutes")
	}
	root := os.Getenv(obs.PortableEnv)
	if root == "" {
		t.Skip("set " + obs.PortableEnv + " to a portable OBS copy")
	}
	if _, err := os.Stat(filepath.Join(root, "obs_portable_mode.txt")); err != nil {
		t.Fatalf("%s has no obs_portable_mode.txt — refusing", root)
	}
	if obs.Running() {
		t.Skip("an OBS is already open; close it first (this must only ever drive the portable copy)")
	}
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("needs ffmpeg")
	}
	stageLen := 3 * time.Minute
	if d, err := time.ParseDuration(os.Getenv("CRICKETSTREAM_BENCH_STAGE")); err == nil && d >= 30*time.Second {
		stageLen = d
	}
	own := ownOBSFiles(t)
	t.Cleanup(func() {
		for p, m := range ownOBSFiles(t) {
			if before, ok := own[p]; !ok || !before.Equal(m) {
				t.Errorf("this machine's own OBS settings changed: %s", p)
			}
		}
	})
	app, err := os.MkdirTemp("", "cricketstream-bench")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(app) })
	t.Cleanup(func() {
		if obs.Running() && !obs.Close(30*time.Second) {
			obs.Kill()
		}
		for end := time.Now().Add(30 * time.Second); obs.Running() && time.Now().Before(end); {
			time.Sleep(500 * time.Millisecond)
		}
	})

	// ── The cameras: 1080p30 H.264 at about 8 Mbps, with detail that moves every frame ──
	clip := filepath.Join(app, "camera.mp4")
	if out, err := exec.Command(ff, "-y", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc2=s=1920x1080:r=30:d=20,noise=alls=10:allf=t",
		"-f", "lavfi", "-i", "sine=f=300:d=20,volume=0.2",
		"-c:v", "libx264", "-preset", "veryfast", "-b:v", "8M", "-maxrate", "8M", "-bufsize", "8M", "-g", "60",
		"-pix_fmt", "yuv420p", "-c:a", "aac", clip).CombinedOutput(); err != nil {
		t.Fatalf("camera clip: %v\n%s", err, out)
	}

	const password = "bench-test-pass"
	port, talkPort, linkPort, sink := freePort(t), freePort(t), freePort(t), freePort(t)
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	cfgText := "[App]\nrole = streaming\n\n[Club]\nname = Bench CC\nabbreviation = BCH\nhome_colour = #224466\nplaycricket_id = 1\n\n" +
		"[OBS]\nobs_password =\nmanage_obs = yes\nreplay_folder = " + filepath.Join(app, "replays") + "\n\n" +
		"[Graphics]\nscorebar_style = modern\n\n[Stream]\nmax_overs = 50\nbitrate_kbps = 6000\noutput_resolution = 1080p\nfps = 30\n\n" +
		"[Auth]\nclub_password = " + password + "\n"
	os.MkdirAll(filepath.Join(app, "replays"), 0o755)
	cfgPath := filepath.Join(app, "config.ini")
	os.WriteFile(cfgPath, []byte(cfgText), 0o644)
	exe := filepath.Join(app, "CricketStream-bench.exe")
	if out, err := exec.Command("go", "build", "-o", exe, "../../cmd/cricketstream").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	env := append(os.Environ(), "CRICKETSTREAM_HOME="+app, fmt.Sprintf("CRICKETSTREAM_PORT=%d", port), fmt.Sprintf("CRICKETSTREAM_TALK_PORT=%d", talkPort),
		fmt.Sprintf("CRICKETSTREAM_CLUBHOUSE_PORT=%d", linkPort), "CRICKETSTREAM_NO_PAUSE=1", "CRICKETSTREAM_NO_BROWSER=1",
		"CRICKETSTREAM_NO_WINDOW=1", "CRICKETSTREAM_APP_PORT=0")

	stop := make(chan struct{})
	t.Cleanup(func() { close(stop) })
	partsDir := filepath.Join(app, "received")
	os.MkdirAll(partsDir, 0o755)
	go func() { // the receiver, again after each stream ends
		for n := 1; ; n++ {
			select {
			case <-stop:
				return
			default:
			}
			cmd := exec.Command(ff, "-hide_banner", "-loglevel", "error", "-y", "-listen", "1", "-i", fmt.Sprintf("rtmp://127.0.0.1:%d/live/test", sink),
				"-c", "copy", "-f", "flv", filepath.Join(partsDir, fmt.Sprintf("part%02d.flv", n)))
			cmd.Start()
			done := make(chan struct{})
			go func() { cmd.Wait(); close(done) }()
			select {
			case <-stop:
				cmd.Process.Kill()
				<-done
				return
			case <-done:
			}
		}
	}()
	received := func() int64 {
		var n int64
		parts, _ := filepath.Glob(filepath.Join(partsDir, "part*.flv"))
		for _, p := range parts {
			if fi, err := os.Stat(p); err == nil {
				n += fi.Size()
			}
		}
		return n
	}

	// ── The app, and match day started from its page ──
	log := &syncBuf{}
	appCmd := exec.Command(exe)
	appCmd.Dir, appCmd.Env = app, env
	appCmd.Stdout, appCmd.Stderr = log, log
	if err := appCmd.Start(); err != nil {
		t.Fatal(err)
	}
	appDone := make(chan struct{})
	go func() { appCmd.Wait(); close(appDone) }()
	t.Cleanup(func() {
		select {
		case <-appDone:
		default:
			appCmd.Process.Kill()
		}
		exec.Command("taskkill", "/F", "/IM", "CricketStream-bench.exe").Run()
	})
	waitLog := func(re string, d time.Duration) []string {
		t.Helper()
		rx := regexp.MustCompile(re)
		for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
			if m := rx.FindStringSubmatch(log.String()); m != nil {
				return m
			}
		}
		t.Fatalf("no %q after %v\n%s", re, d, log.String())
		return nil
	}
	pageURL := waitLog(`app page (http://127\.0\.0\.1:\d+)/`, 30*time.Second)[1]
	client := &http.Client{Timeout: 15 * time.Second}
	do := func(method, url string, body any, hdr map[string]string) (int, []byte) {
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, url, rd)
		req.Header.Set("Content-Type", "application/json")
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		r, err := client.Do(req)
		if err != nil {
			return 0, []byte(err.Error())
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return r.StatusCode, b
	}
	_, page := do("GET", pageURL+"/", nil, nil)
	km := regexp.MustCompile(`name="app-key" content="([0-9a-f]{32})"`).FindSubmatch(page)
	if km == nil {
		t.Fatal("no app key on the page")
	}
	appHdr := map[string]string{"X-App-Key": string(km[1]), "Origin": pageURL}
	go func() { // a question nobody's there for is answered no
		for {
			select {
			case <-stop:
				return
			case <-time.After(2 * time.Second):
			}
			_, b := do("GET", pageURL+"/api/status", nil, appHdr)
			var st map[string]any
			json.Unmarshal(b, &st)
			if q, _ := st["question"].(map[string]any); q != nil {
				do("POST", pageURL+"/api/answer", map[string]any{"id": q["id"], "yes": false, "text": ""}, appHdr)
			}
		}
	}()
	if st, b := do("POST", pageURL+"/api/start", map[string]any{"remote": false, "manual": false}, appHdr); st != 200 {
		t.Fatalf("start: %d %s", st, b)
	}
	waitLog(`Control panel: http://localhost:\d+/control`, 4*time.Minute)
	_, b := do("POST", base+"/login", map[string]any{"password": password}, nil)
	var login map[string]any
	json.Unmarshal(b, &login)
	token, _ := login["session_token"].(string)
	if token == "" {
		t.Fatalf("login: %s", b)
	}
	auth := map[string]string{"Authorization": "Bearer " + token}

	cfg, _ := ini.Load(cfgPath)
	target := obsws.Target{Host: "localhost", Port: obs.WSPort, Password: cfg.Get("OBS", "obs_password", "")}
	askOBS := func(typ string, data any) (map[string]any, error) {
		c, err := obsws.Dial(target, 5*time.Second)
		if err != nil {
			return nil, err
		}
		defer c.Close()
		r, err := c.Request(typ, data)
		if err != nil {
			return nil, err
		}
		if !r.OK {
			return nil, fmt.Errorf("%d %s", r.Code, r.Comment)
		}
		return r.Data, nil
	}
	tryOBS := func(typ string, data any) (map[string]any, bool) {
		d, err := askOBS(typ, data)
		return d, err == nil
	}
	mustOBS := func(typ string, data any) map[string]any {
		t.Helper()
		d, err := askOBS(typ, data)
		if err != nil {
			t.Fatalf("OBS refused %s: %v", typ, err)
		}
		return d
	}
	for end := time.Now().Add(10 * time.Minute); ; time.Sleep(3 * time.Second) {
		if _, ok := tryOBS("GetSceneList", nil); ok {
			break
		}
		if time.Now().After(end) {
			t.Fatal("OBS's WebSocket never answered")
		}
	}
	if v, ok := tryOBS("GetVideoSettings", nil); ok {
		t.Logf("OBS video: %vx%v at %v/%v fps", v["outputWidth"], v["outputHeight"], v["fpsNumerator"], v["fpsDenominator"])
	}

	// ── Two cameras in every scene, as CricketStream adds them (GPU decode) ──
	scenes := names(mustOBS("GetSceneList", nil)["scenes"], "sceneName")
	if !has(scenes, "Main-Bowler") {
		mustOBS("CreateScene", map[string]any{"sceneName": "Main-Bowler"})
		mustOBS("CreateSceneItem", map[string]any{"sceneName": "Main-Bowler", "sourceName": "Overlay", "sceneItemEnabled": true})
	}
	// The portable copy keeps its scenes between runs: an earlier run's cameras (this test's or
	// the fault test's) would make CreateInput refuse.
	camNames := []string{"Cricket Camera", "Bowler End Camera", "Extra Camera 1", "Extra Camera 2", "Commentary"}
	for _, sc := range names(mustOBS("GetSceneList", nil)["scenes"], "sceneName") {
		l, _ := mustOBS("GetSceneItemList", map[string]any{"sceneName": sc})["sceneItems"].([]any)
		for _, it := range l {
			if m := it.(map[string]any); has(camNames, fmt.Sprint(m["sourceName"])) {
				mustOBS("RemoveSceneItem", map[string]any{"sceneName": sc, "sceneItemId": m["sceneItemId"]})
			}
		}
	}
	for _, n := range camNames {
		tryOBS("RemoveInput", map[string]any{"inputName": n})
	}
	for i := 0; i < 40; i++ {
		in := names(mustOBS("GetInputList", nil)["inputs"], "inputName")
		left := false
		for _, n := range camNames {
			left = left || has(in, n)
		}
		if !left {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	camSettings := map[string]any{"local_file": clip, "is_local_file": true, "looping": true, "hw_decode": true, "restart_on_activate": true}
	fit := func(scene string, id any, x, y, w, h float64) {
		mustOBS("SetSceneItemTransform", map[string]any{"sceneName": scene, "sceneItemId": id, "sceneItemTransform": map[string]any{
			"positionX": x, "positionY": y, "boundsType": "OBS_BOUNDS_SCALE_INNER", "boundsWidth": w, "boundsHeight": h, "boundsAlignment": 0, "alignment": 5}})
	}
	for _, cam := range []struct{ name, home string }{{"Cricket Camera", "Main"}, {"Bowler End Camera", "Main-Bowler"}} {
		made := mustOBS("CreateInput", map[string]any{"sceneName": cam.home, "inputName": cam.name, "inputKind": "ffmpeg_source",
			"inputSettings": camSettings, "sceneItemEnabled": true})
		mustOBS("SetSceneItemIndex", map[string]any{"sceneName": cam.home, "sceneItemId": made["sceneItemId"], "sceneItemIndex": 0})
		fit(cam.home, made["sceneItemId"], 0, 0, 1920, 1080)
		for _, sc := range []string{"Main", "Main-Bowler", "Replay"} {
			if sc != cam.home {
				it := mustOBS("CreateSceneItem", map[string]any{"sceneName": sc, "sourceName": cam.name, "sceneItemEnabled": true})
				mustOBS("SetSceneItemIndex", map[string]any{"sceneName": sc, "sceneItemId": it["sceneItemId"], "sceneItemIndex": 0})
				fit(sc, it["sceneItemId"], 0, 0, 1920, 1080)
			}
		}
	}
	mustOBS("SetStreamServiceSettings", map[string]any{"streamServiceType": "rtmp_custom",
		"streamServiceSettings": map[string]any{"server": fmt.Sprintf("rtmp://127.0.0.1:%d/live", sink), "key": "test"}})
	if st, b := do("POST", base+"/state", map[string]any{"replay_enabled": true, "graphics_camera_auto_cut": true, "backup_recording": true,
		"graphics_win_predictor": true, "graphics_club_milestones": true}, auth); st != 200 {
		t.Fatalf("state: %d %s", st, b)
	}
	sim := exec.Command(exe, "simulate", "--scenario", "full", "--overs", "50", "--ball-seconds", "6", "--configure", "--seed", "11")
	sim.Dir, sim.Env = app, env
	sim.Stdout, sim.Stderr = log, log
	if err := sim.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sim.Process.Kill(); sim.Wait() })
	if st, b := do("POST", base+"/checklist/action", map[string]any{"action": "go_live"}, auth); st != 200 || !strings.Contains(string(b), `"ok":true`) {
		t.Fatalf("go live: %d %s", st, b)
	}
	for end := time.Now().Add(time.Minute); ; time.Sleep(time.Second) {
		if d, ok := tryOBS("GetStreamStatus", nil); ok && d["outputActive"] == true {
			break
		}
		if time.Now().After(end) {
			t.Fatal("the stream never started")
		}
	}
	time.Sleep(30 * time.Second) // let the replay buffer, recording and first replays settle

	// ── The extra load ──
	var burners []*exec.Cmd
	burn := func(n int) { // n single-threaded software encodes, flat out, at normal priority
		for i := 0; i < n; i++ {
			c := exec.Command(ff, "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=s=1280x720:r=30,noise=alls=10:allf=t",
				"-c:v", "libx264", "-preset", "medium", "-threads", "1", "-f", "null", "-")
			if err := c.Start(); err == nil {
				burners = append(burners, c)
			}
		}
	}
	unburn := func() {
		for _, c := range burners {
			c.Process.Kill()
			c.Wait()
		}
		burners = nil
	}
	t.Cleanup(unburn)
	extraCams := func() {
		for i, pos := range [][2]float64{{1340, 40}, {1340, 380}} {
			name := fmt.Sprintf("Extra Camera %d", i+1)
			made := mustOBS("CreateInput", map[string]any{"sceneName": "Main", "inputName": name, "inputKind": "ffmpeg_source",
				"inputSettings": camSettings, "sceneItemEnabled": true})
			fit("Main", made["sceneItemId"], pos[0], pos[1], 540, 304)
		}
	}

	measure := func(name string) benchStage {
		mustOBS("SetCurrentProgramScene", map[string]any{"sceneName": "Main"})
		s0, _ := tryOBS("GetStats", nil)
		o0, _ := tryOBS("GetStreamStatus", nil)
		b0, t0 := received(), time.Now()
		var counters map[string]any
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, err := exec.Command("powershell", "-NoProfile", "-Command", "& {"+benchCountersPS+"}", fmt.Sprint(int(stageLen.Seconds())-10)).Output()
			if err == nil {
				json.Unmarshal(bytes.TrimSpace(out), &counters)
			}
		}()
		var obsCPU, fps, renderMs float64
		var n float64
		for end := t0.Add(stageLen); time.Now().Before(end); time.Sleep(5 * time.Second) {
			if s, ok := tryOBS("GetStats", nil); ok {
				obsCPU += num(s, "cpuUsage")
				fps += num(s, "activeFps")
				renderMs += num(s, "averageFrameRenderTime")
				n++
			}
		}
		wg.Wait()
		s1, _ := tryOBS("GetStats", nil)
		o1, _ := tryOBS("GetStreamStatus", nil)
		secs := time.Since(t0).Seconds()
		pct := func(skip, total string, a, b map[string]any) float64 {
			dt := num(b, total) - num(a, total)
			if dt <= 0 {
				return 0
			}
			return 100 * (num(b, skip) - num(a, skip)) / dt
		}
		r := benchStage{Name: name, Seconds: secs, ReceivedKbps: float64(received()-b0) * 8 / 1000 / secs,
			RenderMissed:  pct("renderSkippedFrames", "renderTotalFrames", s0, s1),
			EncodeMissed:  pct("outputSkippedFrames", "outputTotalFrames", s0, s1),
			StreamDropped: pct("outputSkippedFrames", "outputTotalFrames", o0, o1), GPU: map[string]float64{}}
		if n > 0 {
			r.OBSCPU, r.ActiveFPS, r.FrameRenderMs = obsCPU/n, fps/n, renderMs/n
		}
		if counters != nil {
			r.SystemCPU = num(counters, "cpu")
			if g, ok := counters["gpu"].(map[string]any); ok {
				for k, v := range g {
					f, _ := v.(float64)
					r.GPU[k] = f
				}
			}
		}
		_, hb := do("GET", base+"/health", nil, nil)
		var h map[string]any
		json.Unmarshal(hb, &h)
		if th, ok := h["thermal"].(map[string]any); ok {
			r.SpeedLimit = num(th, "speed_limit_pct")
		}
		gpu := []string{}
		for k, v := range r.GPU {
			if v >= 0.5 {
				gpu = append(gpu, fmt.Sprintf("%s %.0f%%", k, v))
			}
		}
		t.Logf("BENCH %-34s %5.0f kbps received, %4.1f fps, render %5.2f ms, missed: render %.2f%% encode %.2f%% stream %.2f%% | CPU %3.0f%% (OBS %3.0f%%) | GPU %s | speed limit %.0f%%",
			name, r.ReceivedKbps, r.ActiveFPS, r.FrameRenderMs, r.RenderMissed, r.EncodeMissed, r.StreamDropped,
			r.SystemCPU, r.OBSCPU, strings.Join(gpu, ", "), r.SpeedLimit)
		return r
	}

	threads := runtime.NumCPU()
	t.Logf("machine: %d logical processors", threads)
	var results []benchStage
	results = append(results, measure("1 match day, 2 cameras"))
	extraCams()
	results = append(results, measure("2 four cameras"))
	burn(threads / 2)
	results = append(results, measure(fmt.Sprintf("3 four cameras + %d busy threads", threads/2)))
	unburn()
	burn(threads)
	results = append(results, measure(fmt.Sprintf("4 four cameras + %d busy threads", threads)))
	unburn()

	if out := os.Getenv("CRICKETSTREAM_BENCH_OUT"); out != "" {
		os.MkdirAll(out, 0o755)
		b, _ := json.MarshalIndent(map[string]any{"threads": threads, "stage_seconds": stageLen.Seconds(), "stages": results}, "", "  ")
		os.WriteFile(filepath.Join(out, "bench.json"), b, 0o644)
		os.WriteFile(filepath.Join(out, "app-output.log"), []byte(log.String()), 0o644)
	}
	do("POST", base+"/checklist/action", map[string]any{"action": "stop_stream"}, auth)
	// Match day itself: what anyone would accept on air.
	if r := results[0]; r.RenderMissed > 1 || r.EncodeMissed > 1 || r.StreamDropped > 1 {
		t.Errorf("match day with two cameras missed frames: render %.2f%%, encode %.2f%%, stream %.2f%%", r.RenderMissed, r.EncodeMissed, r.StreamDropped)
	}
}
