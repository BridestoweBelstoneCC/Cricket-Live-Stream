package server

import (
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"
)

// What the operator can put on screen from On air (POST /screen/show), and what's really
// up (GET /screen/now). The overlay says what's showing each time it asks for its commands:
// it puts graphics up and takes them down by itself too, so a guess made from the buttons
// pressed would be wrong half the time.

var (
	onScreenMu sync.Mutex
	onScreen   []string
	onScreenAt time.Time
)

// onScreenFresh is how long the overlay's last word counts for: it asks every 3s.
const onScreenFresh = 12 * time.Second

// noteOnScreen keeps what the overlay says is showing: "weather,break:rain".
func noteOnScreen(on string) {
	var list []string
	for _, w := range strings.Split(on, ",") {
		if w = trim(w); w != "" && len(w) <= 24 && len(list) < 20 {
			list = append(list, w)
		}
	}
	onScreenMu.Lock()
	onScreen, onScreenAt = list, time.Now()
	onScreenMu.Unlock()
}

// OnScreenNow is GET /screen/now. seen is false when the overlay isn't asking (OBS closed,
// or the overlay not loaded), when nothing can be said about what's up.
func OnScreenNow() M {
	onScreenMu.Lock()
	defer onScreenMu.Unlock()
	if onScreenAt.IsZero() || time.Since(onScreenAt) > onScreenFresh {
		return M{"seen": false, "on": []string{}}
	}
	return M{"seen": true, "on": append([]string{}, onScreen...)}
}

// screenShow is POST /screen/show: {"what": "closing"|"qr"|"potm", "on": bool, "name": ...}.
func screenShow(req M) M {
	switch gs(req, "what", "") {
	case "closing":
		word := "off"
		if gb(req, "on", true) {
			word = "on"
		}
		setCommand("closing", word)
	case "qr":
		if qrLink(LoadState()) == "" {
			return M{"ok": false, "error": "Add the QR code's link first: Graphics → QR code."}
		}
		setCommand("show_qr", true)
	case "potm":
		if juniorMode(LoadState()) {
			return M{"ok": false, "error": "Junior match mode is on, so no player is picked out by name."}
		}
		name := truncRunes(trim(gs(req, "name", "")), 40)
		if name == "" {
			return M{"ok": false, "error": "Pick a player first."}
		}
		out := M{"name": name, "team": "", "figures": ""}
		for _, p := range MatchPlayers() {
			if strings.EqualFold(gs(p, "name", ""), name) {
				out = p
				break
			}
		}
		setCommand("show_potm", out)
	default:
		return M{"ok": false, "error": "Nothing called that to show."}
	}
	return M{"ok": true}
}

// MatchPlayers is everyone who's batted or bowled today with what they did, from the
// scorer's own figures, best first: the panel's list for the player of the match. Empty in
// junior mode, and in a practice match (which logs nothing).
func MatchPlayers() []M {
	out := []M{}
	if juniorMode(LoadState()) {
		return out
	}
	db, innings := mergedMatchFacts()
	type player struct {
		name, team string
		bits       []string
		worth      int
	}
	var order []*player
	byKey := map[string]*player{}
	get := func(name, team string) *player {
		k := team + "\x00" + name
		if byKey[k] == nil {
			byKey[k] = &player{name: name, team: team}
			order = append(order, byKey[k])
		}
		return byKey[k]
	}
	other := map[string]string{"1": "2", "2": "1"}
	cfg := LoadState()
	home, away := gs(cfg, "home_team", ""), gs(cfg, "away_team", "")
	team := func(inn string) string {
		if t := gs(gm(innings, inn), "batting_team", ""); t != "" {
			return t
		}
		// The side that hasn't batted yet: the other one.
		switch gs(gm(innings, other[inn]), "batting_team", "") {
		case home:
			return away
		case away:
			return home
		}
		return ""
	}
	for _, k := range []string{"1", "2"} {
		for _, x := range gl(gm(db, "batters"), k) {
			b, _ := x.(M)
			if gi(b, "balls", 0) == 0 && gi(b, "runs", 0) == 0 && !gb(b, "out", false) {
				continue
			}
			star := "*"
			if gb(b, "out", false) {
				star = ""
			}
			p := get(gs(b, "name", ""), team(k))
			p.bits = append(p.bits, fmt.Sprintf("%d%s (%d)", gi(b, "runs", 0), star, gi(b, "balls", 0)))
			p.worth += gi(b, "runs", 0)
		}
	}
	for _, k := range []string{"1", "2"} {
		for _, x := range gl(gm(db, "bowlers"), k) {
			b, _ := x.(M)
			p := get(gs(b, "name", ""), team(other[k]))
			p.bits = append(p.bits, fmt.Sprintf("%d-%d (%s ov)", gi(b, "w", 0), gi(b, "r", 0), gs(b, "o", "0")))
			p.worth += 20 * gi(b, "w", 0)
		}
	}
	for len(order) > 0 {
		best := 0
		for i, p := range order {
			if p.worth > order[best].worth {
				best = i
			}
		}
		p := order[best]
		order = append(order[:best], order[best+1:]...)
		if p.name != "" && p.name != "—" {
			out = append(out, M{"name": p.name, "team": p.team, "figures": strings.Join(p.bits, " · ")})
		}
	}
	return out
}

// qrLink is the club's QR code link, whole, or "" when there's none or it isn't a web
// address. "bbcc.org/give" is what people type, so a missing https:// is added.
func qrLink(cfg M) string {
	s := trim(gs(cfg, "qr_link", ""))
	if s == "" || len(s) > 300 || strings.ContainsAny(s, " \t\r\n") {
		return ""
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || !strings.Contains(u.Host, ".") {
		return ""
	}
	return s
}

// ── The next home game, for the closing slate ──

var (
	nextFixMu       sync.Mutex
	nextFixKey      string
	nextFixOut      M
	nextFixUntil    time.Time // when it couldn't be asked for: try again after this
	nextFixBuilding bool
)

// NextFixture is GET /fixture/next: {"ready": false} while PlayCricket's asked, then
// {"ready": true, "usable": ...}. Asked for once a day, or
// again after a minute when PlayCricket couldn't be reached (the line often drops at the end).
func NextFixture() M {
	cfg := LoadState()
	key := strings.Join([]string{trim(gs(cfg, "home_club_id", "")), trim(gs(cfg, "pc_match_id", "")),
		h2hNow().Format("2006-01-02"), fmt.Sprint(gs(cfg, "playcricket_api_key", "") != "")}, "|")
	nextFixMu.Lock()
	defer nextFixMu.Unlock()
	if nextFixKey == key && nextFixOut != nil && (nextFixUntil.IsZero() || h2hNow().Before(nextFixUntil)) {
		return nextFixOut
	}
	if !nextFixBuilding {
		nextFixBuilding = true
		safeGo("next fixture", func() {
			out, asked := M{"ready": true, "usable": false}, false
			defer func() {
				nextFixMu.Lock()
				nextFixOut, nextFixKey, nextFixBuilding, nextFixUntil = out, key, false, time.Time{}
				if !asked {
					nextFixUntil = h2hNow().Add(time.Minute)
				}
				nextFixMu.Unlock()
			}()
			out, asked = buildNextFixture(cfg, h2hNow())
		})
	}
	return M{"ready": false}
}

// buildNextFixture also says whether PlayCricket answered.
func buildNextFixture(cfg M, now time.Time) (M, bool) {
	none := M{"ready": true, "usable": false}
	key, site := trim(gs(cfg, "playcricket_api_key", "")), trim(gs(cfg, "home_club_id", ""))
	if key == "" || site == "" {
		return none, true
	}
	data, err := pcGetJSON(fmt.Sprintf("https://play-cricket.com/api/v2/matches.json?api_token=%s&site_id=%s&season=%d",
		key, site, now.Year()), 15*time.Second)
	if err != nil {
		return none, false
	}
	return nextHomeGame(toMs(gl(data, "matches")), site, trim(gs(cfg, "pc_match_id", "")), now), true
}

// nextHomeGame picks the next home game after today: the side playing today if it has one,
// else any of the club's. Only home games: they're the ones that are streamed.
func nextHomeGame(matches []M, site, todayID string, now time.Time) M {
	side := ""
	for _, m := range matches {
		if todayID != "" && anyStr(m, "id", "") == todayID {
			side = anyStr(m, "home_team_id", "")
		}
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	pick := func(team string) (best M, when time.Time) {
		for _, m := range matches {
			if anyStr(m, "home_club_id", "") != site || (team != "" && anyStr(m, "home_team_id", "") != team) ||
				strings.EqualFold(gs(m, "status", ""), "Deleted") {
				continue
			}
			if d := pcDate(gs(m, "match_date", "")); d.After(today) && (best == nil || d.Before(when)) {
				best, when = m, d
			}
		}
		return best, when
	}
	m, when := pick(side)
	if m == nil && side != "" {
		m, when = pick("")
	}
	if m == nil {
		return M{"ready": true, "usable": false}
	}
	return M{"ready": true, "usable": true, "date": when.Format("Mon 2 January"), "time": gs(m, "match_time", ""),
		"team": gs(m, "home_team_name", ""), "opposition": gsOr(m, "away_club_name", gs(m, "away_team_name", ""))}
}
