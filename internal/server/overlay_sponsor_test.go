package server

import "testing"

// The player card's "Sponsored by" line, through the real _loadSponsor: shown with the
// logo for the batter it was asked about, timed for the airtime report (a show beacon,
// then a hide when the card moves on), a late answer about the last batter ignored, and
// nothing asked in a junior match.
func TestOverlayPlayerCardSponsor(t *testing.T) {
	src := overlayFunctions(t, "_loadSponsor", "_sponsorBeacon") + `
var els = {};
var document = { getElementById: function (id) {
  return els[id] || (els[id] = { id: id, style: {}, textContent: '' });
} };
var SERVER = '', cfg = {}, _sponsoredOnCard = {};
var asked = [], beacons = [], pending = [];
function fetch(u, opt) {
  if (opt && opt.method === 'POST') { beacons.push(JSON.parse(opt.body)); return Promise.resolve({}); }
  asked.push(u);
  return new Promise(function (res) { pending.push(function (d) { res({ json: function () { return d; } }); }); });
}
var _lastBattingTeam = 'Home CC 1st XI';
var settle = function () { return new Promise(function (r) { setImmediate(r); }); };
var out = {};
(async function () {
  var name = els['pc-name'] = { textContent: 'SMITH', style: {} };
  _loadSponsor('', 'SMITH', 'num=7', name);
  out.url = asked[0];
  pending.shift()({ player: 'Peter Smith', sponsor: 'Acme Builders', logo: '/sponsor/acme' });
  await settle();
  out.shown = [els['pc-sponsor'].style.display, els['pc-sponsor-name'].textContent, els['pc-sponsor-logo'].src,
               els['pc-sponsor-name'].style.display];
  els['pc-sponsor-logo'].onerror();     // a logo that won't load: the name instead
  out.nameBack = els['pc-sponsor-name'].style.display;

  name.textContent = 'JONES';
  _loadSponsor('', 'JONES', '', name);
  out.hidden = els['pc-sponsor'].style.display;
  var late = pending.shift();
  name.textContent = 'BROWN';           // the card moved on before the answer came
  late({ player: 'Dan Jones', sponsor: 'The Plough' });
  await settle();
  out.late = [els['pc-sponsor'].style.display, els['pc-sponsor-name'].textContent];

  cfg.junior_mode = true;
  var before = asked.length;
  _loadSponsor('', 'BROWN', '', name);
  out.juniorAsks = asked.length - before;
  out.beacons = beacons.map(function (b) { return b.player + ':' + b.event; });
  process.stdout.write(JSON.stringify(out));
})();`
	var got struct {
		URL        string   `json:"url"`
		Shown      []string `json:"shown"`
		Hidden     string   `json:"hidden"`
		NameBack   string   `json:"nameBack"`
		Late       []string `json:"late"`
		JuniorAsks int      `json:"juniorAsks"`
		Beacons    []string `json:"beacons"`
	}
	runJS(t, src, &got)
	mustEq(t, got.URL, "/player/sponsor?name=SMITH&num=7&team=Home%20CC%201st%20XI")
	mustEq(t, len(got.Shown), 4)
	mustEq(t, got.Shown[3], "none") // the logo, not the name
	mustEq(t, got.NameBack, "")
	mustEq(t, got.Shown[0], "")
	mustEq(t, got.Shown[1], "Acme Builders")
	mustEq(t, got.Shown[2], "/sponsor/acme")
	mustEq(t, got.Hidden, "none")
	mustEq(t, got.Late[0], "none")
	mustEq(t, got.Late[1], "Acme Builders") // never overwritten with the stale answer
	mustEq(t, got.JuniorAsks, 0)
	mustEq(t, len(got.Beacons), 2)
	mustEq(t, got.Beacons[0], "Peter Smith:show")
	mustEq(t, got.Beacons[1], "Peter Smith:hide")
}
