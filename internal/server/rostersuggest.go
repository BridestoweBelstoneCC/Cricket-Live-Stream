package server

// The squad roster's "Fill from PlayCricket": everyone who has played for the club in the
// last year, from its scorecards, for the roster. PlayCricket has no shirt numbers, so they
// go in with "?" for a number (rosterUnnumbered): the names alone already help the Pictures
// tab, the sponsors' list and junior mode, and a "?" left on two players sharing a surname is
// what the panel and the pre-match check point at. Only a shirt number tells brothers apart.

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"cricketstream/internal/pyval"
)

// rosterSuggestDays: how far back a player counts as one of the squad.
const rosterSuggestDays = 365

// rosterUnnumbered: a roster entry added without a shirt number is kept under "?" and its
// name, so it can never answer a number from the scorer's feed (always digits).
const rosterUnnumbered = "?"

// rosterNumbered says whether a roster key is a real shirt number.
func rosterNumbered(key string) bool { return isDigits(trim(key)) }

type rosterSuggestion struct {
	name   string
	games  int
	last   time.Time
	teams  map[string]bool
	junior bool // only ever seen in junior sides
}

// RosterFromPlayCricket lists the club's players of the last year, most games first, with
// the teams they played for, whether they're already in the roster, and which share a
// surname with someone else (in the list or the roster).
func RosterFromPlayCricket(st M) (M, error) {
	key := trim(gs(st, "playcricket_api_key", ""))
	site := trim(gs(st, "home_club_id", ""))
	if key == "" || !isDigits(site) {
		return nil, fmt.Errorf("add the PlayCricket key and your club's id first (This laptop)")
	}
	today := careerNow()
	start := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)
	from := start.AddDate(0, 0, -rosterSuggestDays)
	people := map[string]*rosterSuggestion{}
	var order []string
	matches := 0
	for season := today.Year(); season >= from.Year(); season-- {
		list, err := h2hCached(fmt.Sprintf("matches-%s-%d.json", site, season), season < today.Year(), func() (M, error) {
			pcSleep(200 * time.Millisecond)
			return pcGetJSON(fmt.Sprintf("https://play-cricket.com/api/v2/matches.json?api_token=%s&site_id=%s&season=%d",
				key, site, season), 15*time.Second)
		})
		if err != nil {
			return nil, fmt.Errorf("PlayCricket: %v", err)
		}
		for _, m := range toMs(gl(list, "matches")) {
			d := pcDate(gs(m, "match_date", ""))
			if d.IsZero() || d.Before(from) || d.After(start) {
				continue
			}
			id := anyStr(m, "id", "")
			fresh := start.Sub(d) < careerFreshDays*24*time.Hour
			det, err := h2hCached("detail-"+id+".json", !fresh, func() (M, error) {
				pcSleep(200 * time.Millisecond)
				return pcGetJSON(fmt.Sprintf("https://play-cricket.com/api/v2/match_detail.json?api_token=%s&match_id=%s", key, id), 15*time.Second)
			})
			if err != nil {
				continue
			}
			md := firstDetail(det)
			// Called off with the team entered: nobody played.
			if !careerMatch(md, m, site, func(string) *careerAcc { return &careerAcc{} }) {
				continue
			}
			matches++
			team, junior := "", sideKind(m, site) == sideJunior || sideKind(m, site) == sideGirls
			for _, side := range []string{"home", "away"} {
				if anyStr(m, side+"_club_id", "") == site {
					team = trim(gs(m, side+"_team_name", ""))
				}
			}
			seen := map[string]bool{}
			for _, names := range careerTeamLists(md, m, site) {
				for _, n := range names {
					// "Lily - Rose Woods" on a scorecard is Lily-Rose.
					n = strings.ReplaceAll(strings.Join(strings.Fields(n), " "), " - ", "-")
					k := normNameKey(n)
					if k == "" || careerNobody(n) || blankName(n) || seen[k] {
						continue
					}
					seen[k] = true
					p := people[k]
					if p == nil {
						p = &rosterSuggestion{name: n, teams: map[string]bool{}, junior: true}
						people[k] = p
						order = append(order, k)
					}
					p.games++
					if d.After(p.last) {
						p.last = d
					}
					if team != "" {
						p.teams[team] = true
					}
					p.junior = p.junior && junior
				}
			}
		}
	}
	// "P Smith" on one scorecard and "Peter Smith" on another are one player, when only one
	// Peter-or-P Smith has a first name: the initial's games go to the full name.
	full := map[string][]string{} // initial+surname → keys of names with a first name
	for _, k := range order {
		if is, first := careerInitSur(people[k].name); len(first) > 1 {
			full[is] = append(full[is], k)
		}
	}
	for _, k := range order {
		p := people[k]
		is, first := careerInitSur(p.name)
		if len(first) > 1 || len(full[is]) != 1 {
			continue
		}
		to := people[full[is][0]]
		to.games += p.games
		if p.last.After(to.last) {
			to.last = p.last
		}
		for t := range p.teams {
			to.teams[t] = true
		}
		to.junior = to.junior && p.junior
		delete(people, k)
	}
	// Who's in the roster already, and every surname with more than one person to it.
	have := map[string]string{} // name key → its roster number ("?" without one)
	for num, v := range gm(st, "roster") {
		if n := trim(pyval.Str(v)); n != "" {
			if rosterNumbered(num) {
				have[normNameKey(n)] = trim(num)
			} else if have[normNameKey(n)] == "" {
				have[normNameKey(n)] = rosterUnnumbered
			}
		}
	}
	surnames := map[string]map[string]bool{}
	addSurname := func(n string) {
		if k := nameKeys(n); k.surname != "" {
			if surnames[k.surname] == nil {
				surnames[k.surname] = map[string]bool{}
			}
			surnames[k.surname][k.full] = true
		}
	}
	for _, p := range people {
		addSurname(p.name)
	}
	for _, v := range gm(st, "roster") {
		addSurname(trim(pyval.Str(v)))
	}
	list := make([]*rosterSuggestion, 0, len(people))
	for _, p := range people {
		list = append(list, p)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].games != list[j].games {
			return list[i].games > list[j].games
		}
		return list[i].name < list[j].name
	})
	players := make([]any, 0, len(list))
	for _, p := range list {
		teams := make([]string, 0, len(p.teams))
		for t := range p.teams {
			teams = append(teams, t)
		}
		sort.Strings(teams)
		players = append(players, M{
			"name": p.name, "games": p.games, "last": p.last.Format("2006-01-02"), "teams": teams,
			"junior": p.junior, "roster": have[normNameKey(p.name)],
			"shares_surname": len(surnames[nameKeys(p.name).surname]) > 1,
		})
	}
	return M{"ok": true, "players": players, "matches": matches, "since": from.Format("2006-01-02")}, nil
}
