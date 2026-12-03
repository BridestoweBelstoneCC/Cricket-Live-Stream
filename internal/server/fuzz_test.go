package server

import (
	"encoding/json"
	"strings"
	"testing"

	"cricketstream/internal/passhash"
)

// Fuzz tests for what reaches the server from outside: the scorer's file (written by NV
// Play, or sent across the network by the agent or bridge), the names in it, and the Host
// header. A panic in these runs on the overlay's /live poll, so it stops the graphics.
// `go test` runs only the seeds; `go test -fuzz FuzzX ./internal/server` searches.

// pcsSeed is a scorer's frame shaped like NV Play's, from the parser's own tests.
func pcsSeed() string {
	b, _ := json.Marshal(M{
		"BattingTeamName": "Home CC", "BowlingTeamName": "Away CC", "Score": "123/4",
		"Overs": "20.3", "Batter1Name": "J Smith", "Batter1Runs": "45", "Batter1Balls": "38",
		"Batter2Name": "Patrick Ewen", "Batter2Runs": "12", "Batter2Balls": "9",
		"BowlerName": "A Bowler", "BowlerFigures": "2-25", "LastBall": "1 . 4 W",
		"Innings": "2", "Target": "180", "BallsRemaining": "57",
	})
	return string(b)
}

func FuzzParsePCSJSON(f *testing.F) {
	f.Add(pcsSeed())
	f.Add(`{}`)
	f.Add(`{"BattingTeamName":"{{BattingTeamName}}","Overs":"{{Overs}}"}`)
	f.Add(`{"BattingTeamName":"X","Overs":"-1.9","Score":"a/b/c","Innings":"1e309"}`)
	f.Add(`{"BattingTeamName":"X","Overs":[1,2],"Score":{"a":1},"LastBall":null}`)
	f.Fuzz(func(t *testing.T, raw string) {
		var data M
		if json.Unmarshal([]byte(raw), &data) != nil || data == nil {
			return
		}
		out := ParsePCSJSON(data)
		if out != nil {
			if _, err := json.Marshal(out); err != nil {
				t.Fatalf("the parsed frame can't be sent to the overlay: %v", err)
			}
		}
	})
}

// The junior forms of a name: every one the overlay can be handed.
func FuzzJuniorNames(f *testing.F) {
	for _, s := range []string{"Patrick Ewen", "J Smith", ". Smith", "Smith", "", " ", "—",
		"Unsure", "O'Neill-Brown Jr", "ÉLODIE Ä", "a b c d", ". .", "..", "J. R. R. Tolkien"} {
		f.Add(s, "7", "Patrick Ewen|James Smith")
	}
	SetAppDir(f.TempDir()) // label() saves the match's labels beside the app
	f.Fuzz(func(t *testing.T, feed, num, knownJoined string) {
		known := strings.Split(knownJoined, "|")
		_ = juniorPlain(feed)
		_ = shortName(feed, true)
		_ = shortName(feed, false)
		_ = nameKeys(feed)
		full := juniorFullName(feed, num, known)
		if full != "" && strings.TrimSpace(full) == "" {
			t.Fatalf("juniorFullName(%q) = blank %q", feed, full)
		}
		b := &juniorBook{Labels: map[string]string{}}
		l1 := b.label(feed, num, known)
		if !blankName(feed) && strings.TrimSpace(l1) == "" {
			t.Fatalf("label(%q) is blank", feed)
		}
		// A second, different player with the same name must get a different label.
		l2 := b.label(feed+" Jr", num, known)
		if !blankName(feed) && l2 == l1 && nameKeys(feed+" Jr").full != nameKeys(feed).full {
			t.Logf("same label %q for %q and %q", l1, feed, feed+" Jr")
		}
		// No label may hold the full surname of a name with a first name and a long surname.
		toks := strings.Fields(feed)
		if len(toks) >= 2 && full == "" {
			sur := []rune(toks[len(toks)-1])
			if len(sur) >= 4 && strings.Contains(strings.ToLower(l1), strings.ToLower(string(sur))) {
				t.Fatalf("label(%q) = %q gives away the whole surname", feed, l1)
			}
		}
	})
}

func FuzzHostAllowed(f *testing.F) {
	for _, s := range []string{"", "localhost:5000", "127.0.0.1", "[::1]:5000", "evil.com",
		"x.ts.net", "LOCALHOST.", "192.168.1.2:80", "[fe80::1%eth0]:5000", ":", "[", "a:b:c"} {
		f.Add(s, "club.example.org")
	}
	f.Fuzz(func(t *testing.T, host, extra string) {
		saved := ExtraHosts
		defer func() { ExtraHosts = saved }()
		ExtraHosts = parseExtraHosts(extra)
		_ = hostAllowed(host)
	})
}

func FuzzPasshashVerify(f *testing.F) {
	h, _ := passhash.Hash("secret")
	for _, s := range []string{h, "pbkdf2-sha256$600000$x$y", "pbkdf2-sha256$0$$", "pbkdf2-sha256$99999999999$a$b",
		"pbkdf2-sha256$-1$a$b", "plain", ""} {
		f.Add(s, "secret")
	}
	f.Fuzz(func(t *testing.T, stored, typed string) {
		_ = passhash.IsHash(stored)
		_ = passhash.Verify(stored, typed)
	})
}
