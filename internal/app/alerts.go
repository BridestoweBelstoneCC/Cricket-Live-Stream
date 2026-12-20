package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"cricketstream/internal/port"
)

// Alerts: Windows notifications for what needs someone's attention when nobody's
// looking at CricketStream — the scorer's feed going quiet mid-match, OBS crashing (and
// being reopened), the server restarting, the streaming laptop no longer collecting the
// score, the stream stopping, a new version. Each says so once, and once again when it's
// put right: a 40-minute tea break is one notification, not forty. All but the new version
// also go to the club's Discord channel when Settings has a webhook (discord.go).

type notice struct {
	Title, Text string
	Warn        bool
	Local       bool // this laptop's news only (a new version), not the club channel's
}

type alertState struct {
	feedSeen     bool    // the feed has been live this match day
	feedAlerted  bool    // "gone quiet" said, waiting for it to come back
	obsEventSeen float64 // the last OBS recovery event already reported (0: none yet)
	obsBaseline  bool    // the first look sets the baseline; only later events are news
	collecting   bool    // the streaming laptop has been collecting (scorer's laptop)
	agentAlerted bool
	updateSaid   string
	streamSeen   bool      // the stream has been on air this match day
	streamOff    time.Time // when it went off (zero while it's on)
	streamSaid   bool      // "stream stopped" said, waiting for it to come back
	reconnSaid   bool      // "the internet has dropped" said, waiting for it to come back
	silentSaid   bool      // "no sound" said, waiting for it to come back
	frozenSaid   map[string]bool
}

// streamGrace: how long the stream may be off before it's news. A quality step stops and
// starts it (5-10s, longer on a congested line), and so does an operator restarting it.
const streamGrace = 90 * time.Second

// stream reads the server's /stream/monitor: did the stream stop, and stay stopped? Said
// at the end of the match too, which is when the club channel wants to know anyway.
func (s *alertState) stream(m map[string]any, now time.Time) []notice {
	on, _ := m["streaming"].(bool)
	// OBS reconnecting is still "streaming" to OBS, so the internet dropping out is its own
	// news, from the dropout watch (the server's streamdrop.go).
	var out []notice
	d, _ := m["dropout"].(map[string]any)
	reconn, _ := d["reconnecting"].(bool)
	secs, _ := d["reconnecting_secs"].(float64)
	switch {
	case reconn && !s.reconnSaid && secs >= reconnectGrace.Seconds():
		s.reconnSaid = true
		text := "OBS is trying to reconnect, and the stream restarts as soon as the line's back."
		if rec, _ := d["recording"].(bool); rec {
			text += " The backup recording on this laptop carries on, so nothing's lost."
		}
		out = append(out, notice{Title: "The internet has dropped", Warn: true, Text: text})
	case !reconn && s.reconnSaid:
		s.reconnSaid = false
		if on {
			out = append(out, notice{Title: "Back on air", Text: "The internet's back and so is the stream."})
		}
	}
	return append(out, s.streamOnOff(on, now)...)
}

// reconnectGrace: a blip OBS rides out by itself isn't news.
const reconnectGrace = 30 * time.Second

func (s *alertState) streamOnOff(on bool, now time.Time) []notice {
	switch {
	case on:
		var out []notice
		if s.streamSaid {
			out = append(out, notice{Title: "Back on air", Text: "The stream is live again."})
		}
		s.streamSeen, s.streamSaid, s.streamOff = true, false, time.Time{}
		return out
	case !s.streamSeen || s.streamSaid:
	case s.streamOff.IsZero():
		s.streamOff = now
	case now.Sub(s.streamOff) >= streamGrace:
		s.streamSaid = true
		return []notice{{Title: "The stream has stopped", Warn: true,
			Text: "Nothing has gone to YouTube for over a minute. If the match isn't over: the control panel's Match-day checklist → Go live."}}
	}
	return nil
}

// health reads the running server's /health (match day).
func (s *alertState) health(h map[string]any) []notice {
	var out []notice
	pcs, _ := h["pcs"].(map[string]any)
	if pcs != nil && pcs["practice"] == true {
		// A practice match feeds the score, then stops: that's not the scorer's feed going
		// quiet (it was, after every rehearsal). Start again from "not seen yet".
		s.feedSeen, s.feedAlerted = false, false
	} else if pcs != nil && pcs["manual_scoring"] != true {
		fresh, _ := pcs["fresh"].(bool)
		switch {
		case fresh:
			if s.feedAlerted {
				out = append(out, notice{"Scorer's feed is back", "The score is updating again.", false, false})
			}
			s.feedSeen, s.feedAlerted = true, false
		case s.feedSeen && !s.feedAlerted && pcs["source"] == "agent":
			// Asked every second, the scorer's laptop answers even at a break: quiet means
			// out of touch. The last score stays on screen meanwhile.
			s.feedAlerted = true
			out = append(out, notice{"Can't reach the scorer's laptop",
				"No answer from it for 2 minutes; the last score stays on screen. Check CricketStream is open on it and it's on the wifi.", true, false})
		case s.feedSeen && !s.feedAlerted:
			s.feedAlerted = true
			out = append(out, notice{"The scorer's feed has gone quiet",
				"No update for 2 minutes. Fine at a break; otherwise check NV Play on the scorer's laptop.", true, false})
		}
	}
	if av, _ := h["av"].(map[string]any); av != nil && av["watching"] == true {
		switch sound, _ := av["sound"].(string); {
		case sound == "silent" && !s.silentSaid:
			s.silentSaid = true
			out = append(out, notice{"No sound on the stream",
				"There was sound, and now there's none. Check the ground microphone, and that nothing in OBS is muted.", true, false})
		case sound == "ok" && s.silentSaid:
			s.silentSaid = false
			out = append(out, notice{"The sound is back", "There's sound on the stream again.", false, false})
		}
		if s.frozenSaid == nil {
			s.frozenSaid = map[string]bool{}
		}
		cams, _ := av["cameras"].([]any)
		for _, x := range cams {
			c, _ := x.(map[string]any)
			name, _ := c["name"].(string)
			frozen, _ := c["frozen"].(bool)
			switch {
			case name == "":
			case frozen && !s.frozenSaid[name]:
				s.frozenSaid[name] = true
				body := "Its picture hasn't changed for a while: the camera may have dropped off the network. The control panel's Cameras card can reload it."
				if phone, _ := c["phone"].(bool); phone {
					body = "Its picture hasn't changed for a while. It's a phone: check it hasn't gone to sleep, taken a call or lost the wifi, and that its camera app is still open."
				}
				out = append(out, notice{name + " has frozen", body, true, false})
			case !frozen && s.frozenSaid[name]:
				s.frozenSaid[name] = false
				out = append(out, notice{name + " is moving again", "The picture is live again.", false, false})
			}
		}
	}
	if rec, _ := h["obs_recovery"].(map[string]any); rec != nil {
		ev, _ := rec["last_event"].(map[string]any)
		t, _ := ev["time"].(float64)
		what, _ := ev["what"].(string)
		switch {
		case !s.obsBaseline:
			s.obsBaseline, s.obsEventSeen = true, t
		case t > s.obsEventSeen && what != "":
			s.obsEventSeen = t
			if !strings.Contains(what, "closed normally") {
				// Only a reopen that worked is good news ("reopened, not answering" isn't).
				ok := strings.HasPrefix(what, "OBS crashed — reopened")
				out = append(out, notice{"OBS", strings.ToUpper(what[:1]) + what[1:] + ".", !ok, false})
			}
		}
	}
	return out
}

// agent reads the scorer's laptop's own status: is the streaming laptop collecting?
func (s *alertState) agent(info map[string]any) []notice {
	ago, has := info["collected_ago"].(int)
	if !has {
		return nil
	}
	switch {
	case ago < 30:
		var out []notice
		if s.agentAlerted {
			out = append(out, notice{"Streaming laptop connected again", "It's collecting the score again.", false, false})
		}
		s.collecting, s.agentAlerted = true, false
		return out
	case ago > 90 && s.collecting && !s.agentAlerted:
		s.agentAlerted = true
		return []notice{{"The streaming laptop stopped collecting the score",
			"Nothing collected for over a minute — is CricketStream still running there, on the same wifi?", true, false}}
	}
	return nil
}

func (s *alertState) update(latest string) []notice {
	if latest == "" || latest == s.updateSaid {
		return nil
	}
	s.updateSaid = latest
	return []notice{{"CricketStream v" + latest + " is available", "Open CricketStream to update — your settings stay.", false, true}}
}

// logLine reacts to what the launcher prints (the server restarting after a crash).
func logLineNotice(line string) *notice {
	if strings.Contains(line, "Server stopped unexpectedly") {
		return &notice{"CricketStream restarted its server", "It stopped unexpectedly and was restarted — the graphics carry on.", true, false}
	}
	if strings.Contains(line, "keeps crashing") {
		return &notice{"CricketStream needs attention", "The server keeps stopping, so the score and graphics aren't updating. It's trying again every minute. The stream carries on. See the Activity log.", true, false}
	}
	if strings.Contains(line, "Server's been running again") {
		return &notice{"CricketStream's server is back", "It's been running without a problem for a while now.", false, false}
	}
	return nil
}

// healthURL is the running server's /health, and monitorURL its /stream/monitor (test
// seams).
var healthURL = func() string { return fmt.Sprintf("http://127.0.0.1:%d/health", port.Server()) }
var monitorURL = func() string { return fmt.Sprintf("http://127.0.0.1:%d/stream/monitor", port.Server()) }

func fetchHealth() map[string]any { return fetchJSON(healthURL()) }

func fetchJSON(u string) map[string]any {
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Get(u)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var h map[string]any
	if json.NewDecoder(resp.Body).Decode(&h) != nil {
		return nil
	}
	return h
}

// watch checks for alerts every few seconds while the app runs.
func (a *App) watch(every time.Duration) {
	var s alertState
	for {
		select {
		case <-a.done:
			return
		case <-time.After(every):
		}
		var out []notice
		a.mu.Lock()
		phase, agentRun, folder, how, agentErr := a.phase, a.agentRun, a.agentFolder, a.agentHow, a.agentErr
		a.mu.Unlock()
		switch phase {
		case phRunning:
			if h := fetchHealth(); h != nil {
				out = append(out, s.health(h)...)
			}
			if m := fetchJSON(monitorURL()); m != nil {
				out = append(out, s.stream(m, time.Now())...)
			}
		case phAgent:
			out = append(out, s.agent(agentInfo(agentRun, folder, how, agentErr))...)
		}
		if st := a.upd.status(); st != nil {
			latest, _ := st["latest"].(string)
			out = append(out, s.update(latest)...)
		}
		for _, n := range out {
			a.notify(n)
		}
	}
}

// notify shows a notice (a Windows notification from the icon by the clock), puts it in
// the activity log, and sends it to the club's Discord channel.
func (a *App) notify(n notice) {
	mark := "  ✓ "
	if n.Warn {
		mark = "  ⚠ "
	}
	fmt.Println(mark + n.Title + " — " + n.Text)
	a.mu.Lock()
	w := a.win
	a.mu.Unlock()
	if w != nil {
		w.Notify(n.Title, n.Text, n.Warn)
	}
	if !n.Local {
		discordSends.Add(1)
		go func() {
			defer discordSends.Done()
			sendDiscord(n)
		}()
	}
}

// discordSends counts the alerts on their way to Discord, so the tests can wait for them:
// each reads config.ini from the app's folder, which the next test moves.
var discordSends sync.WaitGroup
