package server

import "testing"

// A four/six's replay comes after its animation, not on top of it: the clip is still asked
// for 700ms in (so it covers the same seconds), with the animation's length as the server's
// hold. Nothing is drawn here: the wipe and the tag come from the server's cut (replaysting.go).
func TestReplayWaitsForTheBoundaryAnimation(t *testing.T) {
	src := overlayFunctions(t, "triggerReplay") + `
var FLASH = { four: { ms: 3100 }, six: { ms: 3900 } };
var SERVER = '', cfg = { replay_enabled: true, graphics_boundary_flash: true }, _lastReplayTime = -1e9;
var clock = 0, timers = [], log = [], print = console.log;
console.log = function () {};
function setTimeout(fn, ms) { timers.push({ at: clock + (ms || 0), fn: fn }); }
async function run() {
  while (timers.length) {
    timers.sort(function (a, b) { return a.at - b.at; });
    var x = timers.shift(); clock = x.at; x.fn();
    for (var i = 0; i < 20; i++) await null;
  }
}
function fetch(url, o) {
  var b = JSON.parse(o.body);
  log.push(clock + ' ask ' + b.reason + (b.hold_ms ? ' hold ' + b.hold_ms : ''));
  return Promise.resolve({ ok: true });
}
(async function () {
  var out = {};
  log = []; clock = 0; _lastReplayTime = -1e9; triggerReplay('Six', 'six'); await run(); out.six = log;
  log = []; clock = 0; _lastReplayTime = -1e9; triggerReplay('Boundary', 'four'); await run(); out.four = log;
  log = []; clock = 0; _lastReplayTime = -1e9; triggerReplay('Wicket'); await run(); out.wicket = log;
  cfg.graphics_boundary_flash = false;
  log = []; clock = 0; _lastReplayTime = -1e9; triggerReplay('Boundary', 'four'); await run(); out.noFlash = log;
  print(JSON.stringify(out));
})();`
	var got map[string][]string
	runJS(t, src, &got)
	eqv(t, got["six"], []string{"700 ask Six hold 3900"})
	eqv(t, got["four"], []string{"700 ask Boundary hold 3100"})
	eqv(t, got["wicket"], []string{"700 ask Wicket"})
	eqv(t, got["noFlash"], []string{"700 ask Boundary"})
}

// The wipe and the tag, through the real playSting and stingLoop: the tag goes up under
// the wipe in (450ms, as the server's cut), says SIDE-ON for camera 2's clip, comes down
// under the wipe out; the loop never plays what was there before the page opened.
func TestReplayStingPutsUpAndTakesDownTheTag(t *testing.T) {
	src := overlayFunctions(t, "showReplayBanner", "hideReplayBanner", "playSting", "stingLoop", "replayOnAir") + `
var _replayOnAirUntil = 0, REPLAY_ON_AIR_MAX_MS = 120000;
var els = {};
function mk(id) { return els[id] || (els[id] = { id: id, textContent: '', offsetWidth: 1,
  classList: { s: {}, add: function (c) { this.s[c] = true; }, remove: function (c) { delete this.s[c]; },
               contains: function (c) { return !!this.s[c]; } } }); }
function el(id) { return mk(id); }
var STING = { in: { label: 'Instant', word: 'Replay' }, side: { label: 'Camera 2', word: 'Side-on' }, out: { label: 'Back to', word: 'Live' } };
var cfg = { replay_motto: 'Up the Belstone' }, replayBannerTimer = null, SERVER = '', _stingSeq = -1;
var clock = 0, timers = [];
function setTimeout(fn, ms) { timers.push({ at: clock + (ms || 0), fn: fn }); return timers.length; }
function clearTimeout() {}
function runTo(t) {
  timers.sort(function (a, b) { return a.at - b.at; });
  while (timers.length && timers[0].at <= t) { var x = timers.shift(); clock = x.at; x.fn(); timers.sort(function (a, b) { return a.at - b.at; }); }
  clock = t;
}
var out = {};
playSting('in', 'SIX · Smith 45* · 120-4');
out.wipe = [mk('replay-transition').classList.contains('active'), mk('replay-transition-text').textContent,
            mk('replay-transition-line').textContent, mk('replay-transition-motto').textContent];
out.onAir = replayOnAir();
runTo(449); out.before = mk('replay-banner').classList.contains('show');
runTo(450); out.tag = [mk('replay-banner').classList.contains('show'), mk('replay-label').textContent, mk('replay-sub').textContent];
runTo(1300); out.wipeGone = mk('replay-transition').classList.contains('active');
playSting('side', 'Side-on · SIX · Smith 45*'); runTo(clock + 450);
out.side = mk('replay-label').textContent;
playSting('out', ''); runTo(clock + 450);
out.down = !mk('replay-banner').classList.contains('show');
out.offAir = !replayOnAir();
// The way back never signalled (the server died mid-replay): it runs out by itself.
playSting('in', 'x'); _replayOnAirUntil -= REPLAY_ON_AIR_MAX_MS + 1; out.runsOut = !replayOnAir();

var answers = [{ seq: 7, kind: 'in', caption: 'old' }, { seq: 8, kind: 'in', caption: 'new' }], played = [];
playSting = function (k, c) { played.push(k + ' ' + c); };
var n = 0;
var urls = [];
fetch = function (u) { urls.push(u); if (n >= answers.length) return new Promise(function () {}); return Promise.resolve({ json: function () { return answers[n++]; } }); };
stingLoop();
(async function () {
  for (var r = 0; r < 4; r++) { for (var i = 0; i < 20; i++) await null; runTo(clock + 250); }
  out.played = played;
  out.held = urls.filter(function (u) { return u.indexOf('wait=0') < 0; }).length;
  process.stdout.write(JSON.stringify(out));
})();`
	var got struct {
		Wipe     []any    `json:"wipe"`
		Before   bool     `json:"before"`
		Tag      []any    `json:"tag"`
		WipeGone bool     `json:"wipeGone"`
		Side     string   `json:"side"`
		Down     bool     `json:"down"`
		Played   []string `json:"played"`
		Held     int      `json:"held"`
		OnAir    bool     `json:"onAir"`
		OffAir   bool     `json:"offAir"`
		RunsOut  bool     `json:"runsOut"`
	}
	runJS(t, src, &got)
	eqv(t, got.Wipe, []any{true, "Replay", "SIX", "Up the Belstone"})
	mustEq(t, got.Before, false)
	eqv(t, got.Tag, []any{true, "Replay", "SIX · Smith 45* · 120-4"})
	mustEq(t, got.WipeGone, false)
	mustEq(t, got.Side, "Side-on")
	mustEq(t, got.Down, true)
	eqv(t, got.Played, []string{"in new"}) // seq 7 was there before the page opened
	mustEq(t, got.OnAir, true)
	mustEq(t, got.OffAir, true)
	mustEq(t, got.RunsOut, true)
	mustEq(t, got.Held, 0) // never a held request: it stops a headless browser's clock
}

// The wipe starts STING_START_MS after the server's sting, however late in its poll the page
// heard it, so OBS's cut (700ms + a 300ms fade) is always under it; heard too late, or from a
// clock that disagrees with the server's, it starts at once.
func TestReplayStingStartsAtAFixedTimeAfterTheSting(t *testing.T) {
	src := overlayFunctions(t, "showReplayBanner", "hideReplayBanner", "playSting", "replayOnAir") + `
var _replayOnAirUntil = 0, REPLAY_ON_AIR_MAX_MS = 120000, STING_START_MS = 280;
var els = {};
function mk(id) { return els[id] || (els[id] = { id: id, textContent: '', offsetWidth: 1,
  classList: { s: {}, add: function (c) { this.s[c] = true; }, remove: function (c) { delete this.s[c]; },
               contains: function (c) { return !!this.s[c]; } } }); }
function el(id) { return mk(id); }
var STING = { in: { label: 'Instant', word: 'Replay' }, side: { label: 'Camera 2', word: 'Side-on' }, out: { label: 'Back to', word: 'Live' } };
var cfg = {}, replayBannerTimer = null;
var clock = 1000000, timers = [];
Date.now = function () { return clock; };
function setTimeout(fn, ms) { timers.push({ at: clock + (ms || 0), fn: fn }); return timers.length; }
function clearTimeout() {}
function runTo(t) {
  timers.sort(function (a, b) { return a.at - b.at; });
  while (timers.length && timers[0].at <= t) { var x = timers.shift(); clock = x.at; x.fn(); timers.sort(function (a, b) { return a.at - b.at; }); }
  clock = t;
}
function wipe() { return mk('replay-transition').classList.contains('active'); }
function tag() { return mk('replay-banner').classList.contains('show'); }
var out = {};
var sting = clock;
clock += 100; // heard 100ms after the sting
playSting('in', 'SIX', sting / 1000);
out.onAirAtOnce = replayOnAir();
runTo(sting + 279); out.early = wipe();
runTo(sting + 280); out.started = wipe();
runTo(sting + 729); out.tagEarly = tag();
runTo(sting + 730); out.tagAtCut = tag();
runTo(sting + 2000);
sting = clock; clock += 400; // heard after it should have started
playSting('out', '', sting / 1000); out.lateAtOnce = wipe();
runTo(clock + 2000);
playSting('in', 'x', clock / 1000 + 30); out.otherClockAtOnce = wipe(); // a clock 30s apart
process.stdout.write(JSON.stringify(out));`
	var got map[string]bool
	runJS(t, src, &got)
	want := map[string]bool{"onAirAtOnce": true, "early": false, "started": true, "tagEarly": false, "tagAtCut": true,
		"lateAtOnce": true, "otherClockAtOnce": true}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %v, want %v (all: %v)", k, got[k], v, got)
		}
	}
}
