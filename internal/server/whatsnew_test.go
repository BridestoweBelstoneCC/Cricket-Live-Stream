package server

import (
	"strings"
	"testing"
)

// whatsNewJS is the panel's version logic, with its own list of releases so the test
// doesn't change with every release's notes.
func whatsNewJS(t *testing.T) string {
	panel := page(t, "control.html")
	return `const WHATS_NEW = [
  {version: '3.0.0-beta.20', items: [{text: 'b20'}]},
  {version: '3.0.0-beta.19', items: [{text: 'b19'}]},
  {version: '3.0.0-beta.18', items: [{text: 'b18a'}, {text: 'b18b'}]},
];
` + extractFunction(t, panel, "cmpVersion") + extractFunction(t, panel, "whatsNewItems")
}

func TestWhatsNewShowsWhatsAfterTheLastSeen(t *testing.T) {
	var got map[string][]string
	runJS(t, whatsNewJS(t)+`
const texts = (r, s) => whatsNewItems(r, s).map(i => i.text);
process.stdout.write(JSON.stringify({
  upgraded: texts('3.0.0-beta.20', '3.0.0-beta.18'),  // skipped beta 19: both shown
  same: texts('3.0.0-beta.19', '3.0.0-beta.19'),
  first: texts('3.0.0-beta.19', ''),                  // new install: this version only
  older: texts('3.0.0-beta.18', '3.0.0-beta.17'),     // later entries not shown early
  release: texts('3.0.0', '3.0.0-beta.19'),           // a release comes after its betas
  dev: texts('', ''),
  devbuild: texts('dev', '3.0.0-beta.18'),
}));`, &got)
	eqv(t, got, map[string][]string{
		"upgraded": {"b20", "b19"},
		"same":     {},
		"first":    {"b19"},
		"older":    {"b18a", "b18b"},
		"release":  {"b20"},
		"dev":      {},
		"devbuild": {},
	})
}

func TestWhatsNewPointsAtRealSettings(t *testing.T) {
	panel := page(t, "control.html")
	start := strings.Index(panel, "const WHATS_NEW = [")
	end := strings.Index(panel[start:], "\n];")
	if start < 0 || end < 0 {
		t.Fatal("no WHATS_NEW list in the panel")
	}
	list := panel[start : start+end]
	// Every "Show me" must find its setting, or the link does nothing.
	for _, part := range strings.Split(list, "field: '")[1:] {
		id := part[:strings.Index(part, "'")]
		if !strings.Contains(panel, `id="`+id+`"`) {
			t.Errorf("WHATS_NEW points at %q, which isn't in the panel", id)
		}
	}
	if kind, ok := postedStateKind("whats_new_seen"); !ok || kind != "string" {
		t.Error("POST /state must take whats_new_seen, or the card comes back every time")
	}
}

func TestStateReportsTheVersion(t *testing.T) {
	s := newTestServer(t, "")
	old := Version
	Version = "v3.0.0-beta.18"
	t.Cleanup(func() { Version = old })
	_, st := s.getJSON("/state")
	mustEq(t, st["app_version"], any("3.0.0-beta.18"))
}

// A save of one field (a badge, putting the card away) isn't a change of where the scorer's
// laptop is: it used to send the server looking for it again.
func TestOneFieldSaveKeepsTheScorersLaptop(t *testing.T) {
	s := newTestServer(t, "")
	setState(t, M{"agent_host": "10.0.0.9", "pcs_source": "agent"})
	agentMu.Lock()
	agentResolved = "10.0.0.9:5099"
	agentMu.Unlock()
	t.Cleanup(func() { agentMu.Lock(); agentResolved = ""; agentMu.Unlock() })
	origin := map[string]string{"Origin": "http://" + s.addr}

	st, _ := s.postJSON("/state", M{"whats_new_seen": "3.0.0-beta.18"}, origin)
	mustEq(t, st, 200)
	agentMu.Lock()
	kept := agentResolved
	agentMu.Unlock()
	mustEq(t, kept, "10.0.0.9:5099")
	mustEq(t, LoadState()["whats_new_seen"], any("3.0.0-beta.18"))

	// Changing it still does.
	s.postJSON("/state", M{"agent_host": "10.0.0.10"}, origin)
	agentMu.Lock()
	kept = agentResolved
	agentMu.Unlock()
	mustEq(t, kept, "")
}
