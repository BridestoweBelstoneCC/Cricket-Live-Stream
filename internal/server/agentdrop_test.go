package server

// The scorer's laptop's link (agent mode) dropping, through the real /live with a real agent
// behind a link that can be cut. Found by a probe, 2026-12-20: after two minutes out of touch
// the score went and the overlay put the pre-match graphics on air mid-match; the first frame
// back replayed the gap's wickets and boundaries; and a laptop off the wifi held every /live
// for 5s (9.5s once the search for a moved laptop ran).

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cricketstream/internal/agent"
	"cricketstream/internal/simulate"
)

const (
	linkPass = iota
	linkRefuse
	linkSilent // packets go nowhere: a laptop off the wifi
)

// cutLink sits between the server and the agent.
type cutLink struct {
	mode  atomic.Int32
	ln    net.Listener
	up    string
	mu    sync.Mutex
	conns []net.Conn
}

func (l *cutLink) set(mode int32) {
	l.mode.Store(mode)
	l.mu.Lock() // a kept-alive connection would carry on regardless
	for _, c := range l.conns {
		c.Close()
	}
	l.conns = nil
	l.mu.Unlock()
}

func (l *cutLink) keep(c ...net.Conn) {
	l.mu.Lock()
	l.conns = append(l.conns, c...)
	l.mu.Unlock()
}

func (l *cutLink) serve() {
	for {
		c, err := l.ln.Accept()
		if err != nil {
			return
		}
		switch l.mode.Load() {
		case linkRefuse:
			c.(*net.TCPConn).SetLinger(0)
			c.Close()
		case linkSilent:
			l.keep(c)
			go io.Copy(io.Discard, c)
		default:
			u, err := net.Dial("tcp", l.up)
			if err != nil {
				c.Close()
				continue
			}
			l.keep(c, u)
			go func() { io.Copy(u, c); u.Close() }()
			go func() { io.Copy(c, u); c.Close() }()
		}
	}
}

type agentRig struct {
	t     *testing.T
	s     *testServer
	link  *cutLink
	feed  string
	live  []map[string]string
	clock *atomic.Int64 // seconds the fake clock is ahead
	said  *bytes.Buffer
	sayMu *sync.Mutex
}

func newAgentRig(t *testing.T) *agentRig {
	t.Helper()
	s := newTestServer(t, "")
	ResetAgentClient()
	t.Cleanup(ResetAgentClient)
	r := &agentRig{t: t, s: s, clock: &atomic.Int64{}, said: &bytes.Buffer{}, sayMu: &sync.Mutex{}}
	sayOut = writerFunc(func(p []byte) (int, error) { r.sayMu.Lock(); defer r.sayMu.Unlock(); return r.said.Write(p) })
	t.Cleanup(func() { sayOut = io.Discard })
	clk := func() float64 { return float64(time.Now().UnixNano())/1e9 + float64(r.clock.Load()) }
	clockOverride.Store(&clk)
	t.Cleanup(func() { clockOverride.Store(nil) })
	savedD, savedS := DiscoverAgents, ScanForAgents
	t.Cleanup(func() { DiscoverAgents, ScanForAgents = savedD, savedS })
	DiscoverAgents = func(d time.Duration) []M { time.Sleep(d); return nil } // their real cost, no LAN traffic
	ScanForAgents = func(d time.Duration) []M { time.Sleep(d); return nil }

	folder := t.TempDir()
	aln, _ := net.Listen("tcp", "127.0.0.1:0")
	asrv := &http.Server{Handler: agent.NewState(folder, aln.Addr().(*net.TCPAddr).Port).Handler()}
	go asrv.Serve(aln)
	t.Cleanup(func() { asrv.Close() })
	pln, _ := net.Listen("tcp", "127.0.0.1:0")
	r.link = &cutLink{ln: pln, up: aln.Addr().String()}
	go r.link.serve()
	t.Cleanup(func() { pln.Close(); r.link.set(linkPass) })

	match, err := simulate.NewMatch("full", 20, 21, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range match.Frames() {
		if f.Label != "prematch" {
			r.live = append(r.live, f.Data)
		}
	}
	r.feed = filepath.Join(folder, "nvplay-scoreboard1.xml")
	setState(t, M{"pcs_source": "agent", "agent_host": pln.Addr().String()})
	return r
}

// write puts the match's i'th frame in the scorer's folder.
func (r *agentRig) write(i int) {
	b, _ := json.Marshal(r.live[i])
	os.WriteFile(r.feed, b, 0o644)
	mt := time.Now().Add(time.Duration(i) * time.Second)
	os.Chtimes(r.feed, mt, mt)
}

// poll is the overlay's /live (or the panel's /live/view), with ReadAgentFile asking the
// laptop itself as it does without the background loop.
func (r *agentRig) poll(path string) M {
	r.t.Helper()
	var m M
	if err := json.Unmarshal(r.s.get(path).body, &m); err != nil {
		r.t.Fatal(err)
	}
	return m
}

func score(m M) string {
	st, _ := m["state"].(map[string]any)
	if st == nil {
		return "none"
	}
	return pyStrOr(st["score"], "?") + "-" + pyStrOr(st["wickets"], "?")
}

func (r *agentRig) saidCount(s string) int {
	r.sayMu.Lock()
	defer r.sayMu.Unlock()
	return strings.Count(r.said.String(), s)
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func TestScorersLaptopOutOfTouchKeepsTheScore(t *testing.T) {
	r := newAgentRig(t)
	r.write(30)
	want := score(r.poll("/live"))
	if want == "none" {
		t.Fatal("no score to start with")
	}
	r.link.set(linkRefuse)
	for _, at := range []int64{5, 60, 125, 600} {
		r.clock.Store(at)
		if got := score(r.poll("/live")); got != want {
			t.Fatalf("%ds out of touch: score %s, want %s (none = the pre-match graphics mid-match)", at, got, want)
		}
	}
	mustEq(t, r.saidCount("Lost contact"), 1, "the activity log hears of an outage once")

	// Back, eight balls later: the first overlay frame says how long it was gone, once,
	// and a panel's /live/view never takes it from the overlay.
	r.write(38)
	r.link.set(linkPass)
	view := r.poll("/live/view")
	if view["resumed_after"] != nil {
		t.Fatalf("/live/view took the gap: %v", view["resumed_after"])
	}
	back := r.poll("/live")
	if n, _ := back["resumed_after"].(float64); n < 600 {
		t.Fatalf("resumed_after = %v, want the ten minutes it was down", back["resumed_after"])
	}
	if score(back) == want {
		t.Fatal("still the old score after the link came back")
	}
	if again := r.poll("/live"); again["resumed_after"] != nil {
		t.Fatalf("said twice: %v", again["resumed_after"])
	}
	mustEq(t, r.saidCount("In contact with the scorer's laptop again"), 1)
}

// A blip (well under a minute) isn't a gap: what happened in it plays as usual.
func TestScorersLaptopBlipIsNoGap(t *testing.T) {
	r := newAgentRig(t)
	r.write(30)
	r.poll("/live")
	r.link.set(linkRefuse)
	r.clock.Store(20)
	r.poll("/live")
	r.write(31)
	r.link.set(linkPass)
	if m := r.poll("/live"); m["resumed_after"] != nil {
		t.Fatalf("a 20s blip: %v", m["resumed_after"])
	}
}

// The streaming laptop's server restarted while the scorer's laptop was out of touch: the
// last score is kept on disk, so the overlay still has it.
func TestServerRestartKeepsTheScorersLastScore(t *testing.T) {
	r := newAgentRig(t)
	r.write(30)
	want := score(r.poll("/live"))
	r.link.set(linkRefuse)
	ResetAgentClient() // the restart: memory gone
	if got := score(r.poll("/live")); got != want {
		t.Fatalf("after a restart with the laptop away: %s, want %s", got, want)
	}
	r.clock.Store(300)
	r.write(40)
	r.link.set(linkPass)
	if m := r.poll("/live"); m["resumed_after"] == nil {
		t.Fatal("no gap reported coming back after a restart")
	}
	// Last week's kept frame is still last week's (leftoverFeed): no score.
	ResetAgentClient()
	r.link.set(linkRefuse)
	r.clock.Store(3 * 86400)
	if got := score(r.poll("/live")); got != "none" {
		t.Fatalf("a frame from days ago went on air: %s", got)
	}
}

// With the background loop asking the laptop, /live never waits on a laptop gone off the
// wifi (each ask waited 5s for it, 9.5s once the search for a moved laptop ran).
func TestLiveNeverWaitsForTheScorersLaptop(t *testing.T) {
	r := newAgentRig(t)
	r.write(30)
	fetchAgentFile(LoadState())
	agentSyncOn.Store(true)
	t.Cleanup(func() { agentSyncOn.Store(false) })
	r.link.set(linkSilent)
	r.clock.Store(40) // past agentLookAgainAfter: the search runs too
	done := make(chan struct{})
	go func() { fetchAgentFile(LoadState()); close(done) }()
	t0 := time.Now()
	m := r.poll("/live")
	if d := time.Since(t0); d > time.Second {
		t.Fatalf("/live took %v with the laptop silent", d)
	}
	if score(m) == "none" {
		t.Fatal("no score while the laptop's silent")
	}
	select {
	case <-done:
		t.Fatal("the silent ask came back too soon: the link isn't silent")
	default:
	}
	r.link.set(linkPass)
	<-done
}

// NV Play on a machine elsewhere (the bridge): the same gap, the same catch-up.
func TestBridgeGapIsReported(t *testing.T) {
	sandbox(t, "")
	var off atomic.Int64
	clk := func() float64 { return float64(time.Now().UnixNano())/1e9 + float64(off.Load()) }
	clockOverride.Store(&clk)
	t.Cleanup(func() { clockOverride.Store(nil) })
	pcsBridgeMu.Lock()
	pcsBridgeStatus["last_sync"], bridgeResumedGap = nil, 0
	pcsBridgeMu.Unlock()
	bridgeSynced()
	off.Store(2)
	bridgeSynced()
	mustEq(t, takeScoreGap(), 0.0, "every 2s is no gap")
	off.Store(95)
	bridgeSynced()
	if g := takeScoreGap(); g < 90 {
		t.Fatalf("gap %v", g)
	}
	mustEq(t, takeScoreGap(), 0.0, "taken once")
}

// The overlay with the scorer's link down three minutes: /live kept answering with the same
// score, then it jumps on. The server's resumed_after makes it catch up instead of replaying.
func TestOverlayCatchesUpAfterTheScorersLinkGap(t *testing.T) {
	src := catchupStubs + topLevelFunction(t, "processPCSData") + topLevelFunction(t, "detectEvents") + topLevelFunction(t, "parseOverString") +
		overlayFunctions(t, "noteLiveFrame", "scoreGapCatchUp", "classifyBall", "tickerOverOf", "newTickerBalls") + `
function gapFrame(gap, overs, ticker, score, wickets) {
  t += 2500; shown = [];
  _catchingUp = noteLiveFrame(t) || scoreGapCatchUp({resumed_after: gap});
  var st = { overs: overs, last_ball: ticker, score: score, wickets: wickets, innings: 1,
             batter1: { name: 'Smith', runs: 10, balls: 12, onStrike: true },
             batter2: { name: 'Jones', runs: 5, balls: 8 }, bowler: { name: 'Patel' } };
  detectEvents(st, null); processPCSData(st);
  return shown.slice().sort();
}
var out = {};
frame(0, 4.2, '1 .', 30, 1);
frame(3, 4.3, '1 . 4', 34, 1);
for (var i = 0; i < 72; i++) gapFrame(0, 4.3, '1 . 4', 34, 1);
out.back = gapFrame(180, 6.3, '6 W 4', 61, 2);
out.next = gapFrame(0, 6.4, '6 W 4 6', 67, 2);
out.blip = (function () { frame(0, 7.0, '', 67, 2); return gapFrame(30, 7.1, '4', 71, 2); })();
process.stdout.write(JSON.stringify(out));`
	var got map[string][]string
	runJS(t, src, &got)
	for k, v := range got {
		if v == nil {
			got[k] = []string{}
		}
	}
	eqv(t, got["back"], []string{}, "first frame after the scorer's link came back")
	eqv(t, got["next"], []string{"flash six", "replay Six"}, "the first ball after catching up")
	eqv(t, got["blip"], []string{"flash four", "replay Boundary"}, "a 30s blip still plays")
	if !strings.Contains(page(t, "overlay.html"), "catchingUp:noteLiveFrame(now) || scoreGapCatchUp(liveData)") {
		t.Fatal("poll() no longer asks the server about a gap in the scorer's link")
	}
}
