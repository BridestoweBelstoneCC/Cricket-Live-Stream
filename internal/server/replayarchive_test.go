package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// archived lists today's kept replays, waiting up to 2s for count of them (camera 2's
// is kept once its clip is cut, on its own goroutine).
func archived(t *testing.T, folder string, count int) []string {
	t.Helper()
	dir := filepath.Join(folder, "match-replays", time.Now().Format("2006-01-02"))
	var names []string
	for i := 0; i < 40; i++ {
		names = nil
		es, _ := os.ReadDir(dir)
		for _, e := range es {
			names = append(names, e.Name())
		}
		if len(names) >= count {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	return names
}

// Every replay is kept, from both cameras, even one that isn't played side-on; and the
// rolling buffer deleting the clip doesn't take the kept one with it.
func TestEveryReplayKeptFromBothCameras(t *testing.T) {
	_, folder := replayRig(t, true, true)
	UpdateState(func(s M) { s["camera2_rtsp_url"] = "rtsp://cam2" }) // side-on replays off
	pcsMu.Lock()
	was := pcsLastState
	pcsLastState = M{"batter1": M{"name": "Smith", "runs": 45, "onStrike": true}}
	pcsMu.Unlock()
	t.Cleanup(func() { pcsMu.Lock(); pcsLastState = was; pcsMu.Unlock() })
	side := filepath.Join(t.TempDir(), "side_x.mp4")
	os.WriteFile(side, []byte("side"), 0o644)
	saved := sideOnClipFor
	sideOnClipFor = func(M, float64) (string, string) { return side, "" }
	t.Cleanup(func() { sideOnClipFor = saved })

	ObsTriggerReplay(LoadState(), "Six")
	names := archived(t, folder, 2)
	if len(names) != 2 || !strings.HasSuffix(names[0], " SIX - Smith 45 - camera 1.mp4") || !strings.HasSuffix(names[1], " SIX - Smith 45 - camera 2.mp4") {
		t.Fatalf("kept %v", names)
	}
	os.Remove(filepath.Join(folder, "Replay new.mp4")) // the buffer's limit
	dir := filepath.Join(folder, "match-replays", time.Now().Format("2006-01-02"))
	if b, _ := os.ReadFile(filepath.Join(dir, names[0])); string(b) != "y" {
		t.Fatalf("the kept clip went with the buffer's: %q", b)
	}
	// The kept ones are in a subfolder: the replay folder's own list never sees them.
	for _, c := range listClips(folder) {
		if strings.Contains(c, "match-replays") {
			t.Fatalf("listClips found a kept clip: %s", c)
		}
	}
}

func TestReplayNotKeptWhenOffOrDiskFull(t *testing.T) {
	_, folder := replayRig(t, true, true)
	UpdateState(func(s M) { s["replay_archive"] = false })
	ObsTriggerReplay(LoadState(), "Four")
	if n := archived(t, folder, 0); len(n) != 0 {
		t.Fatalf("switched off, kept %v", n)
	}

	_, folder = replayRig(t, true, true)
	saved := archiveDiskFree
	archiveDiskFree = func(string) (uint64, error) { return 2 << 30, nil }
	t.Cleanup(func() { archiveDiskFree = saved })
	ObsTriggerReplay(LoadState(), "Four")
	if n := archived(t, folder, 0); len(n) != 0 {
		t.Fatalf("disk nearly full, kept %v", n)
	}
}

// Camera 2 is recorded for keeping replays even with side-on replays off.
func TestSideRecordWanted(t *testing.T) {
	cam := M{"camera2_rtsp_url": "rtsp://x"}
	if !sideRecordWanted(cam) {
		t.Fatal("keeping replays (on by default) should record camera 2")
	}
	if sideRecordWanted(M{"camera2_rtsp_url": "rtsp://x", "replay_archive": false}) {
		t.Fatal("nothing wants camera 2 recorded")
	}
	if !sideRecordWanted(M{"camera2_rtsp_url": "rtsp://x", "replay_archive": false, "replay_side_on": true}) {
		t.Fatal("side-on replays want it")
	}
	if sideRecordWanted(M{}) {
		t.Fatal("no camera 2")
	}
}

func TestArchiveName(t *testing.T) {
	at := time.Date(2027, 5, 1, 14, 3, 22, 0, time.Local)
	mustEq(t, archiveName(at, "SIX  ·  Smith 45*  ·  120-4 (23.2 ov)", "camera 1", ".mp4"),
		"14-03-22 SIX - Smith 45 - 120-4 (23.2 ov) - camera 1.mp4")
	mustEq(t, archiveName(at, "WICKET  ·  O'Neill  ·  c Jones b Brown", "camera 2", ".mkv"),
		"14-03-22 WICKET - O'Neill - c Jones b Brown - camera 2.mkv")
	mustEq(t, archiveName(at, "Fifty: J/Smith?", "camera 1", ".mp4"), "14-03-22 Fifty JSmith - camera 1.mp4")
	mustEq(t, archiveName(at, "", "camera 1", ""), "14-03-22 Replay - camera 1.mp4")
}
