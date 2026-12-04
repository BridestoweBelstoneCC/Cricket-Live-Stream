package server

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const pcStore = "https://s3-eu-west-1.amazonaws.com/p-c2gallery.ecb.co.uk/uploads/website_configuration/badge_image/"

// A match page laid out as PlayCricket's (website/results/<id>, seen 2026-12-04): the
// home cell, the result, the away cell; the clubs' names in the next row.
func fakeMatchPage(homeImg, awayImg, homeName, awayName string) string {
	cell := func(side, src string) string {
		if src == "" {
			return `<td><p class="team-ttl team-` + side + `"> <span class='bgRed'>L</span></p></td>`
		}
		return `<td class="col-md-4 text-center"> <p class="team-ttl team-` + side + `"> <img class="img-responsive center-block" style="border-radius: 50%" src="` + src + `" /> <span class='bgRed'>L</span></p> </td>`
	}
	return `<html><img src="https://s3-eu-west-1.amazonaws.com/pc-static.ecb.co.uk/images/logo.png" />
<div class="container main-header main-header-lg d-none d-lg-block"><table><tr>` +
		cell("cov", homeImg) + `<td><p class="match-ttl win-cb-name">X</p></td>` + cell("att", awayImg) +
		`</tr><tr><td><p class="team-name">` + homeName + `</p></td><td><p class="team-name">` + awayName + `</p></td></tr></table></div></html>`
}

func badgePNG(c color.NRGBA) []byte {
	im := image.NewNRGBA(image.Rect(0, 0, 60, 60))
	for i := 0; i < len(im.Pix); i += 4 {
		im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3] = c.R, c.G, c.B, 255
	}
	var b bytes.Buffer
	png.Encode(&b, im)
	return b.Bytes()
}

func stubBadgeNet(t *testing.T, pages map[string]string, imgs map[string][]byte) *[]string {
	t.Helper()
	var asked []string
	badgePageGet = func(id string) (string, error) {
		asked = append(asked, "page "+id)
		if p, ok := pages[id]; ok {
			return p, nil
		}
		return "", errors.New("404")
	}
	badgeImageGet = func(u string) ([]byte, error) {
		asked = append(asked, "img "+u)
		if b, ok := imgs[u]; ok {
			return b, nil
		}
		return nil, errors.New("404")
	}
	return &asked
}

func TestMatchPageBadges(t *testing.T) {
	h, a, names := matchPageBadges(fakeMatchPage(pcStore+"9586/home.jpeg?123", pcStore+"8612/away.jpg", "Home CC", "Graces &amp; District CC"))
	if h != pcStore+"9586/home.jpeg?123" || a != pcStore+"8612/away.jpg" {
		t.Errorf("badges: %q %q", h, a)
	}
	if len(names) != 2 || names[1] != "Graces & District CC" {
		t.Errorf("names: %q", names)
	}
	// Only PlayCricket's own store, over https: never the stand-in or anywhere else.
	for _, u := range []string{"http://s3-eu-west-1.amazonaws.com/p-c2gallery.ecb.co.uk/uploads/website_configuration/badge_image/1/a.png",
		"https://evil.example/p-c2gallery.ecb.co.uk/uploads/website_configuration/badge_image/1/a.png",
		"https://s3-eu-west-1.amazonaws.com/pc-static.ecb.co.uk/images/logo.png"} {
		if badgeURLOK(u) {
			t.Errorf("%s accepted", u)
		}
	}
	if h, a, _ := matchPageBadges(fakeMatchPage("https://evil.example/x.png", "", "A", "B")); h != "" || a != "" {
		t.Errorf("took %q %q", h, a)
	}
}

func TestFetchMatchBadges(t *testing.T) {
	dir := sandbox(t, "")
	logos := filepath.Join(dir, "logos")
	os.MkdirAll(logos, 0o755)
	mine := badgePNG(color.NRGBA{1, 2, 3, 255})
	os.WriteFile(filepath.Join(logos, "111.png"), mine, 0o644) // the home club's own: kept
	away := badgePNG(color.NRGBA{200, 0, 0, 255})
	page := fakeMatchPage(pcStore+"1/home.png", pcStore+"2/away.png", "Home CC", "Rivals CC")
	asked := stubBadgeNet(t, map[string]string{"900": page}, map[string][]byte{pcStore + "2/away.png": away})

	got := fetchMatchBadges("900", "111", "222", "Home CC", "Rivals CC")
	if len(got) != 1 || !got[0].Saved || got[0].ClubID != "222" || got[0].Club != "Rivals CC" {
		t.Fatalf("results: %+v", got)
	}
	if b, _ := os.ReadFile(filepath.Join(logos, "222.png")); !bytes.Equal(b, away) {
		t.Error("the away badge wasn't saved as 222.png")
	}
	if b, _ := os.ReadFile(filepath.Join(logos, "111.png")); !bytes.Equal(b, mine) {
		t.Error("the club's own badge was replaced")
	}
	for _, a := range *asked {
		if strings.Contains(a, "home.png") {
			t.Error("fetched a badge the club already has")
		}
	}
	// Both there: PlayCricket isn't asked at all.
	*asked = nil
	if got := fetchMatchBadges("900", "111", "222", "", ""); got != nil || len(*asked) != 0 {
		t.Errorf("asked again: %v %v", got, *asked)
	}
}

// A page with the sides the other way round from the fixture is read by the names.
func TestFetchMatchBadgesFollowsTheNames(t *testing.T) {
	dir := sandbox(t, "")
	red, blue := badgePNG(color.NRGBA{200, 0, 0, 255}), badgePNG(color.NRGBA{0, 0, 200, 255})
	page := fakeMatchPage(pcStore+"1/rivals.png", pcStore+"2/home.png", "Rivals Cricket Club", "Home CC")
	stubBadgeNet(t, map[string]string{"5": page}, map[string][]byte{pcStore + "1/rivals.png": red, pcStore + "2/home.png": blue})
	got := fetchMatchBadges("5", "111", "222", "Home CC", "Rivals CC")
	if len(got) != 2 {
		t.Fatalf("%+v", got)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "logos", "111.png")); !bytes.Equal(b, blue) {
		t.Error("the home club got the other club's badge")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "logos", "222.png")); !bytes.Equal(b, red) {
		t.Error("the away club got the other club's badge")
	}
}

// No badge on the page, a page that won't open, a "picture" that isn't one: nothing
// saved, and a reason for each.
func TestFetchMatchBadgesFailsQuietly(t *testing.T) {
	dir := sandbox(t, "")
	page := fakeMatchPage("", pcStore+"2/away.png", "Home CC", "Rivals CC")
	stubBadgeNet(t, map[string]string{"1": page}, map[string][]byte{pcStore + "2/away.png": []byte("<html>not a picture</html>")})
	got := fetchMatchBadges("1", "111", "222", "Home CC", "Rivals CC")
	if len(got) != 2 || got[0].Saved || got[1].Saved || got[0].Why == "" || got[1].Why == "" {
		t.Fatalf("%+v", got)
	}
	if got := fetchMatchBadges("404", "111", "", "", ""); len(got) != 1 || got[0].Saved {
		t.Fatalf("%+v", got)
	}
	if entries, _ := os.ReadDir(filepath.Join(dir, "logos")); len(entries) != 0 {
		t.Errorf("saved something: %v", entries)
	}
}

// The season: one match page per club missing a badge, never two pages for one club.
func TestSeasonBadges(t *testing.T) {
	sandbox(t, "")
	UpdateState(func(st M) { st["playcricket_api_key"], st["home_club_id"] = "KEY", "111" })
	saved := badgeSeasonMatches
	t.Cleanup(func() { badgeSeasonMatches = saved; badgeSeasonGap = 700 * time.Millisecond })
	badgeSeasonGap = 0
	badgeSeasonMatches = func(key, site string) ([]M, error) {
		return []M{
			{"id": 1, "home_club_id": "111", "away_club_id": "222", "home_club_name": "Home CC", "away_club_name": "Rivals CC"},
			{"id": 2, "home_club_id": "222", "away_club_id": "111"}, // both already asked for
			{"id": 3, "home_club_id": "333", "away_club_id": "111", "home_club_name": "Third CC", "away_club_name": "Home CC"},
		}, nil
	}
	img := badgePNG(color.NRGBA{0, 120, 0, 255})
	asked := stubBadgeNet(t, map[string]string{
		"1": fakeMatchPage(pcStore+"a/1.png", pcStore+"b/2.png", "Home CC", "Rivals CC"),
		"3": fakeMatchPage(pcStore+"c/3.png", pcStore+"a/1.png", "Third CC", "Home CC"),
	}, map[string][]byte{pcStore + "a/1.png": img, pcStore + "b/2.png": img, pcStore + "c/3.png": img})
	if !startSeasonBadges() {
		t.Fatal("didn't start")
	}
	waitBackground(t)
	st := seasonBadgesStatus()
	if st["running"] != false || st["total"] != 2 || st["done"] != 2 || st["fixtures"] != 3 {
		t.Fatalf("status %v", st)
	}
	saved3 := 0
	for _, r := range st["results"].([]BadgeFetched) {
		if r.Saved {
			saved3++
		}
	}
	if saved3 != 3 {
		t.Errorf("saved %d badges, want 3: %+v", saved3, st["results"])
	}
	pages := 0
	for _, a := range *asked {
		if strings.HasPrefix(a, "page ") {
			pages++
		}
	}
	if pages != 2 {
		t.Errorf("opened %d match pages, want 2: %v", pages, *asked)
	}
}

// The real thing, opt-in: CRICKETSTREAM_PC_MATCH=<a PlayCricket match id> fetches both
// clubs' badges from its page into a sandbox. Says nothing if PlayCricket changes its page
// without this being run, so run it when touching badgefetch.go.
func TestFetchMatchBadgesFromPlayCricket(t *testing.T) {
	id := os.Getenv("CRICKETSTREAM_PC_MATCH")
	if id == "" {
		t.Skip("CRICKETSTREAM_PC_MATCH not set")
	}
	page, img := badgePageGet, badgeImageGet
	dir := sandbox(t, "")
	badgePageGet, badgeImageGet = page, img
	got := fetchMatchBadges(id, "1", "2", "", "")
	t.Logf("%+v", got)
	for _, r := range got {
		if !r.Saved {
			t.Errorf("club %s: %s", r.ClubID, r.Why)
		}
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "logos"))
	for _, e := range entries {
		info, _ := e.Info()
		t.Logf("saved %s (%d bytes)", e.Name(), info.Size())
	}
}

// "Fetch today's match" fetches the opposition's badge when there isn't one.
func TestFetchTodaysMatchFetchesTheBadge(t *testing.T) {
	s := newTestServer(t, "")
	saved := FetchTodaysMatch
	t.Cleanup(func() { FetchTodaysMatch = saved })
	FetchTodaysMatch = func(string, string) M {
		return M{"away_team": "1st XI", "away_club": "Rivals CC", "home_club_id": "111", "away_club_id": "222", "match_id": "99"}
	}
	img := badgePNG(color.NRGBA{0, 0, 150, 255})
	stubBadgeNet(t, map[string]string{"99": fakeMatchPage("", pcStore+"2/r.png", "Home CC", "Rivals CC")},
		map[string][]byte{pcStore + "2/r.png": img})
	s.getJSON("/match/fetch")
	waitBackground(t)
	if b, _ := os.ReadFile(filepath.Join(logosFolder(LoadState()), "222.png")); !bytes.Equal(b, img) {
		t.Error("the opposition's badge wasn't fetched")
	}
}
