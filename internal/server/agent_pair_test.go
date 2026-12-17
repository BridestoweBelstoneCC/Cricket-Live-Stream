package server

import (
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"cricketstream/internal/agent"
)

// The scorer's laptop's pairing code connects the panel to it — saved only once that
// laptop answers; a typo or a laptop that isn't there changes nothing.
func TestPairingCodeConnectsTheScorersLaptop(t *testing.T) {
	s := newTestServer(t, "")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	st := agent.NewState(t.TempDir(), ln.Addr().(*net.TCPAddr).Port)
	srv := &http.Server{Handler: st.Handler()}
	go srv.Serve(ln)
	defer srv.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	code := agent.PairingCode("127.0.0.1", port)
	status, d := s.postJSON("/agent/pair", M{"code": strings.ToLower(code)})
	if status != 200 || d["ok"] != true || d["address"] != ln.Addr().String() {
		t.Fatalf("pair: %d %v", status, d)
	}
	cur := LoadState()
	if cur["agent_host"] != ln.Addr().String() || cur["pcs_source"] != "agent" {
		t.Errorf("not saved: %v %v", cur["agent_host"], cur["pcs_source"])
	}

	// A typo: refused, nothing changed.
	typo := []byte(code)
	typo[0] = map[byte]byte{'0': '1'}[typo[0]]
	if typo[0] == 0 {
		typo[0] = '0'
	}
	if status, _ := s.postJSON("/agent/pair", M{"code": string(typo)}); status != 400 {
		t.Errorf("typo: %d", status)
	}
	// A code for a laptop that isn't there: says so, keeps the working one.
	closed, _ := net.Listen("tcp", "127.0.0.1:0")
	gone := closed.Addr().(*net.TCPAddr).Port
	closed.Close()
	if _, d := s.postJSON("/agent/pair", M{"code": agent.PairingCode("127.0.0.1", gone)}); d["ok"] != false {
		t.Errorf("a missing laptop paired: %v", d)
	}
	if LoadState()["agent_host"] != ln.Addr().String() {
		t.Error("a failed pairing replaced the working address")
	}
}

func TestPairingNeedsTheLogin(t *testing.T) {
	s := newTestServer(t, "pw")
	if status, _ := s.postJSON("/agent/pair", M{"code": "0000-0000"}); status != 401 {
		t.Errorf("without the login: %d", status)
	}
}

// The club test, 2026-12-16: the router was restarted and gave the scorer's laptop a new
// address. Paired by code (a fixed address), the streaming laptop asked the old one for
// the rest of the day. Now, 30s without an answer, it looks for the same laptop by name.
func TestPairedScorersLaptopFoundAtItsNewAddress(t *testing.T) {
	sandbox(t, "")
	ResetAgentClient()
	t.Cleanup(ResetAgentClient)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	st := agent.NewState(t.TempDir(), ln.Addr().(*net.TCPAddr).Port)
	srv := &http.Server{Handler: st.Handler()}
	go srv.Serve(ln)
	defer srv.Close()
	info, why := AgentPing(ln.Addr().String(), 2*time.Second)
	if info == nil {
		t.Fatal(why)
	}
	name := gs(info, "hostname", "")

	closed, _ := net.Listen("tcp", "127.0.0.1:0")
	old := closed.Addr().String()
	closed.Close()
	setState(t, M{"pcs_source": "agent", "agent_host": old, "agent_paired_name": name})

	savedD, savedS := DiscoverAgents, ScanForAgents
	t.Cleanup(func() { DiscoverAgents, ScanForAgents = savedD, savedS })
	someoneElse := M{"address": "127.0.0.1:1", "hostname": "THE-BAR-TILL"}
	DiscoverAgents = func(time.Duration) []M { return nil } // the broadcast doesn't get through
	ScanForAgents = func(time.Duration) []M { return []M{someoneElse, info} }

	ReadAgentFile(LoadState())                        // the old address: nothing
	mustEq(t, gs(LoadState(), "agent_host", ""), old) // not straight away: a blip isn't a move
	agentMu.Lock()
	agentFailSince = now() - 40
	agentMu.Unlock()
	ReadAgentFile(LoadState())
	mustEq(t, gs(LoadState(), "agent_host", ""), ln.Addr().String())

	// Another laptop alone isn't taken for it.
	setState(t, M{"pcs_source": "agent", "agent_host": old, "agent_paired_name": name})
	ScanForAgents = func(time.Duration) []M { return []M{someoneElse} }
	agentMu.Lock()
	agentFailSince, agentNextDiscover = now()-40, 0
	agentMu.Unlock()
	ReadAgentFile(LoadState())
	mustEq(t, gs(LoadState(), "agent_host", ""), old)
	if !strings.Contains(AgentStatus(LoadState())["error"].(string), "couldn't be found") {
		t.Fatal(AgentStatus(LoadState()))
	}
}

func TestScorersTemplateIsRecognised(t *testing.T) {
	tpl, err := os.ReadFile("../../scoreboard.template")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ raw, want string }{
		{string(tpl), "ours"}, // the template itself, unfilled, has every key
		{`{"batter1_name":"Smith","runs":"12","overs":"3.2","bowling_team":"Opp"}`, "ours"},
		{`<scoreboard><score>12</score><overs>3.2</overs></scoreboard>`, "other"}, // NV Play's own
		// The same fields as XML: the server reads that too, so it's a working feed.
		{`<scoreboard><batter1_name>Smith</batter1_name><runs>12</runs><overs>3.2</overs><bowling_team>Opp</bowling_team></scoreboard>`, "ours"},
		{`<scoreboard><runs>12</broken>`, "other"},
		{`{"Score":"12/1"}`, "other"},
		{"", ""},
	} {
		if got := scoreboardTemplate(c.raw); got != c.want {
			t.Errorf("%.40q: %q, want %q", c.raw, got, c.want)
		}
	}
}

// A new scorer's laptop typed into the panel: the old one's name goes, so the search for a
// laptop that's moved never goes back to the one the club stopped using.
func TestNewAgentAddressForgetsTheOldLaptopsName(t *testing.T) {
	ts := newTestServer(t, "")
	setState(t, M{"pcs_source": "agent", "agent_host": "192.168.1.40:8788", "agent_paired_name": "OLD-LAPTOP"})
	mustEq(t, ts.post("/state", M{"agent_host": "192.168.1.41:8788"}).status, 200)
	mustEq(t, gs(LoadState(), "agent_paired_name", "x"), "")
	setState(t, M{"agent_paired_name": "NEW-LAPTOP"})
	mustEq(t, ts.post("/state", M{"agent_host": "192.168.1.41:8788"}).status, 200) // unchanged: kept
	mustEq(t, gs(LoadState(), "agent_paired_name", ""), "NEW-LAPTOP")
}
