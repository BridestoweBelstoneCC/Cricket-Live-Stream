package server

import (
	"strings"
	"testing"
	"time"

	"cricketstream/internal/obsws"
)

// clipOBS is an in-memory OBS for loadClip: one scene, its items, each input's settings
// and filters, and every request made, in order.
type clipOBS struct {
	items    []M // sceneItems of "Replay"
	settings map[string]M
	filters  map[string][]any
	program  string
	calls    []string
	nextID   int
	refuse   map[string]bool
	// OBS 32.1.1: RemoveInput answers OK and leaves the input (stuckRemove); an input
	// lingering with no scene item after its items are removed (linger).
	stuckRemove, linger bool
}

func newClipOBS() *clipOBS {
	return &clipOBS{
		items: []M{
			{"sourceName": "Camera", "sceneItemId": 1, "sceneItemIndex": 0, "sceneItemEnabled": true, "inputKind": "ffmpeg_source"},
			{"sourceName": "ReplayClip", "sceneItemId": 2, "sceneItemIndex": 1, "sceneItemEnabled": true, "inputKind": "ffmpeg_source"},
			{"sourceName": "Sponsor logo", "sceneItemId": 3, "sceneItemIndex": 2, "sceneItemEnabled": true, "inputKind": "image_source"},
		},
		settings: map[string]M{"ReplayClip": {"restart_on_activate": true, "looping": false, "local_file": "old.mp4", "clear_on_media_end": false}},
		filters:  map[string][]any{"ReplayClip": {M{"filterName": "Sharpen", "filterKind": "sharpness_filter_v2", "filterSettings": M{"sharpness": 0.1}, "filterEnabled": false}}},
		program:  "Main", nextID: 10, refuse: map[string]bool{},
	}
}

func (o *clipOBS) item(name string) M {
	for _, it := range o.items {
		if it["sourceName"] == name {
			return it
		}
	}
	return nil
}

func (o *clipOBS) Request(typ string, data any) (*obsws.Response, error) {
	d, _ := data.(M)
	o.calls = append(o.calls, typ)
	if o.refuse[typ] {
		return &obsws.Response{OK: false, Data: M{}}, nil
	}
	ok := func(r M) (*obsws.Response, error) { return &obsws.Response{OK: true, Data: r}, nil }
	switch typ {
	case "GetSceneItemList":
		var l []any
		for _, it := range o.items {
			l = append(l, it)
		}
		return ok(M{"sceneItems": l})
	case "GetSceneList":
		return ok(M{"scenes": []any{M{"sceneName": "Replay"}}})
	case "GetInputSettings":
		if o.settings[gs(d, "inputName", "")] == nil {
			return &obsws.Response{OK: false, Code: 600, Data: M{}}, nil
		}
		return ok(M{"inputKind": "ffmpeg_source", "inputSettings": o.settings[gs(d, "inputName", "")]})
	case "GetSceneItemTransform":
		return ok(M{"sceneItemTransform": M{"positionX": 0.0, "boundsType": "OBS_BOUNDS_SCALE_INNER", "boundsWidth": 1920.0,
			"boundsHeight": 1080.0, "sourceWidth": 1280.0, "width": 1920.0}})
	case "GetSourceFilterList":
		return ok(M{"filters": o.filters[gs(d, "sourceName", "")]})
	case "GetInputVolume":
		return ok(M{"inputVolumeMul": 0.5})
	case "GetCurrentProgramScene":
		return ok(M{"sceneName": o.program})
	case "SetInputSettings":
		n := gs(d, "inputName", "")
		if o.settings[n] == nil {
			o.settings[n] = M{}
		}
		for k, v := range gm(d, "inputSettings") {
			o.settings[n][k] = v
		}
	case "RemoveSceneItem":
		var keep []M
		n := ""
		for _, it := range o.items {
			if it["sceneItemId"] != d["sceneItemId"] {
				keep = append(keep, it)
			} else {
				n = gs(it, "sourceName", "")
			}
		}
		o.items = keep
		if n != "" && o.item(n) == nil && !o.linger {
			o.settings[n], o.filters[n] = nil, nil
		}
	case "CreateSceneItem":
		n := gs(d, "sourceName", "")
		o.nextID++
		o.items = append(o.items, M{"sourceName": n, "sceneItemId": o.nextID, "sceneItemIndex": len(o.items),
			"sceneItemEnabled": d["sceneItemEnabled"], "inputKind": "ffmpeg_source"})
		return ok(M{"sceneItemId": o.nextID})
	case "RemoveInput":
		if o.stuckRemove {
			break
		}
		n := gs(d, "inputName", "")
		var keep []M
		for _, it := range o.items {
			if it["sourceName"] != n {
				keep = append(keep, it)
			}
		}
		o.items, o.settings[n], o.filters[n] = keep, nil, nil
	case "CreateInput":
		n := gs(d, "inputName", "")
		if o.settings[n] != nil {
			return &obsws.Response{OK: false, Code: 601, Comment: "A source already exists by that input name.", Data: M{}}, nil
		}
		o.nextID++
		o.items = append(o.items, M{"sourceName": n, "sceneItemId": o.nextID, "sceneItemIndex": len(o.items),
			"sceneItemEnabled": d["sceneItemEnabled"], "inputKind": d["inputKind"]})
		o.settings[n] = gm(d, "inputSettings")
		return ok(M{"sceneItemId": o.nextID})
	case "SetSceneItemIndex", "SetSceneItemEnabled":
		for _, it := range o.items {
			if it["sceneItemId"] == d["sceneItemId"] {
				if typ == "SetSceneItemIndex" {
					it["sceneItemIndex"] = d["sceneItemIndex"]
				} else {
					it["sceneItemEnabled"] = d["sceneItemEnabled"]
				}
			}
		}
	case "CreateSourceFilter":
		n := gs(d, "sourceName", "")
		o.filters[n] = append(o.filters[n], M{"filterName": d["filterName"], "filterKind": d["filterKind"], "filterSettings": d["filterSettings"]})
	}
	return ok(M{})
}

func (o *clipOBS) count(typ string) int {
	n := 0
	for _, c := range o.calls {
		if c == typ {
			n++
		}
	}
	return n
}

func clipSizes(t *testing.T, sizes map[string]string) {
	t.Helper()
	sandbox(t, "")
	clipSize = func(p string) string { return sizes[p] }
	saved := replaySleep
	replaySleep = func(time.Duration) {}
	t.Cleanup(func() { replaySleep = saved })
}

// A clip of a new size gets a new source, where the old one was and as it was set up; the
// same size again is only a new file.
func TestClipOfANewSizeGetsAFreshSource(t *testing.T) {
	clipSizes(t, map[string]string{"a.mp4": "1280x720", "b.mp4": "1280x720", "side.mp4": "3840x2160"})
	o := newClipOBS()
	if !loadClip(o, "Replay", "ReplayClip", "a.mp4", false) {
		t.Fatal("not loaded")
	}
	// First of the day: the source may hold anything, so it's made fresh.
	mustEq(t, o.count("RemoveSceneItem"), 1)
	it := o.item("ReplayClip")
	mustEq(t, gi(it, "sceneItemIndex", -1), 1) // under the sponsor logo, as before
	mustEq(t, gs(o.settings["ReplayClip"], "local_file", ""), "a.mp4")
	mustEq(t, o.settings["ReplayClip"]["restart_on_activate"], true) // its own settings kept
	mustEq(t, len(o.filters["ReplayClip"]), 1)
	mustEq(t, o.count("SetSourceFilterEnabled"), 1) // the filter was off, and stays off
	mustEq(t, o.count("SetInputVolume"), 1)

	o.calls = nil
	loadClip(o, "Replay", "ReplayClip", "b.mp4", false)
	mustEq(t, strings.Join(o.calls, ","), "SetInputSettings")

	o.calls = nil
	loadClip(o, "Replay", "ReplayClip", "side.mp4", false)
	mustEq(t, o.count("RemoveSceneItem"), 1)
	mustEq(t, gs(o.settings["ReplayClip"], "local_file", ""), "side.mp4")
}

// On air (the last replay still showing), never made again: it'd flash what's under it.
// Nor when the size can't be told.
func TestClipSourceNeverRemadeOnAirOrBlind(t *testing.T) {
	clipSizes(t, map[string]string{"a.mp4": "1280x720", "b.mp4": "854x480"})
	o := newClipOBS()
	loadClip(o, "Replay", "ReplayClip", "a.mp4", false)
	o.calls = nil
	loadClip(o, "Replay", "ReplayClip", "b.mp4", true)
	mustEq(t, strings.Join(o.calls, ","), "SetInputSettings")
	o.calls = nil
	loadClip(o, "Replay", "ReplayClip", "unknown.mkv", false)
	mustEq(t, strings.Join(o.calls, ","), "SetInputSettings")
	// The size after an unknown one is not known to match: fresh.
	o.calls = nil
	loadClip(o, "Replay", "ReplayClip", "a.mp4", false)
	mustEq(t, o.count("RemoveSceneItem"), 1)
}

// If OBS won't make it again as it was, a plain one is made: replays need somewhere to play.
func TestClipSourceRemadePlainWhenOBSRefuses(t *testing.T) {
	clipSizes(t, map[string]string{"a.mp4": "1280x720"})
	o := newClipOBS()
	first := true
	o.refuse["CreateInput"] = false
	wrapped := &refuseOnce{o: o, typ: "CreateInput", first: &first}
	if !loadClip(wrapped, "Replay", "ReplayClip", "a.mp4", false) {
		t.Fatal("not loaded")
	}
	mustEq(t, o.count("CreateInput"), 2)
	mustEq(t, gs(o.settings["ReplayClip"], "local_file", ""), "a.mp4")
}

type refuseOnce struct {
	o     *clipOBS
	typ   string
	first *bool
}

func (r *refuseOnce) Request(typ string, data any) (*obsws.Response, error) {
	if typ == r.typ && *r.first {
		*r.first = false
		r.o.calls = append(r.o.calls, typ)
		return &obsws.Response{OK: false, Data: M{}}, nil
	}
	return r.o.Request(typ, data)
}

// Side-on clips have their own source: made hidden, directly above ReplayClip and placed as
// it is, shown only while it plays.
func TestSideClipMadeHiddenAboveTheReplay(t *testing.T) {
	clipSizes(t, map[string]string{"side.mp4": "3840x2160"})
	o := newClipOBS()
	if sideClipItem(o, "Replay") == nil {
		t.Fatal("no SideClip")
	}
	it := o.item(sideClipSource)
	mustEq(t, it["sceneItemEnabled"], false)
	mustEq(t, gi(it, "sceneItemIndex", -1), 2) // ReplayClip's + 1
	mustEq(t, o.count("SetSceneItemTransform"), 1)
	// Made once.
	sideClipItem(o, "Replay")
	mustEq(t, o.count("CreateInput"), 1)
	if !loadClip(o, "Replay", sideClipSource, "side.mp4", false) {
		t.Fatal("not loaded")
	}
	showSideClip(o, "Replay", true)
	mustEq(t, o.item(sideClipSource)["sceneItemEnabled"], true)
	showSideClip(o, "Replay", false)
	mustEq(t, o.item(sideClipSource)["sceneItemEnabled"], false)
	mustEq(t, gs(o.settings["ReplayClip"], "local_file", ""), "old.mp4") // never camera 2's clip
}

func TestSettableTransformDropsReadOnlyFields(t *testing.T) {
	tr := settableOnly(M{"positionX": 1.0, "sourceWidth": 1280.0, "width": 10.0, "boundsWidth": 0.0, "boundsType": "OBS_BOUNDS_NONE"})
	if _, has := tr["sourceWidth"]; has {
		t.Fatal(tr)
	}
	if _, has := tr["boundsWidth"]; has {
		t.Fatal("OBS refuses a bounds size under 1:", tr)
	}
	mustEq(t, len(tr), 2)
}

// Refused twice (OBS still freeing the old one): asked a third time rather than leave no
// ReplayClip for the rest of the day.
func TestClipSourceRemadeWhenOBSRefusesTwice(t *testing.T) {
	clipSizes(t, map[string]string{"a.mp4": "1280x720"})
	o := newClipOBS()
	n := 2
	wrapped := &refuseN{o: o, typ: "CreateInput", n: &n}
	if !loadClip(wrapped, "Replay", "ReplayClip", "a.mp4", false) {
		t.Fatal("not loaded")
	}
	mustEq(t, o.count("CreateInput"), 3)
	mustEq(t, gs(o.settings["ReplayClip"], "local_file", ""), "a.mp4")
}

type refuseN struct {
	o   *clipOBS
	typ string
	n   *int
}

func (r *refuseN) Request(typ string, data any) (*obsws.Response, error) {
	if typ == r.typ && *r.n > 0 {
		*r.n--
		r.o.calls = append(r.o.calls, typ)
		return &obsws.Response{OK: false, Data: M{}}, nil
	}
	return r.o.Request(typ, data)
}

// OBS 32.1.1 answered RemoveInput with OK and kept ReplayClip, so every replay after the first
// was skipped (the fault test, 2026-12-18). Its scene items are removed instead, which frees it.
func TestClipSourceRemadeWhenRemoveInputDoesNothing(t *testing.T) {
	clipSizes(t, map[string]string{"a.mp4": "1280x720", "b.mp4": "854x480"})
	o := newClipOBS()
	o.stuckRemove = true
	for _, clip := range []string{"a.mp4", "b.mp4", "a.mp4"} {
		if !loadClip(o, "Replay", "ReplayClip", clip, false) {
			t.Fatal("not loaded:", clip)
		}
		mustEq(t, gs(o.settings["ReplayClip"], "local_file", ""), clip)
	}
	mustEq(t, o.count("CreateInput"), 3) // each made fresh, never refused
	mustEq(t, gi(o.item("ReplayClip"), "sceneItemIndex", -1), 1)
}

// If the old one still won't go, it's put back where it was and given the clip: the replay
// plays (maybe at risk, but never an empty scene), and nothing's left without a ReplayClip.
func TestClipSourcePutBackWhenItWontGo(t *testing.T) {
	clipSizes(t, map[string]string{"a.mp4": "1280x720"})
	o := newClipOBS()
	o.stuckRemove, o.linger = true, true
	if !loadClip(o, "Replay", "ReplayClip", "a.mp4", false) {
		t.Fatal("not loaded")
	}
	mustEq(t, o.count("CreateInput"), 0)
	mustEq(t, o.count("CreateSceneItem"), 1)
	it := o.item("ReplayClip")
	if it == nil {
		t.Fatal("ReplayClip not put back in the scene")
	}
	mustEq(t, gi(it, "sceneItemIndex", -1), 1)
	mustEq(t, gs(o.settings["ReplayClip"], "local_file", ""), "a.mp4")
}
