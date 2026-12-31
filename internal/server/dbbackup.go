package server

// A copy of the match database for each day it's used (backups/match_data-<day>.db): every
// ball, scorecard, clip and chapter time is in one file, and a damaged one took the lot.
//
// The copy is SQLite's own (VACUUM INTO), whole whatever the server is writing, on a
// connection of its own: the write-ahead log means it never holds up a ball being logged.
// It's made beside its final name and checked before it takes it, so a day's good copy is
// only ever replaced by another good one, and old ones only go once a new one is in.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"
)

// dbBackupKeep is how many days' copies are kept: days CricketStream was used, so for most
// clubs about two months of matches.
const dbBackupKeep = 10

var (
	dbBackupMu   sync.Mutex
	dbBackupNow  = time.Now // swappable
	dbBackupName = regexp.MustCompile(`^match_data-(\d{4}-\d{2}-\d{2})\.db$`)
)

func dbBackupDir() string { return filepath.Join(filepath.Dir(DBFile), "backups") }

func dbBackupFile(t time.Time) string {
	return filepath.Join(dbBackupDir(), "match_data-"+t.Format("2006-01-02")+".db")
}

// dbBackups are the days there's a copy of, oldest first.
func dbBackups() []string {
	var days []string
	entries, _ := os.ReadDir(dbBackupDir())
	for _, e := range entries {
		if m := dbBackupName.FindStringSubmatch(e.Name()); m != nil && !e.IsDir() {
			days = append(days, m[1])
		}
	}
	sort.Strings(days)
	return days
}

var errNothingToBackUp = errors.New("no matches in the database yet")

// BackupDB makes today's copy, replacing an earlier one of today's. A database with nothing
// in it isn't copied: that's a new laptop, or one whose file was lost, and the copies are
// what's left of it.
func BackupDB(ctx context.Context) error {
	dbBackupMu.Lock()
	defer dbBackupMu.Unlock()
	if !fileExists(DBFile) {
		return errNothingToBackUp
	}
	src, err := sql.Open("sqlite", "file:"+filepath.ToSlash(DBFile)+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer src.Close()
	var some bool
	if err := src.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM matches) OR EXISTS(SELECT 1 FROM balls)").Scan(&some); err != nil {
		return err
	}
	if !some {
		return errNothingToBackUp
	}
	if err := os.MkdirAll(dbBackupDir(), 0o755); err != nil {
		return err
	}
	to := dbBackupFile(dbBackupNow())
	tmp := to + ".tmp"
	os.Remove(tmp) // SQLite won't write over one a killed server left
	defer os.Remove(tmp)
	if _, err := src.ExecContext(ctx, "VACUUM INTO ?", tmp); err != nil {
		return err
	}
	if err := checkDB(ctx, tmp); err != nil {
		return fmt.Errorf("the copy didn't check out: %w", err)
	}
	if err := os.Rename(tmp, to); err != nil {
		return err
	}
	days := dbBackups()
	for len(days) > dbBackupKeep {
		os.Remove(filepath.Join(dbBackupDir(), "match_data-"+days[0]+".db"))
		days = days[1:]
	}
	return nil
}

// checkDB reads a database through and says what's wrong with it.
func checkDB(ctx context.Context, path string) error {
	h, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		return err
	}
	defer h.Close()
	var res string
	if err := h.QueryRowContext(ctx, "PRAGMA quick_check(1)").Scan(&res); err != nil {
		return err
	}
	if res != "ok" {
		return errors.New(res)
	}
	return nil
}

// backupDBQuietly is BackupDB for the match-day loop: it says what went wrong, and nothing
// it does can stop anything else.
func backupDBQuietly(limit time.Duration) {
	defer func() { recover() }()
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	if err := BackupDB(ctx); err != nil && !errors.Is(err, errNothingToBackUp) {
		say("  ⚠  Today's copy of the match data wasn't made: %v", err)
	}
}

// StartDBBackup makes the day's copy when the server starts, and looks every hour for a new
// day. One already made today is left alone: the end of match day replaces it (Run).
func StartDBBackup() {
	go func() {
		for {
			if !fileExists(dbBackupFile(dbBackupNow())) {
				backupDBQuietly(time.Minute)
			}
			time.Sleep(time.Hour)
		}
	}()
}
