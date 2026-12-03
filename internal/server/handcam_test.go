package server

import (
	"strings"
	"testing"

	"cricketstream/internal/obs"
)

// A phone through DroidCam's plugin, dropped into Main by hand at 640x480: OBS left it
// at native size in the top-left corner, on top of the Overlay, and only in Main.
func TestAHandAddedPhoneIsFittedPutUnderTheGraphicsAndInReplay(t *testing.T) {
	sandbox(t, "")
	f := newScenes(map[string][]string{"Main": {"Overlay", "DroidCam"}, "Replay": {"ReplayClip"}})
	f.sizes = map[string][2]int{"DroidCam": {640, 480}}
	cam, did := lookAfterHandCamera(dialScenes(t, f), LoadState())

	eqv(t, cam.Name, "DroidCam")
	mustEq(t, cam.Phone, true, "a DroidCam plugin source is a phone")
	eqv(t, []int{cam.Width, cam.Height}, []int{640, 480})
	eqv(t, f.order("Main"), []string{"Overlay", "DroidCam"})
	tr := f.tr("Main", "DroidCam")
	eqv(t, tr["boundsType"], "OBS_BOUNDS_SCALE_INNER") // fit: the whole picture, bars at the sides
	eqv(t, []any{tr["boundsWidth"], tr["boundsHeight"]}, []any{canvasW, canvasH})
	eqv(t, f.order("Replay"), []string{"ReplayClip", "DroidCam"}) // there, under the replay
	if len(did) != 2 {
		t.Fatalf("did = %v", did)
	}
}

func TestAHandPlacedCameraIsLeftWhereItIsButStillGoesInReplay(t *testing.T) {
	sandbox(t, "")
	f := newScenes(map[string][]string{"Main": {"Webcam", "Overlay"}, "Replay": {"ReplayClip"}})
	tr := f.tr("Main", "Webcam")
	tr["positionX"], tr["scaleX"], tr["scaleY"] = 200.0, 1.5, 1.5 // the club arranged it
	_, did := lookAfterHandCamera(dialScenes(t, f), LoadState())

	tr = f.tr("Main", "Webcam")
	eqv(t, []any{tr["positionX"], tr["scaleX"], tr["boundsType"]}, []any{200, 1.5, "OBS_BOUNDS_NONE"})
	eqv(t, f.order("Replay"), []string{"ReplayClip", "Webcam"})
	eqv(t, len(did), 1)
}

func TestNothingIsDoneTwice(t *testing.T) {
	sandbox(t, "")
	f := newScenes(map[string][]string{"Main": {"Webcam", "Overlay"}, "Replay": {"ReplayClip"}})
	c := dialScenes(t, f)
	lookAfterHandCamera(c, LoadState())
	_, did := lookAfterHandCamera(c, LoadState())
	eqv(t, len(did), 0)
	eqv(t, f.order("Replay"), []string{"ReplayClip", "Webcam"})
}

func TestTheClubsOwnCameraMeansNothingIsAdopted(t *testing.T) {
	sandbox(t, "")
	// "Cricket Camera" (obs_camera_name) exists: the Cameras card's camera is in charge.
	f := newScenes(map[string][]string{"Main": {"Cricket Camera", "Webcam", "Overlay"}, "Replay": {"ReplayClip"}})
	cam, did := lookAfterHandCamera(dialScenes(t, f), LoadState())
	eqv(t, cam.Name, "")
	eqv(t, len(did), 0)
	eqv(t, f.order("Replay"), []string{"ReplayClip"})
}

func TestTheCameraOnScreenIsTheOneLookedAfter(t *testing.T) {
	sandbox(t, "")
	// Two webcams; the higher one is what viewers see. A hidden one and a looping video
	// file (ffmpeg_source) are never picked.
	f := newScenes(map[string][]string{"Main": {"Webcam A", "Webcam B", "Webcam Hidden", "Intro video", "Overlay"}})
	f.disabled = map[string]bool{"Webcam Hidden": true}
	cam, _ := lookAfterHandCamera(dialScenes(t, f), LoadState())
	eqv(t, cam.Name, "Webcam B")
	mustEq(t, cam.Phone, false, "a plain webcam")
}

func TestAPhoneThroughItsWebcamDriverIsKnownToBeAPhone(t *testing.T) {
	sandbox(t, "")
	f := newScenes(map[string][]string{"Main": {"Webcam", "Overlay"}})
	f.device = map[string]string{"Webcam": "DroidCam Source 3:\\\\?\\root#image#0000"}
	cam, _ := lookAfterHandCamera(dialScenes(t, f), LoadState())
	mustEq(t, cam.Phone, true, "DroidCam's webcam driver")
}

func TestNoCameraInMainIsNothing(t *testing.T) {
	sandbox(t, "")
	f := newScenes(map[string][]string{"Main": {"Intro video", "Overlay"}})
	cam, _ := lookAfterHandCamera(dialScenes(t, f), LoadState())
	eqv(t, cam.Name, "")
}

func TestWhatAHandAddedCameraIsSending(t *testing.T) {
	p, fix := handCamProblem(handCam{Name: "DroidCam", Phone: true})
	if !strings.Contains(p, "isn't sending a picture") || !strings.Contains(fix, "phone") {
		t.Fatal(p, fix)
	}
	p, fix = handCamProblem(handCam{Name: "DroidCam", Phone: true, Width: 640, Height: 480})
	if !strings.Contains(p, "640x480") || !strings.Contains(fix, "DroidCam Pro") {
		t.Fatal(p, fix)
	}
	p, fix = handCamProblem(handCam{Name: "Webcam", Width: 640, Height: 480})
	if strings.Contains(fix, "DroidCam") {
		t.Fatal("a webcam isn't told about DroidCam:", fix)
	}
	if p, _ = handCamProblem(handCam{Name: "Webcam", Width: 1280, Height: 720}); p != "" {
		t.Fatal(p)
	}
}

func TestThePictureWatchAndSpotterLookAtTheHandAddedCamera(t *testing.T) {
	sandbox(t, "")
	t.Cleanup(func() { setHandCamera(handCam{}) })
	setHandCamera(handCam{Name: "DroidCam", Phone: true, Width: 640, Height: 480})
	eqv(t, spotterCameras(LoadState()), [][2]string{{"Wide camera", "DroidCam"}})
	mustEq(t, isPhoneCamera("DroidCam"), true, "phone")

	// With an IP camera set up in the Cameras card, that one is watched.
	setState(t, M{"camera_rtsp_url": "rtsp://cam/1"})
	eqv(t, spotterCameras(LoadState()), [][2]string{{"Wide camera", "Cricket Camera"}})
}

func TestThePreMatchCheckSaysASoftPictureIsSoft(t *testing.T) {
	sandbox(t, "")
	t.Cleanup(func() { setHandCamera(handCam{}) })
	setHandCamera(handCam{Name: "DroidCam", Phone: true, Width: 640, Height: 480})
	r := pcCameras(LoadState())
	if r.Status != "warn" || !strings.Contains(r.Detail, "640x480") {
		t.Fatalf("%+v", r)
	}
	setHandCamera(handCam{Name: "DroidCam", Phone: true, Width: 1920, Height: 1080})
	if r = pcCameras(LoadState()); r.Status != "ok" {
		t.Fatalf("%+v", r)
	}
}

func TestDroidCamsPluginIsAPictureSource(t *testing.T) {
	// So OBS setup keeps it below the scorebar, like any camera.
	mustEq(t, obs.IsPictureKind("droidcam_obs"), true, "droidcam_obs")
	items := []map[string]any{
		{"sourceName": "Overlay", "sceneItemIndex": 0, "inputKind": "browser_source"},
		{"sourceName": "DroidCam", "sceneItemIndex": 1, "inputKind": "droidcam_obs"},
	}
	eqv(t, len(obs.CoveringPictures(items, "Overlay")), 1)
}
