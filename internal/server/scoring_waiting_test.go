package server

import (
	"strings"
	"testing"
)

// A tap sent again because its answer was lost counts once, through a restart too; one from
// another match, or after somebody else has scored, isn't slipped in.
func TestPhoneTapsCountOnce(t *testing.T) {
	s := newTestServer(t, "")
	st := setupMatch(t, s)
	sess, rev := gs(st, "session", ""), gi(st, "rev", -1)
	if sess == "" || rev < 0 {
		t.Fatalf("no session or rev: %v", st)
	}
	four := M{"kind": "4", "id": "a1", "session": sess}
	s.postJSON("/scoring/ball", four)
	_, d := s.postJSON("/scoring/ball", four)
	eqv(t, d["ok"], true)
	eqv(t, gm(d, "state")["score"], 4)
	ResetManual(false) // the server restarts
	_, d = s.postJSON("/scoring/ball", four)
	eqv(t, gm(d, "state")["score"], 4)
	now := gi(gm(d, "state"), "rev", -1)

	// Undone, and undone again by the same tap: only the one ball goes.
	s.postJSON("/scoring/ball", M{"kind": "1", "id": "a2", "session": sess, "rev": now})
	undo := M{"id": "a3", "session": sess}
	s.postJSON("/scoring/undo", undo)
	_, d = s.postJSON("/scoring/undo", undo)
	eqv(t, gm(d, "state")["score"], 4)

	code, d := s.postJSON("/scoring/ball", M{"kind": "6", "id": "a4", "session": sess, "rev": now})
	mustEq(t, code, 409)
	eqv(t, d["moved"], true)
	code, d = s.postJSON("/scoring/ball", M{"kind": "6", "id": "a5", "session": "yesterday"})
	mustEq(t, code, 409)
	eqv(t, d["gone"], true)
	// One the engine refused isn't taken for done.
	code, _ = s.postJSON("/scoring/ball", M{"kind": "nonsense", "id": "a6", "session": sess})
	mustEq(t, code, 400)
	_, d = s.postJSON("/scoring/ball", M{"kind": "1", "id": "a6", "session": sess})
	eqv(t, gm(d, "state")["score"], 5)
	// A page from before all this still works.
	_, d = s.postJSON("/scoring/ball", M{"kind": "1"})
	eqv(t, gm(d, "state")["score"], 6)

	// Taps that waited minutes make the overlay catch up, once; the panel's look doesn't take it.
	s.getJSON("/live")
	s.postJSON("/scoring/ball", M{"kind": "6", "id": "a7", "session": sess, "late": 180})
	s.getJSON("/live/view")
	_, live := s.getJSON("/live")
	eqv(t, live["resumed_after"], 180)
	_, live = s.getJSON("/live")
	if live["resumed_after"] != nil {
		t.Error("caught up twice")
	}
}

// The page's own list of taps, against a PC that comes and goes.
func TestScoringPageKeepsTapsUntilSent(t *testing.T) {
	html := page(t, "scoring.html")
	i := strings.Index(html, "const WAIT_KEY")
	j := strings.Index(html, "// When set, the next outcome tap CORRECTS")
	if i < 0 || j < i {
		t.Fatal("the waiting list isn't in the page")
	}
	src := `var kv = {}, localStorage = { getItem: k => k in kv ? kv[k] : null, setItem: (k, v) => { kv[k] = v; } };
var els = {}, window = { addEventListener() {} };
var document = { getElementById: id => els[id] || (els[id] = { style: {}, classList: { contains: () => false } }) };
setTimeout = () => 0; clearTimeout = () => {};
var _state = { session: 'm', rev: 0 }, flashed = '';
function render(s) { _state = s; } function flash(m) { flashed = m; } function refresh() {}
// The PC.
var up = true, loseReply = false, pc = { session: 'm', rev: 0, log: [], seen: {} };
async function apiFetch(path, o) {
  if (!up) throw new TypeError('offline');
  const b = JSON.parse(o.body), out = (status, d) => ({ status, text: async () => JSON.stringify(d) });
  if (b.session !== pc.session) return out(409, { ok: false, gone: true });
  if (!pc.seen[b.id]) {
    if ('rev' in b && b.rev !== pc.rev) return out(409, { ok: false, moved: true });
    if (b.kind === 'bad') return out(400, { ok: false, error: 'no' });
    pc.seen[b.id] = 1; pc.rev++;
    if (path.endsWith('undo')) pc.log.pop(); else pc.log.push(b.kind);
  }
  if (loseReply) { loseReply = false; throw new TypeError('lost'); }
  return out(200, { ok: true, state: { session: pc.session, rev: pc.rev } });
}
` + html[i:j] + `
const tap = k => send('/scoring/ball', { kind: k }, k), text = () => els['wait-text'].textContent;
(async () => {
  const out = {};
  await Promise.all([tap('1'), tap('2'), tap('3')]); out.order = pc.log.join('');
  loseReply = true; await tap('4'); out.lost = waiting().length; await flush(); out.once = pc.log.join('');
  up = false; await tap('6'); await tap('bad'); await tap('1'); await tap('2'); await undo(); out.said = text();
  _mem = null;                       // a refresh: only what's in storage is left
  up = true; await flush(); out.back = pc.log.join(''); out.refused = text(); dismissRefused(); out.clear = text();
  up = false; await tap('4'); pc.rev++; pc.log.push('X'); up = true; await flush();
  out.asked = text(); out.held = pc.log.join(''); answerMoved(true); await _sending; out.added = pc.log.join('');
  up = false; await tap('4'); await undo(); await undo(); up = true; await flush(); out.undone = pc.log.join('');
  up = false; await tap('4'); pc.session = 'n'; up = true; await flush(); out.other = text(); out.left = waiting().length;
  process.stdout.write(JSON.stringify(out));
})();`
	var got map[string]any
	runJS(t, src, &got)
	for k, want := range map[string]any{"order": "123", "lost": 1.0, "once": "1234", "back": "123461", "clear": "",
		"held": "123461X", "added": "123461X4", "undone": "123461X", "left": 0.0} {
		if got[k] != want {
			t.Errorf("%s: %v, not %v", k, got[k], want)
		}
	}
	for k, want := range map[string]string{"said": "3 taps waiting to send: 6, bad, 1.", "refused": "Not added: bad (no)",
		"asked": "Someone else has scored", "other": "match has been reset: 4"} {
		if s, _ := got[k].(string); !strings.Contains(s, want) {
			t.Errorf("%s: %q", k, got[k])
		}
	}
}
