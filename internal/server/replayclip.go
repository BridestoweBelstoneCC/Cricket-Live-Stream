package server

// Loading a clip into OBS's media sources without crashing OBS.
//
// At the 2026-12-16 game-day test, OBS 33 crashed playing a replay: the quality ladder had
// dropped the output to 480p, so the clip was a different frame size from the one the
// ReplayClip source had played before, and OBS fell over updating the source's texture
// during the fade into the Replay scene (gs_texture_set_image ← obs_source_update_async_video,
// under fade_video_render). Reproduced on a portable OBS 33.0.3 (internal/integration/
// replaysize_windows_test.go): clips of mixed sizes through one source crashed it within one
// to three rounds, a 4K side-on clip after 1080p replays too, and emptying the source first
// didn't help. One size all day never crashed (120 plays), and removing the source and
// making it again for each clip never crashed either (150 plays of the mix that crashed).
//
// So: the ladder no longer changes the resolution (StreamLadderHeight), camera 2's side-on
// clips play in their own source (SideClip, always camera 2's size), and a clip whose size
// differs from the last one in its source — the break show mixes both cameras' kept clips —
// gets a freshly made source, its place, settings, filters and volume kept. Never while the
// source is on air: making it again would show what's under it for a moment.

import (
	"strings"
	"sync"
	"time"

	"cricketstream/internal/obs"
	"cricketstream/internal/obsws"
	"cricketstream/internal/proc"
)

const sideClipSource = obs.SideClipName

// clipSize is "1920x1080" for a video file, "" if it can't be told (no ffprobe).
// Swappable for tests.
var clipSize = func(path string) string {
	clipSizeMu.Lock()
	if s, ok := clipSizeCache[path]; ok {
		clipSizeMu.Unlock()
		return s
	}
	clipSizeMu.Unlock()
	r, err := proc.Run("ffprobe", []string{"-v", "error", "-select_streams", "v:0", "-show_entries",
		"stream=width,height", "-of", "csv=p=0:s=x", path}, proc.Options{Timeout: 8 * time.Second})
	s := ""
	if err == nil && r.Code == 0 {
		s = strings.TrimSpace(strings.SplitN(strings.TrimSpace(r.Stdout), "\n", 2)[0])
		if w, h, ok := strings.Cut(s, "x"); !ok || atoiOr0(w) <= 0 || atoiOr0(h) <= 0 {
			s = ""
		}
	}
	clipSizeMu.Lock()
	if len(clipSizeCache) > 500 {
		clipSizeCache = map[string]string{}
	}
	clipSizeCache[path] = s
	clipSizeMu.Unlock()
	return s
}

var (
	clipSizeMu    sync.Mutex
	clipSizeCache = map[string]string{}

	clipLoadMu sync.Mutex
	clipLoaded = map[string]string{} // source → the size of the last clip put in it
)

// obsRequester is the one call these need, so tests can use the fake OBS's connection.
type obsRequester interface {
	Request(requestType string, data any) (*obsws.Response, error)
}

// loadClip puts path into the media source `source` in `scene`. onAir says the source can
// be seen right now (its scene is live and it's shown): then it's only ever given the new
// file. Otherwise, a clip of another size than the last one gets a new source.
func loadClip(c obsRequester, scene, source, path string, onAir bool) bool {
	size := clipSize(path)
	clipLoadMu.Lock()
	last, known := clipLoaded[source]
	clipLoadMu.Unlock()
	// After a restart the source may hold anything: a known size that isn't a known match
	// is made fresh too, once.
	fresh := size != "" && (!known || last != size) && !onAir
	ok := false
	if fresh {
		ok = remakeClipSource(c, scene, source, path)
	}
	if !ok {
		ok = reqOK(c.Request("SetInputSettings", M{"inputName": source, "inputSettings": M{"local_file": path}}))
	}
	clipLoadMu.Lock()
	if ok {
		clipLoaded[source] = size
	} else {
		delete(clipLoaded, source)
	}
	clipLoadMu.Unlock()
	return ok
}

// The transform fields SetSceneItemTransform takes (the rest are read-only).
var settableTransform = []string{"positionX", "positionY", "rotation", "scaleX", "scaleY", "alignment",
	"boundsType", "boundsAlignment", "boundsWidth", "boundsHeight",
	"cropLeft", "cropRight", "cropTop", "cropBottom", "cropToBounds"}

func settableOnly(tr M) M {
	out := M{}
	for _, k := range settableTransform {
		if v, ok := tr[k]; ok && v != nil {
			if (k == "boundsWidth" || k == "boundsHeight") && gf(tr, k, 0) < 1 {
				continue // OBS refuses a bounds size under 1, which an unbounded item reports
			}
			out[k] = v
		}
	}
	return out
}

// remakeClipSource removes source and makes it again with path, where it was in scene,
// with its settings, filters and volume. False (and nothing changed) if the source isn't in
// scene; if making it again fails, it's made bare so replays still have somewhere to play.
func remakeClipSource(c obsRequester, scene, source, path string) bool {
	var item M
	for _, it := range toMs(gl(reqData(c.Request("GetSceneItemList", M{"sceneName": scene})), "sceneItems")) {
		if gs(it, "sourceName", "") == source {
			item = it
		}
	}
	if item == nil {
		return false
	}
	in := reqData(c.Request("GetInputSettings", M{"inputName": source}))
	kind := gs(in, "inputKind", "ffmpeg_source")
	settings := M{}
	for k, v := range gm(in, "inputSettings") {
		settings[k] = v
	}
	settings["local_file"], settings["is_local_file"] = path, true
	id := item["sceneItemId"]
	tr := settableOnly(gm(reqData(c.Request("GetSceneItemTransform", M{"sceneName": scene, "sceneItemId": id})), "sceneItemTransform"))
	filters := toMs(gl(reqData(c.Request("GetSourceFilterList", M{"sourceName": source})), "filters"))
	vol := reqData(c.Request("GetInputVolume", M{"inputName": source}))
	idx := gi(item, "sceneItemIndex", 0)
	enabled := gb(item, "sceneItemEnabled", true)

	if !removeClipSource(c, source) {
		// Still there: put it back where it was, so this replay still has somewhere to play
		// (loadClip then gives it the file, as on air).
		if !sourceIn(c, scene, source) {
			if back := reqData(c.Request("CreateSceneItem", M{"sceneName": scene, "sourceName": source, "sceneItemEnabled": enabled})); back["sceneItemId"] != nil {
				placeClipItem(c, scene, back["sceneItemId"], tr, idx)
			}
		}
		return false
	}
	made := reqData(c.Request("CreateInput", M{"sceneName": scene, "inputName": source, "inputKind": kind,
		"inputSettings": settings, "sceneItemEnabled": enabled}))
	newID, has := made["sceneItemId"]
	if !has {
		say("  ✗  OBS wouldn't make the %s source again — making a plain one", source)
		made = reqData(c.Request("CreateInput", M{"sceneName": scene, "inputName": source, "inputKind": "ffmpeg_source",
			"inputSettings":    M{"local_file": path, "is_local_file": true, "restart_on_activate": true, "looping": false},
			"sceneItemEnabled": enabled}))
		if newID, has = made["sceneItemId"]; !has {
			// Once more, given longer: the old one's gone, and with no ReplayClip at all
			// every replay after this would be skipped until OBS setup runs again.
			replaySleep(time.Second)
			made = reqData(c.Request("CreateInput", M{"sceneName": scene, "inputName": source, "inputKind": "ffmpeg_source",
				"inputSettings":    M{"local_file": path, "is_local_file": true, "restart_on_activate": true, "looping": false},
				"sceneItemEnabled": enabled}))
			if newID, has = made["sceneItemId"]; !has {
				say("  ✗  OBS wouldn't make the %s source again: running OBS setup (This laptop → OBS) puts it back", source)
				return false
			}
		}
	}
	placeClipItem(c, scene, newID, tr, idx)
	for _, f := range filters {
		c.Request("CreateSourceFilter", M{"sourceName": source, "filterName": gs(f, "filterName", ""),
			"filterKind": gs(f, "filterKind", ""), "filterSettings": gm(f, "filterSettings")})
		if !gb(f, "filterEnabled", true) {
			c.Request("SetSourceFilterEnabled", M{"sourceName": source, "filterName": gs(f, "filterName", ""), "filterEnabled": false})
		}
	}
	if mul, ok := vol["inputVolumeMul"]; ok {
		c.Request("SetInputVolume", M{"inputName": source, "inputVolumeMul": mul})
	}
	return true
}

// removeClipSource gets rid of the input `source`: true once OBS no longer knows the name.
// RemoveInput alone isn't enough: on a portable OBS 32.1.1 it answered OK for ReplayClip and
// left it there, scene item and all (the fault test, 2026-12-18; a camera input went fine),
// so the CreateInput after it was refused ("A source already exists by that input name") and
// every replay after the first was skipped. Removing its scene items frees it at once;
// RemoveInput is only for whatever is left.
func removeClipSource(c obsRequester, source string) bool {
	gone := func() bool { return !reqOK(c.Request("GetInputSettings", M{"inputName": source})) }
	for _, sc := range toMs(gl(reqData(c.Request("GetSceneList", nil)), "scenes")) {
		name := gs(sc, "sceneName", "")
		for _, it := range toMs(gl(reqData(c.Request("GetSceneItemList", M{"sceneName": name})), "sceneItems")) {
			if gs(it, "sourceName", "") == source {
				c.Request("RemoveSceneItem", M{"sceneName": name, "sceneItemId": it["sceneItemId"]})
			}
		}
	}
	if gone() {
		return true
	}
	c.Request("RemoveInput", M{"inputName": source})
	for i := 0; i < 15; i++ { // OBS may free it on its own thread
		if gone() {
			return true
		}
		replaySleep(200 * time.Millisecond)
	}
	return gone()
}

func sourceIn(c obsRequester, scene, source string) bool {
	for _, it := range toMs(gl(reqData(c.Request("GetSceneItemList", M{"sceneName": scene})), "sceneItems")) {
		if gs(it, "sourceName", "") == source {
			return true
		}
	}
	return false
}

func placeClipItem(c obsRequester, scene string, id any, tr M, idx int) {
	if len(tr) > 0 {
		c.Request("SetSceneItemTransform", M{"sceneName": scene, "sceneItemId": id, "sceneItemTransform": tr})
	}
	c.Request("SetSceneItemIndex", M{"sceneName": scene, "sceneItemId": id, "sceneItemIndex": idx})
}

// sideClipItem is SideClip's scene item in scene, made if it's missing: hidden, fitted
// and placed exactly as ReplayClip is, directly above it (so anything the club put above
// the replay stays above this too). Nil if there's no ReplayClip to copy.
func sideClipItem(c obsRequester, scene string) M {
	find := func() (replay, side M) {
		for _, it := range toMs(gl(reqData(c.Request("GetSceneItemList", M{"sceneName": scene})), "sceneItems")) {
			switch gs(it, "sourceName", "") {
			case "ReplayClip":
				replay = it
			case sideClipSource:
				side = it
			}
		}
		return
	}
	replay, side := find()
	if replay == nil {
		return nil
	}
	if side != nil {
		return side
	}
	made := reqData(c.Request("CreateInput", M{"sceneName": scene, "inputName": sideClipSource, "inputKind": "ffmpeg_source",
		"inputSettings":    M{"is_local_file": true, "restart_on_activate": true, "looping": false, "local_file": ""},
		"sceneItemEnabled": false}))
	id, ok := made["sceneItemId"]
	if !ok {
		return nil
	}
	tr := settableOnly(gm(reqData(c.Request("GetSceneItemTransform", M{"sceneName": scene, "sceneItemId": replay["sceneItemId"]})), "sceneItemTransform"))
	if len(tr) > 0 {
		c.Request("SetSceneItemTransform", M{"sceneName": scene, "sceneItemId": id, "sceneItemTransform": tr})
	}
	c.Request("SetSceneItemIndex", M{"sceneName": scene, "sceneItemId": id, "sceneItemIndex": gi(replay, "sceneItemIndex", 0) + 1})
	say("  ✓  Made the %s source in %s for side-on replays", sideClipSource, scene)
	_, side = find()
	return side
}

// showSideClip shows or hides SideClip in scene. Hidden, the scene shows ReplayClip again.
func showSideClip(c obsRequester, scene string, on bool) {
	for _, it := range toMs(gl(reqData(c.Request("GetSceneItemList", M{"sceneName": scene})), "sceneItems")) {
		if gs(it, "sourceName", "") == sideClipSource {
			if gb(it, "sceneItemEnabled", false) != on {
				c.Request("SetSceneItemEnabled", M{"sceneName": scene, "sceneItemId": it["sceneItemId"], "sceneItemEnabled": on})
			}
			return
		}
	}
}

// programSceneOn is the scene on air, on this connection ("" if OBS won't say).
func programSceneOn(c obsRequester) string {
	d := reqData(c.Request("GetCurrentProgramScene", nil))
	return gsOr(d, "sceneName", gs(d, "currentProgramSceneName", ""))
}
