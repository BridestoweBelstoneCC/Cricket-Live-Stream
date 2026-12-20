package server

import (
	"testing"
	"time"

	"cricketstream/internal/obsws"
)

// item is one entry of OBS's GetSceneItemList, as obs-websocket 5 sends it.
func item(name, kind string, x, y, w, h float64, align int, extra ...any) M {
	tr := M{"positionX": x, "positionY": y, "width": w, "height": h, "alignment": float64(align), "boundsType": "OBS_BOUNDS_NONE"}
	for i := 0; i+1 < len(extra); i += 2 {
		tr[extra[i].(string)] = extra[i+1]
	}
	return M{"sourceName": name, "inputKind": kind, "sceneItemEnabled": true, "sceneItemTransform": tr}
}

func sceneList(it ...M) M {
	l := []any{}
	for _, x := range it {
		l = append(l, x)
	}
	return M{"sceneItems": l}
}

// The strap goes beneath the club's own logos in the top left; nothing else moves it.
func TestStrapGoesBelowTheClubsTopLeftPictures(t *testing.T) {
	cam := item("Cricket Camera", "ffmpeg_source", 0, 0, 1280, 720, 5)
	overlay := item("Overlay", "browser_source", 0, 0, 1280, 720, 5)
	sponsor := item("Sponsor A", "image_source", 20, 20, 200, 100, 5)       // top-left aligned: down to 120
	sponsor2 := item("Sponsor B", "image_source", 120, 180, 200, 80, 0)     // centred on 180: down to 220
	rightLogo := item("League logo", "image_source", 1260, 20, 150, 150, 6) // top right: not ours to dodge
	frame := item("Border", "image_source", 0, 0, 1280, 720, 5)             // a full-screen frame
	off := item("Old sponsor", "image_source", 20, 300, 200, 100, 5)
	off["sceneItemEnabled"] = false

	mustEq(t, clubPicturesBelow([]M{sceneList(cam, overlay, rightLogo, frame)}, 1280, 720), 0.0, "no logos top left")
	// 720-line canvas, the overlay's 1080: ×1.5.
	mustEq(t, clubPicturesBelow([]M{sceneList(cam, sponsor, overlay)}, 1280, 720), 180.0, "one logo")
	mustEq(t, clubPicturesBelow([]M{sceneList(sponsor), sceneList(sponsor2, off)}, 1280, 720), 330.0, "the lowest across the scenes")
	// Bounds win over the picture's own size.
	bounded := item("Sponsor C", "image_source", 10, 10, 900, 900, 5, "boundsType", "OBS_BOUNDS_SCALE_INNER", "boundsWidth", 240.0, "boundsHeight", 90.0)
	mustEq(t, clubPicturesBelow([]M{sceneList(bounded)}, 1920, 1080), 100.0, "bounded")
	mustEq(t, clubPicturesBelow([]M{sceneList(sponsor)}, 0, 0), 0.0, "no canvas size")
}

// The talk check measures it from the scenes it already reads, and /talk/onair hands it on.
func TestTalkOnAirSaysWhereTheStrapGoes(t *testing.T) {
	talkSandbox(t, "pw")
	t.Cleanup(func() { talk.Lock(); talk.strapBelow = 0; talk.Unlock() })
	f := newTalkFakeOBS("Main", "Replay")
	f.inputs["Cricket Camera"] = M{}
	f.inputs["Overlay"] = M{}
	f.items["Main"] = []string{"Cricket Camera", "Overlay"}
	obsCall = func(s M, reqs []obsws.Req, d time.Duration) []map[string]any {
		out := f.call(s, reqs, d)
		for i, r := range reqs {
			switch r.Type {
			case "GetVideoSettings":
				out[i] = M{"baseWidth": 1920.0, "baseHeight": 1080.0}
			case "GetSceneItemList":
				if dd, _ := r.Data.(M); gs(dd, "sceneName", "") == "Main" {
					l := out[i]["sceneItems"].([]any)
					out[i]["sceneItems"] = append(l, item("Sponsor", "image_source", 30, 30, 300, 150, 5))
				}
			}
		}
		return out
	}
	talkEnsureOBS()
	if got := TalkOnAir()["below"]; got != 180 {
		t.Fatalf("below = %v, want 180", got)
	}
	// The logos taken out: no "below", and the strap goes back to its own place.
	obsCall = func(s M, reqs []obsws.Req, d time.Duration) []map[string]any {
		out := f.call(s, reqs, d)
		for i, r := range reqs {
			if r.Type == "GetVideoSettings" {
				out[i] = M{"baseWidth": 1920.0, "baseHeight": 1080.0}
			}
		}
		return out
	}
	talkEnsureOBS()
	if got, ok := TalkOnAir()["below"]; ok {
		t.Fatalf("below = %v with no logos", got)
	}
}
