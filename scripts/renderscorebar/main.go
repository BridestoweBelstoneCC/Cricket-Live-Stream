// Command renderscorebar renders every scorebar style to a PNG, headlessly, with fixed
// mock data.
//
// Why this exists: the scorebar styles are pure CSS over a shared DOM, and the failure
// mode is always visual, never a syntax error — a team colour that vanishes into the
// background, an inline colour from applyColours() winning over the stylesheet, one
// style's full-width accent covering another element's. None of that shows up in go vet
// or the test suite. Two real bugs found by rendering during the 2026-09-24 style pass:
// Minimal's bowler name was white-on-white (applyColours sets color:#fff inline), and
// Impact's footer rule painted straight over the striker underline.
//
// It stubs fetch() rather than talking to a server, so every style renders the IDENTICAL
// match state — what changes between two shots is the design, not the score. The state
// is a deliberately busy one (2nd-innings chase, full ball ticker, target block visible,
// bowler figures), because that's the most crowded the bar ever gets.
//
//	go run ./scripts/renderscorebar                  # all styles -> examples/
//	go run ./scripts/renderscorebar modern impact    # just these
//	go run ./scripts/renderscorebar -out-dir /tmp    # somewhere else
//	go run ./scripts/renderscorebar -panels          # the pop-up panels too, full frame
//	go run ./scripts/renderscorebar -size large      # at another scorebar_size
//	go run ./scripts/renderscorebar -long-names      # long surnames and club names
//	go run ./scripts/renderscorebar -bar '#0b6e4f' -hl '#ffd23f'   # with a club's own colours
//
// Needs Chrome or Edge installed; no running server.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var styles = []string{"classic", "modern", "impact", "minimal", "franchise", "neon", "block", "scoreboard", "tv"}

// sizes are scorebar_size's values and how much each scales the 72px bar (overlay.html's
// body.size-* blocks).
var sizes = map[string]float64{"small": 0.85, "medium": 1, "large": 1.1}

// size is the -size flag: the scorebar_size every shot is rendered at.
var size = "medium"

// barColour, hlColour and textColour are -bar, -hl and -text: the scorebar_colour,
// scorebar_highlight and scorebar_text.
var barColour, hlColour, textColour string

var browsers = []string{
	`C:\Program Files\Google\Chrome\Application\chrome.exe`,
	`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
	filepath.Join(os.Getenv("LOCALAPPDATA"), `Google\Chrome\Application\chrome.exe`),
	`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
	`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
	"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
}

func findBrowser() string {
	for _, name := range []string{"google-chrome", "chromium", "chromium-browser", "microsoft-edge"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	for _, p := range browsers {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// Club-agnostic sample data — no real club names here, same rule as DEFAULT_STATE and
// config.example.ini (CLAUDE.md's "no hardcoded club identity" gotcha).
func state(style string) map[string]any {
	s := map[string]any{
		"home_team": "Home CC", "away_team": "Rival CC",
		"home_abbrev": "HOME", "away_abbrev": "RIV",
		"home_colour": "#1a3a5c", "away_colour": "#7b2d2d",
		"max_overs": 20, "scorebar_style": style, "scorebar_size": size,
		"scorebar_colour": barColour, "scorebar_highlight": hlColour, "scorebar_text": textColour,
		"home_club_id": "", "away_club_id": "",
		"sponsor_name": "", "sponsor_id": "", "anthropic_key_set": false,
		"camera2_configured": false, "drinks_over": 0, "replay_enabled": false,
	}
	for _, g := range []string{"fow", "partnership", "lineup", "boundary_flash", "milestones",
		"innings_summary", "commentary", "commentary_over", "over_summary", "partnership_display",
		"runrate_trend", "league_table", "player_card", "camera_auto_cut"} {
		s["graphics_"+g] = false
	}
	return s
}

var live = map[string]any{
	"source": "pcs", "feed": "file", "club_id": 0, "events": []any{},
	"state": map[string]any{
		"battingTeamName": "Rival CC", "bowlingTeamName": "Home CC",
		"innings": 2, "score": 137, "wickets": 4, "overs": 15.3,
		"batter1": map[string]any{"name": "J Hatton", "number": "21", "runs": 48, "balls": 31,
			"onStrike": true, "sr": 154.8, "fours": 5, "sixes": 2, "howOut": ""},
		"batter2": map[string]any{"name": "T Gostling", "number": "7", "runs": 23, "balls": 19,
			"onStrike": false, "sr": 121.0, "fours": 2, "sixes": 0, "howOut": ""},
		"bowler":     map[string]any{"name": "S Ewen", "overs": "3.3", "runs": 28, "wickets": 2, "maidens": 0},
		"statusText": "Needs 31 off 27", "run_rate": 8.84,
		"targetRuns": 168, "runsRequired": 31, "ballsRemaining": 27,
		"partnership_runs": 44, "partnership_balls": 28,
		"lastWicketHowOut": "", "lastWicketBatter": "", "lastWicketBowler": "",
		"lastWicketFielder": "", "lastWicketType": "",
		"last_ball": "1 4 . 6 W 2", "last_over_runs": 13, "over_history": "",
		"pcs_overs": 15.3, "card": map[string]any{"batters": []any{}, "bowlers": []any{}},
		"home_abbrev": "HOME", "away_abbrev": "RIV",
	},
}

// useLongNames swaps in the names that have pushed the bar off the screen: Block once ran
// its bowler off the right edge with these at medium.
func useLongNames() {
	st := live["state"].(map[string]any)
	st["battingTeamName"] = "Stoke Climsland Fourth XI"
	st["bowlingTeamName"] = "Bridestowe and Belstone CC"
	st["batter1"].(map[string]any)["name"] = "J Hetherington-Smythe"
	st["batter2"].(map[string]any)["name"] = "T Fotheringham"
	st["bowler"].(map[string]any)["name"] = "S Wolstenholme-Price"
}

const stub = `
<script>
(function(){
  const STATE = __STATE__, LIVE = __LIVE__;
  const j = (o) => Promise.resolve({ ok: true, status: 200,
      json: () => Promise.resolve(o), text: () => Promise.resolve(JSON.stringify(o)) });
  window.fetch = function(url) {
    url = String(url);
    if (url.includes('/state'))    return j(STATE);
    if (url.includes('/live'))     return j(LIVE);
    if (url.includes('/commands')) return j({commands: []});
    return j({});
  };
  // Hide everything that isn't the scorebar — the rotating panels would otherwise cover it
  // at whatever point in their cycle the screenshot lands.
  window.addEventListener('load', function(){
    setTimeout(function(){
      var sel = '.graphic-panel, #partnership-display, #runrate-display, #winpred-display,'
              + '#over-commentary-display, #commentary-lower, #weather-widget, #vs-badge,'
              + '#innings-pill, #target-banner, #replay-banner, #event-flash, #sponsor-strap';
      document.querySelectorAll(sel).forEach(function(e){ e.style.display = 'none'; });
    }, 900);
  });
})();
</script>
`

// panelShots are the pop-up panels -panels renders, each over the same match state: a
// strap above the bar, the end of the over's band, the new batter's card, and the scorecard. Each fills in the panel
// the way the overlay's own code would and shows it with its transition switched off.
var panelShots = map[string]string{
	"strap": `var p = document.getElementById('milestone-panel');
		document.getElementById('milestone-runs').textContent = '50';
		document.getElementById('milestone-name').textContent = 'Hatton';
		document.getElementById('milestone-sub').textContent = '50 off 33 balls · 6 fours, 2 sixes';
		p.style.display = ''; p.style.transition = 'none'; p.classList.add('show');`,
	"over": `var p = document.getElementById('over-summary-panel');
		document.getElementById('over-num').textContent = '15';
		document.getElementById('over-runs').textContent = '13';
		document.getElementById('over-bowler').textContent = 'S Ewen 3-0-28-2';
		document.getElementById('over-balls-row').innerHTML = ['1','4','·','6','W','2'].map(function(b){
			var c = {'4':'four','6':'six','W':'wicket','·':'dot'}[b] || '';
			return '<div class="over-ball-dot ' + c + '">' + b + '</div>'; }).join('');
		p.style.display = ''; p.style.transition = 'none'; p.classList.add('show');`,
	"card": `var p = document.getElementById('player-card');
		document.getElementById('pc-name').textContent = 'J Hatton';
		document.getElementById('pc-avg').textContent = '34.6';
		document.getElementById('pc-hs').textContent = '88*';
		document.getElementById('pc-inn').textContent = '11';
		document.getElementById('pc-apps').textContent = '142';
		document.getElementById('pc-apps-key').textContent = 'Club appearances since 2011';
		document.getElementById('pc-club').style.display = 'contents';
		p.style.display = ''; p.style.transition = 'none'; p.classList.add('show');`,
	"scorecard": `var p = document.getElementById('scorecard-panel');
		document.getElementById('sc-team').textContent = 'Rival CC';
		document.getElementById('sc-total').textContent = '137-4';
		document.getElementById('sc-overs').textContent = '15.3 overs';
		var bat = [['J Hatton','not out','48','31',1],['R Gostling','not out','23','19',1],
			['T Marsh','c Clarke b Ewen','31','22',0],['P Kerr','b Ewen','14','9',0],
			['D Laine','lbw b Price','9','8',0],['A Yeo','run out','4','5',0]];
		document.getElementById('sc-bat').innerHTML = bat.map(function(r){
			return '<div class="sc-row' + (r[4] ? ' notout' : '') + '"><span class="sc-name">' + r[0] +
				'</span><span class="sc-out">' + r[1] + '</span><span class="sc-runs">' + r[2] +
				'</span><span class="sc-balls">' + r[3] + '</span></div>'; }).join('');
		document.getElementById('sc-bwl-rows').innerHTML = [['S Ewen','3.3-0-28-2'],['M Price','4-0-31-1'],
			['K Clarke','4-0-40-0'],['B Hale','4-0-36-0']].map(function(r){
			return '<div class="sc-bwl-row"><span class="sc-name">' + r[0] + '</span><span class="sc-figs">' +
				r[1] + '</span></div>'; }).join('');
		p.style.display = ''; p.style.transition = 'none'; p.classList.add('show');`,
}

func render(style, outPNG, browser string) bool { return renderShot(style, "", outPNG, browser) }

func renderShot(style, shot, outPNG, browser string) bool {
	b, err := os.ReadFile("overlay.html")
	if err != nil {
		fmt.Printf("  ✗  %v (run this from the repository root)\n", err)
		return false
	}
	html := string(b)
	st, _ := json.Marshal(state(style))
	lv, _ := json.Marshal(live)
	s := strings.Replace(strings.Replace(stub, "__STATE__", string(st), 1), "__LIVE__", string(lv), 1)
	// Inject ahead of the overlay's own first <script> so the stub is installed before any
	// of its code runs and tries a real fetch.
	idx := strings.Index(html, "<script>")
	if idx < 0 {
		fmt.Println("  ✗  overlay.html has no <script> block")
		return false
	}
	html = html[:idx] + s + html[idx:]
	if shot != "" {
		html = strings.Replace(html, "</body>", "<script>window.addEventListener('load', function(){"+
			"setTimeout(function(){"+panelShots[shot]+"}, 1200); });</script></body>", 1)
	}
	// The overlay asks its server for /fonts/; from a file:// page that's the repository's.
	if wd, err := os.Getwd(); err == nil {
		html = strings.ReplaceAll(html, "url('/fonts/", "url('file:///"+filepath.ToSlash(wd)+"/fonts/")
	}
	tmp := filepath.Join(os.TempDir(), "_scorebar_render_"+style+shot+size+".html")
	if err := os.WriteFile(tmp, []byte(html), 0o644); err != nil {
		fmt.Printf("  ✗  %v\n", err)
		return false
	}
	defer os.Remove(tmp)
	os.Remove(outPNG)
	abs, _ := filepath.Abs(outPNG)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	exec.CommandContext(ctx, browser, "--headless=new", "--disable-gpu", "--hide-scrollbars",
		"--force-device-scale-factor=1", "--window-size=1920,1080",
		"--virtual-time-budget=4000", "--screenshot="+abs,
		"file:///"+strings.ReplaceAll(tmp, `\`, "/")).Run()
	_, err = os.Stat(abs)
	return err == nil
}

// cropToBar keeps the bottom of the frame the bar takes up at this size: the bar itself.
func cropToBar(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	im, err := png.Decode(f)
	f.Close()
	if err != nil {
		return err
	}
	b := im.Bounds()
	h := int(72*sizes[size] + 0.999)
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), h))
	draw.Draw(out, out.Rect, im, image.Pt(b.Min.X, b.Max.Y-h), draw.Src)
	w, err := os.Create(path)
	if err != nil {
		return err
	}
	defer w.Close()
	return png.Encode(w, out)
}

func main() {
	outDir := flag.String("out-dir", "examples", "where to write the PNGs")
	full := flag.Bool("full", false, "keep the whole 1920x1080 frame instead of cropping to the bar")
	panels := flag.Bool("panels", false, "also render the pop-up panels (strap, over summary, player card, scorecard) per style")
	flag.StringVar(&size, "size", "medium", "the scorebar_size to render at: small, medium or large")
	flag.StringVar(&barColour, "bar", "", "a scorebar_colour (#rrggbb) to render with")
	flag.StringVar(&hlColour, "hl", "", "a scorebar_highlight (#rrggbb) to render with")
	flag.StringVar(&textColour, "text", "", "a scorebar_text (#rrggbb) to render with")
	longNames := flag.Bool("long-names", false, "two long batter surnames, a long bowler and long club names: the widest the bar gets")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: go run ./scripts/renderscorebar [-out-dir DIR] [-full] [-panels] [-size SIZE] [-long-names] [-bar #RRGGBB] [-hl #RRGGBB] [-text #RRGGBB] [style ...]\n  styles: %s\n", strings.Join(styles, ", "))
	}
	flag.Parse()
	if _, ok := sizes[size]; !ok {
		fmt.Printf("  ✗  Unknown size %q (known: small, medium, large)\n", size)
		os.Exit(1)
	}
	// Medium keeps the names it always had, so a render doesn't move the examples' files.
	suffix := ""
	if size != "medium" {
		suffix = "-" + size
	}
	if *longNames {
		useLongNames()
		suffix += "-long"
	}
	if barColour != "" {
		suffix += "-bar" + strings.TrimPrefix(barColour, "#")
	}
	if textColour != "" {
		suffix += "-text" + strings.TrimPrefix(textColour, "#")
	}
	if hlColour != "" {
		suffix += "-hl" + strings.TrimPrefix(hlColour, "#")
	}

	browser := findBrowser()
	if browser == "" {
		fmt.Println("  ✗  No Chrome/Edge found — install one, or add its path to browsers.")
		os.Exit(1)
	}
	want := flag.Args()
	if len(want) == 0 {
		want = styles
	}
	var unknown []string
	for _, s := range want {
		if !slices.Contains(styles, s) {
			unknown = append(unknown, s)
		}
	}
	if len(unknown) > 0 {
		fmt.Printf("  ✗  Unknown style(s): %s (known: %s)\n", strings.Join(unknown, ", "), strings.Join(styles, ", "))
		os.Exit(1)
	}

	os.MkdirAll(*outDir, 0o755)
	fmt.Printf("  Browser: %s\n", browser)
	failed := 0
	for _, style := range want {
		out := filepath.Join(*outDir, "scorebar-"+style+suffix+".png")
		if !render(style, out, browser) {
			fmt.Printf("  ✗  %s: no screenshot produced\n", style)
			failed++
			continue
		}
		if !*full {
			if err := cropToBar(out); err != nil {
				fmt.Printf("  ✗  %s: %v\n", style, err)
				failed++
				continue
			}
		}
		fmt.Printf("  OK   %s  ->  %s\n", style, out)
		if *panels {
			for _, shot := range []string{"strap", "over", "card", "scorecard"} {
				out := filepath.Join(*outDir, "panel-"+style+"-"+shot+suffix+".png")
				if !renderShot(style, shot, out, browser) {
					fmt.Printf("  ✗  %s %s: no screenshot produced\n", style, shot)
					failed++
					continue
				}
				fmt.Printf("  OK   %s %s  ->  %s\n", style, shot, out)
			}
		}
	}
	if failed > 0 {
		os.Exit(1)
	}
}
