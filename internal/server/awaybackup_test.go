package server

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSecondCopyOfBackups(t *testing.T) {
	backupSandbox(t)
	saved := ExportClub
	ExportClub = func(w io.Writer) error { _, err := io.WriteString(w, "club"); return err }
	t.Cleanup(func() { ExportClub = saved })
	if err := CopyBackupsAway(); err != nil || AwayBackupStatus()["last"] != "" {
		t.Fatalf("with no folder chosen: %v", err)
	}
	stick := filepath.Join(t.TempDir(), "stick")
	setState(t, M{"backup_folder": stick})
	// The stick's out: said, and nothing made in its place.
	if err := CopyBackupsAway(); err == nil || isDir(stick) {
		t.Fatalf("no stick: %v", err)
	}
	if r := pcSecondCopy(LoadState()); r.Status != "warn" {
		t.Error(r)
	}
	os.Mkdir(stick, 0o755)
	addMatch(t, "a")
	if err := BackupDB(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := CopyBackupsAway(); err != nil {
		t.Fatal(err)
	}
	to := filepath.Join(awayDir(stick), "match_data-2026-06-06.db")
	if n := matchesIn(t, to); n != 1 {
		t.Fatal(n)
	}
	// The same day's later one replaces it.
	addMatch(t, "b")
	time.Sleep(20 * time.Millisecond)
	BackupDB(context.Background())
	later := time.Now().Add(time.Second)
	os.Chtimes(dbBackupFile(dbBackupNow()), later, later)
	if err := CopyBackupsAway(); err != nil {
		t.Fatal(err)
	}
	if n := matchesIn(t, to); n != 2 {
		t.Errorf("%d matches in the second copy, not 2", n)
	}
	st := AwayBackupStatus()
	if st["last"] == "" || st["error"] != "" {
		t.Error(st)
	}
	if r := pcSecondCopy(LoadState()); r.Status != "ok" {
		t.Error(r)
	}
	// Old ones go; somebody's own file doesn't.
	dir := awayDir(stick)
	for i := 0; i < awayKeep+3; i++ {
		os.WriteFile(filepath.Join(dir, "match_data-"+time.Date(2025, 1, 1+i, 0, 0, 0, 0, time.UTC).Format("2006-01-02")+".db"), nil, 0o600)
	}
	os.WriteFile(filepath.Join(dir, "match_data-mine.db"), nil, 0o600)
	CopyBackupsAway()
	n := 0
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "match_data-20") {
			n++
		}
	}
	if n != awayKeep || !fileExists(filepath.Join(dir, "match_data-mine.db")) || !fileExists(to) {
		t.Errorf("%d kept", n)
	}
}

// The panel: Drive's folder is offered, chosen and copied to; only with a login.
func TestSecondCopyFromThePanel(t *testing.T) {
	s := newTestServer(t, "")
	drive := t.TempDir()
	saved := driveCandidates
	driveCandidates = func() []string { return []string{filepath.Join(drive, "nope"), drive} }
	t.Cleanup(func() { driveCandidates = saved })
	_, d := s.getJSON("/data/second_copy")
	mustEq(t, d["drive"], any(drive))
	s.postJSON("/state", M{"backup_folder": drive})
	_, d = s.postJSON("/data/second_copy", M{})
	if d["ok"] != true || d["last"] == "" {
		t.Fatal(d)
	}
}
