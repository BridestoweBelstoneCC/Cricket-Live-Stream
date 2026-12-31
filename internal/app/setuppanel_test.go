package app

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"cricketstream/internal/launcher"
)

// fakeSetupPanel stands in for the server run for its panel only.
type fakeSetupPanel struct {
	opened, stopped atomic.Int32
	crash           func()
}

func withFakeSetupPanel(t *testing.T) *fakeSetupPanel {
	t.Helper()
	f := &fakeSetupPanel{}
	saved := openSetupPanel
	t.Cleanup(func() { openSetupPanel = saved })
	openSetupPanel = func() (*launcher.SetupPanel, error) {
		f.opened.Add(1)
		done := make(chan struct{})
		f.crash = func() { close(done) }
		return &launcher.SetupPanel{URL: "http://127.0.0.1:5000/control", Done: done,
			Stop: func() { f.stopped.Add(1); close(done) }}, nil
	}
	return f
}

func setUpHome(t *testing.T) *testApp {
	t.Helper()
	ta := newTestApp(t)
	saved := runPrecheck
	t.Cleanup(func() { runPrecheck = saved })
	runPrecheck = func() map[string]any { return map[string]any{"ok": true, "checks": []any{}} }
	ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242"})
	return ta
}

// A problem's button opens the control panel before match day; the match-day screen is
// back once it's finished with, and the panel can be opened again.
func TestFixOpensThePanelBeforeMatchDay(t *testing.T) {
	ta := setUpHome(t)
	f := withFakeSetupPanel(t)
	for i := int32(1); i <= 2; i++ {
		if r := ta.api("POST", "fix", M{"check": "cameras"}); r.status != 200 {
			t.Fatalf("%d %s", r.status, r.body)
		}
		ta.waitFor("the panel", func(st M) bool { return st["phase"] == phPanel && st["panel_opening"] == false })
		if s := (chHost{ta.App}).Status(); s["phase"] != phHome || s["server_ready"] != false {
			t.Errorf("the clubhouse screen is told %v", s)
		}
		// The page's other buttons use the same panel.
		ta.api("POST", "fix", M{"check": "upload"})
		ta.waitFor("it to open again", func(st M) bool { return st["panel_opening"] == false })
		if n := f.opened.Load(); n != i {
			t.Fatalf("opened %d servers", n)
		}
		ta.api("POST", "fix_done", M{})
		if st := ta.status(); st["phase"] != phHome || f.stopped.Load() != i {
			t.Fatalf("after: %v, stopped %d", st["phase"], f.stopped.Load())
		}
	}
}

// Match day takes over from the panel, whoever starts it: its server's gone before the
// launcher looks for the port, and nothing's fixed from here once match day's on.
func TestMatchDayClosesThePanelFirst(t *testing.T) {
	ta := setUpHome(t)
	f := withFakeSetupPanel(t)
	saved := runLauncher
	t.Cleanup(func() { runLauncher = saved })
	block := make(chan struct{})
	defer close(block)
	early := make(chan bool, 1)
	runLauncher = func(o launcher.Options) int {
		early <- f.stopped.Load() == 1
		o.OpenPanel("http://127.0.0.1:5000/control", "")
		<-block
		return 0
	}
	ta.api("POST", "fix", M{})
	ta.waitFor("the panel", phaseIs(phPanel))
	if err := (chHost{ta.App}).StartMatchDay(false); err != nil {
		t.Fatal(err)
	}
	if !<-early {
		t.Error("match day started with the panel's server still up")
	}
	ta.waitFor("running", phaseIs(phRunning))
	for _, p := range []string{"fix", "youtube_signin"} {
		if r := ta.api("POST", p, M{}); r.status != 409 {
			t.Errorf("%s during match day: %d", p, r.status)
		}
	}
}

// A panel that won't open, or stops by itself, says so on the match-day screen.
func TestPanelBeforeMatchDayFails(t *testing.T) {
	ta := setUpHome(t)
	f := withFakeSetupPanel(t)
	ta.api("POST", "fix", M{})
	ta.waitFor("the panel", phaseIs(phPanel))
	f.crash()
	ta.waitFor("home", func(st M) bool {
		return st["phase"] == phHome && strings.Contains(st["panel_error"].(string), "stopped by itself")
	})
	openSetupPanel = func() (*launcher.SetupPanel, error) { return nil, errors.New("no port") }
	ta.api("POST", "fix", M{})
	ta.waitFor("the reason", func(st M) bool { return st["panel_error"] == "no port" && st["phase"] == phHome })
}

// Saving Settings ends the panel: both would write the same files.
func TestSavingSettingsClosesThePanel(t *testing.T) {
	ta := setUpHome(t)
	f := withFakeSetupPanel(t)
	ta.api("POST", "fix", M{})
	ta.waitFor("the panel", phaseIs(phPanel))
	ta.saveSetup(M{"role": "streaming", "name": "Test Town CC", "pc_id": "4242"})
	if st := ta.status(); st["phase"] != phHome || f.stopped.Load() != 1 {
		t.Errorf("%v, stopped %d", st["phase"], f.stopped.Load())
	}
}

// Sign in to YouTube on the match-day screen: waiting, then the reason or a fresh check.
// Pressed again, the first press's end changes nothing.
func TestYouTubeSignInFromTheHomeScreen(t *testing.T) {
	ta := setUpHome(t)
	saved := youTubeSignIn
	t.Cleanup(func() { youTubeSignIn = saved })
	first, second := make(chan error), make(chan error)
	var n atomic.Int32
	youTubeSignIn = func() error {
		if n.Add(1) == 1 {
			return <-first
		}
		return <-second
	}
	var checks atomic.Int32
	runPrecheck = func() map[string]any { checks.Add(1); return map[string]any{"ok": true, "checks": []any{}} }
	yt := func(st M) M { return st["youtube"].(M) }
	ta.api("POST", "youtube_signin", M{})
	for n.Load() < 1 {
		ta.status()
	}
	ta.api("POST", "youtube_signin", M{})
	first <- errors.New("a newer Google login was opened")
	if y := yt(ta.status()); y["waiting"] != true || y["error"] != "" {
		t.Errorf("%v", y)
	}
	second <- nil
	ta.waitFor("signed in", func(st M) bool { return yt(st)["waiting"] == false && checks.Load() == 1 })

	youTubeSignIn = func() error { return errors.New("cancelled") }
	ta.api("POST", "youtube_signin", M{})
	ta.waitFor("the reason", func(st M) bool { return yt(st)["error"] == "cancelled" })
}

// Every check the page sends to the control panel has a card there to land on.
func TestEveryFixHasAPlaceInThePanel(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "control.html"))
	if err != nil {
		t.Fatal(err)
	}
	panel := regexp.MustCompile(`(?s)const PRECHECK_GO = \{(.*?)\n\};`).FindSubmatch(b)
	ids := regexp.MustCompile(`(?s)var PC_PANEL = \[(.*?)\];`).FindStringSubmatch(pageHTML)
	if panel == nil || ids == nil {
		t.Fatal("the lists have moved")
	}
	for _, m := range regexp.MustCompile(`'(\w+)'`).FindAllStringSubmatch(ids[1], -1) {
		if !regexp.MustCompile(`\b` + m[1] + `: \[`).Match(panel[1]) {
			t.Errorf("%s has no card in PRECHECK_GO", m[1])
		}
	}
	setupPage, err := os.ReadFile(filepath.Join("..", "setup", "setup.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"pc_key", "anthropic_key", "discord_webhook"} {
		if !strings.Contains(pageHTML, "'"+id+"'") || !strings.Contains(string(setupPage), `id="`+id+`"`) {
			t.Errorf("Settings has no box %s", id)
		}
	}
}

// The window keeps every login script it's given and runs them all on each page: the
// newest login wins once, and one typed in the panel since isn't undone by a reload.
func TestNewestPanelLoginWins(t *testing.T) {
	a := panelLoginScript("http://127.0.0.1:5000/control", "settings")
	b := panelLoginScript("http://127.0.0.1:5000/control", "matchday")
	js := `var location = {origin: 'http://127.0.0.1:5000'}, kv = {};
var sessionStorage = {getItem: k => k in kv ? kv[k] : null, setItem: (k, v) => { kv[k] = String(v); }};
const got = () => kv.cricketstream_token;
location.origin = 'http://elsewhere';
` + a + `if (got() !== undefined) throw new Error('logged in to another site');
location.origin = 'http://127.0.0.1:5000';
` + a + `if (got() !== 'settings') throw new Error('first ' + got());
` + a + b + `if (got() !== 'matchday') throw new Error('second ' + got());
kv.cricketstream_token = 'typed';
` + panelLoginScript("http://127.0.0.1:5000/control", "matchday") + `if (got() !== 'typed') throw new Error('shown again ' + got());
` + a + b + `if (got() !== 'typed') throw new Error('reload ' + got());
console.log('ok');`
	f := filepath.Join(t.TempDir(), "l.js")
	os.WriteFile(f, []byte(js), 0o644)
	if out, err := exec.Command(node(t), f).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
