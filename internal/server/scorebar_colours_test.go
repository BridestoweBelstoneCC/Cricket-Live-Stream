package server

import (
	"regexp"
	"strings"
	"testing"
)

// colourJS is the overlay's colour logic with a stand-in <body> that records what it sets.
func colourJS(t *testing.T) string {
	t.Helper()
	ov := page(t, "overlay.html")
	block := func(start, end string) string {
		i := strings.Index(ov, start)
		if i < 0 {
			t.Fatalf("%q not in overlay.html", start)
		}
		j := strings.Index(ov[i:], end)
		return ov[i:i+j+len(end)] + "\n"
	}
	js := `var classes = {}, props = {};
var document = {body: {
  classList: {toggle: function(c, on) { if (on) classes[c] = true; else delete classes[c]; }},
  style: {setProperty: function(k, v) { props[k] = v; }, removeProperty: function(k) { delete props[k]; }},
}};
`
	js += block("const STYLE_COLOURS = {", "};")
	js += block("const SB_VARS = [", "];")
	js += block("var _SB_WHITE", ";")
	for _, f := range []string{"_sbRgb", "_sbLum", "_sbContrast", "_sbMix", "_sbCss", "_sbInk", "_sbText", "applyScorebarColours"} {
		js += extractFunction(t, ov, f) + "\n"
	}
	return js + `
function rgb(s) { return s.match(/[\d.]+/g).slice(0, 3).map(Number); }
function run(style, bar, hl, txt) { classes = {}; props = {}; applyScorebarColours(style, bar, hl, txt);
  return {classes: Object.keys(classes).sort(), props: Object.assign({}, props)}; }
`
}

// Nothing picked changes nothing: the bar is exactly the style's own.
func TestScorebarColoursOffByDefault(t *testing.T) {
	var got map[string]any
	runJS(t, colourJS(t)+`
var r = run('tv', '', '', ''), bad = run('tv', 'red', 'url(x)', 'blue');
process.stdout.write(JSON.stringify({props: Object.keys(r.props).length, classes: r.classes,
  badProps: Object.keys(bad.props).length, badClasses: bad.classes}));`, &got)
	if got["props"].(float64) != 0 || got["badProps"].(float64) != 0 {
		t.Errorf("a style's own colours set CSS variables: %v", got)
	}
	for _, k := range []string{"classes", "badClasses"} {
		for _, c := range got[k].([]any) {
			if c == "sb-bg" || c == "sb-custom" || c == "sb-ink" || c == "sb-txt" || c == "sb-light" {
				t.Errorf("%s: %v with nothing (or nothing valid) picked", k, c)
			}
		}
	}
}

// Whatever a club picks, the words stay readable: the bar's ink, the highlight as text on
// the bar, the card and the pop-ups, and white type on the pop-ups.
func TestScorebarColoursStayReadable(t *testing.T) {
	var got []map[string]any
	runJS(t, colourJS(t)+`
var picks = [['#ffffff', '#ffff00'], ['#000000', '#000000'], ['#ffd23f', '#ffd23f'], ['#0b6e4f', '#ffd23f'],
  ['#808080', '#7f7f7f'], ['#1a3a5c', ''], ['', '#ffffff'], ['#ffffff', '']];
var styles = Object.keys(STYLE_COLOURS), out = [];
picks.forEach(function(p) { styles.forEach(function(s) {
  var r = run(s, p[0], p[1]), v = r.props, bar = _sbRgb(p[0]) || _sbRgb(STYLE_COLOURS[s].bar);
  var card = _sbRgb(p[0]) || _sbRgb(STYLE_COLOURS[s].card);
  var panel = v['--sb-panel'] ? rgb(v['--sb-panel']) : [11, 20, 34];
  out.push({pick: p.join(' '), style: s,
    ink: v['--sb-ink'] ? _sbContrast(rgb(v['--sb-ink']), bar) : 99,
    text: _sbContrast(rgb(v['--sb-hl-text']), bar),
    onCard: _sbContrast(rgb(v['--sb-hl-card']), card),
    onPanel: _sbContrast(rgb(v['--sb-hl-panel']), panel),
    white: _sbContrast([255, 255, 255], panel),
    onFill: _sbContrast(rgb(v['--sb-hl-ink']), rgb(v['--sb-hl']))});
}); });
process.stdout.write(JSON.stringify(out));`, &got)
	if len(got) == 0 {
		t.Fatal("nothing checked")
	}
	for _, r := range got {
		for k, min := range map[string]float64{"ink": 4.5, "text": 3, "onCard": 3, "onPanel": 3, "white": 7, "onFill": 4.5} {
			if r[k].(float64) < min {
				t.Errorf("%s on %s: %s contrast %.2f, under %.1f", r["pick"], r["style"], k, r[k], min)
			}
		}
	}
}

// Every style the overlay has must say what its own colours are, or a pick on it is
// measured against the wrong background.
func TestEveryStyleHasItsOwnColours(t *testing.T) {
	overlay, _, js, _ := scorebarStyles(t)
	m := regexp.MustCompile(`(?s)const STYLE_COLOURS = \{(.*?)\n\};`).FindStringSubmatch(overlay)
	if m == nil {
		t.Fatal("STYLE_COLOURS not found")
	}
	for _, s := range append([]string{"classic"}, js...) {
		if !regexp.MustCompile(`\n\s*` + s + `:\s*\{ bar: '#[0-9a-f]{6}', hl: '#[0-9a-f]{6}', card: '#[0-9a-f]{6}' \}`).MatchString(m[1]) {
			t.Errorf("STYLE_COLOURS has no colours for %q", s)
		}
	}
	// Classic has no style-* class (TestClassicIsNotAStyleClass), so the CSS calls it sb-classic.
	contains(t, extractFunction(t, overlay, "applyScorebarColours"), "body.classList.toggle('sb-classic'")
	contains(t, extractFunction(t, overlay, "poll"), "applyScorebarColours(cfg.scorebar_style, cfg.scorebar_colour, cfg.scorebar_highlight, cfg.scorebar_text)")
	contains(t, extractFunction(t, overlay, "startPreview"), "applyScorebarColours(styleOverride, barOverride, hlOverride, textOverride)")
}

// The colours are picked in Settings on the laptop (internal/setup); the panel only shows
// what's saved, and never posts them back.
func TestPanelShowsSavedScorebarColours(t *testing.T) {
	panel := page(t, "control.html")
	contains(t, panel, `id="scorebar_colours"`, "'scorebar_style','scorebar_size'];", "showScorebarColours(s);")
	contains(t, extractFunction(t, panel, "refreshScorebarPreview"), "'&bar=' + encodeURIComponent(_sbSaved.bar)", "'&hl=' + encodeURIComponent(_sbSaved.hl)",
		"'&txt=' + encodeURIComponent(_sbSaved.txt)")
	if strings.Contains(panel, `id="scorebar_colour"`) {
		t.Error("the panel has a scorebar colour input again: they're set in Settings")
	}
	for _, k := range []string{"scorebar_colour", "scorebar_highlight", "scorebar_text"} {
		if v, ok := DefaultState()[k]; !ok || v != "" {
			t.Errorf("%s must default to \"\" (the style's own), got %v", k, v)
		}
	}
}

// The four and six follow the colours too (they once kept every style's own), with rules
// that outrank each style's (body.style-x #event-flash.four: they must come after them).
func TestBoundaryGraphicsFollowTheColours(t *testing.T) {
	ov := page(t, "overlay.html")
	for _, want := range []string{
		"body.sb-custom #event-flash.four, body.sb-custom #event-flash.six {\n  --fx-accent: var(--sb-hl-panel); --fx-tile: var(--sb-hl); --fx-tile-ink: var(--sb-hl-ink);",
		"body.sb-bg #event-flash.four, body.sb-bg #event-flash.six { --fx-band: var(--sb-panel); }",
	} {
		contains(t, ov, want)
	}
	ours := strings.Index(ov, "body.sb-custom #event-flash.four")
	for _, m := range regexp.MustCompile(`body\.style-[a-z]+ #event-flash[^{]*\{`).FindAllStringIndex(ov, -1) {
		if m[0] > ours {
			t.Errorf("a style's four/six rule comes after the colours' and would win: %q", ov[m[0]:m[1]])
		}
	}
}

// A highlight that doesn't read on the bar is the same colour made lighter or darker, never
// plain white: a navy kit colour on TV's blue bar left the score white, and it looked as if
// the highlight did nothing.
func TestScorebarHighlightKeepsItsColour(t *testing.T) {
	var got map[string]any
	runJS(t, colourJS(t)+`
var v = run('tv', '', '#1a3a5c', '').props, t = rgb(v['--sb-hl-text']);
process.stdout.write(JSON.stringify({text: t, contrast: _sbContrast(t, _sbRgb('#163b94'))}));`, &got)
	c := got["text"].([]any)
	r, g, b := c[0].(float64), c[1].(float64), c[2].(float64)
	if r == g && g == b {
		t.Errorf("a navy highlight on TV's bar came out grey or white: %v", c)
	}
	if b <= r {
		t.Errorf("a navy highlight lost its blue: %v", c)
	}
	if got["contrast"].(float64) < 3 {
		t.Errorf("the lightened highlight doesn't read on the bar: %v", got["contrast"])
	}
}

// The text colour is the club's, as picked, on its own or with a bar; and a light bar under
// the styles whose team blocks fade into it gets them solid (sb-light).
func TestScorebarTextColour(t *testing.T) {
	var got map[string]any
	runJS(t, colourJS(t)+`
var alone = run('tv', '', '', '#ffd23f'), withBar = run('modern', '#ffffff', '', '#7b1e2c'),
  light = run('tv', '#ffffff', '', ''), dark = run('tv', '#0b2545', '', '');
process.stdout.write(JSON.stringify({aloneInk: alone.props['--sb-ink'], aloneClasses: alone.classes,
  barInk: withBar.props['--sb-ink'], lightClasses: light.classes, darkClasses: dark.classes}));`, &got)
	if got["aloneInk"] != "rgb(255,210,63)" || got["barInk"] != "rgb(123,30,44)" {
		t.Errorf("the text colour isn't the one picked: %v, %v", got["aloneInk"], got["barInk"])
	}
	has := func(k, c string) bool {
		for _, x := range got[k].([]any) {
			if x == c {
				return true
			}
		}
		return false
	}
	if !has("aloneClasses", "sb-ink") || !has("aloneClasses", "sb-txt") || has("aloneClasses", "sb-bg") {
		t.Errorf("a text colour alone: %v", got["aloneClasses"])
	}
	if !has("lightClasses", "sb-light") || has("darkClasses", "sb-light") {
		t.Errorf("sb-light: white bar %v, navy bar %v", got["lightClasses"], got["darkClasses"])
	}
	ov := page(t, "overlay.html")
	contains(t, ov, "body.sb-light.style-tv #seg-batting-team", "body.sb-ink:not(.style-scoreboard) .batter-name")
}

// The end of the over's bands take each style's colours and the club's picks, like the four
// and six, and the sponsor rides on them.
func TestEndOfOverBandsFollowTheColours(t *testing.T) {
	ov := page(t, "overlay.html")
	contains(t, ov,
		"body.sb-custom .eb, body.sb-custom #sponsor-strap, body.sb-custom #runrate-display, body.sb-custom .bc, body.sb-custom .vs-card, body.sb-custom .ebc {\n  --eb-accent: var(--sb-hl-panel); --eb-tile: var(--sb-hl); --eb-tile-ink: var(--sb-hl-ink); }",
		"body.sb-bg .eb, body.sb-bg #sponsor-strap, body.sb-bg #runrate-display, body.sb-bg .bc, body.sb-bg .vs-card, body.sb-bg .ebc { --eb-band: var(--sb-panel); }")
	// The pre-match and break cards (.bc) and the versus card take the same colours.
	for _, s := range []string{"franchise", "neon", "block", "scoreboard", "tv"} {
		contains(t, ov, "body.style-"+s+" .eb, body.style-"+s+" #sponsor-strap, body.style-"+s+" #runrate-display, body.style-"+s+" .bc, body.style-"+s+" .vs-card, body.style-"+s+" .ebc {")
	}
	ours := strings.Index(ov, "body.sb-custom .eb, ")
	for _, m := range regexp.MustCompile(`body\.style-[a-z]+ \.eb, `).FindAllStringIndex(ov, -1) {
		if m[0] > ours {
			t.Errorf("a style's band rule comes after the colours' and would win: %q", ov[m[0]:m[1]])
		}
	}
	// Long names shrink to fit, or the partnership's second batter went off the end.
	contains(t, extractFunction(t, ov, "nextGraphic"), "fitBandText(panel)")
	contains(t, extractFunction(t, ov, "fitBandText"), "pair.classList.add('two')")
	for _, id := range []string{"over-summary-panel", "partnership-display", "winpred-display", "over-commentary-display"} {
		if !regexp.MustCompile(`id="` + id + `" class="eb"|class="graphic-panel eb" id="` + id + `"`).MatchString(ov) {
			t.Errorf("%s isn't a band", id)
		}
	}
}
