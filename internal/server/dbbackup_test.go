package server

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func backupSandbox(t *testing.T) {
	t.Helper()
	sandbox(t, "")
	DBInit()
	day := time.Date(2026, 6, 6, 12, 0, 0, 0, time.Local)
	saved := dbBackupNow
	dbBackupNow = func() time.Time { return day }
	t.Cleanup(func() { dbBackupNow = saved })
}

func addMatch(t *testing.T, id string) {
	t.Helper()
	withDBExec(t, "INSERT INTO matches(match_id,date,home,away) VALUES(?,?,?,?)", id, "2026-06-06", "Home CC", "Away CC")
}

func matchesIn(t *testing.T, path string) int {
	t.Helper()
	h, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	n := 0
	if err := h.QueryRow("SELECT COUNT(*) FROM matches").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// The copy has what's only in the write-ahead log so far, a later one of the same day
// takes its place, and nothing's left beside it.
func TestBackupDB(t *testing.T) {
	backupSandbox(t)
	ctx := context.Background()
	if err := BackupDB(ctx); !errors.Is(err, errNothingToBackUp) || len(dbBackups()) != 0 {
		t.Fatalf("an empty database: %v %v", err, dbBackups())
	}
	addMatch(t, "a")
	for want := 1; want <= 2; want++ {
		if err := BackupDB(ctx); err != nil {
			t.Fatal(err)
		}
		if n := matchesIn(t, dbBackupFile(dbBackupNow())); n != want {
			t.Fatalf("%d matches in the copy, want %d", n, want)
		}
		addMatch(t, "b"+string(rune('0'+want)))
	}
	if e, _ := os.ReadDir(dbBackupDir()); len(e) != 1 {
		t.Errorf("left behind: %v", e)
	}
	if d := DBStatus(); d["last_backup"] != "2026-06-06" || d["backups"] != 1 {
		t.Errorf("%v", d)
	}
}

// Written to at the same time, as in a match: neither waits on the other's lock.
func TestBackupDBWhileABallIsBeingLogged(t *testing.T) {
	backupSandbox(t)
	addMatch(t, "a")
	err := withDB(func(tx *sql.Tx) error {
		if _, err := tx.Exec("INSERT INTO matches(match_id) VALUES('half')"); err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		return BackupDB(ctx)
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := matchesIn(t, dbBackupFile(dbBackupNow())); n != 1 {
		t.Errorf("%d matches: the copy has half a write in it", n)
	}
}

func TestBackupDBKeepsTheLastTen(t *testing.T) {
	backupSandbox(t)
	addMatch(t, "a")
	other := filepath.Join(dbBackupDir(), "config-20260101.ini")
	os.MkdirAll(dbBackupDir(), 0o755)
	os.WriteFile(other, []byte("x"), 0o644)
	first := dbBackupNow()
	for i := range dbBackupKeep + 3 {
		dbBackupNow = func() time.Time { return first.AddDate(0, 0, 7*i) }
		if err := BackupDB(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	days := dbBackups()
	if len(days) != dbBackupKeep || days[0] != "2026-06-27" || !fileExists(other) {
		t.Errorf("%v, the other file there: %v", days, fileExists(other))
	}
}

// A damaged database is never copied over the day's good one.
func TestBackupDBKeepsTheGoodCopyWhenTheDatabaseIsDamaged(t *testing.T) {
	backupSandbox(t)
	addMatch(t, "a")
	if err := BackupDB(context.Background()); err != nil {
		t.Fatal(err)
	}
	closeDB()
	b, err := os.ReadFile(DBFile)
	if err != nil {
		t.Fatal(err)
	}
	for i := 4096; i < len(b); i++ {
		b[i] = 0xA5
	}
	os.WriteFile(DBFile, b, 0o644)
	if err := BackupDB(context.Background()); err == nil {
		t.Error("a damaged database was copied")
	}
	if n := matchesIn(t, dbBackupFile(dbBackupNow())); n != 1 {
		t.Errorf("the good copy has %d matches", n)
	}
	if e, _ := os.ReadDir(dbBackupDir()); len(e) != 1 {
		t.Errorf("left behind: %v", e)
	}
}

// The settings file damaged with the laptop off (a power cut): the last copy's used, not
// the defaults, and saving a change keeps the rest.
func TestDamagedSettingsComeBackFromTheCopy(t *testing.T) {
	backupSandbox(t)
	UpdateState(func(s M) { s["home_team"], s["sponsor_name"] = "Bradfield CC", "The Mill" })
	cfg := filepath.Join(appDir, "config.ini")
	os.WriteFile(cfg, []byte("[Club]\nname = Bradfield CC\n"), 0o600)
	if err := backupSettings(); err != nil {
		t.Fatal(err)
	}
	restart := func() {
		stateCacheMu.Lock()
		lastGoodState, stateCache, stateCacheKey = nil, nil, stateKey{}
		stateCacheMu.Unlock()
	}
	for _, bad := range []string{"", "\x00\x00\x00\x00", `{"home_team": "Brad`} {
		os.WriteFile(StateFile, []byte(bad), 0o600)
		os.WriteFile(cfg, []byte(bad), 0o600)
		if err := backupSettings(); err != nil { // never over the good copies
			t.Fatal(err)
		}
		if s := LoadExistingState(); s["home_team"] != "Bradfield CC" {
			t.Errorf("match day would start from %v", s["home_team"])
		}
		restart()
		if s := LoadState(); s["home_team"] != "Bradfield CC" || s["sponsor_name"] != "The Mill" {
			t.Fatalf("%q: %v", bad, s["home_team"])
		}
		if b, _ := os.ReadFile(StateFile + ".damaged"); string(b) != bad {
			t.Errorf("damaged file not kept: %q", b)
		}
		UpdateState(func(s M) { s["sponsor_name"] = "The Mill" })
		restart()
		if s := LoadState(); s["home_team"] != "Bradfield CC" {
			t.Errorf("after a save: %v", s["home_team"])
		}
		if b, _ := os.ReadFile(filepath.Join(dbBackupDir(), "config-2026-06-06.ini")); len(b) < 20 {
			t.Errorf("the config copy: %q", b)
		}
	}
}
