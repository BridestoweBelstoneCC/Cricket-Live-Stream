package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"cricketstream/internal/server"
)

// A newer release: a banner on every screen of the window, and on Windows an Update now
// that replaces CricketStream.exe in place and restarts it. Asked in the background until
// it's answered once: opened as Windows starts, the wifi may not have joined yet (the mini
// PC's took 14 minutes, 2026-12-29). Any failure to ask is silent.
//
// The new file is trusted only after three checks: its SHA-256 matches the one GitHub
// publishes for the release asset; Windows accepts its signature AND it's signed by the
// same publisher as the copy running now (a signed CricketStream never "updates" to an
// unsigned or differently-signed file); and its own version resource says the version
// the release does. Until then it's only a download beside the app; the swap renames
// the running file aside (Windows allows that, not overwriting it) and puts it back if
// anything after fails.
//
// The copy set aside stays, as CricketStream.exe.old, for "Go back" in the window: an
// update that turns out wrong on a match morning is undone in seconds, with no internet.

// ReleaseSigner is the name on the certificate real releases are signed with, set when a
// signed release is built (-ldflags "-X cricketstream/internal/app.ReleaseSigner=...",
// from the repository variable RELEASE_SIGNER). With it, an update must be validly signed
// by exactly that name, whatever this copy is: comparing with the running copy alone
// trusts whoever signed it, and an unsigned copy has nobody to compare with. "" (a dev
// build, and every release until signing is set up) leaves the comparison.
var ReleaseSigner = ""

// Swappable for tests.
var (
	releasesAPI    = "https://api.github.com/repos/BridestoweBelstoneCC/Cricket-Live-Stream/releases/latest"
	releasesPage   = "https://github.com/BridestoweBelstoneCC/Cricket-Live-Stream/releases/latest"
	currentExe     = os.Executable
	updateHTTP     http.RoundTripper // nil: the default; tests trust their own TLS server
	fileSignatureF = fileSignature
	fileVersionF   = fileVersion
	relaunch       = func(exe string) error {
		cmd := exec.Command(exe)
		cmd.Dir = filepath.Dir(exe)
		cmd.Env = append(os.Environ(), UpdatedEnv+"=1")
		return cmd.Start()
	}
)

// UpdatedEnv tells the restarted copy it's the update: wait for the old one to let go of
// the window's port, and say so in the log.
const UpdatedEnv = "CRICKETSTREAM_UPDATED"

const maxDownload = 300 << 20

type releaseAsset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"` // "sha256:<hex>"
}

type updateInfo struct {
	mu       sync.Mutex
	latest   string
	tag      string // its release page is releases/tag/<tag>
	asset    *releaseAsset
	state    string // "", "downloading", "checking", "restarting", "failed"
	progress float64
	err      string
	previous string // the version set aside, to go back to ("" = none)
}

// ReleasesEnv points the update check at another releases API — an end-to-end test's
// fake release on this machine (only there may the download be plain HTTP).
const ReleasesEnv = "CRICKETSTREAM_RELEASES_API"

func loopbackURL(u string) bool {
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "http" {
		return false
	}
	ip := net.ParseIP(p.Hostname())
	return ip != nil && ip.IsLoopback()
}

// assetName is the release file for this computer.
func assetName() string {
	switch {
	case runtime.GOOS == "windows" && runtime.GOARCH == "arm64":
		return "CricketStream-arm64.exe"
	case runtime.GOOS == "windows":
		return "CricketStream.exe"
	}
	return ""
}

type ghRelease struct {
	Tag    string         `json:"tag_name"`
	Draft  bool           `json:"draft"`
	Assets []releaseAsset `json:"assets"`
}

func getRelease(u string, v any) bool {
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "CricketStream-app")
	resp, err := (&http.Client{Timeout: 8 * time.Second, Transport: updateHTTP}).Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200 && json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(v) == nil
}

// updateRetry is how long to wait before asking again when GitHub didn't answer.
var updateRetry = 3 * time.Minute

func (u *updateInfo) checkUntilAnswered(have string) {
	for !u.check(have) {
		time.Sleep(updateRetry)
	}
}

// updateEvery is how often a window left open looks again: a mini PC's is open for days,
// and one opened before a release never offered it (2026-12-31).
var updateEvery = 6 * time.Hour

// watchForUpdates asks now, then every updateEvery for as long as the window's open. Not in
// match day, nor over an update under way.
func (a *App) watchForUpdates(have string) {
	a.upd.checkUntilAnswered(have)
	for {
		select {
		case <-a.done:
			return
		case <-time.After(updateEvery):
		}
		switch a.currentPhase() {
		case phStarting, phRunning:
			continue
		}
		a.upd.mu.Lock()
		busy := a.upd.busy()
		a.upd.mu.Unlock()
		if !busy {
			a.upd.check(have)
		}
	}
}

// check asks once; false when there was no answer.
func (u *updateInfo) check(have string) bool {
	have = strings.TrimPrefix(have, "v")
	if have == "" {
		return true // a development build
	}
	// releases/latest is never a pre-release, so a beta asks the recent list too: someone
	// on beta.1 is offered beta.2 (and then the release). A release is only ever offered
	// releases.
	var rels []ghRelease
	answered := false
	if strings.Contains(have, "-") {
		answered = getRelease(strings.TrimSuffix(releasesAPI, "/latest")+"?per_page=20", &rels)
	}
	var latest ghRelease
	if getRelease(releasesAPI, &latest) {
		rels = append(rels, latest)
		answered = true
	}
	var best *ghRelease
	bestV := have
	for i := range rels {
		v := strings.TrimPrefix(rels[i].Tag, "v")
		if !rels[i].Draft && v != "" && server.VersionNewer(v, bestV) {
			best, bestV = &rels[i], v
		}
	}
	if best == nil {
		return answered
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.latest, u.tag = bestV, best.Tag
	for i := range best.Assets {
		if a := best.Assets[i]; a.Name == assetName() && (strings.HasPrefix(a.URL, "https://") || loopbackURL(a.URL)) {
			u.asset = &a
		}
	}
	return true
}

// status is nil, or the newer version, where to get it, and how an update is going.
func (u *updateInfo) status() map[string]any {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.latest == "" {
		return nil
	}
	page := releasesPage
	if u.tag != "" {
		page = strings.TrimSuffix(releasesPage, "/latest") + "/tag/" + url.PathEscape(u.tag)
	}
	return map[string]any{"latest": u.latest, "url": page, "can_update": u.asset != nil,
		"state": u.state, "progress": u.progress, "error": u.err}
}

func (u *updateInfo) set(state string, progress float64, err string) {
	u.mu.Lock()
	u.state, u.progress, u.err = state, progress, err
	u.mu.Unlock()
}

// startUpdate begins Update now (not during match day).
func (a *App) startUpdate() error {
	switch a.currentPhase() {
	case phStarting, phRunning:
		return errors.New("Stop match day first — the update restarts CricketStream.")
	}
	a.upd.mu.Lock()
	asset, latest, busy := a.upd.asset, a.upd.latest, a.upd.busy()
	if asset != nil && !busy {
		a.upd.state, a.upd.progress, a.upd.err = "downloading", 0, "" // before a second press
	}
	a.upd.mu.Unlock()
	if asset == nil {
		return errors.New("There's no update to install here — download it from the releases page.")
	}
	if busy {
		return nil
	}
	go func() {
		defer crashed()
		if err := a.performUpdate(*asset, latest); err != nil {
			a.upd.set("failed", 0, err.Error())
			fmt.Println("  ✗ Update didn't go ahead: " + err.Error())
		}
	}()
	return nil
}

func (a *App) performUpdate(asset releaseAsset, latest string) error {
	exe, err := resolvedExe()
	if err != nil {
		return err
	}
	dl := exe + ".download"
	defer os.Remove(dl)
	fmt.Printf("  Downloading CricketStream v%s...\n", latest)
	a.upd.set("downloading", 0, "")
	sum, err := download(asset, dl, func(p float64) { a.upd.set("downloading", p, "") })
	if err != nil {
		return fmt.Errorf("the download failed (%w) — try again, or download it from the releases page", err)
	}

	a.upd.set("checking", 1, "")
	if want, ok := strings.CutPrefix(asset.Digest, "sha256:"); ok && !strings.EqualFold(want, sum) {
		return errors.New("the download doesn't match the release's checksum — it was damaged or isn't the real file")
	}
	curSigner, curErr := fileSignatureF(exe)
	newSigner, newErr := fileSignatureF(dl)
	switch {
	case ReleaseSigner != "" && newErr != nil:
		return fmt.Errorf("the download isn't validly signed (%v) — real releases are signed by %s", newErr, ReleaseSigner)
	case ReleaseSigner != "" && newSigner != ReleaseSigner:
		return fmt.Errorf("the download is signed by %q, not %q like every real release", newSigner, ReleaseSigner)
	case curErr == nil && newErr != nil:
		return fmt.Errorf("the download isn't validly signed (%v) — this copy is, so it won't be replaced by it", newErr)
	case curErr == nil && newSigner != curSigner:
		return fmt.Errorf("the download is signed by %q, not %q like this copy", newSigner, curSigner)
	case curErr != nil && newErr != nil && asset.Digest == "":
		return errors.New("the download has neither a signature nor a published checksum to check it against")
	}
	if v := strings.TrimPrefix(fileVersionF(dl), "v"); v != latest {
		return fmt.Errorf("the download says it's version %q, not %s", v, latest)
	}

	// The swap: the running file aside, the new one in its place, then start it.
	if err := a.beginSwap(); err != nil {
		return err
	}
	swapped := false
	defer func() {
		if !swapped {
			a.endSwap()
		}
	}()
	old := exe + ".old"
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		return fmt.Errorf("couldn't move this copy aside (%w) — is the folder read-only?", err)
	}
	if err := os.Rename(dl, exe); err != nil {
		os.Rename(old, exe)
		return fmt.Errorf("couldn't put the new copy in place: %w", err)
	}
	a.upd.set("restarting", 1, "")
	fmt.Printf("  ✓ Checked (%s) — restarting as v%s\n", map[bool]string{true: "signed by " + newSigner, false: "checksum matches"}[newErr == nil], latest)
	if err := relaunch(exe); err != nil {
		os.Remove(exe)
		os.Rename(old, exe)
		return fmt.Errorf("the new copy wouldn't start (%w) — this one is back as it was", err)
	}
	swapped = true
	a.quit()
	return nil
}

// busy: an update is under way. Caller holds u.mu.
func (u *updateInfo) busy() bool {
	return u.state == "downloading" || u.state == "checking" || u.state == "restarting"
}

// beginSwap claims the restart: refused once match day has started (a download takes long
// enough to start one), and match day is refused after it, until endSwap.
func (a *App) beginSwap() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.launcherOn || a.phase == phStarting || a.phase == phRunning {
		return errors.New("match day has started, and this restarts CricketStream — press it again once match day has stopped")
	}
	a.swapping = true
	return nil
}

func (a *App) endSwap() {
	a.mu.Lock()
	a.swapping = false
	a.mu.Unlock()
}

// findPrevious notes the version an update set aside, if it's older than this one (after
// going back it's the newer one, which Update now offers).
func (u *updateInfo) findPrevious(have string) {
	exe, err := resolvedExe()
	if err != nil {
		return
	}
	v, have := strings.TrimPrefix(fileVersionF(exe+".old"), "v"), strings.TrimPrefix(have, "v")
	if v == "" || have == "" || !server.VersionNewer(have, v) {
		v = ""
	}
	u.mu.Lock()
	u.previous = v
	u.mu.Unlock()
}

func (u *updateInfo) goBackTo() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.previous
}

func resolvedExe() (string, error) {
	exe, err := currentExe()
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	return exe, nil
}

// goBack puts the copy the last update set aside back and starts it; this one is set aside
// in its place. That file was the running CricketStream until the update, in the folder
// this one runs from, so there's nothing to check it against but its version. The caller
// closes this copy (a.quit) once the page has its answer.
func (a *App) goBack() error {
	a.upd.mu.Lock()
	want, busy := a.upd.previous, a.upd.busy()
	a.upd.mu.Unlock()
	if want == "" {
		return errors.New("There's no earlier version kept here to go back to.")
	}
	if busy {
		return errors.New("An update is under way — wait for it to finish.")
	}
	switch a.currentPhase() {
	case phStarting, phRunning:
		return errors.New("Stop match day first — going back restarts CricketStream.")
	}
	exe, err := resolvedExe()
	if err != nil {
		return err
	}
	old, aside := exe+".old", exe+".goingback.old"
	if v := strings.TrimPrefix(fileVersionF(old), "v"); v != want {
		return fmt.Errorf("The earlier version isn't there any more (%s).", filepath.Base(old))
	}
	if err := a.beginSwap(); err != nil {
		return err
	}
	fail := func(err error) error {
		a.endSwap()
		fmt.Println("  ✗ Going back didn't go ahead: " + err.Error())
		return err
	}
	os.Remove(aside)
	if err := os.Rename(exe, aside); err != nil {
		return fail(fmt.Errorf("Couldn't move this copy aside (%w) — is the folder read-only?", err))
	}
	if err := os.Rename(old, exe); err != nil {
		os.Rename(aside, exe)
		return fail(fmt.Errorf("Couldn't put v%s back: %w", want, err))
	}
	fmt.Printf("  Going back to v%s...\n", want)
	if err := relaunch(exe); err != nil {
		os.Rename(exe, old)
		os.Rename(aside, exe)
		return fail(fmt.Errorf("v%s wouldn't start (%w) — this version is back as it was", want, err))
	}
	os.Rename(aside, old)
	return nil
}

// download fetches the asset to path, reporting progress 0..1; its SHA-256 in hex.
func download(asset releaseAsset, path string, progress func(float64)) (string, error) {
	req, _ := http.NewRequest("GET", asset.URL, nil)
	req.Header.Set("User-Agent", "CricketStream-app")
	resp, err := (&http.Client{Timeout: 10 * time.Minute, Transport: updateHTTP}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	total := asset.Size
	if total <= 0 {
		total = resp.ContentLength
	}
	var got int64
	buf := make([]byte, 256<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			got += int64(n)
			if got > maxDownload {
				return "", errors.New("the download is far bigger than CricketStream")
			}
			if _, err := f.Write(buf[:n]); err != nil {
				return "", err
			}
			h.Write(buf[:n])
			if total > 0 {
				progress(float64(got) / float64(total))
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return "", rerr
		}
	}
	if asset.Size > 0 && got != asset.Size {
		return "", fmt.Errorf("got %d bytes of %d", got, asset.Size)
	}
	return hex.EncodeToString(h.Sum(nil)), f.Close()
}

// cleanUpAfterUpdate removes any half-finished download. The copy set aside stays (goBack).
func cleanUpAfterUpdate() {
	if exe, err := resolvedExe(); err == nil {
		os.Remove(exe + ".download")
	}
}
