package server

import "testing"

// Hand scoring's wickets, from the phone's own words to the graphics' feed and the match data.
func TestScoringRunOutAndRetirementReachTheMatchData(t *testing.T) {
	s := newTestServer(t, "")
	setupMatch(t, s)
	tap := func(path string, b M) {
		t.Helper()
		code, d := s.postJSON(path, b)
		mustEq(t, code, 200, d)
		mustEq(t, d["ok"], any(true), d)
		s.getJSON("/live")
	}
	s.getJSON("/live")
	tap("/scoring/ball", M{"kind": "4"})
	tap("/scoring/ball", M{"kind": "W", "wicket_type": "stumped", "off": "wide", "fielder": "Rival CC 5"})
	tap("/scoring/retire", M{"name": "J Smith"})
	for i := 0; i < 4; i++ {
		tap("/scoring/ball", M{"kind": "dot"})
	}
	_, d := s.getJSON("/scoring/state")
	who := gs(gm(d, "striker"), "name", "")
	eqv(t, d["last_action"], "dot ball")
	eqv(t, d["retired"], []any{map[string]any{"name": "J Smith", "runs": 0}})
	tap("/scoring/ball", M{"kind": "W", "wicket_type": "run out", "runs": 1, "out": who, "faces": "new"}) // the over's last ball

	mustEq(t, rowsStr(queryRows(t, "SELECT outcome, runs, is_wicket FROM balls WHERE over=0 ORDER BY ball")),
		"[[4 4 0] [W 1 1] [dot 0 0] [dot 0 0] [dot 0 0] [dot 0 0] [W 1 1]]")
	mustEq(t, rowsStr(queryRows(t, "SELECT wicket, batter FROM live_fow ORDER BY wicket")), "[[1 P Smith] [2 "+who+"]]")
	// A stumping is the bowler's; a run out off the over's last ball isn't. Nor is anyone
	// who retired not out counted as out.
	mustEq(t, rowsStr(queryRows(t, "SELECT SUM(wickets), SUM(runs) FROM live_bowling")), "[[1 6]]")
	mustEq(t, rowsStr(queryRows(t, "SELECT out FROM live_batting WHERE name='J Smith'")), "[[0]]")

	_, b := s.getJSON("/scoring/balls")
	eqv(t, len(b["balls"].([]any)), 7)
	eqv(t, len(b["fielding"].([]any)[0].([]any)), 11)
	if _, d := s.postJSON("/scoring/retire", M{"name": "Nobody"}); d["ok"] == any(true) {
		t.Error("somebody who isn't in retired")
	}
}

// The batter at the far end run out: the graphics name them, not whoever was facing. And a
// retirement is no replay.
func TestOverlayNamesTheBatterWhoWent(t *testing.T) {
	got := catchup(t, `
function triggerFOW(name) { shown.push('out ' + name); }
function f(ticker, wickets, one, two, type) {
  t += 3000; shown = []; noteLiveFrame(t);
  var st = { overs: '4.' + ticker.split(' ').length, last_ball: ticker, score: 30, wickets: wickets, innings: 1, lastWicketType: type,
    batter1: { name: one, runs: 10, balls: 12, onStrike: true }, batter2: { name: two, runs: 5, balls: 8 }, bowler: { name: 'Patel' } };
  detectEvents(st, null); processPCSData(st);
  return shown.filter(function (s) { return /^out|^replay/.test(s); });
}
f('1', 1, 'Smith', 'Jones', '');
out.farEnd = f('1 1W', 2, 'Smith', 'Brown', 'RUN OUT');
out.striker = f('1 1W W', 3, 'Green', 'Brown', 'BOWLED');
out.retired = f('1 1W W', 4, 'Green', 'Hart', 'RETIRED OUT');
`)
	eqv(t, got["farEnd"], []string{"out Jones", "replay Wicket"})
	eqv(t, got["striker"], []string{"out Smith", "replay Wicket"})
	eqv(t, got["retired"], []string{"out Brown"})
}
