package server

// Club badges from PlayCricket. The API has no badge, but every match's public page
// (play-cricket.com/website/results/<match id>, no key needed) shows both clubs' badges
// from their own PlayCricket sites: the home club's on the left, the away club's on the
// right, each club's name beneath. So when today's match is fetched, a club with no badge
// in the logos folder gets the one from the match page, and the Pictures tab can fetch
// every club in the season's fixtures in one go. A badge already in the folder is never
// replaced: one the club chose beats PlayCricket's.

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Test seams: the match page, and a badge's picture.
var (
	badgePageGet = func(matchID string) (string, error) {
		return httpGetText("https://play-cricket.com/website/results/"+url.PathEscape(matchID),
			map[string]string{"User-Agent": browserUA, "Referer": "https://play-cricket.com/"}, 20*time.Second)
	}
	badgeImageGet = func(u string) ([]byte, error) {
		req, err := http.NewRequest("GET", u, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", browserUA)
		resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
		if err != nil {
			return nil, scrubURLError(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("the picture answered %d", resp.StatusCode)
		}
		b, err := io.ReadAll(io.LimitReader(resp.Body, SponsorUploadMaxBytes+1))
		if err != nil {
			return nil, scrubURLError(err)
		}
		if len(b) > SponsorUploadMaxBytes {
			return nil, fmt.Errorf("the picture is over %d MB", SponsorUploadMaxBytes/(1024*1024))
		}
		return b, nil
	}
)

// The header of the match page: one cell per side, the badge then (in the next row) the
// club's name. "team-cov" is the left (home) cell, "team-att" the right.
var (
	badgeCellRe = regexp.MustCompile(`class="team-ttl team-(cov|att)">\s*<img[^>]*\ssrc="([^"]+)"`)
	badgeNameRe = regexp.MustCompile(`<p class="team-name">([^<]*)</p>`)
)

// badgeURLOK: only a badge a club uploaded to its PlayCricket site, from PlayCricket's
// own picture store (never PlayCricket's stand-in logo, never anywhere else).
func badgeURLOK(u string) bool {
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "https" {
		return false
	}
	return strings.HasSuffix(p.Hostname(), ".amazonaws.com") &&
		strings.Contains(p.Path, "/p-c2gallery.ecb.co.uk/uploads/website_configuration/badge_image/")
}

// matchPageBadges reads the two badges' addresses off a match page: home, away ("" for a
// side without one). names are the two clubs' names as the page has them.
func matchPageBadges(page string) (home, away string, names []string) {
	for _, m := range badgeCellRe.FindAllStringSubmatch(page, -1) {
		u := strings.ReplaceAll(m[2], "&amp;", "&")
		if !badgeURLOK(u) {
			continue
		}
		if m[1] == "cov" && home == "" {
			home = u
		}
		if m[1] == "att" && away == "" {
			away = u
		}
	}
	for _, m := range badgeNameRe.FindAllStringSubmatch(page, 2) {
		names = append(names, strings.TrimSpace(htmlUnescape(m[1])))
	}
	return home, away, names
}

func htmlUnescape(s string) string {
	return strings.NewReplacer("&amp;", "&", "&#39;", "'", "&quot;", `"`, "&lt;", "<", "&gt;", ">").Replace(s)
}

// sameClub: two spellings of a club's name ("Bridestowe CC", "Bridestowe Cricket Club").
func sameClub(a, b string) bool {
	norm := func(s string) string {
		s = strings.ToLower(s)
		for _, w := range []string{"cricket club", " cc", "&", " and "} {
			s = strings.ReplaceAll(s, w, " ")
		}
		return strings.Join(strings.Fields(s), " ")
	}
	na, nb := norm(a), norm(b)
	return na != "" && na == nb
}

// BadgeFetched is what happened to one club's badge.
type BadgeFetched struct {
	ClubID string `json:"club_id"`
	Club   string `json:"club,omitempty"`
	Saved  bool   `json:"saved"`
	Why    string `json:"why,omitempty"` // when not saved
}

// fetchMatchBadges saves, from one match's page, the badge of each of the two clubs
// (home, away: PlayCricket club IDs) that has none yet. homeName/awayName, when known,
// check the page's sides are the way round expected.
func fetchMatchBadges(matchID, homeID, awayID, homeName, awayName string) []BadgeFetched {
	var out []BadgeFetched
	dir := logosFolder(LoadState())
	need := func(id string) bool { return isDigits(id) && badgeFile(dir, id) == "" }
	if !need(homeID) && !need(awayID) {
		return nil
	}
	page, err := badgePageGet(matchID)
	if err != nil {
		for _, id := range []string{homeID, awayID} {
			if need(id) {
				out = append(out, BadgeFetched{ClubID: id, Why: "PlayCricket's match page didn't open: " + err.Error()})
			}
		}
		return out
	}
	homeURL, awayURL, names := matchPageBadges(page)
	if len(names) == 2 && (sameClub(names[0], awayName) || sameClub(names[1], homeName)) &&
		!sameClub(names[0], homeName) {
		homeURL, awayURL = awayURL, homeURL // the page has them the other way round
		names[0], names[1] = names[1], names[0]
	}
	for i, side := range []struct{ id, url string }{{homeID, homeURL}, {awayID, awayURL}} {
		if !need(side.id) {
			continue
		}
		r := BadgeFetched{ClubID: side.id}
		if len(names) == 2 {
			r.Club = names[i]
		}
		switch {
		case side.url == "":
			r.Why = "the club hasn't put a badge on its PlayCricket site"
		default:
			data, err := badgeImageGet(side.url)
			if err == nil {
				_, err = LibrarySave("badges", side.id, data) // checks it's a real picture
			}
			if err != nil {
				r.Why = "couldn't save it: " + err.Error()
			} else {
				r.Saved = true
			}
		}
		out = append(out, r)
	}
	return out
}

// fetchTodaysBadges runs after "Fetch today's match": quietly, in the background; it
// only ever adds a missing badge.
func fetchTodaysBadges(matchID, homeID, awayID, homeName, awayName string) {
	if matchID == "" {
		return
	}
	safeGo("badges", func() {
		for _, r := range fetchMatchBadges(matchID, homeID, awayID, homeName, awayName) {
			if r.Saved {
				fmt.Printf("  Club badge for %s (club %s) fetched from PlayCricket.\n", orDash(r.Club), r.ClubID)
			}
		}
	})
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// ── The season's badges, from the Pictures tab ──

var (
	badgeJobMu sync.Mutex
	badgeJob   = M{"running": false}
)

// badgeSeasonMatches lists the season's fixtures (a test seam).
var badgeSeasonMatches = func(key, siteID string) ([]M, error) {
	data, err := pcGetJSON(fmt.Sprintf("https://play-cricket.com/api/v2/matches.json?api_token=%s&site_id=%s&season=%d",
		key, siteID, time.Now().Year()), 20*time.Second)
	if err != nil {
		return nil, err
	}
	return toMs(gl(data, "matches")), nil
}

const badgeSeasonMaxPages = 60 // one match page per club, a big club's season and then some

// startSeasonBadges fetches, in the background, the badge of every club in this season's
// fixtures that has none yet: one match page per club, a moment apart. false when one
// is already running.
func startSeasonBadges() bool {
	badgeJobMu.Lock()
	if badgeJob["running"] == true {
		badgeJobMu.Unlock()
		return false
	}
	badgeJob = M{"running": true, "done": 0, "total": 0, "results": []BadgeFetched{}}
	badgeJobMu.Unlock()
	st := LoadState()
	key, site := trim(gs(st, "playcricket_api_key", "")), trim(gs(st, "home_club_id", ""))
	safeGo("season badges", func() {
		finish := func(err string) {
			badgeJobMu.Lock()
			badgeJob["running"] = false
			if err != "" {
				badgeJob["error"] = err
			}
			badgeJobMu.Unlock()
		}
		if key == "" || site == "" {
			finish("Set the PlayCricket key and club ID first (Settings).")
			return
		}
		matches, err := badgeSeasonMatches(key, site)
		if err != nil {
			finish("Couldn't get this season's fixtures from PlayCricket: " + scrubURLError(err).Error())
			return
		}
		dir := logosFolder(LoadState())
		type page struct{ match, home, away, homeName, awayName string }
		var pages []page
		seen := map[string]bool{}
		for _, m := range matches {
			h, a := anyStr(m, "home_club_id", ""), anyStr(m, "away_club_id", "")
			want := func(id string) bool { return isDigits(id) && !seen[id] && badgeFile(dir, id) == "" }
			if id := anyStr(m, "id", ""); id != "" && (want(h) || want(a)) && len(pages) < badgeSeasonMaxPages {
				seen[h], seen[a] = true, true
				pages = append(pages, page{id, h, a, gs(m, "home_club_name", ""), gs(m, "away_club_name", "")})
			}
		}
		badgeJobMu.Lock()
		badgeJob["total"] = len(pages)
		badgeJob["fixtures"] = len(matches)
		badgeJobMu.Unlock()
		for i, p := range pages {
			if i > 0 {
				time.Sleep(badgeSeasonGap)
			}
			got := fetchMatchBadges(p.match, p.home, p.away, p.homeName, p.awayName)
			badgeJobMu.Lock()
			badgeJob["done"] = i + 1
			badgeJob["results"] = append(badgeJob["results"].([]BadgeFetched), got...)
			badgeJobMu.Unlock()
		}
		finish("")
	})
	return true
}

var badgeSeasonGap = 700 * time.Millisecond // gentle on PlayCricket

func seasonBadgesStatus() M {
	badgeJobMu.Lock()
	defer badgeJobMu.Unlock()
	out := M{}
	for k, v := range badgeJob {
		out[k] = v
	}
	return out
}
