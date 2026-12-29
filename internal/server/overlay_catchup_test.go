package server

import (
	"strings"
	"testing"
)

// After the overlay goes more than a minute without a score (the server down or hung, OBS
// frozen), the first frame back must only bring the scorebar up to date. Before, every
// four and six from the gap flashed and asked for a replay one after another, and a wicket
// from minutes ago got its card and a replay of footage the buffer no longer held — seen
// in the match-day fault test's crash loop. The real processPCSData and detectEvents run
// here; everything they'd put on screen is a stub that records what it was asked for.
const catchupStubs = `
var cfg = { replay_enabled: true, graphics_player_card: false };
var MAX_OVERS = 40, document = { getElementById: function () { return null; } };
var shown = [];
var console = { log: function () {}, warn: function () {} };
setTimeout = function (f) { f(); return 0; };
function showFlash(k) { shown.push('flash ' + k); }
function triggerReplay(r) { shown.push('replay ' + r); }
function showOverSummary(n) { shown.push('summary ' + n); }
function autoCutCameraForOver() { shown.push('cut'); }
function overExtras() { shown.push('extras'); }
function triggerFOW(name, r, b, how, score, wkts) { shown.push('fow ' + score + '-' + wkts); }
function walkOutCut() { shown.push('walk-out'); }
function wicketReplayMs() { return 29000; }
function triggerMilestone() {} function triggerPartnership() {} function showLineup() {}
function eventCardsOn() { return false; } function queueMilestoneCard() {} var _wicketsFallen = 0;
function triggerInningsSummary() {} function showScorecard() {} function updateBreak() {}
function walkOutBall() {} function updateSpell() {} function updateTicker() {}
var _lastResult = '';
function keepFirstInnings() {} function newBowlerCard() {}
function checkBowlerFiveFor() {} function updatePartnership() {} function rrRecordOver() {}
function updateRunRateTrend() {} function fmtSurname(s) { return s; }
function bId(b) { return b.name; } function isRealBatter() { return false; }
function updateHatTrickChain(balls, state) {
  balls.forEach(function (b) { if (b.cls === 'wicket') shown.push('chain W'); });
  _htPrevWickets = parseInt(state.wickets || 0);
}
var prev = { score: null, wickets: null, overs: null, partnership: 0, partnershipMilestone: 0,
  batsmen: [], lineupInnings: 0, summaryInnings: 0, milestonesFired: new Set() };
var _latestWinPrediction = null, _lastPCSinnings = 1, _lastPCSovers = -1, _currentOverBalls = [];
var _spells = {}, _hatTrick = { bowler: '', count: 0 }, _htPrevWickets = 0, _bowlerFived = {};
var _lastCard = null, _lastCardMeta = null, _rrData = { prevScore: 0, prevWickets: 0 }, _inningsBreakDone = false;
function matchResult() { return ''; } function showMatchResult() {}
var _lastPollScore = null, _bowlerFigs = {};
function finishedFigures(b) { return b; } function overConceded() { return null; }
var _lastPolledBowler = null, _lastWicketOver = -1, _overRunHistory = [];
var _lastBallSig = null, _lastBallCount = 0, _lastBallOver = -1;
var _playerCardVisible = false, _cardShownAtBall = -1, _pendingFOW = null;
var _pendingCards = [], _playerCardShown = {}, _wicketReplayAt = 0;
var _lastLiveAt = 0, _catchingUp = false, CATCH_UP_AFTER_MS = 60000, _lastBattingTeam = '';
var t = 1000000;
function frame(after, overs, ticker, score, wickets, striker) {
  t += after * 1000;
  shown = [];
  noteLiveFrame(t);
  var b1 = { name: 'Smith', runs: 10, balls: 12, onStrike: striker !== 'Jones' };
  var b2 = { name: 'Jones', runs: 5, balls: 8, onStrike: striker === 'Jones' };
  var st = { overs: overs, last_ball: ticker, score: score, wickets: wickets, innings: 1,
             batter1: b1, batter2: b2, bowler: { name: 'Patel' } };
  detectEvents(st, null);
  processPCSData(st);
  return shown.slice().sort();
}
`

// topLevelFunction cuts a function out at its closing brace in column 0. processPCSData
// holds the string '{{', which throws extractFunction's brace count.
func topLevelFunction(t *testing.T, name string) string {
	t.Helper()
	html := page(t, "overlay.html")
	start := strings.Index(html, "\nfunction "+name+"(")
	if start < 0 {
		t.Fatalf("function %s not found", name)
	}
	end := strings.Index(html[start:], "\n}\n")
	if end < 0 {
		t.Fatalf("no end to %s", name)
	}
	return html[start : start+end+3]
}

func catchup(t *testing.T, body string) map[string][]string {
	t.Helper()
	src := catchupStubs + topLevelFunction(t, "processPCSData") + topLevelFunction(t, "detectEvents") + topLevelFunction(t, "parseOverString") +
		overlayFunctions(t, "noteLiveFrame", "classifyBall", "tickerOverOf", "newTickerBalls") +
		"\nvar out = {};\n" + body +
		"\nprocess.stdout.write(JSON.stringify(out));"
	var got map[string][]string
	runJS(t, src, &got)
	for k, v := range got {
		if v == nil {
			got[k] = []string{}
		}
	}
	return got
}

func TestOverlayCatchUpAfterAGapReplaysNothing(t *testing.T) {
	got := catchup(t, `
frame(0, 4.2, '1 .', 30, 1);
out.before = frame(3, 4.3, '1 . 4', 34, 1);
// Two minutes with no score: two overs, two sixes, a four and a wicket all went by.
out.back = frame(120, 6.3, '6 W 4', 61, 2);
out.next = frame(3, 6.4, '6 W 4 6', 67, 2);
out.overDone = frame(3, 7.0, '6 W 4 6', 67, 2);
`)
	eqv(t, got["before"], []string{"flash four", "replay Boundary"})
	eqv(t, got["back"], []string{}, "first frame after the gap")
	eqv(t, got["next"], []string{"flash six", "replay Six"}, "the first ball after catching up")
	eqv(t, got["overDone"], []string{"cut", "extras", "summary 7"})
}

func TestOverlayShortGapStillPlaysWhatItMissed(t *testing.T) {
	got := catchup(t, `
frame(0, 4.2, '1 .', 30, 1);
out.back = frame(45, 4.5, '1 . 4 W 6', 40, 2, 'Jones');
`)
	eqv(t, got["back"], []string{"chain W", "flash four", "flash six", "fow 40-2", "replay Boundary",
		"replay Six", "replay Wicket", "walk-out"})
}

func TestOverlayCatchUpThresholdIsAMinute(t *testing.T) {
	src := overlayFunctions(t, "noteLiveFrame") + `
var CATCH_UP_AFTER_MS = 60000, _lastLiveAt = 0, _catchingUp = false;
var console = { log: function () {} };
process.stdout.write(JSON.stringify([noteLiveFrame(500000), noteLiveFrame(560000),
  noteLiveFrame(620001), noteLiveFrame(622000)]));`
	var got []bool
	runJS(t, src, &got)
	eqv(t, got, []bool{false, false, true, false}, "first frame, 60s, 60.001s, 2s")
	if !strings.Contains(page(t, "overlay.html"), "catchingUp:noteLiveFrame(now)") {
		t.Fatal("poll() no longer notes each /live frame")
	}
}

// A wicket with a replay: the dismissed batter's card waits for the replay, and the new
// batter's waits OUT_CARD_MIN_MS after it, never jumping ahead of it. With no replay, the
// out card follows the fall-of-wicket graphic.
func TestOverlayOutCardThenTheNewBatters(t *testing.T) {
	body := `
Date.now = function () { return t; };
cfg.graphics_player_card = true; cfg.graphics_fow = true;
var OUT_CARD_MIN_MS = 8000, _outCard = null;
function eventCardsOn() { return true; }
function isRealBatter(b) { return !!(b && b.name); }
function replayOnAir() { return false; }
function showOutCard() { shown.push('out card ' + _outCard.b.name); _outCard.shownAt = t; }
function showPlayerCard(b) { shown.push('card ' + b.name); }
function showPlayerCardSplit(a, b) { shown.push('cards ' + a.name + ' ' + b.name); }
var log = [];
function f(after, overs, ticker, score, wickets, one, two) {
  t += after * 1000;
  shown = [];
  noteLiveFrame(t);
  var st = { overs: overs, last_ball: ticker, score: score, wickets: wickets, innings: 1,
             batter1: { name: one, runs: 10, balls: 12, onStrike: true },
             batter2: { name: two, runs: 5, balls: 8 }, bowler: { name: 'Patel' } };
  detectEvents(st, null);
  processPCSData(st);
  shown.filter(function (s) { return /card/.test(s); }).forEach(function (s) { log.push(Math.round((t - t0) / 1000) + 's ' + s); });
}
var t0;
f(0, 4.2, '1 .', 30, 1, 'Smith', 'Jones');
f(3, 4.3, '1 . 1', 31, 1, 'Smith', 'Jones');
t0 = t;
f(3, 4.4, '1 . 1 W', 31, 2, 'Jones', '');   // Smith out
for (var i = 0; i < 20; i++) f(3, 4.4, '1 . 1 W', 31, 2, 'Jones', i < 4 ? '' : 'Brown'); // Brown in after 12s
out.withReplay = log;

// No replay: the out card after the fall-of-wicket graphic (8.5s).
cfg.replay_enabled = false; log = [];
f(30, 5.0, '1 . 1 W 1 1', 33, 2, 'Brown', 'Jones');
t0 = t;
f(3, 5.1, '4', 37, 3, 'Jones', '');          // Brown out
for (var i = 0; i < 10; i++) f(3, 5.1, '4', 37, 3, 'Jones', i < 1 ? '' : 'Green');
out.noReplay = log;
`
	got := catchup(t, body)
	// The wicket at 3s; the replay runs 29s (wicketReplayMs): the out card at the first frame
	// after it, Brown's at the first frame 8s after that, though he came in at 15s.
	eqv(t, got["withReplay"], []string{"33s out card Smith", "42s card Brown"})
	// The wicket at 3s, the FOW graphic to 11.5s; Green came in at 6s.
	eqv(t, got["noReplay"], []string{"12s out card Brown", "21s card Green"})
}

// A fifty's card waits for the milestone graphic; a wicket before it shows drops it, whoever's
// out (the wicket's cards come next). With no wicket it shows.
func TestOverlayMilestoneCardGivesWayToAWicket(t *testing.T) {
	src := overlayFunctions(t, "queueMilestoneCard") + `
var t = 1000000, timers = [], shown = [], _wicketsFallen = 0, cfg = { replay_enabled: false };
var _playerCardVisible = false;
Date.now = function () { return t; };
setTimeout = function (f, ms) { timers.push({ at: t + ms, f: f }); };
function run(secs) {
  var end = t + secs * 1000;
  while (true) {
    timers.sort(function (a, b) { return a.at - b.at; });
    if (!timers.length || timers[0].at > end) break;
    var x = timers.shift(); t = x.at; x.f();
  }
  t = end;
}
function eventCardsOn() { return true; }
function replayOnAir() { return false; }
function showPlayerEventCard(kind, b, tag, text) { shown.push(tag + ' ' + b.name + ' ' + text); }
var out = {};
queueMilestoneCard({ name: 'Smith', runs: 50, balls: 41 }, 50);
run(20);
out.alone = shown; shown = [];
queueMilestoneCard({ name: 'Smith', runs: 51, balls: 42 }, 50);
run(3); _wicketsFallen++; run(60);
out.wicket = shown;
process.stdout.write(JSON.stringify(out));
`
	var got map[string][]string
	runJS(t, src, &got)
	eqv(t, got["alone"], []string{"Fifty Smith 50 off 41 balls"})
	eqv(t, got["wicket"], []string(nil))
}
