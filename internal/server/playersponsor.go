package server

// Player sponsors: "Sponsored by Acme Builders" on a player's card. The club sells a
// sponsorship per player for the season; the panel's Players & sponsors tab keeps the list
// (state "player_sponsors": {"Peter Smith": {"sponsor": "Acme Builders", "logo": "3"}},
// the logo a name from Pictures → Sponsor logos, optional: a logo saved under the
// sponsor's own name is found by itself, sponsorLogoFor). The card shows the logo, and
// the sponsor's name only when there's no logo.
//
// The card asks GET /player/sponsor with the name the scorebar shows, the shirt number and
// the batting team. Only our own side's players, never in junior mode (nothing about one
// named child), and only when the name can mean one sponsored player: a scorebar's bare
// "SMITH" with two Smiths in the squad credits neither, the same rule as the season stats.
//
// Time on screen goes in the sponsor airtime report (airtime.go) under
// "<sponsor> (<player>'s player card)", so it comes with a ready-to-send line too.

import (
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// playerSponsor is the sponsor for a card's player, or nil.
func playerSponsor(st M, name, num, team string) M {
	list := gm(st, "player_sponsors")
	if len(list) == 0 || juniorMode(st) || trim(team) == "" || !isOurTeam(team, st) {
		return nil
	}
	lookupBy, _ := resolvePlayer(name, num)
	want := nameKeys(lookupBy)
	if want.surname == "" {
		return nil
	}
	// Everyone the club knows of (the squad roster and the sponsored), one entry per full
	// name, so a shared surname is seen even when only one of a family is sponsored.
	people := map[string]keys{}
	for _, v := range gm(st, "roster") {
		if n, _ := v.(string); trim(n) != "" {
			k := nameKeys(n)
			people[k.full] = k
		}
	}
	type cand struct {
		player string
		k      keys
		rec    M
	}
	var cands []cand
	for player, v := range list {
		rec, _ := v.(map[string]any)
		if trim(player) == "" || rec == nil || trim(gs(rec, "sponsor", "")) == "" {
			continue
		}
		k := nameKeys(player)
		people[k.full] = k
		cands = append(cands, cand{player, k, rec})
	}
	// The one sponsored player match picks, and only if nobody else the club knows could
	// be meant by the same name.
	only := func(match func(keys) bool) *cand {
		var hit *cand
		for i := range cands {
			if match(cands[i].k) {
				if hit != nil {
					return nil
				}
				hit = &cands[i]
			}
		}
		n := 0
		for _, k := range people {
			if match(k) {
				n++
			}
		}
		if n != 1 {
			return nil
		}
		return hit
	}
	toks := strings.Fields(nonAlnumRun.ReplaceAllString(strings.ToLower(lookupBy), " "))
	var hit *cand
	switch {
	case len(toks) == 1: // the scorebar's bare "SMITH"
		hit = only(func(k keys) bool { return k.surname == want.surname })
	case len(toks) == 2 && len(toks[0]) == 1: // "P Smith"
		hit = only(func(k keys) bool { return k.initsur == want.initsur })
	default:
		hit = only(func(k keys) bool { return k.full == want.full })
	}
	if hit == nil {
		return nil
	}
	sponsor := trim(gs(hit.rec, "sponsor", ""))
	out := M{"player": hit.player, "sponsor": sponsor, "logo": ""}
	if id := sponsorLogoFor(trim(gs(hit.rec, "logo", "")), sponsor); id != "" {
		out["logo"] = "/sponsor/" + url.PathEscape(id)
	}
	return out
}

// sponsorLogoFor is the sponsor logo to show (a name in the sponsors folder), or "": the
// one picked in the panel if it's there, else one saved under the sponsor's own name
// ("Acme Builders.png" for "Acme Builders Ltd" too: case, spaces, punctuation and a
// trailing Ltd/Limited don't matter), so a club can drop a folder of logos in and pick
// nothing. With no logo the card shows the sponsor's name instead.
func sponsorLogoFor(picked, sponsor string) string {
	if picked != "" && findSponsorImage(picked) != "" {
		return bareName(picked)
	}
	want := logoKey(sponsor)
	if want == "" {
		return ""
	}
	entries, _ := os.ReadDir(SponsorDir)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if stem, _, ok := hasExt(e.Name(), sponsorImageExts); ok && logoKey(stem) == want {
			return stem
		}
	}
	return ""
}

var logoTail = regexp.MustCompile(`(ltd|limited|plc|llp)$`)

func logoKey(name string) string {
	k := nonAlnumRun.ReplaceAllString(strings.ToLower(name), "")
	return logoTail.ReplaceAllString(k, "")
}

// ── Airtime ──

// A card's appearance is capped at this: the card's own time limit (overlay.html's
// PLAYER_CARD_MAX_MS), so a hide that never came can't count for the rest of the day.
const playerSponsorMaxSec = 120

var (
	playerAirMu   sync.Mutex
	playerAirOpen = map[string]*airOpen{} // by player: two cards can be up at once
)

// PlayerSponsorAirtimeEvent records a sponsored card appearing or going. Never fails: it
// sits behind an overlay beacon.
func PlayerSponsorAirtimeEvent(player, event string, t float64) {
	defer func() {
		if r := recover(); r != nil {
			say("  ✗  Player sponsor airtime not recorded: %v", r)
		}
	}()
	if t == 0 {
		t = now()
	}
	st := LoadState()
	rec, _ := gm(st, "player_sponsors")[player].(map[string]any)
	sponsor := trim(gs(rec, "sponsor", ""))
	live := streamingNow()
	playerAirMu.Lock()
	defer playerAirMu.Unlock()
	if op := playerAirOpen[player]; op != nil {
		secs := min(max(t-op.start, 0), playerSponsorMaxSec)
		data := loadAirtime()
		addAirtime(data, op, secs, live, t)
		delete(playerAirOpen, player)
		if err := saveAirtime(data); err != nil {
			say("  ✗  Player sponsor airtime not recorded: %v", err)
		}
	}
	if event == "show" && sponsor != "" {
		playerAirOpen[player] = &airOpen{sponsor: truncRunes(sponsor+" ("+player+"'s player card)", 160),
			start: t, onAir: live, day: time.Unix(int64(t), 0).Format("2006-01-02")}
	}
}
