package setup

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"cricketstream/internal/assets"
	"cricketstream/internal/bridge"
	"cricketstream/internal/ini"
	"cricketstream/internal/passhash"
)

// A real hash takes a fair part of a second; these tests save many passwords.
func init() { passhash.Iterations = 1000 }

func appDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	saved := assets.Dir()
	assets.SetDir(dir)
	t.Cleanup(func() { assets.SetDir(saved) })
	fakeHome(t)
	return dir
}

// fakeHome gives the test its own home folder: saving looks for NV Play there (to find
// its output folder and install the scoreboard template), and a test must never write
// into the machine's real NV Play folder.
func fakeHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	return home
}

func TestAbbrevFromName(t *testing.T) {
	for name, want := range map[string]string{"Bridestowe and Belstone CC": "BRIDES", "The Heathcoat Cricket Club": "HEATHC",
		"Home & District CC": "HOME", "CC": "", "Up": "UP"} {
		if got := AbbrevFromName(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}

func TestNormaliseAppliesTheWizardsTidying(t *testing.T) {
	v := Values{Name: " Home and District CC ", Colour: "1a3a5c", Abbrev: "toolongname", ScorebarStyle: "nope"}
	v.Normalise()
	if v.Role != RoleStreaming || v.Abbrev != "TOOLON" || v.Colour != "#1a3a5c" || v.ScorebarStyle != "classic" ||
		v.YTTitle != "LIVE: {home} vs {away}" || v.MaxOvers != "50" || v.ReplayFolder != DefaultReplayFolder() {
		t.Fatalf("%+v", v)
	}
	w := Values{Name: "Home and District CC"}
	w.Normalise()
	if w.Abbrev != "HOME" {
		t.Fatal(w.Abbrev)
	}
}

func TestRequiredQuestions(t *testing.T) {
	v := Values{Role: RoleStreaming}
	if len(v.Problems()) != 2 {
		t.Fatal(v.Problems())
	}
	if p := (Values{Role: RoleScorer}).Problems(); len(p) != 0 {
		t.Fatal("a scorer's laptop needs no club details:", p)
	}
}

func TestConfigHasEverySectionTheServerReads(t *testing.T) {
	v := Values{Name: "Test CC", PCID: "111", PCKey: "k", PCSFolder: `C:\NV`, ScorebarStyle: "modern",
		ClubPassword: "pw", AllowRemote: true, YTKey: "abcd"}
	v.Normalise()
	f := v.Config()
	for _, c := range [][3]string{{"App", "role", "streaming"}, {"Club", "name", "Test CC"}, {"Club", "abbreviation", "TEST"},
		{"Club", "playcricket_id", "111"}, {"API", "playcricket_key", "k"}, {"Scoring", "pcs_output_folder", `C:\NV`},
		{"Graphics", "scorebar_style", "modern"}, {"Stream", "youtube_stream_key", "abcd"}, {"Stream", "max_overs", "50"},
		{"Network", "bind_host", "0.0.0.0"}, {"OBS", "obs_password", ""}} {
		if got := f.Get(c[0], c[1], "<missing>"); got != c[2] {
			t.Errorf("[%s] %s = %q, want %q", c[0], c[1], got, c[2])
		}
	}
	// The password is never written as typed: only its hash.
	if got := f.Get("Auth", "club_password", ""); !passhash.IsHash(got) || !passhash.Verify(got, "pw") {
		t.Errorf("[Auth] club_password = %q, want a hash of the password", got)
	}
	if tok := f.Get("Auth", "control_token", ""); len(tok) != 64 {
		t.Fatal("no random control_token:", tok)
	}
}

func TestScorerConfigIsJustTheRole(t *testing.T) {
	v := Values{Role: RoleScorer, PCSFolder: "/nv"}
	v.Normalise()
	f := v.Config()
	if f.HasSection("Club") || f.Get("App", "role", "") != RoleScorer || f.Get("Scoring", "pcs_output_folder", "") != "/nv" {
		t.Fatal(string(f.Bytes()))
	}
}

func TestRoleOfAnOldConfigIsTheStreamingLaptop(t *testing.T) {
	dir := appDir(t)
	if Role() != "" {
		t.Fatal("a role with no config.ini")
	}
	os.WriteFile(filepath.Join(dir, "config.ini"), []byte("[Club]\nname = X\n"), 0o644)
	if Role() != RoleStreaming {
		t.Fatal(Role())
	}
	os.WriteFile(filepath.Join(dir, "config.ini"), []byte("[App]\nrole = Bridge\n"), 0o644)
	if Role() != RoleBridge {
		t.Fatal(Role())
	}
}

func TestRerunKeepsSecretsTokenAndKeysItDoesntOwn(t *testing.T) {
	old, _ := ini.Parse([]byte("[API]\nplaycricket_key = oldkey\nanthropic_key = sk-old\n[Auth]\ncontrol_token = tok\n" +
		"club_password = oldpw\n[OBS]\nobs_password = fromobs\nmanage_obs = no\n[Stream]\nbitrate_kbps = 2500\n"))
	v := Values{Name: "New CC", PCID: "222", ClubPassword: ""}
	v.Normalise()
	f := v.Merge(old)
	for _, c := range [][3]string{{"API", "playcricket_key", "oldkey"}, {"API", "anthropic_key", "sk-old"},
		{"Auth", "control_token", "tok"}, {"Auth", "club_password", "oldpw"}, {"OBS", "obs_password", "fromobs"},
		{"OBS", "manage_obs", "no"}, {"Stream", "bitrate_kbps", "2500"}, {"Club", "name", "New CC"}} {
		if got := f.Get(c[0], c[1], "<missing>"); got != c[2] {
			t.Errorf("[%s] %s = %q, want %q", c[0], c[1], got, c[2])
		}
	}
	// a newly typed secret replaces the old one
	v.PCKey = "newkey"
	if got := v.Merge(old).Get("API", "playcricket_key", ""); got != "newkey" {
		t.Fatal(got)
	}
}

func TestPercentSignsSurviveTheRoundTrip(t *testing.T) {
	dir := appDir(t)
	v := Values{Name: "100% Cricket CC", PCID: "1", ClubPassword: "50%off"}
	v.Normalise()
	if err := v.Save(filepath.Join(dir, "config.ini")); err != nil {
		t.Fatal(err)
	}
	f, err := ini.Load(filepath.Join(dir, "config.ini"))
	if err != nil {
		t.Fatal(err)
	}
	if f.Get("Club", "name", "") != "100% Cricket CC" || !passhash.Verify(f.Get("Auth", "club_password", ""), "50%off") {
		t.Fatal(string(f.Bytes()))
	}
}

func post(t *testing.T, h http.Handler, body any, origin string) (int, map[string]any) {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "http://127.0.0.1:5000/setup/save", bytes.NewReader(b))
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestPageSavesStreamingConfig(t *testing.T) {
	dir := appDir(t)
	h, done := Handler()
	code, out := post(t, h, map[string]any{"role": "streaming", "name": "Test CC", "pc_id": "111", "allow_remote": false}, "http://127.0.0.1:5000")
	if code != 200 || out["ok"] != true {
		t.Fatal(code, out)
	}
	select {
	case <-done:
	default:
		t.Fatal("save didn't finish setup")
	}
	f, err := ini.Load(filepath.Join(dir, "config.ini"))
	if err != nil || f.Get("Club", "name", "") != "Test CC" || f.Get("Network", "bind_host", "") != "127.0.0.1" {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "config.ini"))
	if !strings.HasPrefix(string(b), "# CricketStream Overlay — Club Configuration") {
		t.Fatal("no header")
	}
}

func TestPageRefusesMissingClubAndCrossSite(t *testing.T) {
	appDir(t)
	h, _ := Handler()
	if code, out := post(t, h, map[string]any{"role": "streaming"}, ""); code != 400 || !strings.Contains(out["error"].(string), "club name") {
		t.Fatal(code, out)
	}
	if code, _ := post(t, h, map[string]any{"role": "streaming", "name": "X", "pc_id": "1"}, "http://evil.example"); code != 403 {
		t.Fatal(code)
	}
}

func TestPageSavesBridgeWithAToken(t *testing.T) {
	appDir(t)
	h, _ := Handler()
	code, out := post(t, h, map[string]any{"role": "bridge", "pcs_folder": "/nv/out", "bridge_port": 5051}, "")
	if code != 200 || len(out["bridge_token"].(string)) != 32 {
		t.Fatal(code, out)
	}
	c, ok := bridge.Load()
	if !ok || c.Folder != "/nv/out" || c.Port != 5051 || c.Token != out["bridge_token"] {
		t.Fatal(c)
	}
	// a re-run keeps the token the streaming laptop already has
	_, again := post(t, h, map[string]any{"role": "bridge", "pcs_folder": "/nv/out"}, "")
	if again["bridge_token"] != out["bridge_token"] {
		t.Fatal("token changed on a re-run")
	}
	if Role() != RoleBridge {
		t.Fatal(Role())
	}
}

func TestInfoNeverShowsSecrets(t *testing.T) {
	dir := appDir(t)
	os.WriteFile(filepath.Join(dir, "config.ini"), []byte("[Club]\nname = Test CC\n[API]\nplaycricket_key = SECRETKEY\n"+
		"[Auth]\nclub_password = SECRETPW\n"), 0o600)
	h, _ := Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/setup/info", nil))
	body, _ := io.ReadAll(rec.Body)
	if strings.Contains(string(body), "SECRET") {
		t.Fatal("a secret reached the page")
	}
	if !strings.Contains(string(body), `"name":"Test CC"`) {
		t.Fatal(string(body))
	}
}

func TestPageOffersEveryScorebarStyleTheOverlayHas(t *testing.T) {
	// setup is where a first-time club learns these exist at all.
	b, _ := assets.Embedded("overlay.html")
	for _, s := range ScorebarStyles {
		if s.ID != "classic" && !strings.Contains(string(b), "body.style-"+s.ID+" #scorebar") {
			t.Errorf("setup offers %q but the overlay has no such style", s.ID)
		}
	}
	// And every style the overlay has is offered: its list, plus classic (no class).
	m := regexp.MustCompile(`const SCOREBAR_STYLES = \[(.*?)\];`).FindSubmatch(b)
	if m == nil {
		t.Fatal("SCOREBAR_STYLES not found in overlay.html")
	}
	if want := strings.Count(string(m[1]), "'")/2 + 1; len(ScorebarStyles) != want {
		t.Fatalf("setup offers %d styles, the overlay has %d", len(ScorebarStyles), want)
	}
}

// The page offers the NV Play folder it found, and says why.
func TestInfoOffersTheNVPlayFolderItFound(t *testing.T) {
	appDir(t)
	home := fakeHome(t)
	out := filepath.Join(home, "Documents", "Cricket Matches", "_Scoreboards", "Output")
	os.MkdirAll(out, 0o755)
	os.WriteFile(filepath.Join(out, "nvplay-scoreboard1.xml"), []byte("{}"), 0o644)
	h, _ := Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "http://127.0.0.1:5000/setup/info", nil))
	var d map[string]any
	json.Unmarshal(rec.Body.Bytes(), &d)
	det, _ := d["detected"].(map[string]any)
	if det["folder"] != out || det["how"] != "live" || !strings.Contains(fmt.Sprint(det["why"]), "writing to it right now") {
		t.Fatalf("detected %v", det)
	}
}

// Setup installs NV Play's scoreboard template when NV Play is on this machine, from
// the copy built into the app.
func TestSaveInstallsTheTemplateWhenNVPlayIsHere(t *testing.T) {
	appDir(t)
	home := fakeHome(t)
	sb := filepath.Join(home, "Documents", "Cricket Matches", "_Scoreboards")
	os.MkdirAll(filepath.Join(sb, "Output"), 0o755)
	os.MkdirAll(filepath.Join(sb, "Templates"), 0o755)
	h, _ := Handler()
	code, out := post(t, h, map[string]any{"role": "streaming", "name": "Test CC", "pc_id": "1",
		"pcs_folder": filepath.Join(sb, "Output")}, "http://127.0.0.1:5000")
	if code != 200 {
		t.Fatal(code, out)
	}
	got, err := os.ReadFile(filepath.Join(sb, "Templates", "scoreboard.template"))
	want, _ := assets.Embedded("scoreboard.template")
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("template not installed as the built-in copy: %v", err)
	}
	if tp, _ := out["template"].(map[string]any); tp["result"] != "installed" {
		t.Errorf("reply doesn't say so: %v", out["template"])
	}
}

// Phones and tablets only with a club password: typed now or already saved. Removing the
// password takes them away again. (The server refuses without one anyway; this stops the
// match-day screen offering what it can't have.)
func TestRemoteAccessNeedsAClubPassword(t *testing.T) {
	bind := func(v Values, old string) string {
		var f *ini.File
		if old != "" {
			f, _ = ini.Parse([]byte(old))
		}
		v.Name, v.PCID = "Test CC", "1"
		v.Normalise()
		return v.Merge(f).Get("Network", "bind_host", "")
	}
	saved := "[Auth]\nclub_password = oldpw\n"
	for _, c := range []struct {
		name string
		v    Values
		old  string
		want string
	}{
		{"no password", Values{AllowRemote: true}, "", "127.0.0.1"},
		{"typed now", Values{AllowRemote: true, ClubPassword: "pw"}, "", "0.0.0.0"},
		{"saved before", Values{AllowRemote: true}, saved, "0.0.0.0"},
		{"saved but removed", Values{AllowRemote: true, Clear: []string{"club_password"}}, saved, "127.0.0.1"},
		{"not wanted", Values{AllowRemote: false, ClubPassword: "pw"}, "", "127.0.0.1"},
	} {
		if got := bind(c.v, c.old); got != c.want {
			t.Errorf("%s: bind_host %q, want %q", c.name, got, c.want)
		}
	}
}

// CricketStream's own folder isn't NV Play's: its newest .json is one of CricketStream's
// own files, which would read as a live scoreboard.
func TestTheAppsOwnFolderIsntNVPlays(t *testing.T) {
	dir := appDir(t)
	for _, role := range []string{RoleScorer, RoleBridge, RoleStreaming} {
		v := Values{Role: role, Name: "X", PCID: "1", PCSFolder: dir}
		if p := v.Problems(); len(p) == 0 || !strings.Contains(p[0], "CricketStream's own folder") {
			t.Errorf("%s: %v", role, p)
		}
	}
	v := Values{Role: RoleScorer, PCSFolder: filepath.Join(dir, "Output")}
	if p := v.Problems(); len(p) != 0 {
		t.Errorf("a folder inside it is fine: %v", p)
	}
}

// Full screen on the preview must have a way back out: in the app's window there's no
// browser bar saying "press Esc", and a club found itself stuck until it closed the app.
func TestPreviewFullScreenHasAWayOut(t *testing.T) {
	for _, want := range []string{
		`id="fullscreen_exit"`,
		".stage:fullscreen .stage-exit{display:block}",
		"$('fullscreen_exit').addEventListener('click', leaveFullscreen);",
		"$('stage').addEventListener('dblclick', leaveFullscreen);",
		"if (e.key === 'Escape') leaveFullscreen();",
		"document.exitFullscreen()",
	} {
		if !strings.Contains(string(pageHTML), want) {
			t.Errorf("setup.html is missing %q", want)
		}
	}
}

// The scorebar's colours are chosen on this page: tidied, checked, written to config.ini
// ("" for the style's own) and offered again next time.
func TestSetupPicksScorebarColours(t *testing.T) {
	v := Values{Name: "Home CC", PCID: "1", ScorebarColour: " 0B6E4F ", ScorebarHighlight: ""}
	v.Normalise()
	if v.ScorebarColour != "#0b6e4f" || v.ScorebarHighlight != "" {
		t.Fatalf("normalised to %q, %q", v.ScorebarColour, v.ScorebarHighlight)
	}
	if p := v.Problems(); len(p) != 0 {
		t.Fatalf("problems with good colours: %v", p)
	}
	f := v.Config()
	if got, ok := f.Lookup("Graphics", "scorebar_colour"); !ok || got != "#0b6e4f" {
		t.Errorf("scorebar_colour = %q (%v)", got, ok)
	}
	if got, ok := f.Lookup("Graphics", "scorebar_highlight"); !ok || got != "" {
		t.Errorf("scorebar_highlight must be written empty for the style's own: %q (%v)", got, ok)
	}
	tv := Values{Name: "Home CC", PCID: "1", ScorebarText: "FFD23F"}
	tv.Normalise()
	if tv.ScorebarText != "#ffd23f" {
		t.Errorf("text colour normalised to %q", tv.ScorebarText)
	}
	if got, ok := tv.Config().Lookup("Graphics", "scorebar_text"); !ok || got != "#ffd23f" {
		t.Errorf("scorebar_text = %q (%v)", got, ok)
	}
	short := Values{Name: "Home CC", PCID: "1", ScorebarText: "#12"}
	short.Normalise()
	if p := short.Problems(); len(p) != 1 || !strings.Contains(p[0], "text") {
		t.Errorf("a text colour of \"#12\" should be refused: %v", p)
	}
	bad := Values{Name: "Home CC", PCID: "1", ScorebarHighlight: "red"}
	bad.Normalise()
	if p := bad.Problems(); len(p) != 1 || !strings.Contains(p[0], "highlight") {
		t.Errorf("a highlight of \"red\" should be refused: %v", p)
	}
	page := string(pageHTML)
	for _, want := range []string{`id="scorebar_colour"`, `id="scorebar_highlight"`, `id="scorebar_colour_pick"`,
		"kit.id = 'scorebar_kit';", "var SB_SWATCHES = [", "b.classList.toggle('on', on);", "'scorebar_colour','scorebar_highlight','scorebar_text'];", "'&bar=' + encodeURIComponent(sbColour('scorebar_colour'))",
		"'&hl=' + encodeURIComponent(sbColour('scorebar_highlight'))", `id="scorebar_text"`,
		"'&txt=' + encodeURIComponent(sbColour('scorebar_text'))"} {
		if !strings.Contains(page, want) {
			t.Errorf("setup.html is missing %q", want)
		}
	}
}

// The preview's club badge: the cut-out copy from the logos folder, by PlayCricket ID
// only, so a path in the address reaches nothing else.
func TestPreviewServesClubBadge(t *testing.T) {
	dir := appDir(t)
	os.MkdirAll(filepath.Join(dir, "logos"), 0o755)
	im := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			c := color.NRGBA{255, 255, 255, 255}
			if x > 30 && x < 70 && y > 30 && y < 70 {
				c = color.NRGBA{20, 40, 100, 255}
			}
			im.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, im)
	os.WriteFile(filepath.Join(dir, "logos", "4321.png"), buf.Bytes(), 0o644)
	os.WriteFile(filepath.Join(dir, "config.ini"), []byte("[Club]\nname = Test CC\n"), 0o600)
	h, _ := Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/logo/4321?cut=1", nil))
	if rec.Code != 200 {
		t.Fatalf("badge: %d", rec.Code)
	}
	got, err := png.Decode(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	if got.Bounds().Dx() > 50 {
		t.Errorf("not cut out and trimmed: %v", got.Bounds())
	}
	for _, bad := range []string{"/logo/..%2Fconfig.ini", "/logo/4321.png", "/logo/", "/logo/abc"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", bad, nil))
		if rec.Code != 404 {
			t.Errorf("%s: %d, want 404", bad, rec.Code)
		}
	}
}
