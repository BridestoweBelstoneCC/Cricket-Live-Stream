package server

import (
	"fmt"
	"strings"
	"testing"
)

// Fill from PlayCricket: the last year's players, most games first, a called-off match and
// a match over a year ago left out, "P Smith" joined to the one Peter Smith, and the roster
// and the surnames read.
func TestRosterFromPlayCricket(t *testing.T) {
	f := careerFake(t) // today is 6 June 2026
	f.seasons[2025] = append(f.seasons[2025], fixture("C", "01/09/2025", 100, 12, 300, 31))
	f.details["C"] = M{"innings": []any{
		innings(12, "Home CC 2nd XI", 80, 3, "20", []any{pcBat("P Smith", 12, "b"), pcBat("Karl Jones", 3, "ct"), pcBat("Lily - Rose Woods", 1, "b")}, nil),
	}}
	UpdateState(func(s M) { s["roster"] = M{"7": "James Smith", "?Ann Able": "Ann Able"} })
	out, err := RosterFromPlayCricket(LoadState())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range toMs(gl(out, "players")) {
		got = append(got, strings.Join([]string{gs(p, "name", ""), anyStr(p, "games", ""), gs(p, "roster", ""),
			fmt.Sprint(p["shares_surname"])}, "|"))
	}
	// A (2 June), today's match and C count; B (a year and a week ago) and OFF don't.
	eqv(t, got, []string{"Karl Jones|3||false", "Peter Smith|2||true", "Ann Able|1|?|false", "Lily-Rose Woods|1||false"})
	mustEq(t, gi(out, "matches", 0), 3)
	if f.count("detail B") != 0 || f.count("season 2024") != 0 {
		t.Fatalf("asked for more than the last year: %v", f.calls)
	}
}

func TestRosterFromPlayCricketNeedsTheKey(t *testing.T) {
	sandbox(t, "")
	if _, err := RosterFromPlayCricket(LoadState()); err == nil {
		t.Fatal("no key, no club: should say so")
	}
}

// A name with no shirt number never answers a number from the scorer's feed.
func TestUnnumberedRosterNamesNeverMatchANumber(t *testing.T) {
	sandbox(t, "")
	UpdateState(func(s M) { s["roster"] = M{"?Peter Smith": "Peter Smith", "21": "James Smith"} })
	mustEq(t, rosterName("21"), "James Smith")
	if n, byNum := resolvePlayer("SMITH", ""); byNum || n != "SMITH" {
		t.Fatal(n, byNum)
	}
}
