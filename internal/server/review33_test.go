package server

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Off with nobody ending it is kept until it's back or someone says it's over; an end that
// was asked for isn't one, even while OBS takes its time to stop.
func TestStreamOffWithNobodyEndingIt(t *testing.T) {
	sandbox(t, "")
	streamMonMu.Lock()
	saved := streamMon
	streamMon = newStreamMon()
	streamMonMu.Unlock()
	t.Cleanup(func() { streamMonMu.Lock(); streamMon = saved; streamMonMu.Unlock() })
	see := func(live bool) any {
		streamMonMu.Lock()
		streamMon["streaming"] = live
		noteStreamOnLocked(live)
		streamMonMu.Unlock()
		return streamMonitorStatus()["off_for_sec"]
	}
	if see(false) != nil {
		t.Error("never on, but said to have stopped")
	}
	see(true)
	if see(false) == nil || see(false) == nil {
		t.Error("stopped, and not said")
	}
	ChecklistAction("stream_over")
	if see(false) != nil {
		t.Error("said to be over, and still warned about")
	}
	see(true)
	streamMonMu.Lock()
	streamMon["end_asked"] = now() - 100
	streamMonMu.Unlock()
	see(true)
	noteStreamEnd()
	see(true) // still flushing
	if see(false) != nil || streamMonitorStatus()["ended"] != true {
		t.Error("ended on purpose, and warned about")
	}
}

// A copy of a logo stays a copy through a rename, and a deleted logo's number, used again,
// isn't taken for a copy of the old one.
func TestSponsorCopiesFollowRenames(t *testing.T) {
	sandbox(t, "")
	os.MkdirAll(SponsorDir, 0o755)
	put := func(n string) { os.WriteFile(filepath.Join(SponsorDir, n), tinyPNG(t), 0o644) }
	put("3.png")
	put("4.png")
	recordSponsorVariant("4", "3")
	if _, err := LibraryRename("sponsors", "4.png", "Plough Inn"); err != nil {
		t.Fatal(err)
	}
	put("4.png") // another sponsor
	if n := len(sponsorLogosForCard(SponsorDir, "")); n != 2 {
		t.Errorf("%d sponsors on the card, not 2: %v", n, sponsorVariants())
	}
	if _, err := LibraryRename("sponsors", "3.png", "Plough"); err != nil {
		t.Fatal(err)
	}
	if n := len(sponsorLogosForCard(SponsorDir, "")); n != 2 {
		t.Errorf("original renamed: %d, not 2: %v", n, sponsorVariants())
	}
	if err := LibraryDelete("sponsors", "Plough.png"); err != nil {
		t.Fatal(err)
	}
	if v := sponsorVariants(); len(v) != 0 {
		t.Errorf("left over: %v", v)
	}
}

// The line dropping as the match ends mustn't cost the closing slate its next home game.
func TestNextFixtureAsksAgainAfterAnError(t *testing.T) {
	sandbox(t, "")
	savedNow, savedGet := h2hNow, pcGetJSON
	at := time.Date(2027, 6, 5, 18, 0, 0, 0, time.Local)
	h2hNow = func() time.Time { return at }
	fail := true
	pcGetJSON = func(string, time.Duration) (M, error) {
		if fail {
			return nil, errors.New("no internet")
		}
		return M{"matches": []any{M{"id": "9", "match_date": "12/06/2027", "home_club_id": "42", "away_club_id": "7",
			"home_club_name": "Home CC", "away_club_name": "Rival CC", "status": "New"}}}, nil
	}
	t.Cleanup(func() {
		h2hNow, pcGetJSON = savedNow, savedGet
		nextFixMu.Lock()
		nextFixOut, nextFixKey = nil, ""
		nextFixMu.Unlock()
	})
	UpdateState(func(s M) { s["playcricket_api_key"], s["home_club_id"] = "k", "42" })
	ask := func() M {
		for i := 0; i < 200; i++ {
			if d := NextFixture(); gb(d, "ready", false) {
				return d
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("never ready")
		return nil
	}
	if gb(ask(), "usable", true) {
		t.Fatal("a fixture from nowhere")
	}
	fail = false
	at = at.Add(2 * time.Minute)
	if d := ask(); !gb(d, "usable", false) {
		t.Errorf("not asked again: %v", d)
	}
}
