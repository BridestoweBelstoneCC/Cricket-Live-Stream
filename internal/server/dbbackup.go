package server

// A copy of the match database for each day it's used (backups/match_data-<day>.db): every
// ball, scorecard, clip and chapter time is in one file, and a damaged one took the lot.
// The settings go with it (config.ini and match_state.json): LoadState uses the panel's by
// itself if the file is damaged.
//
// The copy is SQLite's own (VACUUM INTO), whole whatever the server is writing, on a
// connection of its own: the write-ahead log means it never holds up a ball being logged.
// It's made beside its final name and checked before it takes it, so a day's good copy is
// only ever replaced by another good one, and old ones only go once a new one is in.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"cricketstream/internal/ini"
	"cricketstream/internal/safefile"
)

// dbBackupKeep is how many days' copies are kept: days CricketStream was used, so for most
// clubs about two months of matches.
const dbBackupKeep = 10

var (
	dbBackupMu  sync.Mutex
	dbBackupNow = time.Now // swappable
)

func dbBackupDir() string { return filepath.Join(filepath.Dir(DBFile), "backups") }

func dbBackupFile(t time.Time) string {
	return filepath.Join(dbBackupDir(), "match_data-"+t.Format("2006-01-02")+".db")
}

var backupDay = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// backupDays are the days there's a copy of name-<day>ext for, oldest first.
func backupDays(name, ext string) []string {
	var days []string
	entries, _ := os.ReadDir(dbBackupDir())
	for _, e := range entries {
		if day, ok := strings.CutPrefix(e.Name(), name+"-"); ok && !e.IsDir() {
			if day, ok = strings.CutSuffix(day, ext); ok && backupDay.MatchString(day) {
				days = append(days, day)
			}
		}
	}
	sort.Strings(days)
	return days
}

func dbBackups() []string { return backupDays("match_data", ".db") }

// pruneBackups keeps the last dbBackupKeep days of one file's copies.
func pruneBackups(name, ext string) {
	for days := backupDays(name, ext); len(days) > dbBackupKeep; days = days[1:] {
		os.Remove(filepath.Join(dbBackupDir(), name+"-"+days[0]+ext))
	}
}

// backupSettings copies config.ini and the panel's settings, each only if it reads as it
// should: a damaged one never replaces the day's good copy.
func backupSettings() error {
	dbBackupMu.Lock()
	defer dbBackupMu.Unlock()
	day := dbBackupNow().Format("2006-01-02")
	var failed error
	for _, f := range []struct {
		path, name, ext string
		good            func([]byte) bool
	}{
		{StateFile, "match_state", ".json", func(b []byte) bool { return decodeState(b) != nil }},
		{filepath.Join(appDir, "config.ini"), "config", ".ini", func(b []byte) bool {
			c, err := ini.Parse(b)
			return err == nil && c.Get("Club", "name", "") != ""
		}},
	} {
		b, err := os.ReadFile(f.path)
		if err != nil || !f.good(b) {
			continue
		}
		if err := os.MkdirAll(dbBackupDir(), 0o755); err != nil {
			return err
		}
		if err := safefile.Write(filepath.Join(dbBackupDir(), f.name+"-"+day+f.ext), b, 0o600); err != nil {
			failed = err
			continue
		}
		pruneBackups(f.name, f.ext)
	}
	return failed
}

func decodeState(b []byte) M {
	var m M
	if json.Unmarshal(b, &m) != nil || len(m) == 0 {
		return nil
	}
	return m
}

// settingsFromBackup is the panel's settings from the newest copy that reads, and
// its day; nil without one.
func settingsFromBackup() (M, string) {
	days := backupDays("match_state", ".json")
	for i := len(days) - 1; i >= 0; i-- {
		b, err := os.ReadFile(filepath.Join(dbBackupDir(), "match_state-"+days[i]+".json"))
		if err != nil {
			continue
		}
		if m := decodeState(b); m != nil {
			return m, days[i]
		}
	}
	return nil, ""
}

// keepDamaged puts a file that can't be read aside, for whoever's asked to look at it.
func keepDamaged(path string, b []byte) string {
	p := path + ".damaged"
	os.WriteFile(p, b, 0o600)
	return p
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
	pruneBackups("match_data", ".db")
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
	if err := backupSettings(); err != nil {
		say("  ⚠  Today's copy of the settings wasn't made: %v", err)
	}
	if err := BackupDB(ctx); err != nil && !errors.Is(err, errNothingToBackUp) {
		say("  ⚠  Today's copy of the match data wasn't made: %v", err)
	}
}

// StartDBBackup makes the day's copy when the server starts, and looks every hour for a new
// day. One already made today is left alone: the end of match day replaces it (Run).
func StartDBBackup() {
	go func() {
		first := true
		for {
			made := first // the last match's copy may have been made as the computer went off
			if days := backupDays("match_state", ".json"); len(days) == 0 ||
				days[len(days)-1] != dbBackupNow().Format("2006-01-02") || !fileExists(dbBackupFile(dbBackupNow())) {
				backupDBQuietly(time.Minute)
				made = true
			}
			// Tried again each hour while it isn't working: Drive may only just have opened.
			if made || readAwayStatus().Error != "" {
				copyAwayQuietly()
			}
			first = false
			time.Sleep(time.Hour)
		}
	}()
}
