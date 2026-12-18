package obs

import "testing"

// SideClip (camera 2's side-on replays) sits directly above ReplayClip on purpose: OBS setup
// must not count it as covering the replay and move it underneath, where it'd never be seen.
// A real camera above the replay still is moved.
func TestSideClipIsNotCoveringTheReplay(t *testing.T) {
	items := []map[string]any{
		{"sourceName": "Camera", "inputKind": "ffmpeg_source", "sceneItemIndex": 0},
		{"sourceName": "ReplayClip", "inputKind": "ffmpeg_source", "sceneItemIndex": 1},
		{"sourceName": SideClipName, "inputKind": "ffmpeg_source", "sceneItemIndex": 2},
		{"sourceName": "Camera 2", "inputKind": "ffmpeg_source", "sceneItemIndex": 3},
	}
	over := CoveringPictures(items, "ReplayClip")
	if len(over) != 1 || over[0]["sourceName"] != "Camera 2" {
		t.Fatalf("covering: %v", over)
	}
}
