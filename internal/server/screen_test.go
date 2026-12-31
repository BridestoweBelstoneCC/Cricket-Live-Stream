package server

import (
	"strings"
	"testing"
	"time"
)

func TestQRLinkIsAWebAddressOrNothing(t *testing.T) {
	for in, want := range map[string]string{
		"":                                "",
		"example.com/give":                "https://example.com/give",
		" https://example.com ":           "https://example.com",
		"http://example.com":              "http://example.com",
		"javascript:alert(1)":             "",
		"javascript://example.com":        "",
		"file:///C:/secret.txt":           "",
		"two words.com":                   "",
		"localhost":                       "",
		strings.Repeat("a", 400) + ".com": "",
	} {
		if got := qrLink(M{"qr_link": in}); got != want {
			t.Errorf("qrLink(%q) = %q, want %q", in, got, want)
		}
	}
}

// The panel's buttons light by the overlay's word, and only while it's still asking.
func TestScreenNowIsTheOverlaysWord(t *testing.T) {
	sandbox(t, "")
	forget := func() {
		onScreenMu.Lock()
		onScreen, onScreenAt = nil, time.Time{}
		onScreenMu.Unlock()
	}
	forget() // another test's overlay may have asked
	t.Cleanup(forget)
	if OnScreenNow()["seen"] != false {
		t.Fatal("seen before the overlay ever asked")
	}
	ts := newTestServer(t, "")
	if code, _ := ts.getJSON("/commands?on=weather,closing"); code != 200 {
		t.Fatalf("commands: %d", code)
	}
	now := OnScreenNow()
	eqv(t, now["on"], []string{"weather", "closing"})
	if now["seen"] != true {
		t.Error("not seen")
	}
	onScreenMu.Lock()
	onScreenAt = time.Now().Add(-time.Minute)
	onScreenMu.Unlock()
	if OnScreenNow()["seen"] != false {
		t.Error("a minute-old answer still counts: OBS may have closed")
	}
}

func TestScreenShowCommands(t *testing.T) {
	sandbox(t, "")
	popCommands()
	if screenShow(M{"what": "qr"})["ok"] != false {
		t.Error("a QR code with no link went up")
	}
	screenShow(M{"what": "closing", "on": true})
	mustEq(t, popCommands()["closing"], any("on"))
	screenShow(M{"what": "closing", "on": false})
	mustEq(t, popCommands()["closing"], any("off"))
	if screenShow(M{"what": "potm", "name": " "})["ok"] != false {
		t.Error("a player of the match with no name")
	}
	if screenShow(M{"what": "potm", "name": "A Player"})["ok"] != true {
		t.Error("a typed name was refused")
	}
	mustEq(t, gs(popCommands()["show_potm"].(M), "name", ""), "A Player")
	// One child, by name, is exactly what junior mode is there to stop.
	UpdateState(func(s M) { s["junior_mode"] = true })
	if screenShow(M{"what": "potm", "name": "A Player"})["ok"] != false || len(MatchPlayers()) != 0 {
		t.Error("junior mode still picks out a player")
	}
}

func TestNextHomeGame(t *testing.T) {
	now := time.Date(2027, 5, 15, 14, 0, 0, 0, time.Local)
	g := func(id, home, team, date, opp string) M {
		return M{"id": id, "home_club_id": home, "home_team_id": team, "home_team_name": "XI " + team, "match_date": date,
			"match_time": "13:00", "away_club_name": opp}
	}
	list := []M{g("1", "10", "A", "15/05/2027", "Today CC"), g("2", "10", "A", "05/06/2027", "Later CC"),
		g("3", "10", "A", "29/05/2027", "Next CC"), g("4", "10", "B", "22/05/2027", "Seconds CC"),
		g("5", "99", "Z", "16/05/2027", "Us, away"), g("6", "10", "A", "01/05/2027", "Past CC")}
	got := nextHomeGame(list, "10", "1", now)
	mustEq(t, gs(got, "opposition", ""), "Next CC") // the same side's, not the seconds' nor an away game
	mustEq(t, gs(got, "date", ""), "Sat 29 May")
	mustEq(t, gs(nextHomeGame(list, "10", "", now), "opposition", ""), "Seconds CC")
	mustEq(t, nextHomeGame(list[:1], "10", "1", now)["usable"], any(false))
}

// A new bowler's card goes up between overs, in the worm's place, once, and never over a ball.
func TestOverlayNewBowlerCard(t *testing.T) {
	src := overlayFunctions(t, "newBowlerCard") + `
var _bowlersSeen = {}, queue = [], graphicActive = true, cfg = {}, _catchingUp = false, _lastWicketOver = -1, _break = null;
function replayOnAir() { return false; } function fillBowlerCard() {}
function queueGraphic(id, duration) { queue.push({ id: id, duration: duration }); }
function ids() { return queue.map(function (q) { return q.id; }); }
function st(overs, name, figs) { return { innings: 1, overs: overs, bowler: { name: name, overs: figs } }; }
var out = {};
newBowlerCard(st(0.1, 'Ewen', '0.1'), false);
queue = [{ id: 'over-summary-panel' }, { id: 'partnership-display' }, { id: 'runrate-display' }, { id: 'winpred-display' }];
newBowlerCard(st(1, 'Rice', 0), true); out.first = ids();
newBowlerCard(st(1, 'Rice', 0), true); out.twice = ids();
newBowlerCard(st(1.1, 'Rice', '0.1'), false); out.ball = ids();
queue = []; newBowlerCard(st(2, 'Ewen', '1'), true); out.back = ids();
_lastWicketOver = 3; newBowlerCard(st(3, 'Cole', 0), true); out.wicket = ids();
cfg.junior_mode = true; newBowlerCard(st(4, 'Daw', 0), true); out.junior = ids();
process.stdout.write(JSON.stringify(out));`
	var got map[string][]string
	runJS(t, src, &got)
	eqv(t, got["first"], []string{"over-summary-panel", "bowler-panel", "partnership-display", "winpred-display"})
	eqv(t, got["twice"], got["first"])
	eqv(t, got["ball"], []string{"over-summary-panel", "partnership-display", "winpred-display"})
	for _, k := range []string{"back", "wicket", "junior"} {
		if len(got[k]) != 0 {
			t.Errorf("%s: %v", k, got[k])
		}
	}
}

// The over-by-over bars draw only what's known: nothing after a gap, and a part-over at the end.
func TestOverlayOverBarsNeedEveryOver(t *testing.T) {
	src := overlayFunctions(t, "ballsOf", "rrRecordOver", "fillBarsPanel") + `
var _rrData, els = {};
function el(id) { return els[id] || (els[id] = {}); }
function play(from, last, total) {
  _rrData = { inn1: [], inn2: [], team1: '', team2: '', curInn: 1, prevOvers: 0, prevScore: 0, prevWickets: 0, prevInnings: 1 };
  for (var o = from; o <= 8; o++) rrRecordOver({ overs: o, score: o * 5, wickets: 0, innings: 1 });
  var ok = fillBarsPanel({ innings: 1, overs: last, score: total, wickets: 1 });
  return [ok, ok ? (els['bars-svg'].innerHTML.match(/class="bar"/g) || []).length : 0];
}
process.stdout.write(JSON.stringify({ whole: play(1, 8, 40), part: play(1, 8.3, 47), late: play(4, 8, 40), wrong: play(1, 8, 44) }));`
	var got map[string][]any
	runJS(t, src, &got)
	eqv(t, got["whole"], []any{true, 8.0})
	eqv(t, got["part"], []any{true, 9.0})
	eqv(t, got["late"], []any{false, 0.0})  // the overlay opened in the fourth over
	eqv(t, got["wrong"], []any{false, 0.0}) // the overs don't add up to the total
}

// The line across the top: an outage, OBS gone and a quiet scorer are each said, and
// nothing is while all's well, off air, or at a break.
func TestPanelSaysWhatNeedsSomeone(t *testing.T) {
	html := page(t, "control.html")
	i := strings.Index(html, "function topProblems()")
	j := strings.Index(html, "function topAlert()")
	if i < 0 || j < i {
		t.Fatal("topProblems isn't in the panel")
	}
	src := `var cls = {}, _stream = null, _streamSeenLive = 0, _feedQuiet = 0, _feedLost = false, _breakOn = false, _agentGone = 0, _widgetScore = false;
var document = { body: { classList: { contains: function (c) { return !!cls[c]; } } }, getElementById: function () { return null; } };
` + html[i:j] + `
function say(o) { cls = o.cls || {}; _stream = o.s; _streamSeenLive = o.seen || 0; _feedQuiet = o.quiet || 0; _breakOn = !!o.brk; _agentGone = o.agent || 0;
  return topProblems().map(function (p) { return p[0] + ' ' + p[1]; }); }
var on = { 'on-air': 1 }, fine = { streaming: true, reachable: true };
process.stdout.write(JSON.stringify({
  fine: say({ cls: on, s: fine }), off: say({ s: { reachable: false }, quiet: 9 }),
  line: say({ cls: on, s: { streaming: true, dropout: { reconnecting: true, recording: true } }, quiet: 3 }),
  obs: say({ s: { reachable: false }, seen: Date.now() - 5000 }),
  stopped: say({ s: { reachable: true, streaming: false }, seen: Date.now() - 5000 }),
  later: say({ s: { reachable: true, streaming: false, off_for_sec: 1500 } }), ended: say({ s: { streaming: false, ended: true }, seen: Date.now() - 5000 }),
  agent: say({ cls: on, s: fine, agent: 20 }),
  quiet: say({ cls: on, s: fine, quiet: 3 }), brk: say({ cls: on, s: fine, quiet: 3, brk: 1 }) }));`
	var got map[string][]string
	runJS(t, src, &got)
	for _, k := range []string{"fine", "off", "brk", "ended"} {
		if len(got[k]) != 0 {
			t.Errorf("%s: %v", k, got[k])
		}
	}
	if len(got["line"]) != 2 || !strings.HasPrefix(got["line"][0], "bad No internet") {
		t.Errorf("line: %v", got["line"])
	}
	if len(got["obs"]) != 1 || !strings.Contains(got["obs"][0], "OBS has closed") {
		t.Errorf("obs: %v", got["obs"])
	}
	if len(got["stopped"]) != 1 || !strings.Contains(got["stopped"][0], "The stream has stopped") {
		t.Errorf("stopped: %v", got["stopped"])
	}
	if len(got["later"]) != 1 || !strings.Contains(got["later"][0], "The stream has stopped") {
		t.Errorf("25 minutes later: %v", got["later"])
	}
	if len(got["agent"]) != 1 || !strings.Contains(got["agent"][0], "scorer’s laptop (20 minutes)") {
		t.Errorf("agent: %v", got["agent"])
	}
	if len(got["quiet"]) != 1 || !strings.HasPrefix(got["quiet"][0], "warn The score") {
		t.Errorf("quiet: %v", got["quiet"])
	}
}

// The player of the match's list: batting and bowling together, best first, from the
// scorer's figures, and each on the right side before the second innings has a name.
func TestMatchPlayers(t *testing.T) {
	sandbox(t, "")
	ResetLiveFigures()
	UpdateState(func(s M) { s["home_team"], s["away_team"] = "Home CC", "Rival CC" })
	p := func(n string, runs, balls int) M { return M{"name": n, "runs": runs, "balls": balls} }
	for _, o := range []float64{1.1, 1.2} {
		LogLiveFigures(M{"innings": 1, "score": 30, "wickets": 0, "overs": o, "battingTeamName": "Home CC",
			"batter1": p("Hatton", 22, 6), "batter2": p("Reed", 8, 2), "bowler": M{"name": "Cole", "overs": "0.2", "runs": 9, "wickets": 0}})
	}
	got := MatchPlayers()
	if len(got) != 3 {
		t.Fatalf("players: %v", got)
	}
	mustEq(t, gs(got[0], "name", ""), "Hatton")
	mustEq(t, gs(got[0], "figures", ""), "22* (6)")
	mustEq(t, gs(got[2], "name", ""), "Cole")
	mustEq(t, gs(got[2], "team", ""), "Rival CC")
}
