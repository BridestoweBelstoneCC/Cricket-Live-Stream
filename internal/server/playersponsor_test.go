package server

import (
	"os"
	"path/filepath"
	"testing"
)

func sponsorLogo(t *testing.T, name string) {
	t.Helper()
	if err := os.MkdirAll(SponsorDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(SponsorDir, name), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func sponsorState(extra M) M {
	st := M{"home_team": "Home CC", "away_team": "Rivals CC",
		"roster": M{"21": "Peter Smith", "7": "James Smith", "9": "Karl Jones"},
		"player_sponsors": M{
			"Peter Smith": M{"sponsor": "Acme Builders", "logo": "3"},
			"Karl Jones":  M{"sponsor": "The Plough"},
			"Ann Lowe":    M{"sponsor": "Lowe & Co"},
		}}
	for k, v := range extra {
		st[k] = v
	}
	return st
}

func TestPlayerSponsorFoundForOurPlayers(t *testing.T) {
	sandbox(t, "")
	sponsorLogo(t, "3.png")
	st := sponsorState(nil)
	setState(t, st)
	got := playerSponsor(st, "Karl Jones", "", "Home CC")
	mustEq(t, gs(got, "sponsor", ""), "The Plough")
	mustEq(t, gs(got, "logo", ""), "")
	mustEq(t, gs(playerSponsor(st, "JONES", "", "Home CC"), "sponsor", ""), "The Plough") // the scorebar's name
	mustEq(t, gs(playerSponsor(st, "K Jones", "", "Home CC"), "sponsor", ""), "The Plough")
	mustEq(t, gs(playerSponsor(st, "LOWE", "", "Home CC"), "sponsor", ""), "Lowe & Co") // not in the roster
	// A brother: "SMITH" could be Peter or James, so nobody's credited. The shirt number
	// pins Peter.
	if got := playerSponsor(st, "SMITH", "", "Home CC"); got != nil {
		t.Fatal("credited a Smith without knowing which:", got)
	}
	got = playerSponsor(st, "SMITH", "21", "Home CC")
	mustEq(t, gs(got, "sponsor", ""), "Acme Builders")
	mustEq(t, gs(got, "logo", ""), "/sponsor/3")
	if got := playerSponsor(st, "SMITH", "7", "Home CC"); got != nil {
		t.Fatal("James has no sponsor:", got)
	}
}

func TestPlayerSponsorNeverOnTheirPlayersOrJuniors(t *testing.T) {
	sandbox(t, "")
	st := sponsorState(nil)
	setState(t, st)
	if got := playerSponsor(st, "Karl Jones", "", "Rivals CC"); got != nil {
		t.Fatal("their Jones got our sponsor:", got)
	}
	if got := playerSponsor(st, "Karl Jones", "", ""); got != nil {
		t.Fatal("no team, no sponsor:", got)
	}
	jr := sponsorState(M{"junior_mode": true})
	if got := playerSponsor(jr, "Karl Jones", "", "Home CC"); got != nil {
		t.Fatal("a named child's card in junior mode:", got)
	}
}

func TestPlayerSponsorAirtimeInTheReport(t *testing.T) {
	sandbox(t, "")
	setState(t, sponsorState(nil))
	t0 := now()
	PlayerSponsorAirtimeEvent("Karl Jones", "show", t0)
	PlayerSponsorAirtimeEvent("Karl Jones", "hide", t0+40)
	PlayerSponsorAirtimeEvent("Karl Jones", "show", t0+100)
	PlayerSponsorAirtimeEvent("Karl Jones", "hide", t0+100+3600) // a hide that never came: capped
	PlayerSponsorAirtimeEvent("Nobody", "show", t0)              // not sponsored: nothing
	sum := SponsorAirtimeSummary("")
	list := gl(sum, "sponsors")
	if len(list) != 1 {
		t.Fatal(list)
	}
	rec := list[0].(M)
	mustEq(t, gs(rec, "sponsor", ""), "The Plough (Karl Jones's player card)")
	mustEq(t, gf(rec, "off_air_sec", 0), 160.0) // not live in the test: 40 + 120
	mustEq(t, gi(rec, "off_air_shows", 0), 2)
}

func TestPlayerSponsorsArePostedAsASetting(t *testing.T) {
	keep, ignored := checkPostedState(M{"player_sponsors": M{"Karl Jones": M{"sponsor": "The Plough"}}})
	if len(ignored) != 0 || keep["player_sponsors"] == nil {
		t.Fatal(keep, ignored)
	}
}

// The card shows the logo, so a folder of logos saved under the sponsors' names is found
// without anyone picking them; a picked logo that's gone falls back to the same search.
func TestPlayerSponsorLogoFoundByTheSponsorsName(t *testing.T) {
	sandbox(t, "")
	sponsorLogo(t, "the plough.JPG")
	sponsorLogo(t, "Acme Builders.png")
	st := sponsorState(M{"player_sponsors": M{
		"Karl Jones":  M{"sponsor": "The Plough"},
		"Peter Smith": M{"sponsor": "Acme Builders Ltd", "logo": "gone"},
		"Ann Lowe":    M{"sponsor": "Lowe & Co"},
	}})
	setState(t, st)
	mustEq(t, gs(playerSponsor(st, "Karl Jones", "", "Home CC"), "logo", ""), "/sponsor/the%20plough")
	mustEq(t, gs(playerSponsor(st, "Peter Smith", "", "Home CC"), "logo", ""), "/sponsor/Acme%20Builders")
	mustEq(t, gs(playerSponsor(st, "Ann Lowe", "", "Home CC"), "logo", ""), "") // the name, then
}

// The panel's preview of each row's logo matches names as the server does.
func TestPanelSponsorLogoMatchesTheServer(t *testing.T) {
	names := []string{"Acme Builders Ltd", "ACME-builders", "The Plough Inn", "Lowe & Co", "Smith Limited", ""}
	src := extractFunction(t, page(t, "control.html"), "psLogoKey") + `
process.stdout.write(JSON.stringify(` + "[\"Acme Builders Ltd\",\"ACME-builders\",\"The Plough Inn\",\"Lowe & Co\",\"Smith Limited\",\"\"]" + `.map(psLogoKey)));`
	var got []string
	runJS(t, src, &got)
	for i, n := range names {
		mustEq(t, got[i], logoKey(n))
	}
}
