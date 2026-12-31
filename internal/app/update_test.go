package app

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// A fake release: the latest tag, and the build whose bytes say who signed it and what
// version it is (the stand-ins for Windows' checks read them).
type fakeRelease struct {
	srv          *httptest.Server
	tag, body    string
	publishedSum string
}

func newFakeRelease(t *testing.T, tag, body string) *fakeRelease {
	t.Helper()
	f := &fakeRelease{tag: tag, body: body}
	sum := sha256.Sum256([]byte(body))
	f.publishedSum = "sha256:" + hex.EncodeToString(sum[:])
	f.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/download" {
			fmt.Fprint(w, f.body)
			return
		}
		digest := ""
		if f.publishedSum != "" {
			digest = `,"digest":"` + f.publishedSum + `"`
		}
		fmt.Fprintf(w, `{"tag_name":%q,"assets":[{"name":%q,"browser_download_url":%q,"size":%d%s}]}`,
			f.tag, assetName(), f.srv.URL+"/download", len(f.body), digest)
	}))
	t.Cleanup(f.srv.Close)
	saved, savedT := releasesAPI, updateHTTP
	releasesAPI, updateHTTP = f.srv.URL+"/latest", f.srv.Client().Transport
	t.Cleanup(func() { releasesAPI, updateHTTP = saved, savedT })
	return f
}

// A build's bytes: "SIGNED:<who>|v=<version>" or "UNSIGNED|v=<version>".
func stubChecks(t *testing.T) {
	t.Helper()
	sf, sv := fileSignatureF, fileVersionF
	t.Cleanup(func() { fileSignatureF, fileVersionF = sf, sv })
	fileSignatureF = func(p string) (string, error) {
		b, _ := os.ReadFile(p)
		if who, ok := strings.CutPrefix(strings.SplitN(string(b), "|", 2)[0], "SIGNED:"); ok {
			return who, nil
		}
		return "", errors.New("not signed")
	}
	fileVersionF = func(p string) string {
		b, _ := os.ReadFile(p)
		if i := strings.Index(string(b), "|v="); i >= 0 {
			return string(b)[i+3:]
		}
		return ""
	}
}

// installed is this copy, as a file in a folder of its own.
func installed(t *testing.T, ta *testApp, body string) (string, *[]string) {
	t.Helper()
	exe := filepath.Join(ta.dir, "CricketStream.exe")
	os.WriteFile(exe, []byte(body), 0o755)
	se, sr := currentExe, relaunch
	t.Cleanup(func() { currentExe, relaunch = se, sr })
	currentExe = func() (string, error) { return exe, nil }
	calls := &[]string{}
	relaunch = func(p string) error { *calls = append(*calls, p); return nil }
	return exe, calls
}

func (ta *testApp) updateTo(t *testing.T, version string) map[string]any {
	t.Helper()
	ta.upd = updateInfo{}
	ta.upd.check(version)
	if st := ta.upd.status(); st == nil || st["can_update"] != true {
		t.Fatalf("no update offered: %v", st)
	}
	// "restarting" goes up just before the new copy is started, and that can still fail, so
	// it's only an answer once the start has been accepted.
	inner := relaunch
	defer func() { relaunch = inner }()
	var started atomic.Bool
	relaunch = func(p string) error {
		err := inner(p)
		started.Store(err == nil)
		return err
	}
	if r := ta.api("POST", "update", M{}); r.status != 200 {
		t.Fatalf("update: %d %s", r.status, r.body)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		st := ta.upd.status()
		if (st["state"] == "restarting" && started.Load()) || st["state"] == "failed" || time.Now().After(deadline) {
			return st
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestUpdateReplacesTheAppAndRestarts(t *testing.T) {
	if assetName() == "" {
		t.Skip("updating in place is Windows-only")
	}
	ta := newTestApp(t)
	stubChecks(t)
	newFakeRelease(t, "v3.1.0", "SIGNED:SignPath Foundation|v=3.1.0")
	exe, relaunched := installed(t, ta, "SIGNED:SignPath Foundation|v=3.0.0")
	st := ta.updateTo(t, "3.0.0")
	if st["state"] != "restarting" {
		t.Fatalf("state %v: %v", st["state"], st["error"])
	}
	if b, _ := os.ReadFile(exe); string(b) != "SIGNED:SignPath Foundation|v=3.1.0" {
		t.Errorf("not replaced: %q", b)
	}
	if b, _ := os.ReadFile(exe + ".old"); string(b) != "SIGNED:SignPath Foundation|v=3.0.0" {
		t.Errorf("old copy not kept aside: %q", b)
	}
	// The update relaunches the resolved path: a runner's temp folder can be an 8.3 name
	// (RUNNER~1) that resolves to the long one.
	long, _ := filepath.EvalSymlinks(exe)
	if len(*relaunched) != 1 || ((*relaunched)[0] != exe && (*relaunched)[0] != long) {
		t.Errorf("relaunched %v, want %s", *relaunched, exe)
	}
	select {
	case <-ta.done:
	case <-time.After(3 * time.Second):
		t.Error("the old copy didn't close")
	}
	if _, err := os.Stat(exe + ".download"); err == nil {
		t.Error("download left behind")
	}
}

// Every way a download can be wrong leaves this copy exactly as it was.
func TestUpdateRefusesABadDownload(t *testing.T) {
	if assetName() == "" {
		t.Skip("updating in place is Windows-only")
	}
	for _, c := range []struct {
		name, current, download, why string
		pin                          string // ReleaseSigner
		noSum, badSum                bool
	}{
		{name: "another signer", current: "SIGNED:SignPath Foundation|v=3.0.0", download: "SIGNED:Someone Else|v=3.1.0", why: `not "SignPath Foundation"`},
		{name: "unsigned replacing signed", current: "SIGNED:SignPath Foundation|v=3.0.0", download: "UNSIGNED|v=3.1.0", why: "isn't validly signed"},
		{name: "checksum mismatch", current: "UNSIGNED|v=3.0.0", download: "UNSIGNED|v=3.1.0", badSum: true, why: "checksum"},
		{name: "no signature, no checksum", current: "UNSIGNED|v=3.0.0", download: "UNSIGNED|v=3.1.0", noSum: true, why: "neither a signature nor"},
		{name: "not the release signer, this copy unsigned", pin: "SignPath Foundation", current: "UNSIGNED|v=3.0.0", download: "SIGNED:Someone Else|v=3.1.0", why: "like every real release"},
		{name: "not the release signer, this copy signed by them too", pin: "SignPath Foundation", current: "SIGNED:Someone Else|v=3.0.0", download: "SIGNED:Someone Else|v=3.1.0", why: "like every real release"},
		{name: "unsigned, this copy unsigned, checksum right", pin: "SignPath Foundation", current: "UNSIGNED|v=3.0.0", download: "UNSIGNED|v=3.1.0", why: "real releases are signed by SignPath Foundation"},
		{name: "wrong version inside", current: "SIGNED:SignPath Foundation|v=3.0.0", download: "SIGNED:SignPath Foundation|v=2.9.0", why: "says it's version"},
	} {
		t.Run(c.name, func(t *testing.T) {
			ta := newTestApp(t)
			stubChecks(t)
			ReleaseSigner = c.pin
			t.Cleanup(func() { ReleaseSigner = "" })
			f := newFakeRelease(t, "v3.1.0", c.download)
			if c.noSum {
				f.publishedSum = ""
			}
			if c.badSum {
				f.publishedSum = "sha256:" + strings.Repeat("0", 64)
			}
			exe, relaunched := installed(t, ta, c.current)
			st := ta.updateTo(t, "3.0.0")
			if st["state"] != "failed" || !strings.Contains(fmt.Sprint(st["error"]), c.why) {
				t.Errorf("state %v, error %q", st["state"], st["error"])
			}
			if b, _ := os.ReadFile(exe); string(b) != c.current {
				t.Errorf("this copy changed: %q", b)
			}
			for _, leftover := range []string{exe + ".old", exe + ".download"} {
				if _, err := os.Stat(leftover); err == nil {
					t.Errorf("left %s", filepath.Base(leftover))
				}
			}
			if len(*relaunched) != 0 {
				t.Error("restarted after a refused download")
			}
		})
	}
}

// An unsigned beta updates to an unsigned one when the published checksum matches; the
// new copy failing to start puts the old one back.
func TestUpdateUnsignedBetaAndRollback(t *testing.T) {
	if assetName() == "" {
		t.Skip("updating in place is Windows-only")
	}
	ta := newTestApp(t)
	stubChecks(t)
	newFakeRelease(t, "v3.0.0-beta.2", "UNSIGNED|v=3.0.0-beta.2")
	exe, _ := installed(t, ta, "UNSIGNED|v=3.0.0-beta.1")
	// The wait keeps "restarting" on show for a while before it turns into "failed", which
	// is what a real start taking its time does.
	relaunch = func(string) error { time.Sleep(100 * time.Millisecond); return errors.New("blocked") }
	st := ta.updateTo(t, "3.0.0-beta.1")
	if st["state"] != "failed" || !strings.Contains(fmt.Sprint(st["error"]), "back as it was") {
		t.Fatalf("state %v %v", st["state"], st["error"])
	}
	if b, _ := os.ReadFile(exe); string(b) != "UNSIGNED|v=3.0.0-beta.1" {
		t.Errorf("not rolled back: %q", b)
	}
	if _, err := os.Stat(exe + ".old"); err == nil {
		t.Error(".old left after the rollback")
	}

	// With the restart working, it goes through on the checksum alone.
	relaunch = func(string) error { return nil }
	if st := ta.updateTo(t, "3.0.0-beta.1"); st["state"] != "restarting" {
		t.Errorf("unsigned beta update: %v %v", st["state"], st["error"])
	}
}

func TestNoUpdateDuringMatchDay(t *testing.T) {
	ta := newTestApp(t)
	ta.mu.Lock()
	ta.phase = phRunning
	ta.mu.Unlock()
	if r := ta.api("POST", "update", M{}); r.status != 409 || !strings.Contains(r.body, "Stop match day") {
		t.Errorf("%d %s", r.status, r.body)
	}
}

// releases/latest is never a pre-release: a beta finds the next beta in the list, a
// release never offers one, and drafts are never offered.
func TestBetaIsOfferedTheNextBeta(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/latest") {
			fmt.Fprint(w, `{"tag_name":"v2.12","assets":[]}`)
			return
		}
		fmt.Fprint(w, `[{"tag_name":"v3.0.0-beta.3","draft":true,"assets":[]},`+
			`{"tag_name":"v3.0.0-beta.2","assets":[{"name":"CricketStream.exe","browser_download_url":"https://example.invalid/x"}]},`+
			`{"tag_name":"v3.0.0-beta.1","assets":[]},{"tag_name":"v2.12","assets":[]}]`)
	}))
	t.Cleanup(srv.Close)
	saved, savedT := releasesAPI, updateHTTP
	releasesAPI, updateHTTP = srv.URL+"/repos/x/y/releases/latest", srv.Client().Transport
	t.Cleanup(func() { releasesAPI, updateHTTP = saved, savedT })

	var u updateInfo
	u.check("3.0.0-beta.1")
	st := u.status()
	if st == nil || st["latest"] != "3.0.0-beta.2" {
		t.Fatalf("beta.1 was offered %v", st)
	}
	if !strings.HasSuffix(st["url"].(string), "/releases/tag/v3.0.0-beta.2") {
		t.Errorf("page %v", st["url"])
	}
	var rel updateInfo
	rel.check("2.11.0")
	if st := rel.status(); st == nil || st["latest"] != "2.12" {
		t.Errorf("a release was offered %v", st)
	}
	var cur updateInfo
	cur.check("3.0.0-beta.2")
	if st := cur.status(); st != nil {
		t.Errorf("the newest beta was offered %v", st)
	}
}

// Opened as Windows starts, the app can be up before the wifi: it asks again until answered.
func TestUpdateCheckAsksAgainUntilAnswered(t *testing.T) {
	newFakeRelease(t, "v3.1.0", "x")
	good := updateHTTP
	var tries atomic.Int32
	updateHTTP = roundTrip(func(r *http.Request) (*http.Response, error) {
		if tries.Add(1) < 3 {
			return nil, errors.New("no internet")
		}
		return good.RoundTrip(r)
	})
	saved := updateRetry
	updateRetry = time.Millisecond
	t.Cleanup(func() { updateRetry = saved })
	var u updateInfo
	u.checkUntilAnswered("3.0.0")
	if st := u.status(); st == nil || st["latest"] != "3.1.0" || tries.Load() != 3 {
		t.Errorf("after %d tries: %v", tries.Load(), st)
	}
	var same updateInfo
	same.checkUntilAnswered("3.1.0") // answered with nothing newer: it stops there
	if same.status() != nil {
		t.Errorf("offered %v", same.status())
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// setAside is the copy an update left beside this one.
func setAside(t *testing.T, ta *testApp, exe, body, have string) {
	t.Helper()
	if err := os.WriteFile(exe+".old", []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	ta.upd.findPrevious(have)
}

func TestGoBackPutsThePreviousVersionBack(t *testing.T) {
	ta := newTestApp(t)
	stubChecks(t)
	exe, relaunched := installed(t, ta, "UNSIGNED|v=3.0.0-beta.10")
	cleanUpAfterUpdate()
	setAside(t, ta, exe, "UNSIGNED|v=3.0.0-beta.9", "3.0.0-beta.10")
	if v := ta.upd.goBackTo(); v != "3.0.0-beta.9" {
		t.Fatalf("offered %q", v)
	}
	// Refused in match day, and changes nothing.
	ta.mu.Lock()
	was := ta.phase
	ta.phase = phRunning
	ta.mu.Unlock()
	if r := ta.api("POST", "go_back", M{}); r.status != 409 || !strings.Contains(r.body, "Stop match day") {
		t.Errorf("in match day: %d %s", r.status, r.body)
	}
	ta.mu.Lock()
	ta.phase = was
	ta.mu.Unlock()
	// One that won't start leaves this copy running and both files as they were.
	ok := relaunch
	relaunch = func(string) error { return errors.New("blocked") }
	if r := ta.api("POST", "go_back", M{}); r.status != 409 || !strings.Contains(r.body, "back as it was") {
		t.Errorf("wouldn't start: %d %s", r.status, r.body)
	}
	check := func(now, aside string) {
		t.Helper()
		a, _ := os.ReadFile(exe)
		b, _ := os.ReadFile(exe + ".old")
		if string(a) != "UNSIGNED|v="+now || string(b) != "UNSIGNED|v="+aside {
			t.Errorf("exe %q, set aside %q", a, b)
		}
		if _, err := os.Stat(exe + ".goingback.old"); err == nil {
			t.Error("a file was left part way")
		}
	}
	check("3.0.0-beta.10", "3.0.0-beta.9")
	relaunch = ok
	if r := ta.api("POST", "go_back", M{}); r.status != 200 {
		t.Fatalf("%d %s", r.status, r.body)
	}
	check("3.0.0-beta.9", "3.0.0-beta.10")
	if len(*relaunched) != 1 {
		t.Errorf("relaunched %v", *relaunched)
	}
	select {
	case <-ta.done:
	case <-time.After(3 * time.Second):
		t.Error("this copy didn't close")
	}
	// Back on beta 9, the newer one set aside isn't "back".
	ta.upd.findPrevious("3.0.0-beta.9")
	if v := ta.upd.goBackTo(); v != "" {
		t.Errorf("offered %q", v)
	}
}

func TestNothingToGoBackTo(t *testing.T) {
	ta := newTestApp(t)
	stubChecks(t)
	exe, _ := installed(t, ta, "UNSIGNED|v=3.0.0")
	ta.upd.findPrevious("3.0.0")
	if r := ta.api("POST", "go_back", M{}); r.status != 409 {
		t.Errorf("%d %s", r.status, r.body)
	}
	setAside(t, ta, exe, "not a CricketStream", "3.0.0")
	if v := ta.upd.goBackTo(); v != "" {
		t.Errorf("offered %q", v)
	}
	// Offered, then deleted by hand before the press.
	setAside(t, ta, exe, "UNSIGNED|v=2.9.0", "3.0.0")
	os.Remove(exe + ".old")
	if r := ta.api("POST", "go_back", M{}); r.status != 409 || !strings.Contains(r.body, "any more") {
		t.Errorf("%d %s", r.status, r.body)
	}
	if b, _ := os.ReadFile(exe); string(b) != "UNSIGNED|v=3.0.0" {
		t.Errorf("this copy changed: %q", b)
	}
}

// Match day started while the update was downloading: it must not close CricketStream
// under a match. And match day can't start once the swap has.
func TestUpdateWaitsForAMatchDayStartedMeanwhile(t *testing.T) {
	if assetName() == "" {
		t.Skip("updating in place is Windows-only")
	}
	ta := newTestApp(t)
	stubChecks(t)
	newFakeRelease(t, "v3.1.0", "UNSIGNED|v=3.1.0")
	exe, relaunched := installed(t, ta, "UNSIGNED|v=3.0.0")
	version := fileVersionF
	fileVersionF = func(p string) string { // read just before the swap
		ta.mu.Lock()
		ta.phase = phRunning
		ta.mu.Unlock()
		return version(p)
	}
	st := ta.updateTo(t, "3.0.0")
	if st["state"] != "failed" || !strings.Contains(fmt.Sprint(st["error"]), "match day has started") {
		t.Errorf("state %v, error %v", st["state"], st["error"])
	}
	if b, _ := os.ReadFile(exe); string(b) != "UNSIGNED|v=3.0.0" || len(*relaunched) != 0 {
		t.Errorf("swapped in match day: %q, %v", b, *relaunched)
	}
	select {
	case <-ta.done:
		t.Error("CricketStream closed in match day")
	default:
	}

	ta.mu.Lock()
	ta.phase = phHome
	ta.mu.Unlock()
	if err := ta.beginSwap(); err != nil {
		t.Fatal(err)
	}
	if err := ta.startMatchDay(false, false, false); err == nil || !strings.Contains(err.Error(), "restarting") {
		t.Errorf("match day while restarting: %v", err)
	}
	ta.endSwap()
}

func TestOldLogsAreRemoved(t *testing.T) {
	ta := newTestApp(t)
	dir := filepath.Dir(LogFile())
	os.MkdirAll(dir, 0o755)
	first := time.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)
	name := func(i int) string {
		return filepath.Join(dir, "cricketstream-"+first.AddDate(0, 0, i).Format("2006-01-02")+".log")
	}
	for i := range logDays + 5 {
		os.WriteFile(name(i), []byte("x"), 0o644)
	}
	mine := filepath.Join(dir, "cricketstream-2019-notes.log")
	os.WriteFile(mine, []byte("x"), 0o644)
	pruneLogs()
	e, _ := os.ReadDir(dir)
	if len(e) != logDays-1+1 { // today's makes it up to logDays; and the file that isn't ours
		t.Errorf("%d files", len(e))
	}
	_, gone := os.Stat(name(5))
	_, kept := os.Stat(name(6))
	if _, err := os.Stat(mine); err != nil || gone == nil || kept != nil {
		t.Errorf("notes %v, day 5 %v, day 6 %v", err, gone, kept)
	}
	_ = ta
}

// A window left open for days offers a release that came out meanwhile, but doesn't look
// during match day.
func TestAWindowLeftOpenFindsALaterRelease(t *testing.T) {
	f := newFakeRelease(t, "v3.0.0", "x")
	good := updateHTTP
	var asked atomic.Int32
	var tag atomic.Value
	tag.Store("v3.0.0")
	updateHTTP = roundTrip(func(r *http.Request) (*http.Response, error) {
		asked.Add(1)
		return good.RoundTrip(r)
	})
	f.srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"tag_name":%q,"assets":[]}`, tag.Load())
	})
	saved := updateEvery
	updateEvery = 5 * time.Millisecond
	ta := newTestApp(t)
	ta.mu.Lock()
	ta.phase = phRunning
	ta.mu.Unlock()
	ended := make(chan struct{})
	go func() { ta.watchForUpdates("3.0.0"); close(ended) }()
	t.Cleanup(func() { ta.quit(); <-ended; updateEvery = saved })
	time.Sleep(200 * time.Millisecond)
	tag.Store("v3.1.0")
	time.Sleep(100 * time.Millisecond)
	if n := asked.Load(); n != 1 || ta.upd.status() != nil {
		t.Errorf("asked %d times in match day: %v", n, ta.upd.status())
	}
	ta.mu.Lock()
	ta.phase = phHome
	ta.mu.Unlock()
	for i := 0; i < 200 && ta.upd.status() == nil; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if st := ta.upd.status(); st == nil || st["latest"] != "3.1.0" {
		t.Errorf("offered %v", st)
	}
}
