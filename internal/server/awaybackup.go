package server

// A second copy of the backups, off this computer: they're beside the originals, so one dead
// disk took both. They go into a folder the club chooses. With Google Drive's own app on the
// computer that's its folder, and Drive uploads what's put there; a USB stick or another cloud
// app's folder works the same way. So there's no login of Drive's in here to look after.
//
// What goes: each day's match data, and the club file (settings and pictures) WITHOUT the
// passwords and keys, since the folder may be shared or left in a stick.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"cricketstream/internal/safefile"
)

// awayKeep is how many days of each are kept there.
const awayKeep = 30

// ExportClub writes the club file without its secrets. Set by internal/clubpack, which
// imports this package.
var ExportClub func(io.Writer) error

var (
	awayMu      sync.Mutex // one copy at a time
	awayStatMu  sync.Mutex
	awayRunning bool
)

type awayStatus struct {
	At    float64 `json:"at"` // the last copy that worked
	Error string  `json:"error,omitempty"`
}

func awayStatusFile() string { return filepath.Join(dbBackupDir(), "second_copy.json") }

func readAwayStatus() (s awayStatus) {
	b, _ := os.ReadFile(awayStatusFile())
	json.Unmarshal(b, &s)
	return s
}

var notInName = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// awayDir is this computer's folder in the chosen one: two computers may share a Drive.
func awayDir(folder string) string {
	name, _ := os.Hostname()
	if name = strings.Trim(notInName.ReplaceAllString(name, "-"), "-"); name == "" {
		name = "computer"
	}
	return filepath.Join(folder, "CricketStream backups", name)
}

// CopyBackupsAway copies what the chosen folder hasn't got. nil with no folder chosen.
func CopyBackupsAway() (err error) {
	folder := trim(gs(LoadState(), "backup_folder", ""))
	if folder == "" {
		return nil
	}
	awayMu.Lock()
	defer awayMu.Unlock()
	setAwayRunning(true)
	defer setAwayRunning(false)
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("%v", p)
		}
		s := readAwayStatus()
		if s.Error = ""; err != nil {
			s.Error = err.Error()
		} else {
			s.At = now()
		}
		if os.MkdirAll(dbBackupDir(), 0o755) == nil {
			b, _ := json.Marshal(s)
			safefile.Write(awayStatusFile(), b, 0o600)
		}
	}()
	if !filepath.IsAbs(folder) {
		return errors.New("that isn't a whole folder path, like G:\\My Drive")
	}
	// Never made: with Drive signed out or the stick out it isn't there, and a folder made in
	// its place would look like a backup while being on this same disk.
	if !isDir(folder) {
		return errors.New("the folder isn't there. Is Google Drive open and signed in, or the USB stick in?")
	}
	to := awayDir(folder)
	if err := os.MkdirAll(to, 0o755); err != nil {
		return err
	}
	for _, day := range dbBackups() {
		name := "match_data-" + day + ".db"
		from := filepath.Join(dbBackupDir(), name)
		if sameCopy(from, filepath.Join(to, name)) {
			continue
		}
		b, err := os.ReadFile(from)
		if err != nil {
			return err
		}
		if err := safefile.Write(filepath.Join(to, name), b, 0o600); err != nil {
			return err
		}
	}
	if ExportClub != nil {
		var b strings.Builder
		if err := ExportClub(&b); err != nil {
			return err
		}
		name := "club-settings-" + dbBackupNow().Format("2006-01-02") + ".zip"
		if err := safefile.Write(filepath.Join(to, name), []byte(b.String()), 0o600); err != nil {
			return err
		}
	}
	pruneAway(to, "match_data", ".db")
	pruneAway(to, "club-settings", ".zip")
	return nil
}

// sameCopy: the same size, and written after it.
func sameCopy(from, to string) bool {
	a, err1 := os.Stat(from)
	b, err2 := os.Stat(to)
	return err1 == nil && err2 == nil && a.Size() == b.Size() && !b.ModTime().Before(a.ModTime())
}

func pruneAway(dir, name, ext string) {
	entries, _ := os.ReadDir(dir)
	var days []string
	for _, e := range entries {
		day, ok := strings.CutPrefix(strings.TrimSuffix(e.Name(), ext), name+"-")
		if ok && !e.IsDir() && strings.HasSuffix(e.Name(), ext) && backupDay.MatchString(day) {
			days = append(days, day)
		}
	}
	for sort.Strings(days); len(days) > awayKeep; days = days[1:] {
		os.Remove(filepath.Join(dir, name+"-"+days[0]+ext))
	}
}

func setAwayRunning(on bool) {
	awayStatMu.Lock()
	awayRunning = on
	awayStatMu.Unlock()
}

// copyAwayQuietly is CopyBackupsAway for the loops: nothing about it can stop anything else.
func copyAwayQuietly() {
	if err := CopyBackupsAway(); err != nil {
		say("  ⚠  The second copy of the backups wasn't made: %v", err)
	}
}

// AwayBackupStatus is the panel's line about it.
func AwayBackupStatus() M {
	folder := trim(gs(LoadState(), "backup_folder", ""))
	s := readAwayStatus()
	awayStatMu.Lock()
	running := awayRunning
	awayStatMu.Unlock()
	out := M{"ok": true, "folder": folder, "running": running, "error": s.Error, "last": "", "drive": ""}
	if s.At != 0 {
		out["last"] = time.Unix(int64(s.At), 0).Format("Mon 2 Jan, 15:04")
	}
	if folder != "" {
		out["to"] = awayDir(folder)
	} else {
		out["drive"] = findGoogleDrive()
	}
	return out
}

// driveCandidates are where Google Drive's app puts its folder. Swappable for tests.
var driveCandidates = func() []string {
	home, _ := os.UserHomeDir()
	var out []string
	if runtime.GOOS == "windows" {
		for c := 'G'; c <= 'Z'; c++ { // it takes G, or the next one free
			out = append(out, string(c)+`:\My Drive`)
		}
		for c := 'D'; c < 'G'; c++ {
			out = append(out, string(c)+`:\My Drive`)
		}
	}
	mac, _ := filepath.Glob(filepath.Join(home, "Library", "CloudStorage", "GoogleDrive-*", "My Drive"))
	return append(append(out, mac...), filepath.Join(home, "My Drive"))
}

// findGoogleDrive is Drive's folder on this computer, "" without one. A drive letter that's a
// network one gone away can take a long time to say so, so it isn't waited for.
func findGoogleDrive() string {
	found := make(chan string, 1)
	go func() {
		for _, p := range driveCandidates() {
			if isDir(p) {
				found <- p
				return
			}
		}
		found <- ""
	}()
	select {
	case p := <-found:
		return p
	case <-time.After(3 * time.Second):
		return ""
	}
}

func pcSecondCopy(st M) CheckResult {
	folder := trim(gs(st, "backup_folder", ""))
	if folder == "" {
		return extra("The backups are only on this computer.",
			"Keep a second copy in Google Drive or on a USB stick (After the match → Match data).")
	}
	s := readAwayStatus()
	switch {
	case !isDir(folder):
		return chk("warn", "The folder for the second copy of the backups isn't there.",
			"Open Google Drive on this computer and check it's signed in, or put the USB stick in.")
	case s.Error != "":
		return chk("warn", "The last second copy of the backups didn't work: "+s.Error, "Try Copy now (After the match → Match data).")
	case s.At == 0:
		return chk("ok", "The second copy of the backups is made the next time match day starts.", "")
	}
	return chk("ok", "Last copied "+time.Unix(int64(s.At), 0).Format("Mon 2 Jan, 15:04")+".", "")
}
