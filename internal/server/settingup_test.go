package server

import (
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

// Before match day the panel says so, saves settings, and refuses whatever acts on OBS.
func TestSettingUpServer(t *testing.T) {
	t.Setenv(SettingUpEnv, "1")
	s := newTestServer(t, "")
	if r := s.get("/control"); !strings.Contains(string(r.body), `<body class="setting-up">`) {
		t.Error("the panel doesn't say match day hasn't started")
	}
	for p := range matchDayOnly {
		st, d := s.postJSON(p, M{"action": "go_live"})
		if st != 409 || !strings.Contains(gs(d, "error", ""), "Start match day") {
			t.Errorf("%s: %d %v", p, st, d)
		}
		if _, ok := routeAccess("POST", p); !ok {
			t.Errorf("%s isn't a route", p)
		}
	}
	if st, d := s.postJSON("/state", M{"away_team": "Rival CC"}); st != 200 {
		t.Errorf("saving: %d %v", st, d)
	}
	if got := gs(LoadState(), "away_team", ""); got != "Rival CC" {
		t.Errorf("saved %q", got)
	}
}

func TestNotSettingUpServer(t *testing.T) {
	s := newTestServer(t, "")
	if r := s.get("/control"); strings.Contains(string(r.body), `<body class="setting-up">`) {
		t.Error("match day's panel says match day hasn't started")
	}
}

// Signing in replaces the stored login whatever it's like, keeps nothing of the old one
// (it may be another account's), and starts the weekly clock again.
func TestSignInYouTube(t *testing.T) {
	expiredLogin(t, "http://127.0.0.1:1/token")
	saved := interactiveYTLogin
	t.Cleanup(func() { interactiveYTLogin = saved })
	interactiveYTLogin = func(*oauth2.Config) (*oauth2.Token, error) { return nil, errors.New("closed") }
	if err := SignInYouTube(); err == nil {
		t.Fatal("no error")
	}
	if _, f := readYTToken(); f == nil || f.RefreshToken != "r" {
		t.Fatalf("a login that failed changed the stored one: %+v", f)
	}
	interactiveYTLogin = func(*oauth2.Config) (*oauth2.Token, error) {
		return &oauth2.Token{AccessToken: "new", Expiry: time.Now().Add(time.Hour)}, nil
	}
	if err := SignInYouTube(); err != nil {
		t.Fatal(err)
	}
	if _, f := readYTToken(); f == nil || f.Token != "new" || f.RefreshToken != "" {
		t.Fatalf("%+v", f)
	}
	// The time goes with the login, never in the state: a server may be saving that.
	_, f := readYTToken()
	if now()-f.SignedInAt > 60 || gf(LoadState(), "youtube_signed_in_at", 0) != 0 {
		t.Errorf("signed in at %v, state %v", f.SignedInAt, LoadState()["youtube_signed_in_at"])
	}
	was := f.SignedInAt
	writeYTToken(&oauth2.Config{}, &oauth2.Token{AccessToken: "renewed"}, f)
	if _, f = readYTToken(); f.SignedInAt != was {
		t.Error("a renewed login lost the time it was signed in")
	}
}

// A newer login ends the one still waiting, so a tab closed by mistake doesn't block it.
func TestNewYTLoginEndsTheLast(t *testing.T) {
	first := newYTLogin()
	second := newYTLogin()
	select {
	case <-first:
	default:
		t.Error("the first is still waiting")
	}
	select {
	case <-second:
		t.Error("the second was ended")
	default:
	}
}

func TestOutlookNow(t *testing.T) {
	var ok bool
	runJS(t, extractFunction(t, page(t, "overlay.html"), "outlookNow")+`
const at = (h, m) => new Date(2026, 5, 6, h, m);
const wet = {rain_now: true, rain_stops: '14:30', outlook: 'Dry by about 14:30'};
const dry = {rain_now: false, rain_starts: '00:10', outlook: 'Rain expected around 00:10'};
const got = [outlookNow(wet, at(14, 20)), outlookNow(wet, at(14, 30)), outlookNow(wet, at(14, 34)), outlookNow(wet, at(15, 30)),
  outlookNow(dry, at(23, 50)), outlookNow(dry, at(0, 14)), outlookNow({outlook: 'No rain'}, at(9, 0)), outlookNow({}, at(9, 0))];
const want = ['Dry by about 14:30', 'Dry by about 14:30', 'Forecast to be dry by now', '',
  'Rain expected around 00:10', 'Rain expected about now', 'No rain', ''];
if (JSON.stringify(got) !== JSON.stringify(want)) throw new Error(JSON.stringify(got));
console.log('true');
`, &ok)
}
