//go:build windows

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// buildVersion builds the app as `version`, with that version stamped into its Windows
// resources the way the release workflow does (the update checks them).
func buildVersion(t *testing.T, version, out string) {
	t.Helper()
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command")
	}
	build := exec.Command(gobin, "build", "-ldflags", "-X main.version="+version, "-o", out, ".")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v\n%s", version, err, b)
	}
	patch := exec.Command(gobin, "run", "github.com/tc-hib/go-winres@v0.3.3", "patch", "--in", "winres/winres.json",
		"--no-backup", "--product-version", version, "--file-version", strings.SplitN(version, "-", 2)[0]+".0", out)
	if b, err := patch.CombinedOutput(); err != nil {
		t.Skipf("couldn't stamp the version (go-winres): %v\n%s", err, b)
	}
}

// waitVersion waits for the copy answering on the window's port to be version, with its key.
func waitVersion(t *testing.T, pg *appPage, want string) {
	t.Helper()
	// The copy that's closing can still answer, and stop part way: only a full answer counts.
	fetch := func(path, key string) string {
		req, _ := http.NewRequest("GET", pg.base+path, nil)
		req.Header.Set("X-App-Key", key)
		r, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
		if err != nil {
			return ""
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return string(b)
	}
	deadline := time.Now().Add(30 * time.Second)
	var version string
	for time.Now().Before(deadline) {
		if k := keyRx.FindStringSubmatch(fetch("/", "")); k != nil {
			var st struct {
				Version string `json:"version"`
			}
			json.Unmarshal([]byte(fetch("/api/status", k[1])), &st)
			if version = st.Version; version == want {
				pg.key = k[1]
				return
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	t.Fatalf("waiting for v%s, the app reports %q", want, version)
}

// The whole Update now, with real programs: v3.0.0 running, v3.0.1 published (on this
// machine, unsigned but with its checksum), the update downloads, checks, swaps the file,
// and the new copy comes up on the same window port while the old one closes. Then Go back.
func TestE2EUpdateNowReplacesTheRunningApp(t *testing.T) {
	needBinary(t)
	a := newApp(t)
	v1 := filepath.Join(a.dir, "CricketStream.exe")
	v2 := filepath.Join(t.TempDir(), "CricketStream-3.0.1.exe")
	buildVersion(t, "3.0.0", v1)
	buildVersion(t, "3.0.1", v2)
	newBytes, _ := os.ReadFile(v2)
	sum := sha256.Sum256(newBytes)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	rel := "http://" + ln.Addr().String()
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/download" {
			w.Write(newBytes)
			return
		}
		fmt.Fprintf(w, `{"tag_name":"v3.0.1","assets":[{"name":"CricketStream.exe","browser_download_url":%q,"size":%d,"digest":"sha256:%s"}]}`,
			rel+"/download", len(newBytes), hex.EncodeToString(sum[:]))
	})}
	go srv.Serve(ln)
	defer srv.Close()

	port := freePort(t)
	env := append([]string{}, a.env...)
	for i, kv := range env {
		if strings.HasPrefix(kv, "CRICKETSTREAM_APP_PORT=") {
			env[i] = fmt.Sprintf("CRICKETSTREAM_APP_PORT=%d", port)
		}
	}
	env = append(env, "CRICKETSTREAM_RELEASES_API="+rel+"/latest")
	cmd := exec.Command(v1)
	cmd.Dir, cmd.Env = a.dir, env
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	oldDone := make(chan error, 1)
	go func() { oldDone <- cmd.Wait() }()
	t.Cleanup(func() { cmd.Process.Kill() })

	pg := &appPage{t: t, base: fmt.Sprintf("http://127.0.0.1:%d", port)}
	waitHTTP(t, pg.base+"/", 20*time.Second)
	pg.key = keyRx.FindStringSubmatch(get(t, pg.base+"/").body)[1]
	pg.until("the update offered", 20*time.Second, func(st map[string]any) bool {
		u, _ := st["update"].(map[string]any)
		return u != nil && u["can_update"] == true
	})
	if r := pg.api("POST", "update", map[string]any{}); r.status != 200 {
		t.Fatalf("update: %d %s", r.status, r.body)
	}
	select {
	case <-oldDone:
	case <-time.After(60 * time.Second):
		t.Fatal("the old copy didn't close")
	}

	// The new copy on the same port, as v3.0.1.
	waitVersion(t, pg, "3.0.1")
	t.Cleanup(func() { // if the test stops early, don't leave the updated copy running
		req, _ := http.NewRequest("POST", pg.base+"/api/close", strings.NewReader("{}"))
		req.Header.Set("X-App-Key", pg.key)
		req.Header.Set("Origin", pg.base)
		if r, err := (&http.Client{Timeout: 3 * time.Second}).Do(req); err == nil {
			r.Body.Close()
		}
	})
	if got, _ := os.ReadFile(v1); string(got) != string(newBytes) {
		t.Error("CricketStream.exe wasn't replaced")
	}
	st := pg.status()
	var lines []string
	for _, l := range st["log"].([]any) {
		lines = append(lines, l.(map[string]any)["t"].(string))
	}
	mustContain(t, strings.Join(lines, "\n"), "Updated to v3.0.1")
	// Go back: v3.0.0 was kept, and comes up on the same port in its place.
	if st["go_back"] != "3.0.0" {
		t.Fatalf("offered to go back to %v", st["go_back"])
	}
	if r := pg.api("POST", "go_back", map[string]any{}); r.status != 200 {
		t.Fatalf("go back: %d %s", r.status, r.body)
	}
	waitVersion(t, pg, "3.0.0")
	if got, _ := os.ReadFile(v1 + ".old"); string(got) != string(newBytes) {
		t.Error("v3.0.1 wasn't the copy set aside")
	}
	if st := pg.status(); st["go_back"] != "" {
		t.Errorf("back on v3.0.0, offered to go back to %v", st["go_back"])
	}
	pg.api("POST", "close", map[string]any{})
	waitClosed(t, port, 15*time.Second)
	// The port closes before the process has gone, and Windows keeps a running exe's file
	// locked: on a busy CI runner the temp folder's cleanup got there first ("Access is
	// denied"). Wait for the file itself to be free.
	deadline := time.Now().Add(30 * time.Second)
	for {
		err := os.Remove(v1)
		if err == nil || os.IsNotExist(err) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the updated copy never let go of its file: %v", err)
		}
		time.Sleep(300 * time.Millisecond)
	}
}
