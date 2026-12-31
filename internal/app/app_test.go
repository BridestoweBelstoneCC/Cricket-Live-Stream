package app

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cricketstream/internal/agent"
	"cricketstream/internal/assets"
	"cricketstream/internal/bridge"
	"cricketstream/internal/browser"
	"cricketstream/internal/console"
	"cricketstream/internal/launcher"
	"cricketstream/internal/obs"
	"cricketstream/internal/obsws"
	"cricketstream/internal/server"
)

type M = map[string]any

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

// agentTestPort is a free port below the range the system hands out by itself. The agent listens
// well after this and again on a new folder, and from freePort's range a connection's own
// source port could take it in between ("port is in use": 1 in about 3000 runs on a busy Linux).
func agentTestPort(t *testing.T) int {
	t.Helper()
	for range 100 {
		p := 20000 + rand.IntN(10000)
		if ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p)); err == nil {
			ln.Close()
			return p
		}
	}
	t.Fatal("no free port for the agent")
	return 0
}

// testApp is the app's page and API on a test server, in a folder of its own: nothing
// opens, nothing reaches this machine's home folder, NV Play or OBS.
type testApp struct {
	*App
	t   *testing.T
	srv *httptest.Server
	dir string
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()
	dir := t.TempDir()
	saved := assets.Dir()
	assets.SetDir(dir)
	t.Cleanup(func() {
		discordSends.Wait() // an alert still being sent reads config.ini from this folder
		assets.SetDir(saved)
	})
	// Never this machine's OBS: a test that says OBS is open would otherwise ask the real
	// one whether it's streaming.
	sout, send, sserv := obsOutputs, endOBSOutputs, serverEndStream
	obsOutputs = func() (bool, bool, bool) { return false, false, false }
	endOBSOutputs = func() error { return nil }
	serverEndStream = func(string, string) bool { return false }
	t.Cleanup(func() { obsOutputs, endOBSOutputs, serverEndStream = sout, send, sserv })
	home := filepath.Join(dir, "home")
	os.MkdirAll(home, 0o755)
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	t.Setenv("CRICKETSTREAM_NO_BROWSER", "1")
	t.Setenv("CRICKETSTREAM_NO_PAUSE", "")
	portable := filepath.Join(dir, "obs-portable")
	os.MkdirAll(portable, 0o755)
	os.WriteFile(filepath.Join(portable, "obs_portable_mode.txt"), nil, 0o644)
	t.Setenv(obs.PortableEnv, portable)
	t.Setenv(obsws.WSPortEnv, fmt.Sprint(freePort(t)))
	savedOpen, savedFolder := browser.Open, browser.OpenFolder
	browser.Open = func(string) error { return nil }
	browser.OpenFolder = func(string) error { return nil }
	savedLaunch, savedAlready, savedAgent := runLauncher, alreadyRunning, agentOptions
	alreadyRunning = func() bool { return false }
	agentOptions = agent.Options{Port: agentTestPort(t), DiscoveryPort: freePort(t)}
	t.Cleanup(func() {
		browser.Open, browser.OpenFolder = savedOpen, savedFolder
		runLauncher, alreadyRunning, agentOptions = savedLaunch, savedAlready, savedAgent
	})

	a := &App{opts: Options{Headless: true}, key: randomKey(), log: &Log{}, ask: newAsker(), done: make(chan struct{})}
	srv := httptest.NewServer(a)
	a.base = srv.URL
	ta := &testApp{App: a, t: t, srv: srv, dir: dir}
	console.SetUI(a.ask)
	t.Cleanup(func() {
		console.SetUI(nil)
		a.ask.close()
		a.stopAgent()
		a.stopBridge()
		srv.Close()
	})
	return ta
}

type reply struct {
	status int
	body   string
}

func (r reply) json(t *testing.T) M {
	t.Helper()
	var d M
	if err := json.Unmarshal([]byte(r.body), &d); err != nil {
		t.Fatalf("not JSON (%d): %s", r.status, r.body)
	}
	return d
}

func (ta *testApp) do(method, path string, body any, headers map[string]string) reply {
	ta.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, ta.srv.URL+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		if k == "Host" {
			req.Host = v
		} else {
			req.Header.Set(k, v)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		ta.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return reply{resp.StatusCode, string(b)}
}

// api is the page's own call: the key and its own origin.
func (ta *testApp) api(method, path string, body any) reply {
	ta.t.Helper()
	return ta.do(method, "/api/"+path, body, map[string]string{"X-App-Key": ta.key, "Origin": ta.srv.URL})
}

func (ta *testApp) status() M {
	ta.t.Helper()
	return ta.api("GET", "status", nil).json(ta.t)
}

func (ta *testApp) saveSetup(v M) reply {
	ta.t.Helper()
	return ta.do("POST", "/setup/save", v, map[string]string{"Origin": ta.srv.URL, "X-App-Key": ta.key})
}

// waitFor polls the page's status until ok, as the page does.
func (ta *testApp) waitFor(what string, ok func(M) bool) M {
	ta.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		st := ta.status()
		if ok(st) {
			return st
		}
		if time.Now().After(deadline) {
			ta.t.Fatalf("waiting for %s; last status: %v", what, st)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func phaseIs(p string) func(M) bool { return func(st M) bool { return st["phase"] == p } }

// ── The page and who may drive it ──

func TestPageCarriesItsKeyAndOnlyThePageCanDriveTheApp(t *testing.T) {
	ta := newTestApp(t)
	page := ta.do("GET", "/", nil, nil)
	if page.status != 200 || !strings.Contains(page.body, `content="`+ta.key+`"`) {
		t.Fatalf("page %d without its key", page.status)
	}
	if !strings.Contains(page.body, "Which computer is this?") && !strings.Contains(page.body, "which computer is this?") {
		t.Error("no welcome question on the page")
	}
	if r := ta.do("GET", "/api/status", nil, nil); r.status != 403 {
		t.Errorf("status without the key: %d", r.status)
	}
	if r := ta.do("GET", "/api/status", nil, map[string]string{"X-App-Key": "0123"}); r.status != 403 {
		t.Errorf("status with a wrong key: %d", r.status)
	}
	// Another website can't post to it, even holding the key...
	if r := ta.do("POST", "/api/close", M{}, map[string]string{"X-App-Key": ta.key, "Origin": "http://evil.example"}); r.status != 403 {
		t.Errorf("cross-origin close: %d", r.status)
	}
	// ...or reach it under another name (DNS rebinding).
	if r := ta.do("GET", "/", nil, map[string]string{"Host": "evil.example"}); r.status != http.StatusMisdirectedRequest {
		t.Errorf("rebound host: %d", r.status)
	}
	if r := ta.do("POST", "/setup/save", M{"role": "scorer"}, map[string]string{"Origin": "http://evil.example"}); r.status != 403 {
		t.Errorf("cross-origin setup save: %d", r.status)
	}
	// The review's S8: no Origin header at all (a program on this computer) but no key
	// either — never the export with every password in it.
	for _, p := range []string{"/setup/save", "/setup/export", "/setup/import"} {
		if r := ta.do("POST", p, M{"secrets": true}, nil); r.status != 403 {
			t.Errorf("%s with no key: %d", p, r.status)
		}
	}
	if page := ta.do("GET", "/setup", nil, nil); !strings.Contains(page.body, `name="app-key" content="`+ta.key+`"`) {
		t.Error("the setup page in the window has no key")
	}
	// "Origin: null" is a sandboxed iframe or a file:// page — any website can make one.
	for _, p := range []string{"/setup/save", "/setup/import"} {
		if r := ta.do("POST", p, M{"role": "scorer"}, map[string]string{"Origin": "null"}); r.status != 403 {
			t.Errorf("%s from Origin: null: %d", p, r.status)
		}
	}
	if _, err := os.Stat(filepath.Join(ta.dir, "config.ini")); err == nil {
		t.Error("a refused save wrote config.ini")
	}
	// The brand mark and the setup page's preview are served; nothing outside brand/ is.
	if r := ta.do("GET", "/brand/mark-transparent.png", nil, nil); r.status != 200 {
		t.Errorf("brand mark: %d", r.status)
	}
	if r := ta.do("GET", "/brand/../config.example.ini.png", nil, nil); r.status == 200 {
		t.Error("served a path outside brand/")
	}
	// Every picture of NV Play's settings the scorer's how-to shows is there; nothing
	// outside that folder is.
	for _, m := range regexp.MustCompile(`src="(/guide/nvplay/[^"]+)"`).FindAllStringSubmatch(pageHTML, -1) {
		if r := ta.do("GET", m[1], nil, nil); r.status != 200 || !strings.HasPrefix(r.body, "\x89PNG") {
			t.Errorf("%s: %d", m[1], r.status)
		}
	}
	if !strings.Contains(pageHTML, "/guide/nvplay/") {
		t.Error("the scorer's how-to has no pictures")
	}
	if r := ta.do("GET", "/guide/nvplay/..%2F..%2Fconfig.example.ini.png", nil, nil); r.status == 200 {
		t.Error("served a path outside the guide's pictures")
	}
	if r := ta.do("GET", "/setup?app=1&role=scorer", nil, nil); r.status != 200 || !strings.Contains(r.body, "csApp") {
		t.Errorf("setup page in the window: %d", r.status)
	}
	if r := ta.do("GET", "/overlay?preview=1", nil, nil); r.status != 200 {
		t.Errorf("stream preview: %d", r.status)
	}
	if st := ta.status(); st["phase"] != "" && st["phase"] != phWelcome {
		t.Errorf("phase %v before anything started", st["phase"])
	}
}

// ── First run: which computer is this? ──

func TestFirstRunAsTheScorersLaptopSharesTheScoreInTheWindow(t *testing.T) {
	ta := newTestApp(t)
	ta.enterRole("")
	if st := ta.status(); st["phase"] != phWelcome {
		t.Fatalf("first run phase %v", st["phase"])
	}
	nv := filepath.Join(ta.dir, "nv", "Output")
	os.MkdirAll(nv, 0o755)
	os.WriteFile(filepath.Join(nv, "nvplay-scoreboard1.xml"), []byte("<x/>"), 0o644)

	r := ta.saveSetup(M{"role": "scorer", "pcs_folder": nv})
	d := r.json(t)
	if r.status != 200 || d["ok"] != true || d["next"] != "/" {
		t.Fatalf("save: %d %v", r.status, d)
	}
	st := ta.waitFor("the agent", func(st M) bool { a, _ := st["agent"].(M); return a != nil && a["running"] == true })
	a := st["agent"].(M)
	if a["folder"] != nv || a["health"] != "live" || a["file"] != "nvplay-scoreboard1.xml" {
		t.Errorf("agent status %v", a)
	}
	// It's really serving: the streaming laptop collects the file, and the window says so.
	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/pcs", agentOptions.Port))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	st = ta.waitFor("the collection", func(st M) bool { a, _ := st["agent"].(M); return a["collected"] != nil && a["collected"].(float64) > 0 })
	if st["agent"].(M)["client"] != "127.0.0.1" {
		t.Errorf("client %v", st["agent"].(M)["client"])
	}

	// Choosing another folder: a bad one is refused, a good one restarts the sharing on it.
	if r := ta.api("POST", "agent/folder", M{"folder": filepath.Join(ta.dir, "nope")}); r.status != 400 {
		t.Errorf("missing folder: %d", r.status)
	}
	other := filepath.Join(ta.dir, "other")
	os.MkdirAll(other, 0o755)
	if r := ta.api("POST", "agent/folder", M{"folder": `"` + other + `"`}); r.status != 200 {
		t.Fatalf("other folder: %d %s", r.status, r.body)
	}
	if got := agent.LoadSavedFolder(); got != other {
		t.Errorf("remembered %q", got)
	}
	a = ta.status()["agent"].(M)
	if a["folder"] != other || a["running"] != true || a["file"] != "" {
		t.Errorf("after the change: %v", a)
	}

	// Closing asks first (the scorer would stop sharing), then stops and closes.
	if ta.closeRequested() {
		t.Fatal("closed without asking while sharing")
	}
	ta.api("POST", "stop", M{})
	ta.waitFor("sharing stopped", func(st M) bool { return st["agent"].(M)["running"] == false })
	if r := ta.api("POST", "close", M{}); r.status != 200 {
		t.Errorf("close: %d", r.status)
	}
	select {
	case <-ta.done:
	case <-time.After(5 * time.Second):
		t.Fatal("the app didn't close")
	}
	if agentAnswers() {
		t.Error("still sharing after close")
	}
}

// agentAnswers is whether the agent itself is on its port, not whatever else may have been
// given the port since it was freed.
func agentAnswers() bool {
	c := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 2 * time.Second}
	resp, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/ping", agentOptions.Port))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var d M
	json.NewDecoder(resp.Body).Decode(&d)
	return d["service"] == agent.ServiceName
}

// newSharingApp is a scorer's laptop that's sharing, with stopRunningAgent free to be swapped.
func newSharingApp(t *testing.T) *testApp {
	t.Helper()
	ta := newTestApp(t)
	ta.enterRole("")
	nv := filepath.Join(ta.dir, "nv", "Output")
	os.MkdirAll(nv, 0o755)
	os.WriteFile(filepath.Join(nv, "nvplay-scoreboard1.xml"), []byte("<x/>"), 0o644)
	if r := ta.saveSetup(M{"role": "scorer", "pcs_folder": nv}); r.status != 200 {
		t.Fatalf("save: %d %s", r.status, r.body)
	}
	ta.waitFor("the agent", func(st M) bool { a, _ := st["agent"].(M); return a != nil && a["running"] == true })

	saved := stopRunningAgent
	t.Cleanup(func() { stopRunningAgent = saved })
	return ta
}

// Stopping the sharing takes a moment, and until it's done the window mustn't say it has, or
// close with the scorer's file still being served.
func TestSlowStopStillStopsTheSharingBeforeSayingSo(t *testing.T) {
	ta := newSharingApp(t)
	stopRunningAgent = func(r *agent.Running) {
		time.Sleep(300 * time.Millisecond)
		r.Stop()
	}
	ta.api("POST", "stop", M{})
	ta.waitFor("sharing stopped", func(st M) bool { return st["agent"].(M)["running"] == false })
	if agentAnswers() {
		t.Error("the window says stopped while the agent is still sharing")
	}
}

// Close during a slow stop: the app waits for it rather than leaving it to finish after.
func TestCloseWaitsForASlowStop(t *testing.T) {
	ta := newSharingApp(t)
	entered := make(chan struct{})
	var once sync.Once
	stopRunningAgent = func(r *agent.Running) {
		once.Do(func() { close(entered) })
		time.Sleep(300 * time.Millisecond)
		r.Stop()
	}
	ta.api("POST", "stop", M{})
	<-entered
	if r := ta.api("POST", "close", M{}); r.status != 200 {
		t.Fatalf("close: %d", r.status)
	}
	select {
	case <-ta.done:
	case <-time.After(5 * time.Second):
		t.Fatal("the app didn't close")
	}
	if agentAnswers() {
		t.Error("closed with the agent still sharing")
	}
}

// No folder found: the window asks for one (never a console prompt), and the setup's
// folder is used when it exists.
func TestScorersLaptopWithoutAFolderAsksForOne(t *testing.T) {
	ta := newTestApp(t)
	if r := ta.saveSetup(M{"role": "scorer", "pcs_folder": ""}); r.status != 200 {
		t.Fatalf("save: %d %s", r.status, r.body)
	}
	a := ta.status()["agent"].(M)
	if a["need_folder"] != true || a["running"] != false {
		t.Fatalf("expected to ask for a folder: %v", a)
	}
	if ta.ask.Current() != nil {
		t.Error("asked a console-style question instead of showing the folder box")
	}
	nv := filepath.Join(ta.dir, "Output")
	os.MkdirAll(nv, 0o755)
	if r := ta.api("POST", "agent/folder", M{"folder": nv}); r.status != 200 {
		t.Fatalf("choose: %d", r.status)
	}
	if a := ta.status()["agent"].(M); a["running"] != true || a["need_folder"] != false {
		t.Errorf("after choosing: %v", a)
	}
}

func TestBridgeMachineShowsItsAddressAndToken(t *testing.T) {
	ta := newTestApp(t)
	nv := filepath.Join(ta.dir, "Output")
	os.MkdirAll(nv, 0o755)
	os.WriteFile(filepath.Join(nv, "nvplay-scoreboard1.xml"), []byte("<x/>"), 0o644)
	port := freePort(t)
	r := ta.saveSetup(M{"role": "bridge", "pcs_folder": nv, "bridge_port": port})
	if r.status != 200 {
		t.Fatalf("save: %d %s", r.status, r.body)
	}
	b := ta.waitFor("the bridge", func(st M) bool { b, _ := st["bridge"].(M); return b != nil && b["running"] == true })["bridge"].(M)
	token, _ := b["token"].(string)
	if len(token) != 32 || b["folder_ok"] != true || !strings.HasSuffix(b["url"].(string), fmt.Sprintf(":%d", port)) {
		t.Fatalf("bridge status %v", b)
	}
	req, _ := http.NewRequest("GET", fmt.Sprintf("http://127.0.0.1:%d/pcs/latest", port), nil)
	req.Header.Set("X-Bridge-Token", token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	// A wrong token isn't counted as the streaming laptop collecting it.
	req.Header.Set("X-Bridge-Token", "wrong")
	if resp, err := http.DefaultClient.Do(req); err == nil {
		resp.Body.Close()
	}
	b = ta.status()["bridge"].(M)
	if b["collected"] != float64(1) {
		t.Errorf("collected %v", b["collected"])
	}
	if c, ok := bridge.Load(); !ok || c.Token != token {
		t.Error("token not saved in bridge_config.ini")
	}
}

// ── The streaming laptop ──

// "A practice match" on the home page reaches match day as the practice, not manual.
func TestPracticeChoiceReachesMatchDay(t *testing.T) {
	ta := newTestApp(t)
	got := make(chan launcher.Options, 1)
	runLauncher = func(o launcher.Options) int {
		got <- o
		o.OpenPanel("http://127.0.0.1:5000/control", "")
		<-o.Interrupt
		return 0
	}
	if r := ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242"}); r.status != 200 {
		t.Fatalf("save: %d %s", r.status, r.body)
	}
	if r := ta.api("POST", "start", M{"remote": false, "manual": false, "practice": true}); r.status != 200 {
		t.Fatalf("start: %d %s", r.status, r.body)
	}
	o := <-got
	if !o.Practice || (o.Manual != nil && *o.Manual) {
		t.Errorf("practice=%v manual=%v", o.Practice, o.Manual)
	}
	ta.waitFor("the panel", phaseIs(phRunning))
	ta.stop()
	ta.waitFor("stopped", phaseIs(phStopped))
}

// Match day in the window: the two questions answered by the page, the launcher's own
// questions shown in the window, the panel shown once the server is up, and stopping.
// Every test's match day ends in a copy that outlives it: none may touch the real one.
var copiesAway atomic.Int32

func init() { copyBackupsAway = func() error { copiesAway.Add(1); return nil } }

func TestMatchDayInTheWindow(t *testing.T) {
	ta := newTestApp(t)
	copied := copiesAway.Load()
	undo, _ := ta.log.capture() // what Run does: everything printed reaches the window's log
	defer undo()
	var got launcher.Options
	ran := make(chan struct{})
	runLauncher = func(o launcher.Options) int {
		got = o
		close(ran)
		fmt.Println("  ✓ Club: Test Town CC")
		o.OpenPanel("http://127.0.0.1:5000/control", "tok")
		<-o.Interrupt // the operator stops match day
		if yes, ok := console.Confirm("Generate an AI match report for this game?", false); ok && yes {
			fmt.Println("  Saved to: match_report_today.txt")
		}
		return 0
	}
	if r := ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242"}); r.status != 200 {
		t.Fatalf("save: %d %s", r.status, r.body)
	}
	st := ta.status()
	if st["phase"] != phHome || st["home"].(M)["club"] != "Test Town CC" {
		t.Fatalf("home: %v %v", st["phase"], st["home"])
	}
	if r := ta.api("POST", "start", M{"remote": true, "manual": false}); r.status != 200 {
		t.Fatalf("start: %d %s", r.status, r.body)
	}
	<-ran
	if got.Remote == nil || !*got.Remote || got.Manual == nil || *got.Manual {
		t.Errorf("the page's answers didn't reach the launcher: %v %v", got.Remote, got.Manual)
	}
	st = ta.waitFor("the panel", phaseIs(phRunning))
	if st["panel_url"] != "http://127.0.0.1:5000/control" {
		t.Errorf("panel %v", st["panel_url"])
	}
	if r := ta.api("POST", "start", M{}); r.status != 409 {
		t.Errorf("second start: %d", r.status)
	}
	// Settings while running belong to the running server (applied live), not setup.
	if r := ta.saveSetup(M{"role": "streaming", "name": "X", "pc_id": "1"}); r.status != 409 {
		t.Errorf("setup save while running: %d", r.status)
	}
	if r := ta.api("POST", "close", M{}); r.status != 409 {
		t.Errorf("close while running: %d", r.status)
	}
	if ta.closeRequested() {
		t.Error("the close button closed a running match day without asking")
	}

	// Stop: the launcher's report question comes up in the window.
	ta.api("POST", "stop", M{})
	st = ta.waitFor("the report question", func(st M) bool { return st["question"] != nil })
	q := st["question"].(M)
	if q["kind"] != "confirm" || !strings.Contains(q["text"].(string), "match report") || q["default"] != nil && q["default"] != false {
		t.Fatalf("question %v", q)
	}
	if r := ta.api("POST", "answer", M{"id": q["id"], "yes": true}); r.status != 200 {
		t.Fatalf("answer: %d %s", r.status, r.body)
	}
	if r := ta.api("POST", "answer", M{"id": q["id"], "yes": true}); r.status != 409 {
		t.Errorf("answered twice: %d", r.status)
	}
	// Printed lines reach the log through a pipe: on a slow machine the phase can change
	// a moment before the last of them arrive, so wait for those too.
	logText := func(st M) string {
		var lines []string
		for _, l := range st["log"].([]any) {
			lines = append(lines, l.(M)["t"].(string))
		}
		return strings.Join(lines, "\n")
	}
	st = ta.waitFor("match day over", func(st M) bool {
		return phaseIs(phStopped)(st) && strings.Contains(logText(st), "Match day is over")
	})
	for i := 0; copiesAway.Load() == copied; i++ { // the match just played, in the second copy
		if i > 200 {
			t.Fatal("the backups weren't copied after match day")
		}
		time.Sleep(10 * time.Millisecond)
	}
	all := logText(st)
	for _, want := range []string{"Club: Test Town CC", "Saved to: match_report_today.txt", "Match day is over"} {
		if !strings.Contains(all, want) {
			t.Errorf("log missing %q:\n%s", want, all)
		}
	}
	if !ta.closeRequested() {
		t.Error("couldn't close once match day was over")
	}
}

// Closed while still getting ready (the launcher isn't listening for a stop yet): the
// window closes at once rather than waiting on it.
func TestClosingWhileGettingReadyDoesntWait(t *testing.T) {
	ta := newTestApp(t)
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })
	runLauncher = func(o launcher.Options) int { <-block; return 0 }
	ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242"})
	ta.api("POST", "start", M{})
	ta.waitFor("getting ready", phaseIs(phStarting))
	ta.api("POST", "stop", M{})
	select {
	case <-ta.done:
	case <-time.After(5 * time.Second):
		t.Fatal("didn't close")
	}
	start := time.Now()
	ta.finish()
	if time.Since(start) > 3*time.Second {
		t.Errorf("finish waited %v on a launcher that was abandoned", time.Since(start))
	}
}

// A copy already running match day on this laptop: the window offers its control panel.
func TestSecondCopyOnALaptopAlreadyRunningMatchDay(t *testing.T) {
	ta := newTestApp(t)
	alreadyRunning = func() bool { return true }
	ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242"})
	st := ta.status()
	if st["phase"] != phAlready || !strings.HasSuffix(st["panel_url"].(string), "/control") {
		t.Fatalf("%v %v", st["phase"], st["panel_url"])
	}
	if r := ta.api("POST", "start", M{}); r.status != 409 {
		t.Errorf("started a second match day: %d", r.status)
	}
	if !ta.closeRequested() {
		t.Error("couldn't close the second window")
	}
}

// ── Questions, the log, the window's own port ──

func TestQuestionsWaitForTheWindowAndTakeTheirDefaultsWhenItsGone(t *testing.T) {
	a := newAsker()
	shown := 0
	a.show = func() { shown++ }

	a.Problem("Port 5000 is in use", []string{"Another copy is running."})
	done := make(chan struct{})
	go func() { a.Pause(""); close(done) }()
	var q *question
	for q == nil {
		q = a.Current()
		time.Sleep(time.Millisecond)
	}
	if q.Kind != "pause" || q.Title != "Port 5000 is in use" || q.Button != "Close CricketStream" || len(q.Lines) != 1 {
		t.Errorf("fatal pause %+v", q)
	}
	if a.Answer(q.ID+1, answer{}) {
		t.Error("answered a question that isn't showing")
	}
	if !a.Answer(q.ID, answer{}) {
		t.Fatal("couldn't answer")
	}
	<-done
	if shown != 1 {
		t.Errorf("page brought up %d times", shown)
	}
	// The next pause has no problem attached.
	go a.Pause("Close OBS, then press Enter here (or just press Enter to carry on without it)...")
	for q = a.Current(); q == nil || q.Button == "Close CricketStream"; q = a.Current() {
		time.Sleep(time.Millisecond)
	}
	if q.Title != "" || q.Text != "Close OBS, then press Continue (or just press Continue to carry on without it)" {
		t.Errorf("pause %+v", q)
	}
	a.Answer(q.ID, answer{})

	// Input: the typed answer; Confirm: yes/no, or the default when dismissed.
	go func() {
		for a.Current() == nil || a.Current().Kind != "input" {
			time.Sleep(time.Millisecond)
		}
		a.Answer(a.Current().ID, answer{Text: `C:\NV`})
	}()
	if v, ok := a.Input("  Scoreboard output folder: "); v != `C:\NV` || !ok {
		t.Errorf("input %q %v", v, ok)
	}

	// The window closes: a question waiting gets its default, and so does every later one.
	res := make(chan [2]bool)
	go func() { y, ok := a.Confirm("Clear it?", true); res <- [2]bool{y, ok} }()
	for a.Current() == nil {
		time.Sleep(time.Millisecond)
	}
	a.close()
	if r := <-res; r != [2]bool{true, false} {
		t.Errorf("confirm after close: %v", r)
	}
	if y, ok := a.Confirm("Generate a report?", false); y || ok {
		t.Errorf("confirm with no window: %v %v", y, ok)
	}
}

func TestWindowWording(t *testing.T) {
	for in, want := range map[string]string{
		"":                                    "",
		"Press Enter to close this window...": "",
		"Close OBS, then press Enter here (or just press Enter to carry on without it)...": "Close OBS, then press Continue (or just press Continue to carry on without it)",
		"Plug the camera in.": "Plug the camera in.",
	} {
		if got := windowWording(in); got != want {
			t.Errorf("windowWording(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLogSplitsLinesAsTheyArrive(t *testing.T) {
	var echo bytes.Buffer
	l := &Log{echo: &echo}
	l.Write([]byte("  ✓ one\r\n  two"))
	l.Write([]byte(" halves\nprogress 10%\rprogress 100%\n"))
	got, next := l.Since(0)
	want := []string{"  ✓ one", "  two halves", "progress 100%"}
	if len(got) != len(want) || next != 3 {
		t.Fatalf("lines %v next %d", got, next)
	}
	for i, w := range want {
		if got[i].Text != w || got[i].N != i+1 {
			t.Errorf("line %d: %+v", i, got[i])
		}
	}
	if later, _ := l.Since(2); len(later) != 1 || later[0].Text != "progress 100%" {
		t.Errorf("since 2: %v", later)
	}
	if !strings.Contains(echo.String(), "two halves") {
		t.Error("the terminal copy lost text")
	}
	// It keeps the last logKeep lines, numbered on.
	for i := 0; i < logKeep+10; i++ {
		fmt.Fprintf(l, "line %d\n", i)
	}
	all, next := l.Since(0)
	if len(all) != logKeep || all[len(all)-1].N != next || all[0].N != next-logKeep+1 {
		t.Errorf("kept %d, first %d, last %d, next %d", len(all), all[0].N, all[len(all)-1].N, next)
	}
}

// Everything printed while the app runs — this process and the processes it starts —
// reaches the window's log and today's log file beside the app.
func TestCaptureReachesTheLogFile(t *testing.T) {
	dir := t.TempDir()
	saved := assets.Dir()
	assets.SetDir(dir)
	t.Cleanup(func() { assets.SetDir(saved) })
	l := &Log{}
	undo, err := l.capture()
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("  ✓ hello from the app")
	fmt.Fprintln(os.Stderr, "  ✗ and its errors")
	fmt.Print("no newline at the end")
	undo()
	lines, _ := l.Since(0)
	var texts []string
	for _, ln := range lines {
		texts = append(texts, ln.Text)
	}
	joined := strings.Join(texts, "|")
	for _, want := range []string{"hello from the app", "and its errors", "no newline at the end"} {
		if !strings.Contains(joined, want) {
			t.Errorf("window log missing %q: %s", want, joined)
		}
	}
	b, err := os.ReadFile(LogFile())
	if err != nil || !strings.Contains(string(b), "hello from the app") || !strings.Contains(string(b), "and its errors") {
		t.Errorf("log file: %v %q", err, b)
	}
	if !strings.HasPrefix(LogFile(), filepath.Join(dir, "logs")) {
		t.Errorf("log file outside the app folder: %s", LogFile())
	}
}

// The window logs the control panel in: on the panel's own origin only, and with a token that can't break out of the script.
func TestPanelLoginScript(t *testing.T) {
	s := panelLoginScript("http://127.0.0.1:5000/control", `a'b"</script>`)
	for _, want := range []string{`location.origin===a[0]`, `["http://127.0.0.1:5000",`,
		`"a'b\"\u003c/script\u003e"`} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s in %s", want, s)
		}
	}
}

// A second double-click finds the first window by its port and brings it forward; a port
// held by something else just means another port.
func TestSecondDoubleClickFindsTheFirstWindow(t *testing.T) {
	p := freePort(t)
	t.Setenv(AppPortEnv, fmt.Sprint(p))
	ln, err := listen()
	if err != nil {
		t.Fatal(err)
	}
	focused := make(chan struct{}, 1)
	a := &App{opts: Options{Headless: true}}
	a.base = "http://" + ln.Addr().String()
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/hello" && r.Method == "POST" {
			focused <- struct{}{}
		}
		a.ServeHTTP(w, r)
	})}
	go srv.Serve(ln)
	defer srv.Close()

	if _, err := listen(); err != errAlreadyOpen {
		t.Fatalf("second listen: %v", err)
	}
	focusRunningCopy()
	select {
	case <-focused:
	case <-time.After(3 * time.Second):
		t.Error("the first window wasn't asked to come forward")
	}

	// Something else on the port: any free one instead.
	other, _ := net.Listen("tcp", "127.0.0.1:0")
	defer other.Close()
	go http.Serve(other, http.NotFoundHandler())
	t.Setenv(AppPortEnv, fmt.Sprint(other.Addr().(*net.TCPAddr).Port))
	ln2, err := listen()
	if err != nil {
		t.Fatalf("with the port taken by something else: %v", err)
	}
	ln2.Close()
}

var keyPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

func TestKeysAreRandom(t *testing.T) {
	a, b := randomKey(), randomKey()
	if !keyPattern.MatchString(a) || a == b {
		t.Errorf("%q %q", a, b)
	}
}

// A newer release shows in the window; the same or an older one, a development build or
// no answer shows nothing.
func TestUpdateNotice(t *testing.T) {
	tag := "v3.1"
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if tag == "" {
			http.Error(w, "rate limited", 403)
			return
		}
		fmt.Fprintf(w, `{"tag_name": %q}`, tag)
	}))
	defer gh.Close()
	saved := releasesAPI
	releasesAPI = gh.URL
	t.Cleanup(func() { releasesAPI = saved })

	for _, c := range []struct {
		tag, have string
		want      any
	}{
		{"v3.1", "3.0.2", "3.1"},
		{"v3.1", "v3.1", nil},
		{"v3.0", "3.1", nil},
		{"v3.1", "", nil}, // development build
		{"", "3.0", nil},  // no answer
	} {
		tag = c.tag
		var u updateInfo
		u.check(c.have)
		st := u.status()
		var got any
		if st != nil {
			got = st["latest"]
			if st["url"] != strings.TrimSuffix(releasesPage, "/latest")+"/tag/"+c.tag {
				t.Errorf("url %v", st["url"])
			}
		}
		if got != c.want {
			t.Errorf("tag %q have %q: %v, want %v", c.tag, c.have, got, c.want)
		}
	}
}

func TestWindowTitleSaysWhatThisComputerIs(t *testing.T) {
	ta := newTestApp(t)
	if got := windowTitle(""); got != "CricketStream" {
		t.Error(got)
	}
	if got := windowTitle("scorer"); got != "CricketStream — Scorer's laptop" {
		t.Error(got)
	}
	ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242"})
	if got := windowTitle("streaming"); got != "CricketStream — Test Town CC" {
		t.Error(got)
	}
}

// The match-day screen only offers phones and tablets with a club password.
func TestHomeOffersPhonesOnlyWithAPassword(t *testing.T) {
	ta := newTestApp(t)
	ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242", "allow_remote": true})
	if h := ta.status()["home"].(M); h["password"] != false || h["remote"] != false {
		t.Errorf("without a password: %v", h)
	}
	ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242", "allow_remote": true, "club_password": "pw"})
	if h := ta.status()["home"].(M); h["password"] != true || h["remote"] != true {
		t.Errorf("with a password: %v", h)
	}
}

func TestScorersLaptopRefusesTheAppsOwnFolder(t *testing.T) {
	ta := newTestApp(t)
	ta.saveSetup(M{"role": "scorer", "pcs_folder": ""})
	r := ta.api("POST", "agent/folder", M{"folder": ta.dir})
	if r.status != 400 || !strings.Contains(r.body, "CricketStream's own folder") {
		t.Errorf("%d %s", r.status, r.body)
	}
}

// The pre-match check runs from the home screen, in the background, and its results come
// back in the status; once match day is on it's the control panel's, not the home screen's.
func TestPrecheckFromTheHomeScreen(t *testing.T) {
	ta := newTestApp(t)
	saved := runPrecheck
	t.Cleanup(func() { runPrecheck = saved })
	release := make(chan struct{})
	runPrecheck = func() map[string]any {
		<-release
		return map[string]any{"ok": false, "ran_at": "2026-10-18T10:00:00", "checks": []any{
			map[string]any{"id": "playcricket", "name": "PlayCricket", "status": "bad", "detail": "Key refused", "fix": "Check the key"}}}
	}
	ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242"})
	if r := ta.api("POST", "precheck", M{}); r.status != 200 {
		t.Fatalf("start: %d %s", r.status, r.body)
	}
	if p := ta.status()["precheck"].(M); p["running"] != true {
		t.Errorf("not running: %v", p)
	}
	close(release)
	st := ta.waitFor("the result", func(st M) bool { p, _ := st["precheck"].(M); return p != nil && p["result"] != nil })
	res := st["precheck"].(M)["result"].(M)
	if res["ok"] != false || len(res["checks"].([]any)) != 1 {
		t.Errorf("result %v", res)
	}

	block := make(chan struct{})
	t.Cleanup(func() { close(block) })
	runLauncher = func(o launcher.Options) int { o.OpenPanel("http://127.0.0.1:5000/control", ""); <-block; return 0 }
	ta.api("POST", "start", M{})
	ta.waitFor("running", phaseIs(phRunning))
	if r := ta.api("POST", "precheck", M{}); r.status != 409 {
		t.Errorf("precheck during match day: %d", r.status)
	}
}

// The page's status says when the server's gone, and stops once it's back or match day ends.
func TestStatusSaysWhenTheServerIsGone(t *testing.T) {
	ta := newTestApp(t)
	ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242"})
	saved := runLauncher
	t.Cleanup(func() { runLauncher = saved })
	report := make(chan func(bool), 1)
	block := make(chan struct{})
	runLauncher = func(o launcher.Options) int {
		o.OpenPanel("http://127.0.0.1:5000/control", "")
		report <- o.ServerDown
		<-block
		return 0
	}
	ta.api("POST", "start", M{})
	ta.waitFor("running", phaseIs(phRunning))
	down := <-report
	gone := func() any { return ta.status()["server_gone"] }
	if gone() != false {
		t.Fatal("gone before anything happened")
	}
	down(true)
	if gone() != true {
		t.Fatal("not gone")
	}
	down(false)
	if gone() != false {
		t.Fatal("still gone after it came back")
	}
	down(true)
	close(block)
	ta.waitFor("stopped", phaseIs(phStopped))
	if gone() != false {
		t.Fatal("still gone after match day ended")
	}
}

// The check, run the way the home screen runs it, in an app folder of its own, sees
// config.ini's keys (seeded into the state as match day would) — with a stand-in check
// in place of the real ones, so no test talks to PlayCricket.
func TestPrecheckSeesTheConfigsKeys(t *testing.T) {
	ta := newTestApp(t)
	server.SetAppDir(ta.dir)
	t.Cleanup(func() { server.SetAppDir(assets.Dir()) })
	saved := server.Prechecks
	t.Cleanup(func() { server.Prechecks = saved })
	server.Prechecks = []struct {
		ID, Name string
		Fn       func(server.M) server.CheckResult
	}{{"key", "Key", func(st server.M) server.CheckResult {
		k, _ := st["playcricket_api_key"].(string)
		return server.CheckResult{Status: "ok", Detail: k}
	}}}
	os.WriteFile(filepath.Join(ta.dir, "config.ini"),
		[]byte("[App]\nrole = streaming\n[Club]\nname = X\nplaycricket_id = 1\n[API]\nplaycricket_key = abc123\n"), 0o644)
	r := runPrecheck()
	c := r["checks"].([]any)[0].(server.M)
	if c["detail"] != "abc123" {
		t.Errorf("the check saw key %q, not config.ini's", c["detail"])
	}
}

// Settings → Export on one laptop, Import on a new one's welcome screen: it moves straight
// on to the club's match-day screen. Not from another site, not during match day.
func TestMoveSettingsBetweenLaptops(t *testing.T) {
	ta := newTestApp(t)
	server.SetAppDir(ta.dir)
	t.Cleanup(func() { server.SetAppDir(assets.Dir()) })
	ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242", "club_password": "pw"})
	os.MkdirAll(filepath.Join(ta.dir, "logos"), 0o755)
	os.WriteFile(filepath.Join(ta.dir, "logos", "4242.png"), []byte("\x89PNG\r\n\x1a\nx"), 0o644)

	if r := ta.do("POST", "/setup/export", M{}, map[string]string{"Origin": "http://evil.example"}); r.status != 403 {
		t.Errorf("export from another site: %d", r.status)
	}
	r := ta.do("POST", "/setup/export", M{"secrets": false}, map[string]string{"Origin": ta.srv.URL, "X-App-Key": ta.key})
	if r.status != 200 || !strings.HasPrefix(r.body, "PK") {
		t.Fatalf("export: %d %.80q", r.status, r.body)
	}
	zr, err := zip.NewReader(strings.NewReader(r.body), int64(len(r.body)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		if strings.Contains(string(b), "club_password = pw") {
			t.Errorf("the password went into a file exported without keys (%s)", f.Name)
		}
	}
	file := []byte(r.body)

	// A brand-new laptop.
	fresh := newTestApp(t)
	server.SetAppDir(fresh.dir)
	fresh.enterRole("")
	if st := fresh.status(); st["phase"] != phWelcome {
		t.Fatalf("fresh laptop phase %v", st["phase"])
	}
	req, _ := http.NewRequest("POST", fresh.srv.URL+"/setup/import", bytes.NewReader(file))
	req.Header.Set("Origin", fresh.srv.URL)
	req.Header.Set("X-App-Key", fresh.key)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var d M
	json.NewDecoder(resp.Body).Decode(&d)
	resp.Body.Close()
	if d["ok"] != true || d["summary"].(M)["club"] != "Test Town CC" {
		t.Fatalf("import: %v", d)
	}
	st := fresh.status()
	if st["phase"] != phHome || st["home"].(M)["club"] != "Test Town CC" {
		t.Errorf("after import: %v %v", st["phase"], st["home"])
	}
	if _, err := os.Stat(filepath.Join(fresh.dir, "logos", "4242.png")); err != nil {
		t.Error("the badge didn't come across")
	}

	// Not while match day runs.
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })
	runLauncher = func(o launcher.Options) int { o.OpenPanel("http://127.0.0.1:5000/control", ""); <-block; return 0 }
	fresh.api("POST", "start", M{})
	fresh.waitFor("running", phaseIs(phRunning))
	if r := fresh.do("POST", "/setup/import", nil, map[string]string{"Origin": fresh.srv.URL, "X-App-Key": fresh.key}); r.status != 409 {
		t.Errorf("import during match day: %d", r.status)
	}
}

// OBS missing on the streaming laptop: the match-day screen says so, installs it with
// winget (stubbed here — nothing is installed), and checks again afterwards.
func TestInstallOBSFromTheMatchDayScreen(t *testing.T) {
	ta := newTestApp(t)
	saved := [3]any{obsInstalled, findWinget, runInstall}
	t.Cleanup(func() {
		obsInstalled = saved[0].(func() bool)
		findWinget = saved[1].(func() string)
		runInstall = saved[2].(func(string, func(string)) error)
	})
	installed := false
	obsInstalled = func() bool { return installed }
	findWinget = func() string { return `C:\winget.exe` }
	var gotWinget string
	runInstall = func(w string, say func(string)) error {
		gotWinget = w
		say("Found OBS Studio [OBSProject.OBSStudio]")
		installed = true
		return nil
	}
	ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242"})
	o := ta.status()["obs"].(M)
	if o["installed"] != false || o["can_install"] != true {
		t.Fatalf("status %v", o)
	}
	if r := ta.api("POST", "install_obs", M{}); r.status != 200 {
		t.Fatalf("install: %d %s", r.status, r.body)
	}
	st := ta.waitFor("installed", func(st M) bool { o, _ := st["obs"].(M); return o["result"] == "installed" })
	if gotWinget != `C:\winget.exe` || st["obs"].(M)["installed"] != true {
		t.Errorf("winget %q, status %v", gotWinget, st["obs"])
	}
	if r := ta.api("POST", "install_obs", M{}); r.status != 409 {
		t.Errorf("install when already installed: %d", r.status)
	}

	// The installer fails (permission refused): it says what to do, and stays offered.
	installed = false
	runInstall = func(string, func(string)) error { return errors.New("exit status 0x8a150056") }
	ta.api("POST", "install_obs", M{})
	st = ta.waitFor("the failure", func(st M) bool {
		o, _ := st["obs"].(M)
		r, _ := o["result"].(string)
		return strings.Contains(r, "didn't install")
	})
	if o := st["obs"].(M); o["installing"] != false || o["can_install"] != true {
		t.Errorf("after a failure: %v", o)
	}

	// No winget (an old Windows, a Mac): the download link instead.
	findWinget = func() string { return "" }
	if r := ta.api("POST", "install_obs", M{}); r.status != 409 || !strings.Contains(r.body, "obsproject.com") {
		t.Errorf("without winget: %d %s", r.status, r.body)
	}
}

// "Stop and close" (the window's X): match day stops — its report question still comes up —
// then OBS closes if ticked, then CricketStream. If OBS can't close (on air), the app stays
// open with the reason in the log. "Stop match day" (#stop) only stops.
func TestStopAndCloseClosesOBSThenTheApp(t *testing.T) {
	for _, c := range []struct {
		name               string
		closeApp, closeOBS bool
		obsCloses          bool
		wantOBS, wantQuit  bool
	}{
		{"stop only", false, false, true, false, false},
		{"stop and close", true, false, true, false, true},
		{"and OBS", true, true, true, true, true},
		{"OBS on air", true, true, false, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			ta := newTestApp(t)
			undo, _ := ta.log.capture()
			defer undo()
			so, sf := obsOpen, finishOBS
			t.Cleanup(func() { obsOpen, finishOBS = so, sf })
			obsOpen = func() bool { return true }
			var finishedAt atomic.Bool // set on the app's goroutine, read here
			finishedAll := make(chan struct{})
			stopThenCloseDone = func() { close(finishedAll) }
			t.Cleanup(func() { stopThenCloseDone = nil })
			finishOBS = func() (bool, string) {
				finishedAt.Store(true)
				if c.obsCloses {
					return true, ""
				}
				return false, "OBS is still streaming — stop the stream in OBS, then close it"
			}
			runLauncher = func(o launcher.Options) int {
				o.OpenPanel("http://127.0.0.1:5000/control", "tok")
				<-o.Interrupt
				console.Confirm("Generate an AI match report for this game?", false)
				return 0
			}
			ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242"})
			ta.api("POST", "start", M{"remote": false, "manual": false})
			st := ta.waitFor("running", phaseIs(phRunning))
			if st["obs_open"] != true {
				t.Errorf("the close screen isn't told OBS is open: %v", st["obs_open"])
			}
			ta.api("POST", "stop", M{"close": c.closeApp, "close_obs": c.closeOBS})
			q := ta.waitFor("the report question", func(st M) bool { return st["question"] != nil })["question"].(M)
			if finishedAt.Load() {
				t.Error("OBS was closed before match day had finished")
			}
			ta.api("POST", "answer", M{"id": q["id"], "yes": false})
			select {
			case <-finishedAll:
			case <-time.After(10 * time.Second):
				t.Fatal("Stop and close never finished")
			}
			quit := false
			select {
			case <-ta.done:
				quit = true
			default:
			}
			if finished := finishedAt.Load(); finished != c.wantOBS || quit != c.wantQuit {
				t.Errorf("OBS closed %v (want %v), app closed %v (want %v)", finished, c.wantOBS, quit, c.wantQuit)
			}
		})
	}
}

// Found in the real app: "Stop match day" while live said "Match day is over, thanks for
// streaming" with OBS still sending the stream, camera only. Now both screens are told,
// the stop can end the stream first, and the after-match screen can end it too.
func TestStopWhileLiveEndsTheStreamOrSaysSo(t *testing.T) {
	ta := newTestApp(t)
	undo, _ := ta.log.capture()
	defer undo()
	so, sout, send, sserv := obsOpen, obsOutputs, endOBSOutputs, serverEndStream
	t.Cleanup(func() { obsOpen, obsOutputs, endOBSOutputs, serverEndStream = so, sout, send, sserv })
	var live atomic.Bool
	live.Store(true)
	var viaServer, direct atomic.Int32
	obsOpen = func() bool { return true }
	obsOutputs = func() (bool, bool, bool) { return live.Load(), live.Load(), true }
	serverEndStream = func(base, token string) bool { viaServer.Add(1); live.Store(false); return true }
	endOBSOutputs = func() error { direct.Add(1); live.Store(false); return nil }
	runLauncher = func(o launcher.Options) int {
		o.OpenPanel("http://127.0.0.1:5000/control", "tok")
		<-o.Interrupt
		return 0
	}
	ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242"})
	ta.api("POST", "start", M{"remote": false, "manual": false})
	if st := ta.waitFor("running", phaseIs(phRunning)); st["obs_live"] != true {
		t.Fatalf("the stop screen isn't told it's live: %v", st["obs_live"])
	}
	ta.api("POST", "stop", M{"end_stream": true})
	ta.waitFor("stopped", phaseIs(phStopped))
	// Through the server, then OBS asked once more for the recording (the server's look
	// came while the stream was still winding down).
	if viaServer.Load() != 1 || direct.Load() != 1 {
		t.Fatalf("ended through the server %d times, straight to OBS %d", viaServer.Load(), direct.Load())
	}

	// Stopped without ending it: the after-match screen says so, and ends it itself.
	live.Store(true)
	ta.mu.Lock()
	ta.obsOutAt = time.Time{}
	ta.mu.Unlock()
	if st := ta.status(); st["obs_live"] != true {
		t.Fatalf("the after-match screen isn't told it's still live: %v", st["obs_live"])
	}
	if d := ta.api("POST", "end_stream", M{}).json(t); d["ok"] != true || direct.Load() != 2 {
		t.Fatalf("end_stream: %v, straight to OBS %d", d, direct.Load())
	}
}
