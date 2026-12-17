package server

import "testing"

// The player card at a wicket: how they were out, in words, from every shape of NV Play's
// how-out the overlay meets; and the card is off with player cards off, with the setting
// off, and in a junior match (a card about one named child).
func TestOverlayOutCardWords(t *testing.T) {
	src := overlayFunctions(t, "expandHowOut", "dismissalWords", "eventCardsOn") + `
var cfg = {};
var out = {};
out.words = ['c JONES b PATEL', 'C SMITH B HOGGARD', 'st BROWN b KHAN', 'c & b PATEL', 'lbw b PATEL',
  'LBW PATEL', 'b PATEL', 'run out (JONES)', 'run out', 'hit wicket b PATEL', 'retired hurt', '']
  .map(dismissalWords);
out.on = [];
cfg.graphics_player_card = true; out.on.push(eventCardsOn());
cfg.graphics_player_card_events = false; out.on.push(eventCardsOn());
cfg.graphics_player_card_events = true; cfg.junior_mode = true; out.on.push(eventCardsOn());
cfg = {}; out.on.push(eventCardsOn());
process.stdout.write(JSON.stringify(out));`
	var got struct {
		Words []string `json:"words"`
		On    []bool   `json:"on"`
	}
	runJS(t, src, &got)
	want := []string{
		"Caught by Jones · bowled by Patel",
		"Caught by Smith · bowled by Hoggard",
		"Stumped by Brown · bowled by Khan",
		"Caught & bowled by Patel",
		"LBW · bowled by Patel",
		"LBW · bowled by Patel",
		"Bowled by Patel",
		"Run out by Jones",
		"Run out",
		"Hit wicket · bowled by Patel",
		"Retired Hurt",
		"",
	}
	mustEq(t, len(got.Words), len(want))
	for i := range want {
		mustEq(t, got.Words[i], want[i])
	}
	mustEq(t, len(got.On), 4)
	mustEq(t, got.On[0], true)
	mustEq(t, got.On[1], false)
	mustEq(t, got.On[2], false)
	mustEq(t, got.On[3], false)
}
