package server

// The overlay's preview mode in a real browser (headless Chrome/Edge): it must render
// the club's own name and colours and each demo graphic, and — the invariant that
// matters on match day — make no request that could eat the real overlay's events or
// commands, or act on OBS. Skipped when no Chrome or Edge is installed.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func findChrome(t *testing.T) string {
	t.Helper()
	for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge"} {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	for _, p := range []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		filepath.Join(os.Getenv("LOCALAPPDATA"), `Google\Chrome\Application\chrome.exe`),
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	t.Skip("no Chrome or Edge to run the page in")
	return ""
}

var browserHung atomic.Bool

type reqLog struct {
	mu   sync.Mutex
	reqs []string
}

func (l *reqLog) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.reqs...)
}

// renderInBrowser loads path from a real server and returns the DOM after the page has
// run for `budget` of (virtual) time, plus every request it made.
func renderInBrowser(t *testing.T, path string, budget time.Duration) (string, []string) {
	t.Helper()
	return renderInBrowserWith(t, path, budget, nil)
}

// renderInBrowserWith is renderInBrowser with the server's state prepared first (prepare
// runs once the sandbox is in place).
func renderInBrowserWith(t *testing.T, path string, budget time.Duration, prepare func(dir string)) (string, []string) {
	t.Helper()
	chrome := findChrome(t)
	if browserHung.Load() {
		// One hang has already failed the run; another 90s per page only pushes the
		// package past go test's timeout, which hides every other result.
		t.Skip("the browser hung on an earlier page")
	}
	dir := sandbox(t, "")
	if prepare != nil {
		prepare(dir)
	}
	log := &reqLog{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.mu.Lock()
		log.reqs = append(log.reqs, r.Method+" "+r.URL.Path)
		log.mu.Unlock()
		Handler{}.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	// GitHub's macOS runners now and then leave headless Chrome hanging on a page it
	// loads fine the next time (2026-12-14: the same commit passed, then hung), so one
	// hang gets a fresh browser; two fail.
	var out []byte
	var err error
	for try := 1; ; try++ {
		var hung bool
		out, err, hung = runChrome(chrome, t.TempDir(), budget, srv.URL+path)
		if !hung {
			break
		}
		if try == 2 {
			browserHung.Store(true)
			t.Fatalf("browser didn't finish in 90s, twice (%s): %v", chrome, err)
		}
		t.Logf("browser didn't finish in 90s (%s): %v; trying once more", chrome, err)
	}
	if err != nil && len(out) == 0 {
		t.Fatalf("browser: %v", err)
	}
	return string(out), log.all()
}

// runChrome dumps the page's DOM after budget of the page's own time; hung is true when
// Chrome didn't finish within 90 real seconds.
func runChrome(chrome, profile string, budget time.Duration, url string) (out []byte, err error, hung bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	// --use-mock-keychain / --password-store=basic: headless Chrome on macOS (and some
	// Linux desktops) otherwise waits on the system keychain and never loads the page —
	// seen on GitHub's macOS runners, where every browser test sat out its 90 seconds.
	cmd := exec.CommandContext(ctx, chrome, "--headless=new", "--disable-gpu", "--no-first-run",
		"--no-default-browser-check", "--use-mock-keychain", "--password-store=basic", "--user-data-dir="+profile, "--window-size=1920,1080",
		"--virtual-time-budget="+strconv.Itoa(int(budget/time.Millisecond)), "--dump-dom", url)
	// The timeout kills only Chrome's main process; its helpers inherit stdout and keep
	// it open, so without WaitDelay Output() waits on them for ever — on a Mac
	// (2026-11-01) the whole package ran into go test's 10-minute limit instead of
	// failing at 90s.
	cmd.WaitDelay = 5 * time.Second
	out, err = cmd.Output()
	return out, err, ctx.Err() != nil
}

// Anything but reading the page, its assets and /state once is a failure.
func checkPreviewRequests(t *testing.T, reqs []string) {
	t.Helper()
	states := 0
	for _, r := range reqs {
		method, path, _ := strings.Cut(r, " ")
		switch {
		case method != "GET":
			t.Errorf("preview made a %s", r)
		case path == "/state":
			states++
		case path == "/overlay", path == "/favicon.ico", strings.HasPrefix(path, "/fonts/"),
			strings.HasPrefix(path, "/logo/"), strings.HasPrefix(path, "/sponsor/"),
			strings.HasPrefix(path, "/graphics/"), strings.HasPrefix(path, "/headshot/"):
		default:
			t.Errorf("preview requested %s", path)
		}
	}
	if states > 1 {
		t.Errorf("preview read /state %d times — it must read it once, then nothing", states)
	}
}

func TestPreviewShowsTheClubAsBeingEdited(t *testing.T) {
	q := url.Values{"preview": {"1"}, "style": {"modern"}, "name": {"Testbury & District CC"},
		"abbrev": {"tbury"}, "colour": {"#aa0011"}}
	dom, reqs := renderInBrowser(t, "/overlay?"+q.Encode(), 3*time.Second)
	checkPreviewRequests(t, reqs)
	// The club bats in the preview, so its badge gets the big place.
	if !strings.Contains(dom, `id="batting-team-name">TBURY`) {
		t.Error("the abbreviation being typed isn't on the scorebar")
	}
	if !strings.Contains(dom, `class="style-modern`) && !strings.Contains(dom, "style-modern") {
		t.Error("style not applied")
	}
	if !strings.Contains(dom, `id="seg-batting-team" style="background: rgb(170, 0, 17);"`) {
		t.Error("the colour being picked isn't used")
	}
}

func TestPreviewDemoGraphicsMakeNoRequests(t *testing.T) {
	// Element contents, which only the demo graphic fills in. (Whether the panel is
	// mid-animation when the page is captured depends on the browser's frame timing.)
	// Never a figure that counts up: the demo plays again every 11s from 0, and a slow
	// Mac caught the over's runs part way (2026-12-21).
	for g, want := range map[string]string{
		"wicket":      `id="fow-batter">Hatton`,
		"over":        `id="over-bowler">S Ewen 2-41<`,
		"fifty":       `id="milestone-sub">50 off 33 balls`,
		"partnership": `id="partner-runs">50`,
		"six":         `id="flash-word">SIX<`,
		"four":        `id="flash-word">FOUR<`,
		"player":      `id="pc-name">J Hatton<`,
		"openers":     `id="pc-name-right">T Gostling<`,
		"endofover":   `<span class="eb-who">Hatton <em>48</em>`,
		"prematch":    `id="h2h-record">3–2<`,
		"drinks":      `id="break-side-word">Projected<`,
		"result":      `id="rc-margin">Won by 6 wickets<`,
		"closing":     `id="cs-next-who">1st XI v Rival CC<`,
		"qr":          `id="qr-label">Help us buy new covers<`,
		"potm":        `id="potm-name">T Hatton<`,
		"bowler":      `id="nb-name">W Pengelly<`,
		"bars":        `id="bars-total">154-7<`,
	} {
		t.Run(g, func(t *testing.T) {
			dom, reqs := renderInBrowser(t, "/overlay?preview=1&graphic="+g, 15*time.Second)
			checkPreviewRequests(t, reqs)
			if !strings.Contains(dom, want) {
				t.Errorf("%s: %q not on the page", g, want)
			}
		})
	}
}

// The setup page sends the club's PlayCricket ID being typed (club=): the preview asks
// for that badge's cut-out copy, and still nothing but pictures and the one /state.
func TestPreviewAsksForTheClubsBadge(t *testing.T) {
	q := url.Values{"preview": {"1"}, "style": {"tv"}, "name": {"Testbury CC"}, "club": {"4321"}}
	dom, reqs := renderInBrowser(t, "/overlay?"+q.Encode(), 3*time.Second)
	checkPreviewRequests(t, reqs)
	if !strings.Contains(dom, `src="/logo/4321?cut=1"`) {
		t.Error("the preview didn't ask for the club's badge")
	}
}
