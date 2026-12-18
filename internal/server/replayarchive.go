package server

// Keeping every replay ("replay_archive", on by default). The replay folder is a rolling
// buffer (max_clips: the oldest are deleted), and camera 2's view is cut only for a
// wicket, to play on air. With this on, each replay's clip is also kept in
// <replays>/match-replays/<date>/, named by its time and why it was saved, and with a
// camera 2 set up, camera 2's view of the same seconds is cut and kept beside it, for
// every replay (four, six, wicket, fifty...), whether or not it's played.
//
// The archive is a subfolder, so the replay folder's own scan (listClips, newest played)
// never sees it. A hard link costs no copying and no space until the buffer deletes its
// name for the clip; across drives it's a copy. Never with the disk nearly full: the
// match recording and the replay buffer matter more.

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
)

const archiveMinFree = 10 << 30 // bytes free on the replay drive, or nothing's kept

var (
	archiveDiskFree = diskFreeBytes // swappable for tests
	archiveMu       sync.Mutex
	archiveWarned   string // the day the "disk is full" line was printed
)

// replayArchiveOn: keep every replay (both angles, with two cameras).
func replayArchiveOn(st M) bool { return gb(st, "replay_archive", true) }

// sideRecordWanted: record camera 2's ring of segments, for side-on wicket replays on
// air or for keeping every replay's second angle.
func sideRecordWanted(st M) bool {
	return trim(gs(st, "camera2_rtsp_url", "")) != "" &&
		(gb(st, "replay_side_on", false) || replayArchiveOn(st))
}

// replayArchiveDir is today's folder of kept replays.
func replayArchiveDir(st M, at time.Time) string {
	return filepath.Join(replayFolder(st), "match-replays", at.Format("2006-01-02"))
}

// archiveName is "14-03-22 SIX - Smith 45 - 120-4 (23.2 ov) - camera 1.mp4": sorts by
// time, and says what it was and who, from the replay's caption (the reason alone when
// there's none). Only what a file name can hold on every system.
func archiveName(at time.Time, label, angle, ext string) string {
	label = strings.ReplaceAll(label, "·", "-")
	var b strings.Builder
	for _, r := range label {
		if r == ' ' || r == '-' || r == '.' || r == '(' || r == ')' || r == '\'' || r == ',' ||
			unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	why := strings.Join(strings.Fields(b.String()), " ")
	why = strings.Trim(why, " -.")
	if r := []rune(why); len(r) > 100 {
		why = strings.TrimSpace(string(r[:100]))
	}
	if why == "" {
		why = "Replay"
	}
	if ext == "" {
		ext = ".mp4"
	}
	return fmt.Sprintf("%s %s - %s%s", at.Format("15-04-05"), why, angle, ext)
}

// archiveReplay keeps src in today's archive as the given angle, named by label (the
// replay's caption, or its reason), and returns where ("" if it wasn't kept). Never
// panics: a replay on air matters more than keeping it.
func archiveReplay(st M, src, label, angle string, at time.Time) (kept string) {
	defer func() {
		if recover() != nil {
			kept = ""
		}
	}()
	if src == "" || !fileExists(src) {
		return ""
	}
	if rehearsalMatchID() != "" {
		return "" // a practice match keeps nothing: it says so
	}
	dir := replayArchiveDir(st, at)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		say("  ⚠  Couldn't keep the replay: %v", err)
		return ""
	}
	if free, err := archiveDiskFree(dir); err == nil && free < archiveMinFree {
		archiveMu.Lock()
		day := at.Format("2006-01-02")
		if archiveWarned != day {
			archiveWarned = day
			say("  ⚠  Not keeping replays: under %d GB free on the replay drive", archiveMinFree>>30)
		}
		archiveMu.Unlock()
		return ""
	}
	name := archiveName(at, label, angle, filepath.Ext(src))
	dst := filepath.Join(dir, name)
	for i := 2; fileExists(dst); i++ { // two replays in one second
		dst = filepath.Join(dir, strings.TrimSuffix(name, filepath.Ext(name))+fmt.Sprintf(" (%d)", i)+filepath.Ext(name))
	}
	if os.Link(src, dst) != nil {
		if err := copyFile(src, dst); err != nil {
			os.Remove(dst)
			say("  ⚠  Couldn't keep the replay: %v", err)
			return ""
		}
	}
	return dst
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
