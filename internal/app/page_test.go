package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func node(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	return p
}

var scriptRx = regexp.MustCompile(`(?s)<script>(.*)</script>`)

// The window's page: its script parses, and the activity log's lines are sorted the way
// the console showed them (✓ ok, ⚠ warning, ✗ problem), with the consoles' boxes and
// Ctrl+C advice left out of the getting-ready list.
func TestPageScript(t *testing.T) {
	bin := node(t)
	m := scriptRx.FindStringSubmatch(pageHTML)
	if m == nil {
		t.Fatal("no script in app.html")
	}
	script := m[1]
	grab := func(name string) string {
		i := strings.Index(script, "function "+name+"(")
		if i < 0 {
			t.Fatalf("no function %s", name)
		}
		depth, j := 0, strings.Index(script[i:], "{")+i
		for k := j; k < len(script); k++ {
			switch script[k] {
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					return script[i : k+1]
				}
			}
		}
		t.Fatalf("unterminated %s", name)
		return ""
	}
	test := `new Function(` + jsString(script) + `);
` + grab("kind") + `
var logLines = [];
` + grab("stepLines") + `
var cases = {"  ✓ Club: X": "ok", "  ✔  Seeded": "ok", "  ⚠ API: no key": "warn", "  [!!] OBS is open": "warn",
  "  ✗ Error": "bad", "   PROBLEM: Port": "bad", "    Loading config.ini...": ""};
for (var k in cases) if (kind(k) !== cases[k]) throw new Error("kind(" + k + ") = " + kind(k));
logLines = [{n: 1, t: "before"}, {n: 2, t: "  ✓ Local mode"}, {n: 3, t: "  ╔════╗"}, {n: 4, t: "  ║   Control panel → x ║"},
  {n: 5, t: "  ╠══════╣"}, {n: 6, t: "  Keep this window open while streaming. Ctrl+C to stop."}, {n: 7, t: "   "},
  {n: 8, t: "  Press Ctrl+C to stop the server."}, {n: 9, t: "  ✓ Telemetry logging"}];
var got = JSON.stringify(stepLines(1));
if (got !== JSON.stringify(["  ✓ Local mode", "  ✓ Telemetry logging"])) throw new Error("steps " + got);
console.log("ok");
`
	f := filepath.Join(t.TempDir(), "page.js")
	os.WriteFile(f, []byte(test), 0o644)
	out, err := exec.Command(bin, f).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "ok" {
		t.Fatalf("%v\n%s", err, out)
	}
}

func jsString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, "`", "\\`", "${", "\\${")
	return "`" + r.Replace(s) + "`"
}

// The scorer's window is green only while the streaming laptop is really collecting the
// score: it said "Sharing the score" before the other laptop had connected, and
// "collecting it" for ever after it had gone.
func TestAgentLightFollowsTheStreamingLaptop(t *testing.T) {
	bin := node(t)
	script := scriptRx.FindStringSubmatch(pageHTML)[1]
	grab := func(name string) string {
		i := strings.Index(script, "function "+name+"(")
		if i < 0 {
			t.Fatalf("no function %s", name)
		}
		depth := 0
		for k := strings.Index(script[i:], "{") + i; k < len(script); k++ {
			switch script[k] {
			case '{':
				depth++
			case '}':
				if depth--; depth == 0 {
					return script[i : k+1]
				}
			}
		}
		t.Fatalf("unterminated %s", name)
		return ""
	}
	test := grab("ago") + grab("renderAgent") + `
var els = {}, S = {}, agentPicking = false;
function $(id) { return els[id] || (els[id] = {id: id, className: '', dataset: {}, classList: {on: {}, toggle: function (c, v) { this.on[c] = v; }}}); }
function txt(id, v) { $(id).text = v; }
function look(a) { S.agent = a; renderAgent(); return $('agent_light').className + ' | ' + $('agent_title').text + ' | ' + $('a_client').text; }
var base = {running: true, folder: 'C:\\NV', file: 'nvplay-scoreboard1.xml', health: 'live', age: 2, nvplay_template: 'ours', pairing: 'K8Q2-7WMX'};
function an(extra) { var o = {}; for (var k in base) o[k] = base[k]; for (k in extra) o[k] = extra[k]; return o; }
var cases = [
  [an({collected: 0}), 'light warn | Waiting for the streaming laptop | Not connected yet'],
  [an({collected: 40, collected_ago: 3}), 'light ok | Sharing the score | Connected'],
  [an({collected: 40, collected_ago: 300}), 'light warn | The streaming laptop has stopped collecting | Stopped collecting'],
  [an({collected: 40, collected_ago: 3, health: 'stale'}), 'light ok | Ready — waiting for the next ball | Connected'],
];
cases.forEach(function (c) { var got = look(c[0]); if (got !== c[1]) throw new Error('got ' + got + '\nwant ' + c[1]); });
look(an({nvplay_template: 'other', collected: 40, collected_ago: 3}));
if ($('a_file').className.indexOf('bad-t') < 0) throw new Error('the wrong template still shows its file in green');
look({need_folder: true, running: true});
if ($('agent_onstream').classList.on.hidden !== true) throw new Error('the pairing-code steps show with no pairing code');
S.agent = an({discovery_error: 'blocked'}); renderAgent();
if ($('agent_err').text.indexOf('K8Q2-7WMX') < 0) throw new Error('a failed search sends people to the address, not the code: ' + $('agent_err').text);
console.log('ok');
`
	f := filepath.Join(t.TempDir(), "agent.js")
	os.WriteFile(f, []byte(test), 0o644)
	out, err := exec.Command(bin, f).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "ok" {
		t.Fatalf("%v\n%s", err, out)
	}
}

// The home screen's minutes are a row of buttons: one typed into config.ini gets its own,
// a poll doesn't rebuild them (that would take the keyboard's place), and the note is green
// only when match day is really going to start.
func TestAutoStartMinutesAreButtons(t *testing.T) {
	bin := node(t)
	script := scriptRx.FindStringSubmatch(pageHTML)[1]
	i, j := strings.Index(script, "function renderAutoStart("), strings.Index(script, "function setAutoStart(")
	if i < 0 || j < i {
		t.Fatal("renderAutoStart or setAutoStart has moved")
	}
	test := script[i:j] + `
function El() { this.kids = []; this.at = {}; this.cls = {}; var me = this;
  this.classList = {toggle: function (c, v) { me.cls[c] = !!v; }}; }
El.prototype.appendChild = function (k) { this.kids.push(k); };
El.prototype.getAttribute = function (k) { return this.at[k]; };
El.prototype.setAttribute = function (k, v) { this.at[k] = v; };
El.prototype.querySelectorAll = function () { return this.kids.map(function (l) { return l.kids[0]; }); };
Object.defineProperty(El.prototype, 'textContent', {set: function (v) { this.text = v; this.kids = []; }});
var els = {}, S = {}, asBusy = false, document = {createElement: function () { return new El(); }};
function $(id) { return els[id] || (els[id] = new El()); }
function txt(id, v) { $(id).text = v; }
function look(on, minutes, note) {
  S.auto_start = {on: on, minutes: minutes, note: note}; renderAutoStart();
  return $('as_minutes').querySelectorAll().map(function (i) { return i.checked ? '[' + i.value + ']' : i.value; }).join(' ')
    + (els.as_when.cls.hidden ? ' hidden' : '') + (els.as_note.cls['ok-t'] ? ' green' : '');
}
function want(got, w) { if (got !== w) throw new Error('got ' + got + ', want ' + w); }
want(look(true, 20, "Today's match is at 13:00: match day starts by itself at 12:40."), '10 [20] 30 45 60 green');
var first = els.as_minutes.kids[0];
want(look(true, 45, 'Nothing to start for: no fixture today.'), '10 20 30 [45] 60');
if (els.as_minutes.kids[0] !== first) throw new Error('the buttons were rebuilt');
want(look(true, 25, "Today's match started at 13:00: too late to start by itself. Press Start match day."), '10 20 [25] 30 45 60');
want(look(true, 20, "It couldn't start by itself: OBS"), '10 [20] 30 45 60');
want(look(false, 20, ''), '10 [20] 30 45 60 hidden');
console.log('ok');
`
	f := filepath.Join(t.TempDir(), "autostart.js")
	os.WriteFile(f, []byte(test), 0o644)
	out, err := exec.Command(bin, f).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "ok" {
		t.Fatalf("%v\n%s", err, out)
	}
}
