package server

// A camera added in OBS by hand: a USB webcam, a capture card, or a phone through an app
// such as DroidCam (a club trying v3 streams this way). CricketStream's own camera (an IP
// camera from the Cameras card) is fitted to the screen, put in the Replay scene and
// watched for a frozen picture; a hand-added one got none of that, so a 640x480 phone sat
// as a small box in the corner, went missing from Replay (a source missing from a scene
// switches off there and the picture then lags the score) and could freeze unnoticed.
//
// When the club has no camera of CricketStream's own in OBS, the camera viewers see in
// Main is looked after the same way: fitted only if it's still where OBS dropped it, put
// at the bottom of Replay, and named to the picture watch and the spotter. Nothing is
// written to the state, so the Cameras card's settings stay the club's.

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"cricketstream/internal/obs"
	"cricketstream/internal/obsws"
)

// liveCameraKinds are OBS sources that are a live camera. Not ffmpeg_source: that's
// also a looping video file or a replay clip.
var liveCameraKinds = []string{"dshow_input", "v4l2_input", "decklink-input", "ndi_source", "droidcam_obs"}

func isLiveCameraKind(kind string) bool {
	kind = strings.ToLower(kind)
	for _, k := range liveCameraKinds {
		if kind == k {
			return true
		}
	}
	return strings.HasPrefix(kind, "av_capture") || strings.HasPrefix(kind, "macos-avcapture")
}

// phoneApps are the phone-as-a-webcam apps whose name shows in the source or its device.
var phoneApps = []string{"droidcam", "iriun", "camo", "epoccam", "ivcam", "phone"}

func looksLikePhone(texts ...string) bool {
	for _, t := range texts {
		t = strings.ToLower(t)
		for _, p := range phoneApps {
			if strings.Contains(t, p) {
				return true
			}
		}
	}
	return false
}

type handCam struct {
	Name          string
	Phone         bool
	Width, Height int // the picture it's sending; 0 = none
	Seen          float64
}

var (
	handCamMu  sync.Mutex
	handCamNow handCam
	handCamLog string // the last thing said, so a minute's tick doesn't repeat it
)

// handCamera is the camera added by hand that's being looked after, if any.
func handCamera() handCam {
	handCamMu.Lock()
	defer handCamMu.Unlock()
	return handCamNow
}

func setHandCamera(c handCam) {
	handCamMu.Lock()
	handCamNow = c
	handCamMu.Unlock()
}

const handCamEvery = 60 * time.Second

func StartHandCamera() { loop("Camera added in OBS", handCamEvery, handCamTick) }

func handCamTick() {
	st := LoadState()
	if trim(gs(st, "camera_rtsp_url", "")) != "" {
		setHandCamera(handCam{}) // the club's camera is CricketStream's own
		return
	}
	c, err := obsws.Dial(obsTarget(st), 5*time.Second)
	if err != nil {
		return // OBS closed: keep what was known
	}
	defer c.Close()
	cam, did := lookAfterHandCamera(c, st)
	setHandCamera(cam)
	handCamMu.Lock()
	first := cam.Name != "" && handCamLog != cam.Name
	handCamLog = cam.Name
	handCamMu.Unlock()
	if first || len(did) > 0 {
		msg := fmt.Sprintf("  ✓  Camera: looking after %s (added in OBS)", cam.Name)
		if len(did) > 0 {
			msg += ": " + strings.Join(did, ", ")
		}
		say("%s", msg)
	}
	if p, _ := handCamProblem(cam); p != "" && first {
		say("  ⚠  Camera: %s", p)
	}
}

// lookAfterHandCamera finds the hand-added camera viewers see in Main and puts it right:
// fitted if untouched, present in Replay. It returns the camera and what it changed.
// Nothing when the camera CricketStream would add (obs_camera_name) is already in OBS.
func lookAfterHandCamera(c *obsws.Conn, st M) (handCam, []string) {
	main := trim(gsOr(st, "obs_main_scene", "Main"))
	replay := trim(gsOr(st, "obs_replay_scene", "Replay"))
	own := trim(gsOr(st, "obs_camera_name", "Cricket Camera"))
	overlayExists := false
	for _, i := range toMs(gl(reqData(c.Request("GetInputList", nil)), "inputs")) {
		switch gs(i, "inputName", "") {
		case own:
			return handCam{}, nil
		case "Overlay":
			overlayExists = true
		}
	}
	// The topmost enabled camera in Main is the one on screen (OBS setup keeps cameras
	// under the graphics, so it's the one just beneath them).
	var pick M
	for _, it := range toMs(gl(reqData(c.Request("GetSceneItemList", M{"sceneName": main})), "sceneItems")) {
		if !isLiveCameraKind(gs(it, "inputKind", "")) || it["sceneItemEnabled"] == false {
			continue
		}
		if pick == nil || gi(it, "sceneItemIndex", 0) > gi(pick, "sceneItemIndex", 0) {
			pick = it
		}
	}
	if pick == nil {
		return handCam{}, nil
	}
	name := gs(pick, "sourceName", "")
	cam := handCam{Name: name, Seen: now()}
	device := ""
	if s := gm(reqData(c.Request("GetInputSettings", M{"inputName": name})), "inputSettings"); s != nil {
		device = gs(s, "video_device_id", "") + " " + gs(s, "device_name", "") + " " + gs(s, "device", "")
	}
	cam.Phone = gs(pick, "inputKind", "") == "droidcam_obs" || looksLikePhone(name, device)

	vs := reqData(c.Request("GetVideoSettings", nil))
	w, h := gi(vs, "baseWidth", 0), gi(vs, "baseHeight", 0)
	if w == 0 {
		w = 1920
	}
	if h == 0 {
		h = 1080
	}
	var did []string
	tr := gm(reqData(c.Request("GetSceneItemTransform", M{"sceneName": main, "sceneItemId": pick["sceneItemId"]})), "sceneItemTransform")
	cam.Width, cam.Height = gi(tr, "sourceWidth", 0), gi(tr, "sourceHeight", 0)
	if obs.UntouchedPlacement(tr) {
		did = append(did, "fitted to the screen")
	}
	arrangeCameraItem(c, main, name, w, h, true, false, overlayExists)

	inReplay := false
	for _, it := range toMs(gl(reqData(c.Request("GetSceneItemList", M{"sceneName": replay})), "sceneItems")) {
		inReplay = inReplay || gs(it, "sourceName", "") == name
	}
	if !inReplay && reqOK(c.Request("CreateSceneItem", M{"sceneName": replay, "sourceName": name, "sceneItemEnabled": true})) {
		arrangeCameraItem(c, replay, name, w, h, false, true, overlayExists)
		did = append(did, "added to the "+replay+" scene so it stays switched on during replays")
	}
	return cam, did
}

// isPhoneCamera: source is the hand-added camera and it's a phone.
func isPhoneCamera(source string) bool {
	h := handCamera()
	return source != "" && h.Name == source && h.Phone
}

// handCamProblem says what a hand-added camera is sending, for the checklist and the
// pre-match check: "" when it's fine.
func handCamProblem(cam handCam) (problem, fix string) {
	switch {
	case cam.Name == "":
		return "", ""
	case cam.Width == 0 || cam.Height == 0:
		fix = "Check it's switched on and connected."
		if cam.Phone {
			fix = "Open the camera app on the phone and connect it to the laptop again."
		}
		return cam.Name + " isn't sending a picture.", fix
	case cam.Height < 720:
		fix = "Choose 720p or more in the camera's settings."
		if cam.Phone {
			fix = "Choose 720p or more in the phone app's settings. DroidCam's free version stops at 640x480; DroidCam Pro gives 720p and 1080p."
		}
		return fmt.Sprintf("%s sends %dx%d: the stream will look soft.", cam.Name, cam.Width, cam.Height), fix
	}
	return "", ""
}
