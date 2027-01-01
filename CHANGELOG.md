# Changelog

All notable changes to CricketStream Overlay are documented here, most recent first.

---

## Unreleased

- **Scoring by hand knows more of the game.** Run outs keep the runs completed, and ask who
  faces next. Batters can be stumped, run out or hit wicket off a wide, and run out off a
  no-ball, bye or leg bye. Byes off a no-ball, 3 byes, leg byes or wides, and 5 runs, all have
  buttons. A batter can retire, not out (and come back) or out.
- **Fixed: hit wicket was written down as bowled.**
- **Fixed: "Edit a ball" ran off the top of a phone's screen** with no way to reach the latest
  balls. It scrolls now, shows who faced each ball, and asks about the players who were in at
  the time.
- **Undo says what it will take back**, the bowler list starts with whoever's likeliest, and
  Reset match is away from the other buttons. The small print is bigger and easier to read.
- **Fixed: the graphics named the wrong batter** when the one at the far end was run out, and
  an over ending in a wicket was shown a ball short. A run out off the last ball of an over no
  longer goes in the bowler's figures on the match page.
- **Control panel:** the Scoring link button no longer stretches across the whole top bar, some buttons had dark writing on a dark colour, the smallest labels are
  bigger, and the live feed card shows the last ball, not the over's first two.

## v3.0.0-beta.36 — a tidier first screen (2027-01-01)

- **A tidier first screen.** Today's choices are in one card, with starting match day in
  another. The pre-match check's verdict is at the top, and the advice about practice matches
  shows when you pick one.
- **Start match day by itself** has buttons for how many minutes before, in place of the
  drop-down, and its note is green only when it's really going to start.
- Updated the libraries CricketStream is built with (SQLite, Go's image, system and text
  packages) and three of the tools that build the releases.

## v3.0.0-beta.35 — a second copy of the backups (2026-12-31)

- **A second copy of the backups, in Google Drive or on a USB stick.** After the match → Match
  data → **Use Google Drive** (with Google's Drive app on the computer), or type any folder.
  The match data, settings and pictures go there when match day starts and stops, the last 30
  days' kept. Passwords and keys are left out. The pre-match check says if it stops working.
- **Fixed: "Move to another laptop" without passwords still carried the NV Play bridge's token.**

## v3.0.0-beta.34 — scoring by hand on bad wifi (2026-12-31)

- **Scoring by hand copes with bad wifi.** Taps made with no signal wait on the phone, through
  a refresh too, and go in order when it's back; the page says how many are waiting. A tap
  sent twice because its answer was lost counts once. If somebody else has scored meanwhile,
  the page asks before adding the late ones. After a gap of a minute or more the graphics
  catch up instead of replaying it.
- Pulling down on the scoring page no longer refreshes it, on phones that allow that.

## v3.0.0-beta.33 — rain, power cuts and a full review (2026-12-31)

- **A target revised for rain is followed everywhere.** The result card, the match report and
  the hand-scoring scorecard compared the scores with the first innings, so the side that won
  could be shown as losing.
- **Rain: overs / target** on the scoring page changes the overs and the target mid-match.
- **Settings survive a power cut.** Settings, the YouTube login and the clubhouse pairing are
  forced to disk before they replace the old copy. `config.ini` and the panel's settings are
  copied daily with the match data, and damaged panel settings come back from the last copy
  by themselves instead of going back to the defaults.
- **A window left open looks for updates** every six hours, never during match day.
- From a review of everything since beta 27, **fixed**:
  - "The score isn't reaching the stream" showed all match when scoring by hand or from
    PlayCricket.
  - The scorer's laptop dropping off the wifi read as "hasn't changed for 1 minute", however
    long it had been. It now says the laptop can't be reached, and for how long.
  - The warning that the stream has stopped went away after 3 minutes. It stays until the
    stream's back, or someone presses **It's meant to be off**.
  - "Thanks for watching" could cover the cricket when a scorer's slip looked like the end
    of the match and was corrected.
  - Signing in to YouTube while match day was starting could undo a setting.
  - After "Log everyone out", the window's panel could ask for the password again and again.
  - One failed request hid the next home game from the closing slate for the day.
  - Renaming a sponsor's see-through logo could show that sponsor twice, or leave another off.

## v3.0.0-beta.32 — go back after an update (2026-12-31)

- **Go back to the version before.** An update now keeps the copy it replaced, and the foot of
  the window has **Go back to v...** (Windows). One press and a yes puts it back, with no
  download. It isn't offered during match day.
- **Fixed: an update could close CricketStream in the middle of match day**, if match day was
  started while the update was still downloading. The update now leaves match day alone.
- **The match data is copied every day it's used**, into `backups/` beside the app: when match
  day (or the control panel before it) starts, and again when match day stops, with the match
  in it. Each copy is checked before it's kept, and the last 10 days' are. After the match →
  Match data says when the last was made.
- **Old activity logs are cleared out**: the last 60 days CricketStream was open are kept.

## v3.0.0-beta.31 — put problems right before match day (2026-12-31)

- **What the pre-match check finds can be put right before match day starts.** Each problem on
  the match-day screen has its own button: **Sign in to YouTube** opens Google's login there
  and then, keys open Settings at the right box, and the rest open the control panel at the
  right card. The control panel used to exist only once match day had started.
- **Open the control panel** on the match-day screen, before match day, to change any setting.
  It runs without OBS or the graphics, and can't go live. The check runs again on the way back.
- **Sign in to YouTube** has its own button on YouTube & sharing too, and always asks which
  Google account. Closing Google's page by mistake no longer blocks another try for 5 minutes.
- **Fixed: the rain radar could say "Dry by about" a time already past.**

## v3.0.0-beta.30 — the result names the right bowlers (2026-12-30)

From a five-over practice match on beta 29, in a portable OBS:

- **Fixed: the result credited each side with the other's best bowler** (betas 28 and 29).
  A scorecard's bowlers are the fielding side's; each side's now comes from the other
  innings (`sideStars`).
- **Fixed: the end of an over was a ball behind.** The bowler's figures are taken from the
  scorecard once the over's done (they read "2.5-0-24-1"), a last ball after a leg bye or
  a wide earlier in the over is worth what it was (a single showed as a 2), and "This
  spell" no longer charges the bowler for byes.
- **An over ending in a dot shows all its balls**: the last one was left out of the row
  (a second practice match, on beta 30).
- **A long club name on the result** goes onto two lines instead of being cut short.
- **Runs in each over, the rain radar and the two XIs** sit clear of the weather card.
- **No win predictor once the match is won** ("Need 7 off 0 balls").
- **The window keeps asking about a new version until it gets an answer.** It asked once, as
  it opened: a mini PC whose wifi joined 14 minutes later was never offered the update.
- **The panel's top bar stays on one row** on a laptop while on air or in a practice match,
  with two cameras. It wrapped onto a second, pushing the page down.
- **Messages name the panel's pages as they are now** (Scoring, This laptop, Players &
  sponsors), not the old tabs.

## v3.0.0-beta.29 — sponsor logos fixed, and added in one place (2026-12-29)

- **Sponsor logos are added in one place**, the Pictures page (Players & sponsors had a
  second upload). The weekend sponsor picks from them by name, instead of typing a number;
  the see-through background tool is on Pictures too.
- **A sponsor logo can be renamed**, and the weekend sponsor and players' sponsors that use
  it follow the new name.
- **Fixed: a sponsor logo with a space in its name never showed** (`/sponsor/Acme%20Builders`
  was a 404), so a player's sponsor logo named after the sponsor, as the panel asks, was
  missing from their card.
- **Undo after making a logo see-through** is saved: it changed the page only.
- **Keep every replay** and how many clips to keep are with the other replay settings
  (Cameras & replays).

## v3.0.0-beta.28 — a panel that says when something's wrong, and an ending for the match (2026-12-29)

From a human factors test of beta 27: the real app live on a portable OBS, with the
scorer stopped, the line cut and OBS killed while the panel was watched.

- **A line across the top says what needs someone** (`topAlert` in control.html), on every
  page and on a phone: no internet, OBS closed, the stream stopped, a camera's picture
  stopped, no sound, the score missing or not changing (never at a break). The ON AIR pill
  becomes NO INTERNET. Before, an outage was told only on a card below the fold, the pill
  stayed red and the light green.
- **Health names what matters most first** and says how many things there are; a bitrate
  left low is a warning in plain words, not a red that hid the rest.
- **The score is never cut off**: it comes first in the top bar, which stays on one row.
- **On air's buttons light by what's really up.** The overlay names what's showing each
  time it asks for its commands (`/commands?on=`), and `GET /screen/now` hands it to the
  panel. Weather and Thanks for watching come down with a second press.
- **Ending the stream opens After the match** at once.
- **Logging in**: no more "Session expired" or config.ini on a first visit, and a page that
  hasn't logged in yet isn't a red cross in the log.
- **The window's match-day page** leaves out the ball-by-ball lines (the activity log has
  them), and its end page lists the backup recording and the replays.
- **Badges are in one place**, the Pictures page (Graphics had a second picker). A badge
  you've added can be used for today's opposition there. On air's quality card is now
  **Stream quality now**, so it isn't taken for This laptop's settings.
- **The clubhouse Stats tab** says so when the laptop has no PlayCricket key.
- **New graphics**, each with a preview in Settings and a switch in Graphics: the result
  full screen (`#result-card`), Thanks for watching (`#closing-card`: next home game,
  sponsor, QR code), a new bowler between overs (`#bowler-panel`), the first innings over
  by over (`#bars-panel`), player of the match (`#potm-panel`, figures from the scorer's
  own: `GET /match/players`) and the club's QR code (`#qr-panel`, `qr_link`). No named
  player in junior mode. The last batter's card no longer stays up over the result.

## v3.0.0-beta.27 — one look for every graphic, and a new control panel (2026-12-29)

- **The rest of the graphics in the bands' look.** Fall of wicket, batting and bowling
  milestones and the partnership milestone (`.eb`, red or gold whatever the style); the
  player card, club milestone strap and weather (`.ebc`, which only takes the band
  colours); the innings summary and batting order (`.eb`); the scorecard (`.bc`, with
  `shortHowOut`: "c Smith b Ewen"). Each style's own rules for them are gone, about 340
  lines: a style sets the `--eb-*` colours and that's all. The cards take the batting
  side's colour too (`applyColours` missed `.bc` and `.vs-card`, so they were a stock
  blue under Modern, Impact and Minimal). Settings' preview has **End of innings**
  (`graphic=innings`).
- **The control panel, rebuilt in the graphics' style.** A rail down the left: today's
  match as three steps (Before the match, On air, After the match, each with its state),
  then the club's set-up (Scoring, Cameras & replays, Graphics, Players & sponsors,
  Pictures, YouTube & sharing, This laptop). Health along the top as a band, and **Find a
  setting** (Ctrl K) across every page. The checklist's steps are numbered bands that
  tick themselves; going live moves the panel to On air.
- **On air** is one desk: the picture going out (`/preview.jpg`, only while it's open),
  the two cameras, Play it again, what to put on screen, and the breaks.
- **The panel fits its window**, laptop or phone: On air's buttons ran off the right at
  1280 px and below. `TestPanelFitsItsWindow` opens every page at four widths. On a phone
  the strip of pages scrolls to the one that's open.
- **Security: the team photos list stays in its folder** (`/social/photos`). Its `team`
  was joined onto the path as it came, with no login, so another folder's picture names
  could be listed (names only, never the pictures). It takes only a team's own folder now
  and needs the login. Found by CodeQL's first run.
- **Simple or Everything** (This laptop, `panel_view`): Simple hides what a club sets
  once (which graphics show, the AI, the encoder, accounts and keys), so a volunteer sees
  only what running a match needs. Everything is the default. Help text and the server's
  messages name the new pages.
- **Before the match, new graphics in the bands' language**: a full-screen versus card
  (`#vs-card`, the two clubs' colours and badges), then bands above the scorebar for the
  countdown with the match's details (competition, umpires, scorer), the league table,
  head to head (the record, the last meeting, the last five as W/L), each side's season
  form, and cards (`.bc`) for the season leaders, today's XIs and the rain radar. One
  round: `showPreMatchInfo`. The old full-screen panels are gone.
- **Drinks and the innings break** are a band (`#break-panel`): the score and run rate,
  the batters, and the projected total, or the target at the innings break.
- **The league table** shows in the pre-match round and once at the innings break, no
  longer after the reply's first over.
- **Season form is off in junior match mode** (it names one child, with a photo).
- **Long names on the scorebar shrink before they're cut** (`sb-shrink`), and "Needs N"
  makes way first when the target already says it (`sb-nostatus`).
- Settings' preview has **Before the match** and **Drinks**
  (`/overlay?preview=1&graphic=prematch|drinks`). Checked in a portable OBS 32.1.1
  (CEF 127): no frames skipped; the versus card's slide was softened after it read as a
  judder at 30 fps.

## v3.0.0-beta.26 — the end of the over, and your own scorebar colours (2026-12-21)

- **The end of the over** (over summary, partnership, win predictor, AI commentary) are
  slanted bands above the scorebar in the four and six's language (`.eb`, `--eb-*` per
  style; `sb-custom`/`sb-bg`/`sb-classic` outrank them): slide in, the tile slams, the
  balls pop in turn, the runs count up, a shine, slide off (`.eb-out`). The worm keeps the
  whole screen, with a wipe and the lines drawing themselves. The weekend sponsor is a tab
  on the band that grows upward for its logo (88 px tall at most); the over's note is a
  tab on the other side, and the two never meet. Long names shrink to fit
  (`fitBandText`); two long batters go onto a line each. The preview plays it all:
  `/overlay?preview=1&graphic=endofover`. Checked in a portable OBS 32.1.1 (CEF 127).
- **Scorebar text colour** (`[Graphics] scorebar_text`), a third picker in Settings.
- **A highlight that doesn't read on the bar** is taken lighter or darker (`_sbText`),
  never plain white: a navy kit colour on TV's blue bar left the score white.
- **A light bar** makes the faded team blocks solid (`sb-light`): their white names were
  unreadable on it. TV's four and six balls (and Franchise's and Block's six) follow a
  picked highlight.
- **A replay on air hands over its way back**: a newer replay claims it before loading
  its clip (`replayCutMu`), so the older one no longer cuts to "Back to Live" over it.
- The window's "server keeps stopping" list starts at the crash.
- The fault test resets the portable OBS to 2500 kbps before it starts.

---

## v3.0.0-beta.25 — when the internet or the scorer's laptop drops out (2026-12-20)

- **The scorer's laptop off the wifi** (two-laptop mode): the last score stays however long
  it's away (it used to go after 2 minutes, putting the pre-match graphics on air), kept
  on disk for a restart (`agent_last_frame.json`); the window says "Can't reach the
  scorer's laptop". The first overlay `/live` after a gap of 60 s+ (agent or bridge)
  carries `resumed_after`, and the overlay catches up instead of replaying the gap. The
  laptop is asked every second in the background (`StartAgentSync`), so `/live` never
  waits on it (it waited 5-9.5 s); "Lost contact" is logged once an outage.
- **Go live with the internet down** knocks on YouTube's server first and, with no
  answer, goes live by itself once it answers (`goLiveWhenLineBack`, the checklist's
  `cancel_go_live`). OBS's own failed start showed an error box and never retried.
- **A leftover step down is put back** at the next match day's OBS setup from the
  ladder's saved `baseline_kbps`, when config.ini has no bitrate and no upload test is on
  record (`LadderBaselineKbps`).
- A quality step that loses the line as it restarts says so, not "signed in to YouTube".
- **The commentary strap** is top left, beneath the club's own logos in the top left of
  the match scenes (`clubPicturesBelow`, `/talk/onair`'s `below`), off the replay clip.
- The fault test gains stages 7c-7f and 14: the line cut mid-replay, in the break show,
  mid quality step, with the scorer's laptop (agent mode, a silent link), and at Go live.
- Tests: the harness waits for background jobs before restoring anything (a race CI
  caught), and the app's e2e test waits for its last output lines.

---

## v3.0.0-beta.24 — the scorer's laptop and the commentary phone say what's really happening (2026-12-19)

From a usability look at the two screens the 2026-12-18 review skipped:

- **The scorer's laptop window** is green only while the streaming laptop is collecting
  (amber "Waiting for the streaming laptop" before the first collection, amber "has
  stopped collecting" after 30 s without one); a scorer's file not in CricketStream's
  layout shows red; "On the streaming laptop" (with the pairing code) comes straight after
  the status, and the "couldn't find it" message gives the code.
- **The commentary phone** says NOT ON THE STREAM YET, with the reason, when the clubhouse
  has said yes but OBS isn't playing the commentary or isn't streaming (`stream` in every
  reply and in `/talk/status`; the clubhouse screen says it too). Asking again under the
  same name ends the waiting request it replaces (`again`). Stop takes two taps. Volume
  reads in steps of 3 dB on the phone and the screen; a note after 2 minutes waiting; a
  microphone hint before asking.
- **The control panel's cards are packed** into two columns with no holes (`packTiles`:
  4 px grid rows, each card spanning its height; a card alone between two full-width
  ones takes the width; repacked when one changes size or the page goes on air). Saved
  card orders are keyed without emoji, and five headings lost theirs.
- **A beta counts a release candidate as newer** (`versionNewer`: alpha < beta < rc), so
  beta users will be offered `v3.0.0-rc.1`; before, `rc.1` read as older than `beta.23`.
- README and website: the downloads aren't code signed yet (SignPath refused the first
  application); nine scorebar styles, not seven.

---

## v3.0.0-beta.23 — easier to use, and the squad from PlayCricket (2026-12-18)

- **Keep the raw camera footage** (Cameras, off by default). Records every camera's
  full-quality picture and sound for the whole of match day into `raw-footage\<date>` in
  the replay folder, in ten-minute files named by the time they started, with the
  scorer's ball-by-ball feed timed beside them (`scorer-feed.jsonl`): material for
  training on your own ground's pictures. The streams are copied, not re-encoded, so it's
  next to no work for the laptop, but two 4K cameras fill about 7 GB an hour; it stops
  itself under 20 GB free.
- **Fill the squad roster from PlayCricket.** Players & sponsors → Squad roster → **Fill from
  PlayCricket** lists everyone who's played for the club in the last year, most games first,
  with their teams; tick who to add. PlayCricket has no shirt numbers, so they go in as
  `? = Name`, and players who share a surname are marked: they still need a number.
- **Fixed: a fifty or hundred card could show after that batter was out**, when a wicket
  fell within seconds of the milestone. A wicket now drops a milestone card still waiting.
- The Players & sponsors tab's cards fit together, with no gap beside the squad roster.

Easier to use, from a human factors review of the panel, the setup page and the window:

- **Every setting saves itself** as you change it, with a small "Saved" beside it, and the
  top bar says Saved, Saving or Not saved. There's no Save button to forget: a switch that
  waited for one (Junior match among them) read as on while it wasn't. Only what changed is
  sent, so a page left open on a phone can't put back old values.
- **Once you're live, what you need during play comes first** on Match day (cameras, show
  on screen, breaks, stream quality); the before-the-match cards fold away.
- **Back to normal**, in the top bar: camera 1, the weather card down, any break ended.
- **The pre-match check sorts its warnings**: things to fix now, things only settled at the
  ground on the day, and optional extras you haven't set up (folded away). It's also the
  match-day checklist's first step, so there's one list to follow.
- **The window puts Start match day first**, with the check's summary under it.
- **Bigger text**: nothing under 12px (hints were 10-11px), and the longest hints rewritten
  shorter.
- **Plain words**: the camera card asks for the camera's address, not an "RTSP URL", with
  the names in OBS under Advanced; the status bar says the scorer's software and
  PlayCricket where it said PCS and Widget.
- **Setup marks what's required** and takes you to a field that's missing.
- Red is kept for trouble, and "Replay on centuries" is no longer a switch that wasn't one.

From running the real app as a new volunteer would:

- **Stopping match day while live ends the stream first** (ticked by default), with the
  backup recording. It used to say "Match day is over, thanks for streaming" while OBS
  carried on streaming the camera with no score. If OBS is still streaming or recording
  afterwards, the window says so and ends it with one button.
- **End the stream** in the control panel (the Live step, and the on-air card). There
  wasn't one.
- **ON AIR** in the pinned bar while streaming; the score line says "Score:", not "Live".
- **A practice match says so** (PRACTICE MATCH in the pinned bar), can't go live, keeps
  no replays or recording, plays under the club's own name, and asks no report question.
  No AI key, no report question either.
- Messages from buttons show at the bottom of the screen, wherever the page is scrolled.
- Demo mode asks first while live.
- The pre-match check: an empty scorer folder is a warning (it's fine when scoring by
  hand or with the scorer's laptop); the window leaves the scorer's feed out for a practice
  or a match scored by hand; the panel shows the server's check without a reload.
- Setup: phones and tablets can only be ticked with a club password; plainer words in the
  window's match-day log and setup.
- The Large scorebar size no longer claims to be easier to read on a phone: it's a tenth
  bigger, for a big screen across the room.

---

## v3.0.0-beta.22 — fixes from the game day, player sponsors and a clearer panel (2026-12-18)

From the game-day test at Millaton (2026-12-16): the mini PC, both cameras, the scorer's
laptop and the club's 4G line.

- **Fixed: OBS crashing during replays.** OBS 33 can crash when one media source plays
  clips of different picture sizes one after another (the stream dropping to 480p made the
  replay buffer save smaller clips). Each replay now goes into a fresh source when its size
  changes, with the old one's position, filters and volume, and the bottom rung of auto
  quality keeps 720p (it lowers the bitrate only). Camera 2's side-on clip plays in a
  source of its own (`SideClip`) for the same reason. On a portable OBS 33: 120 mixed-size
  replays re-made, no crash; the old way crashed within 10.
- **The REPLAY tag is back, and the replay has a new wipe.** The Overlay is now in the
  Replay scene too (OBS setup adds it), so the corner tag ("REPLAY · SIX · Smith 45*", or
  SIDE-ON for camera 2) shows for the whole replay, with the scorebar. The wipe in and
  out is in the club's colours and comes exactly as OBS cuts, covering the cut, instead of
  seconds early on the live picture.
- **The stream comes back after an internet outage.** A restart of ours that failed on a
  line still down is tried again until the line's back, and stopping the stream on purpose
  stops that. A line that's down no longer counts against the quality ladder.
- **An OBS crash is seen at once**: a new crash report means OBS is restarted, even with
  its window still on screen.
- **The scorer's laptop is found again** when its address changes mid-match.
- **Is NV Play using our template?** The scorer's laptop's window, and the Scoring tab,
  say so, and say how to choose it when it isn't.
- **Player sponsors.** "Sponsored by" and the sponsor's logo on each player's card, set
  in the new **Players & sponsors** tab; time on screen goes in the airtime report.
- **The player card at a wicket, a fifty or a hundred**: who's out, how and to whom, after
  the replay, until the new batter's card replaces it; and the batter at 50 and 100.
- **A clearer control panel.** Eight tabs: Match day, Scoring, Cameras & replays,
  Graphics, Players & sponsors, Pictures, YouTube & after, Setup. **Scoring** starts with
  one question, *where does the score come from?*, with numbered steps for the scorer's
  laptop. Setup's new **Stream quality** card sets the usual bitrate and picture size
  for every match.
- **Ready for the match?** The pre-match check now heads the Match day tab, and the
  match-day screen runs it by itself when it opens. Problems come first, each with what to
  do and a **Go there** button to the setting; the rest fold away.
- **Help for a slow line at the ground** — the thing most clubs will meet. The upload
  check says what a speed gets you and what to try, a new **Wifi or cable** check spots a
  laptop on wifi when the line has little to spare, and the new
  [SLOW_INTERNET.md](SLOW_INTERNET.md) goes through it all: what CricketStream does by
  itself, and what a club can do, cheapest first (a cable, keeping the wifi for the
  stream, the router's signal and aerial, trying 5G on a phone before buying anything).
- **The scorer's laptop shows how to choose the template in NV Play**, step by step with
  pictures, the exact file and a button to open its folder, until NV Play is seen using it.
- **Pre-match check:** a bitrate above what the line can carry is a warning, not an error,
  and an upload test on a different network to the match day's says so.

- **AI camera operator (beta): steadier on a real ground.** Frames are timed by when the
  camera took them, not when they arrived, so a camera on wifi that stalls and catches
  up no longer cuts to the batter early or misses the ball. A cloud, the camera changing
  its exposure, or shade moving across the outfield no longer stops it following a
  delivery. The camera dropping its stream, or a change to the delay, no longer makes it
  forget the bowlers' run-ups or which end they're bowling from, and a spinner back for
  a second spell is followed from their first ball.
- **AI camera operator (beta): watches the camera's small stream on more makes.** Find
  cameras now keeps the camera's own sub-stream, and Hikvision, Dahua, Amcrest, Tapo and
  Uniview addresses get theirs, like Reolink's. The card says if it's watching a
  full-size stream (heavy on the computer), the stream sends too few frames a second, or
  the picture is arriving in fits and starts.

## v3.0.0-beta.21 — badges from PlayCricket, and a better-looking clubhouse screen (2026-12-04)

- **Club badges from PlayCricket.** When today's match is fetched, a club with no badge yet gets the one from its PlayCricket site (from the match's public page: no key needed). **Get this season's badges from PlayCricket** in Pictures does every club in the season's fixtures at once. A badge already added is never replaced.
- **How it'll look:** every badge in Pictures has a strip showing it as the stream will (cut out, in a circle, at its own size), with a tip to click when it won't look its best.
- **The clubhouse screen wears the club's badge**: cut out in the top bar, big and faint behind everything, and above the clock while it sleeps. Its settings (⚙ → **Look**) choose the colours: Pavilion green, Club colours, Night or Light, and whether the big badge shows.
- **Fixed: the clubhouse screen's Raspberry Pi image had no browser** (betas 16 to 20). Raspberry Pi's newest desktop images, from 30 November, come without Chromium; the image is now built on the newest one that has it, and the build stops rather than make one without.

---

## v3.0.0-beta.20 — club badges, cut out (2026-12-04)

- Club badges are cut out of their background and trimmed (the server does it, the file is never changed), then shown bigger with no circle behind them; TV's batting badge fills its block. A badge that can't be cut out keeps the circle, and a dark one (a black wordmark) gets a light edge so it shows on a dark bar.
- TV, Modern, Neon and Scoreboard: the team blocks fade into the bar instead of standing out as boxes, and both sides' badges sit big and faint in the middle of the bar.
- The batting side's badge also appears on the four and six, the player cards, the fifty, the wicket and the scorecard, and both badges face each other on head to head.
- The Settings preview shows the club's own badge (from the PlayCricket club ID being typed), and the club bats in it, so the badge gets the big place.
- Awkward badges: a tiny one is shown no bigger than it is, a wide wordmark gets more width, neither is used for the big faint copies, and every badge is sent to OBS at 400 pixels at most. Uploading a badge in the Pictures tab now says when it won't look its best (too small, a wordmark, a background that can't be cut out, a heavily squeezed JPEG).
- **Ready-made scorebar colours in Settings.** Each colour now has a row of one-click
  swatches (your kit colour first, then black, white, navy, greens, maroon, red, gold and
  more), and the one in use wears a tick. **More colours…** opens the full picker for
  anything else. The browser's own picker has no OK button, so picking from it looked
  unfinished until you clicked away.
- **The four and six follow the scorebar colours too.** They kept every style's own
  colours: the band is now the pop-ups' colour, the number's tile the highlight, and the
  team's name, the six's arc, rays and sparks the highlight as it reads on the band.

---

## v3.0.0-beta.19 — colours in Settings (2026-12-04)

- **The scorebar colours have moved to Settings** (the setup page in CricketStream's
  window), under the styles, beside its full-size preview. They're saved in `config.ini`
  (`[Graphics] scorebar_colour`, `scorebar_highlight`) and read at the start of each match
  day. The control panel shows the colours saved, in its preview. A colour already picked in
  the panel is kept until Settings is next saved.
- **Full screen on the setup page's preview has a way back out.** In the app's window there's
  no browser bar saying "press Esc", and Esc did nothing, so the only way out was to close
  the app. Now there's an **Exit full screen** button, and Esc and a double-click work too.

---

## v3.0.0-beta.18 — your scorebar, your way (2026-12-04)

- **The scorebar comes in three sizes: small, medium and large.** Under **Graphics →
  Scorebar style**, with the preview. Every style keeps its proportions, and the graphics
  that sit on the bar move with it. Medium is the bar as it was. Large drops the small
  "This over" label to make room, and if a busy bar (a chase, long surnames) still wouldn't
  fit across the screen it eases back towards medium rather than run off the edge.
- **Scorebar colours.** Under **Graphics → Scorebar style**, pick the bar's colour and its
  highlight (the score, the striker's marker, the accents) over any style, or **Use our kit
  colour**. The pop-ups and the player card follow. Text is always kept readable: it's white
  or near-black, whichever reads on the bar, and a highlight that wouldn't show up as text
  is drawn in that instead. Left on **Style's own**, every style looks exactly as before.
- **Two new scorebar styles: Scoreboard and TV.** *Scoreboard* is the old ground
  scoreboard: dark green boards, cream painted lettering, the total and the batters' scores
  on black number tiles, and a lamp lit beside the striker. *TV* is a two-row broadcast bar:
  the batting side with its overs beneath, a big orange score, the two batters stacked with
  an arrow by the striker, and this over's balls under the bowler. In both, the team-name
  blocks keep your club colours, and the pop-up panels and the new batter's player card
  take on the style.
- **Long surnames no longer push the bowler off the scorebar.** Two long batters' names
  and a long bowler in a chase ran the bowler's name and figures off the right edge in
  the Block, Neon and Impact styles. Now, in any style and size, the names are cut short
  with "…" only as far as it takes to fit.
- **New in this version.** After an update the control panel lists what's new once, with a
  **Show me** link to each new setting, until someone presses **Got it**. A setting missing
  from `config.ini` has always just meant its default, so an update never broke anything,
  but a new feature that starts off was easy to miss.
- **The player card on a new batter has moved to the Graphics card.** It sat under AI
  Commentary, which said it needed an Anthropic key; it never did. A PlayCricket key adds
  the season stats and club appearances.
- **No "Control panel script error" banner on opening the panel.** The two badge pictures
  started with an empty address, which a browser reports as a failed load before the
  panel's script is ready for it.
- **Saving one setting no longer makes the server look for the scorer's laptop again.**
  Picking a badge, say, used to count as changing the scorer's laptop's address.

---

## v3.0.0-beta.17 — a phone as the camera (2026-12-03)

- **A phone (or any webcam) added in OBS by hand is looked after like CricketStream's own
  camera.** A club trying v3 streams from a phone through DroidCam. With no camera address
  in the Cameras card, the camera you've added in OBS's Main scene is now fitted to the
  screen (unless you've sized it yourself), kept below the scorebar (DroidCam's OBS plugin
  too), added to the Replay scene so the picture doesn't lag after a replay, and watched for
  a frozen picture, with a phone's own reasons (asleep, a call, lost wifi) when it's a
  phone. The checklist and pre-match check say what it's sending, and that 640x480 (free
  DroidCam) will look soft.
- **A stray line in `config.ini` can no longer change the setting above it.** A line with
  an `=` but no name (`= something`) was read as a nameless setting, and when CricketStream
  next saved the file it became part of the setting above. It's now refused, as the Python
  edition refused it. Found by new fuzz tests, which also try the scorer's file, player
  names in junior mode, the Host header and password checking with random input.

---

## v3.0.0-beta.16 — guides brought up to date (2026-12-03)

- **The guides match the app again:** seven scorebar styles (they said four), **Junior
  match** is on the **Match day** tab, the score troubleshooting points at **Settings**, and
  the getting-started guide says Claude Code needs a paid Claude plan.
- **A Python-edition `config.ini` keeps working, and a test now checks it:** every value a
  v2.12 config sets reaches the control panel, and its club password as typed still logs in.
- The SQLite and image libraries are updated (modernc.org/sqlite 1.63.0,
  golang.org/x/image 0.48.0).
- The README's code-signing policy names who commits and approves releases.

---

## v3.0.0-beta.15 — small fixes from the November review (2026-11-29)

- **The clubhouse screen no longer updates itself during a match after a wifi blip.** One
  missed contact with the laptop used to read as "match day isn't on"; the laptop's last
  word now counts for half an hour.
- **Starting by itself remembers a stopped match day through a restart of the app.** Stopping
  match day, then closing and reopening CricketStream before the match, no longer has it
  started again by itself.
- **OBS's replay folder is put back if the server stopped while the backup recording was
  starting.** Replays would otherwise have been saved among the match recordings, where
  nothing looks for them.
- Junior match mode no longer stops the scorebar for a player's name that starts with a dot
  (". Smith"), and the control panel's stream monitor no longer waits on the internet check.
- The WebSocket library is updated for a security advisory (GO-2026-6278: a weak random
  number for the mask on messages it sends, here only to OBS on this laptop).

---

## v3.0.0-beta.14 — the cameras on the clubhouse screen (2026-11-18)

- **The clubhouse screen lights the camera that's on air.** The Cameras tab's cut buttons
  show which camera is live, whoever cut to it: the screen, the control panel on a laptop or
  phone, or the automatic cut at the end of an over.
- **The cameras can be given their own names** ("Pavilion end"), with the screen's
  keyboard: when a found camera is added, or with **Rename the cameras** on the Cameras
  tab. Only the buttons change; OBS's own names for the cameras stay as they are.

---

## v3.0.0-beta.13 — the clubhouse screen follows the laptop (2026-11-18)

- **The clubhouse screen follows the laptop.** When the screen sees the streaming laptop on a
  newer version, it updates itself at the next quiet moment (match day not running, nobody
  touching it), so updating the laptop brings the screen along with nobody pressing
  anything. **Update the screen** on the laptop and **Check for an update** on the screen
  still do it straight away.
- **A screen that couldn't reach the internet when it checked tries again every 15 minutes**,
  instead of the next day. That's usually the check at start-up, when a Pi switched on at the
  plug is still joining the wifi.

---

## v3.0.0-beta.12 — clubs together on the Stats tab (2026-11-17)

- **Clubs together on the clubhouse screen's Stats tab.** The club buttons now add clubs
  together instead of choosing one: the club itself is on to start with, and a tap adds or
  takes away a former club (a merged club's records with Bridestowe's, say), so a player's
  whole record can be seen at once. One club is always on.
- **The stream is restarted only once the line has answered twice running**, 5 seconds
  apart, so a line that flickers up for a moment doesn't get a restart into nothing (a
  start that fails makes OBS stop trying by itself).
- **With OBS on another computer** (`manage_obs = no`), the internet dropping out is only
  reported: CricketStream doesn't record there or restart its stream, since it can't see
  that computer's folders or whether its OBS is signed in to YouTube.
- **The backup recording is stopped first when match day stops**, before anything else
  that could keep the server from finishing in time.

---

## v3.0.0-beta.11 — when the internet drops out (2026-11-17)

- **Back on air within seconds when the internet comes back.** When the line drops, OBS
  keeps trying to reconnect, but it waits half as long again after each try (up to 15
  minutes between tries), so after a ten-minute outage it could sit for another four or five
  minutes with the internet long since back. Now, once OBS has been reconnecting for 20
  seconds, CricketStream knocks on the stream's server every few seconds and restarts the
  stream the moment it answers. Never before: a restart with the line still down makes OBS
  give up. Not when OBS is signed in to YouTube ("Connect account"), where stopping the
  stream ends the broadcast: OBS is left to reconnect by itself there.
- **A backup recording of the whole match, on by default.** OBS now records the match on the
  streaming laptop as well as streaming it, so if the internet drops, nothing is lost: upload
  the missing part afterwards. It starts with the stream and stops two minutes after the
  stream's stopped (or when match day stops), into `match-recordings` inside the replay
  folder. In OBS's usual settings it shares the stream's encoding, so it costs disk space
  (1-3 GB an hour), not processing power. When the drive gets low (under 20 GB free), the
  oldest recordings go, never today's. Switch it off in **Match day → Stream quality**. The
  pre-match check has a new line for it: room in hours, and a ⚠ if OBS would record with an
  encoder of its own or as plain MP4 (lost whole if OBS crashes). Auto quality scaling
  carries on with it running: a step starts a new file.
- **The window says when the internet has dropped**, after 30 seconds, and when it's back;
  the control panel's stream card shows how long OBS has been reconnecting.
- **Off for rain and Drinks on the clubhouse screen.** The Get ready tab (behind the PIN)
  has two buttons for when the break didn't start by itself: the stream shows the break
  card, the scorecard, the season's stats and the best replays so far (and the rain radar
  for rain) until the next ball, or until the same button is pressed again. The control
  panel's Breaks card has a **Drinks** button too.
- **The fault test now drops the line for ten minutes, and flickers it** (5 seconds down,
  20 up, six times), and checks the backup recording grows throughout and never lands among
  the replays. Its line now refuses connections while it's down, as a dead line does.
- **The clubhouse screen updates itself after being switched on at the plug.** It checked
  for a new version once, the moment it started, and a Pi switched on at the wall starts
  before its wifi has joined: the check found no internet, said nothing, and the screen
  stayed on the old version (the club's Pi sat on beta 9 the morning after beta 10). It
  now keeps asking for up to a minute and a half while GitHub can't be reached, and writes
  what happened to `~/cricketstream/clubhouse.log` either way. A screen on beta 10 or
  earlier picks this up the first time it starts with the wifi already joined.
- **See and update the clubhouse screen's version from the laptop.** The screen now tells
  the laptop its version: the match-day screen's *Clubhouse screen* card shows it, and when
  it's behind there's **Update the screen**, which every screen that's on picks up within a
  few seconds (it updates and restarts itself). The pre-match check shows a ⚠ for a screen
  older than the laptop. On the screen itself, its settings have **Check for an update**,
  and a screen left on checks once a day by itself, only when match day isn't running and
  nobody has touched it for ten minutes.
- **Over summaries in the second innings.** The overlay remembered the last over it had
  summed up and never reset it at the change of innings, so the reply's overs up to the
  first innings' length all counted as already shown: no over summary, and none of what
  comes with it (the AI commentary line, partnership, run rate, win predictor). In a real
  match that's most of the chase. Found on a practice match; a new test plays a whole
  simulated match through the overlay's own code and checks both innings.
- **No "scorer's feed has gone quiet" after a practice match.** The practice's own feed
  counted as the scorer's, so two minutes after a rehearsal ended the window (and Discord,
  if it's set up) said the feed had gone quiet. A practice is now its own feed: nothing is
  said at either end of it, and the real feed is watched as usual afterwards.

---

## v3.0.0-beta.10 — drag to scroll on the clubhouse screen (2026-11-15)

- **Drag to scroll on the clubhouse screen.** The Stats tab's list (and every other long
  page on the screen) now scrolls by dragging a finger over it, with a flick carrying on.
  On the first real Pi the touch screen reached Chromium as a mouse, which can't scroll by
  dragging, so the only way down the list was the scroll bar. A drag never also opens the
  player it started on; a tap still does.

---

## v3.0.0-beta.9 — club stats, junior mode, and the security review (2026-11-15)

### The club's stats on the clubhouse screen

- **Club stats on the clubhouse screen.** A new **Stats** tab, on every screen and with
  the laptop off too: every player's record for the club from PlayCricket, as far back as
  it goes (games, runs, average, high score, wickets, best bowling, catches). Filter by
  club, including the clubs a merged club was formed from (before the merger), and by men's,
  ladies' and junior cricket; rank by games, runs, wickets or catches; find yourself with
  the screen's own letters and tap your name for your whole record. The laptop adds them
  up from the scorecards it already keeps for the club milestones, and the screen keeps its
  own copy, refreshed once a week when it finds match day running.
- **The club's own tabs.** A page of the club's own (a darts scorer, a quiz) can be a tab
  on the clubhouse screen: `extra_tabs` in the Pi's `clubhouse.ini`. It stays on the Pi and
  is never part of CricketStream. See CLUBHOUSE_SCREEN.md.

### New (2026-11-13)

Five additions from the same review's ideas. All but the sound and picture warning are off
until you switch them on.

- **Junior match mode.** One switch in the control panel (**Match setup → Junior match**),
  switched on by itself when today's fixture is an age-group side. Every player is shown by
  first name and the first letter of their surname (**Patrick E**) on the stream, the
  scorecard, the match page, the report and the video's chapters. Off while it's on: player
  cards and headshots, club records, season leaders, AI and spoken commentary, the AI
  camera check, and the automatic highlights upload (upload it yourself once it's been
  watched). Replays stay on. First names come from the squad roster and the teams entered
  on PlayCricket; a player in neither shows as initials (**T H**), never a surname, so add
  the squad to the roster. Check the switch before going live: a junior fixture whose name
  doesn't say so has to be switched on by hand.
- **Hold the graphics back to match the camera.** A camera's picture arrives a second or
  more late, so with a quick scorer the score could change before the ball was seen.
  **Cameras → Hold the graphics back** delays the scorebar and every graphic by the time
  you set (replays are cut that much later too). **Measure the camera's delay** puts a
  clock on the stream for a minute: hold a phone's clock up to the camera and the
  difference between the two in OBS is the number to enter. Leave it off unless you've
  seen the score beat the picture.
- **A warning when the stream goes silent or a camera freezes.** While on air,
  CricketStream listens to OBS's sound and looks at each camera every 15 seconds. No sound
  for 45 seconds (after there's been some), or a picture that's stopped changing, shows in
  the panel's health strip and the clubhouse screen's Health tab, and comes as a Windows
  notification and a Discord message. It only warns. On by default (**Stream → Warn about
  silence and a frozen picture**).
- **The chase at the end of each over.** In a chase the over summary leads with
  "Need 48 from 36 balls · 8.00 an over".
- **Start match day by itself.** On the app's home screen, **Start match day by itself N
  minutes before today's match** uses the start time on PlayCricket: OBS opens and the
  pre-match show goes up. Nothing goes live on YouTube until someone presses Go live. The
  laptop has to be on with CricketStream open.

### Security review (2026-11-11)

Fixes from an outside read of the code. None is known to have been used against a club.

- **Fixed: a device on the network could put script into the control panel.** With a club
  password set, a request with a made-up `X-Forwarded-For` header had that text shown, as
  HTML, in the panel's sign-in activity list; and in two-laptop mode a device answering as
  the scorer's laptop could do the same through a player's or team's name. Every value the
  panel and the scoring page show is now escaped, the header is believed only from the
  tunnel or the clubhouse link on the laptop itself, and finding the scorer's laptop needs
  the login.
- **Fixed: the sign-in lockout could be walked past, or turned on the operator.** A new
  made-up address per guess never reached five failures, and the operator's own address
  could be locked out by someone else. Thirty wrong passwords from any mix of addresses now
  also stop sign-ins for 5 minutes, except on the laptop itself.
- **Fixed: a web page open on the streaming laptop could reach a laptop with no password.**
  By pointing its own domain at the laptop (DNS rebinding) a page could change settings or
  press the checklist's buttons. The server now answers only to localhost, an IP address,
  the laptop's own name, Tailscale names and its own Cloudflare tunnel. **If you open the
  panel through your own domain or reverse proxy**, add the name to `[Network] extra_hosts`
  in `config.ini`.
- **Fixed: the PlayCricket key could appear in an error message.** When PlayCricket couldn't
  be reached, the error named the whole address, key included, on pages anyone on the
  network could read, in the log and in Discord alerts.
- **Fixed: other web sites could read the server, and empty the overlay's queue.** The
  score feed and replay queue that only the OBS overlay should read (`/live`, `/commands`)
  now answer only the overlay: on the laptop, or on the computer set as `obs_host`. Nothing
  is readable from another web site any more. `/pcs/debug`, `/logos/debug` and `/status`
  open in a browser on the laptop as before; from another device they need the login. A
  tool of your own that read `/live` should read `/live/view`.
- **Fixed: a signed-in user could overwrite any file through the highlights reel**, by
  naming where to save it. It's always saved in the replay folder now.
- **Fixed: another program on the laptop could ask the app's window for the "move to
  another laptop" file**, passwords and keys included.
- **The club password is no longer kept as typed.** `config.ini` now holds a hash of it (a
  line starting `pbkdf2-sha256$`), so a copy of the file, a backup or a "move to another
  laptop" file doesn't give away a password the club may use elsewhere. Nothing to do: an
  existing password is hashed the next time match day starts, and signing in is unchanged.
  **Forgotten the password?** Type a new one in `config.ini` in place of the hash and
  restart, or change it in Settings.
- **Settings saved from the panel are checked.** Only real settings are saved, and only
  with the right kind of value (text, a number, on/off); anything else is left out and
  named in the activity log.
- **A request that never finishes arriving is dropped** after 20 seconds (2 minutes for a
  picture), where it used to hold a connection open for as long as the sender liked.
- **The match page can't run script**, whatever a team or player is called: it's served
  with a policy that allows its own styles and pictures and nothing else.
- **OBS's password has no made-up default.** It was `CHANGE_ME`, which the panel showed as
  a saved password. An old one reads as blank.
- **Ready for signed releases:** once releases are signed, the updater accepts only a
  download signed by the project's own certificate, not just "the same as this copy".
- **One list of who may call what.** Every address the server answers is now in one table
  saying whether it's open, the overlay's, this laptop's or needs the login, checked before
  anything else, so a new feature can't be left open by mistake. A test holds the list of
  open ones.
- **Making the AI match report is no longer a plain link** (`GET`), which a browser can
  follow by itself: the panel's buttons work as before. A tool of your own that called
  `GET /report/generate` must `POST` to it.
- **Built with Go 1.27.4**, which fixes two faults in Go itself (one could crash the
  server). The build now checks for known vulnerabilities, and Dependabot watches the Go
  modules.
- **The build's own tools are fixed to exact versions.** Each GitHub Action the build and
  release use is named by its commit, so a changed tag can't alter a release. Four Go
  modules are also up to date (SQLite, the Anthropic client, `x/oauth2`, `x/sys`).

---

## v3.0.0-beta.8 — replays after the animation, fielding records (2026-11-09)

- **A four's or six's replay comes after its animation.** The replay's transition and banner used
  to come up on top of the FOUR / SIX animation, and a six could cut to the replay before its
  animation had finished. The clip is still saved at the same moment, so it shows the same
  footage; it just goes on air once the animation is over.
- **The scorebar between the innings shows the reply.** Until the reply's openers were named it
  showed the pre-match bar ("HOME — 0.0", P1). Now it's the chasing side at 0-0, P2, "Innings
  break" and what they need, in their colours.
- **Catches, stumpings and run outs in the club records.** Each player's fielding for the club
  now comes from the same PlayCricket scorecards as their runs and wickets, and a catch that
  takes one of ours to 50, 100 or 150 for the club gets a club milestone strap ("Karl Jones: 50
  catches for the club"). The live catch hasn't been tried on a real NV Play feed yet.
- **Fixed: the scorer's laptop could say it had stopped sharing a moment before it had.** Seen
  only as a test that failed now and then.

---

## v3.0.0-beta.7 — first ball and final result (2026-11-09)

- **Graphics clear for the first ball.** The pre-match show and the innings break now end when
  the scorer names the openers, not once the first ball is scored, and anything they still had
  queued is dropped. A first-ball boundary no longer happens under the graphics, or during a
  break clip. The finished innings' scorecard no longer comes back 4 seconds into the reply.
- **The end of the match has its graphics.** A side reaching its target with overs left used to
  get no post-match graphics. Now any finished chase shows the result ("Rival CC won by 6
  wickets", "Home CC won by 12 runs", "Match tied"), the innings summary and the final scorecard.
- **The innings summary is filled in on NV Play.** Top scorer, best bowling and extras now come
  from the scorecard.
- **Fixed: an old score after a practice match.** The scorer's old file looked new for 12 hours
  after a practice, so last match's score could go back on the scorebar.
- **Practice match names the openers before the first ball,** as a real scorer does, so it
  rehearses all of this, and a first-ball four gets its replay.

---

## v3.0.0-beta.6 — keeping relatives apart (2026-11-09)

- **Fixed: a relative's record on the player card.** A player whose surname matched a
  long-serving player's could be shown that player's appearances and get their club
  milestones, even when the squad roster gave their full name. Now a first name has to fit,
  and a bare surname is checked against today's XIs when they're known.
- **Relatives are harder to mix up.** "C Smith" no longer joins Charles Smith if a Chris Smith
  is on the club's team lists, and names like Sam and Samantha no longer count as one person.
- **Tell it who's who.** `[Club] same_players` in config.ini names players PlayCricket has
  under more than one name, and every name then finds the one record.

---

## v3.0.0-beta.5 — commentary, and staying on air (2026-11-09)

- **Club appearances on the player card.** A home batter's card now shows how many games
  they've played for the club, today's included and counted from every past PlayCricket
  scorecard of the club's sides. It says since when PlayCricket has the club's records, and
  it's left off when a name could be two people.
- **Merged clubs keep their history.** List the old clubs' PlayCricket IDs in config.ini
  (`[Club] former_ids`) and their scorecards count towards appearances and club milestones.
- **Club milestones count a player's whole record.** A player's spellings on old scorecards
  ("J Smith", "Dan" and "Daniel") now count as one person when they can only be one person.
  So some players who used to be left out now get straps, and a strap can come at a different
  point than it would have.
- **A new player card.** The new batter's card now takes the look of your scorebar style, in
  all seven, and is a compact plate rather than a band across the whole screen, so it covers
  less of the picture. The setup page can show it under **Player cards**.
- **A Health tab on the clubhouse screen.** How everything's getting on, worst first: the
  stream and its line, the scorer's feed, the graphics reaching OBS, OBS crashes, and the
  laptop slowing down. Then what the last pre-match check found, and the laptop's latest
  activity. The tab reads **Health ✗** when something's wrong.
- **Commentary from a phone.** A new **Commentary** tab on the clubhouse screen: turn it on,
  a QR code comes up, and whoever scans it can ask to commentate from their phone, with
  nothing to install. You choose who goes on air. Viewers see their name in the corner, and
  the ground's sound dips under their voice by itself. Volume and mute on both the screen
  and the phone. See CLUBHOUSE_SCREEN.md.
- **Match day no longer gives up on the server.** After three quick restarts it keeps trying
  once a minute until you stop match day. The window says what's happening, and the club's
  Discord hears once when it starts and once when the server's been back for 10 minutes. A
  replay on air when it happens is cut back to the live picture rather than left there.
  The clubhouse screen says so too (**The graphics have stopped**; a score-only screen
  says *The score is paused*). Before, it kept its tabs up with nothing behind them.
- **Fixed: OBS left on the replay.** If the server stopped mid-replay, OBS stayed on the
  Replay scene; it now cuts back after two checks with no replay meant to be on. The way
  back also retries, and says so if it fails.
- **Fixed: logged out after a crash.** With a club password set, a crash restart logged the
  clubhouse screen out for the rest of the match. A login now lasts the match day, and
  "log everyone out" holds through a crash.
- **Fixed: a server that never answered** was never replaced, which also blocked OBS's
  crash recovery. It's replaced after two minutes, and one failed relaunch no longer stops
  the restarts for good.
- **Fixed:** no "PCS output folder not set" warning before a practice match or scoring by
  hand, and closing the app no longer cuts off its own last reply.
- **Fixed: a burst of old graphics after the score came back.** When the overlay had been
  without a score for more than a minute (the server down, OBS frozen), the first score back
  played every four, six and wicket it had missed, one after another, with replays of
  footage that was long gone. Now the scorebar just catches up. A gap of under a minute
  still plays what it missed, as before.
- **A new win predictor underneath the same panel.** It now works through the match ball by
  ball from the current state, as WASP does, over a range of possible days, and what's
  happened so far says which day this looks like. It's more decisive than the old one once a
  chase is set. On 120 real chases, at the start of each, it was about as accurate as the old
  one. Checked again on 101 real club chases at every fall of wicket, it was too quick to
  write off a side that had lost early wickets, so it's now slower to decide: it matches or
  beats the old one at every stage of a chase, and is clearly better in the last third.
  It now knows how strong today's two sides are, from their games this season: a 1st XI top
  of the division batting against a side at the bottom starts well above 50%, not at it.
  On 484 Devon league matches, each predicted from only the games before it, that made the
  first innings's chances clearly better; a chase barely changes, as the target already
  says most of it. When the clubs have entered today's XIs on PlayCricket, it also knows
  whether a side is stronger or weaker with the bat than usual (three of its best away,
  say): a smaller gain, but the same way at every stage.
- **A scorecard you can watch.** With YouTube signed in, the match page lists each innings'
  wickets and milestones, each one a link to that moment in the match video, and the
  scorecard's fall of wickets links there too.
- **New four and six graphics.** Bigger, in the batting side's colours and each scorebar
  style's look: a four races across the outfield, a six goes up and over with a burst behind
  it. **Fixed:** the old one sat off-centre, and the replay's black transition, which starts on
  the same ball, covered it for most of its first second.

---

## v3.0.0-beta.4 — more from the ground (2026-11-01)

- **More from a second camera** (all optional, and nothing changes with one camera):
  - **Side-on wicket replays.** A wicket replays twice: camera 1 as before, then camera
    2's view of the same moment, captioned "Side-on". OBS only keeps what was on air, so
    CricketStream records camera 2 itself while this is on — it copies the camera's
    stream without re-encoding, next to no work for the laptop. Needs FFmpeg.
  - **Walking out and off.** After a wicket (once its replays are done), camera 2 while
    the new batter walks out; at the end of an innings, the teams walking off. Back to
    camera 1 after a time you set, or the moment the next ball's bowled.
  - **The over change** holds camera 2 for as long as you set (it was always 8 seconds),
    and never cuts back over a replay that started meanwhile.
  - The control panel calls the cameras **Camera 1** and **Camera 2** (the second needn't
    be at the bowler's end — a side-on camera at the pavilion works well).
- **Rain radar.** In a rain delay, the stream shows the last hour of rain around the
  ground as a moving radar picture, with the ground marked and when it should be dry
  ("Dry by about 15:40") — so viewers can see for themselves whether there'll be more
  cricket. Before play, or at a break, it shows too when rain's forecast; and while play's
  on, a strap gives half an hour's warning ("Rain approaching — likely around 15:20").
  Free services, no key: RainViewer's radar on an OpenStreetMap map, and Open-Meteo's
  15-minute rain forecast. Control panel → On-screen extras → **Rain radar**.
- **Club milestones.** A strap at the top of the stream when a home player passes 500,
  1,000, 1,500… runs or 50, 100… wickets for the club, or makes a first fifty, a hundred
  ("3rd hundred for the club") or a five-for for the club — and a chapter on the match
  video. The records are added up from every past PlayCricket scorecard of the club's
  sides, as far back as PlayCricket has them (the strap says since when); the first build
  takes a few minutes in the background and is cached after. Today's match never counts
  towards it, and a player whose name could be two people (two accounts, or two P Smiths)
  is left out rather than risk a wrong claim. Control panel → On-screen extras →
  **Club milestones**; `/club/career?name=SMITH` shows what a name resolves to.
- **A thumbnail on the match video.** After the stream, the YouTube video's thumbnail
  becomes both clubs' badges, the teams, the date and the result, in the club's colours —
  so the channel isn't a row of identical camera shots. YouTube allows custom thumbnails
  only on a verified channel (youtube.com/verify, once).
- **A highlights video by the evening.** Once the match has a result and the stream has
  ended, the match's replays go up to YouTube as a separate video — captioned, a chapter
  for each, a link to the full match, its own thumbnail, and the same privacy as the match
  video. Once per match; needs FFmpeg and at least three replays. Control panel → YouTube:
  **Preview the thumbnail**, **Set it on the video now**, **Upload the highlights now**,
  and a switch for each.
- **Season leaders.** The home club's top three run-scorers and wicket-takers this season
  (with their averages), from the PlayCricket scorecards the season stats already load —
  in the pre-match show and the break show. Control panel → On-screen extras →
  **Season leaders** turns it off.
- **A practice match from the start.** "How is today's match being scored?" (the app's
  home screen, and the console's match day) has a third answer, **A practice match**: match
  day starts as usual and a 2-over made-up match plays through OBS by itself. The practice
  is now paced like real cricket (15s a ball, plus each replay's own time after a boundary
  or wicket, and time for the end-of-over graphics), so replays finish before the next ball.
- **A QR code for the scorer's phone.** Match day started for manual scoring shows the
  scoring page's QR code once, in the control panel and on the clubhouse screen; the
  panel's **Scoring link** and the screen's **Get ready → Scoring link** bring it back.
- **The clubhouse screen updates itself.** Started at boot, it asks for a newer release
  before the screen opens and installs it into `~/cricketstream` (the download checked
  against GitHub's SHA-256 for it, and run once to confirm its version), then restarts.
  Releases only; a beta follows betas. `[Screen] auto_update = no` turns it off.
- **Fixed:** with manual scoring, the first ball could take up to 20 seconds to reach the
  scorebar (the overlay checked slowly until the match was set up).
- **Fixed:** finishing from the clubhouse screen (or **Stop and close**) left OBS's update
  check switched off until the next match.
- The Mac setup guide shows each step of pointing PCS Pro's scoreboard output at the
  shared folder, with screenshots.

## v3.0.0-beta.3 — a show around the cricket (2026-10-31)

- **The break show, and drinks that work.** Drinks never really showed: the weather card
  came up after the drinks over and went again a poll later, because NV Play leaves the
  finished over's balls in its ticker and that read as play restarting. Breaks now end at
  the first ball after, counted from the overs. During drinks, the innings break, or a
  break started from the control panel (**Breaks → Rain delay / Break in play**), the
  stream shows a break card ("Drinks · Home CC 96/2 after 20 overs", or at the innings
  break what the reply needs), the scorecard and the weather — and replays the match's best
  moments so far (wickets, fifties, sixes, fours) through the Replay scene, captioned.
- **A pre-match show.** Go live before play and the stream has something on it: a
  countdown to the start ("Play starts at 13:00 · in 25 min", and "Starts in 25 min" in
  the scorebar), the head to head with today's opposition, both teams' XIs as entered on
  PlayCricket (captain and keeper marked), and the ground's weather in the corner until
  the first ball — alongside the competition, umpires, season form and league table it
  already showed. The start time comes from today's PlayCricket fixture.
- **Head to head.** Control panel → On-screen extras → **Show head-to-head**: the record
  of today's two teams over their last five meetings (in the last six seasons) and how the
  last one went — both totals, top scorers and best bowlers — from PlayCricket. It's today's
  TEAMS (our 1st XI v their 1st XI), not any two sides of the clubs.
- **Fixed: the league table graphic had no background.** It sat in the bottom-left corner
  over the camera picture; it's now the full-screen panel the other pre-match graphics are.
- **Chapters on the match video.** After the stream ends, the YouTube video's description
  gets a chapter for each innings, wicket, fifty, hundred and five-for (starting a few
  seconds before the scorer entered it, so it opens on the ball itself), and YouTube shows
  them on the video's timeline. The club's own description is kept. Control panel →
  YouTube: **Preview the chapters** / **Add them to the video now**, and a switch to turn
  it off.
- **A ready-made Raspberry Pi image for the clubhouse screen.** Releases now include
  `CricketStream-clubhouse-pi.img.xz`: Raspberry Pi OS with the screen built in. Flash it
  with Raspberry Pi Imager (setting the username and wifi there) and the Pi boots
  straight to pairing — no terminal. See
  [CLUBHOUSE_SCREEN.md](CLUBHOUSE_SCREEN.md#2-the-pi).
- **Pair a clubhouse screen without typing.** Press **Pair from the laptop** on the screen:
  it shows a three-digit code, the laptop's Clubhouse card shows the same code, and one
  press there (**Match-day screen** or **Score-only screen**) pairs it. Typing the key
  still works.
- **Alerts on Discord.** Paste a Discord webhook into **Settings → Alerts on Discord** and
  the match-day alerts go to that channel too — the scorer's feed going quiet, OBS
  crashing, the server restarting — so whoever's at the ground hears about them on their
  phone. **Send a test** tries it there and then, and the pre-match check checks the
  webhook is still there. Messages can't ping anyone, and the link is kept with the club's
  other keys (it only goes into the club file if you include the keys).
- **A new alert: the stream has stopped.** When the stream has been off for a minute and a
  half after going live (longer than a quality step's restart), and again when it's back.
- **Score-only clubhouse screens.** A clubhouse screen can now show the score with no
  buttons at all — for the bar's TV, the pavilion or the scorebox. Tick **Let score-only
  screens show the score** on the laptop's Clubhouse screen card and pair the screen with
  the second key it shows. It shows the score, scorecard, overs, league table and the
  stream picture, and the laptop refuses anything else from that key. See
  [CLUBHOUSE_SCREEN.md](CLUBHOUSE_SCREEN.md#score-only-screens).

## v3.0.0-beta.2 — auto quality that works, and recovery (2026-10-30)

- **Fixed: stream quality steps never changed the quality on match day.** OBS only reads
  the bitrate when it builds the encoder, and it only builds it when nothing is using it.
  The replay buffer shares the stream's encoder and runs all match day, so a step (down,
  up, or *Restore full quality*) restarted the stream and changed nothing: measured on a
  real OBS 33, set to 2000 or 4000 kbps it went on sending the 6000 it started with. A
  step now stops the replay buffer too (a replay in those few seconds is skipped) and
  starts it again after the stream. While OBS is recording, a step is refused with the
  reason, since the recording would have to be split. The old `quality-test` tool missed
  this because it checked the stream survived, not what it sent.
- **The Stream quality card shows what OBS is really sending**, next to what it's set to,
  and warns if OBS keeps sending well over the setting for a minute: either the setting
  hasn't reached the encoder, or the picture is too detailed for H.264 at that bitrate
  (NVENC sent 3x its constant bitrate on an animated test page that even x264 needed
  13 Mbps for at its coarsest; camera footage and heavy grain held their bitrate). The
  same warning goes in the Activity log. `cricketstream
  quality-test` now judges each step by what OBS sends afterwards, not by what the
  server says it set.
- **At the lowest quality step the stream also drops to 480p.** At 1400 kbps 720p breaks
  up into blocks; 480p at that bitrate is a clean picture. Stepping up brings back the
  club's own resolution. A club already streaming at 480p or below is left alone.
- **The pre-match check has an Auto quality line.** It suggests switching auto quality
  scaling on when the last upload test leaves little room over the stream's bitrate, and
  warns if it's on while OBS is signed in to YouTube with "Connect account". In that mode
  a quality step stops the stream, which ends the broadcast; stream with a stream key
  instead. (That's also why auto quality stays off by default.)
- **Fixed: after a server restart mid-match, a stepped-down stream stayed down all day.**
  The ladder's place was kept only in memory, and the server is restarted after a crash
  or a freeze. A new one took the reduced bitrate (and 480p) for the full quality, so auto
  quality had nothing to climb back to and *Restore full quality* "restored" the reduced
  bitrate. The place is now kept in the match state, and a restarted server picks it up
  while OBS is still where the ladder left it. If someone changes the bitrate in OBS
  while it's stepped down, the ladder starts again from that bitrate instead of "stepping
  up" below it. And the health strip no longer shows a step down as red "left over from a
  previous match": it says the quality ladder did it.
- **Fixed: a quality step could leave the stream down while saying it had restarted.** If
  OBS refused the new bitrate, the stream was restarted with a single try, reported
  "restarted" whatever OBS said, and stayed down for the rest of the day when that one try
  was refused. Every path that stops the stream now retries the restart, checks it stayed
  up, and says plainly when you need to press Start Streaming.
- **Fixed: on a congested line a step down could restart the stream for nothing, again
  and again.** Stopping a stream on a slow line takes a while, as OBS flushes its backlog
  (over 30 seconds measured), and a step down happens exactly then. The step gave up after
  10 seconds and restarted at the old quality, then tried again on the next check; a stop
  that finished later left the stream down. A stop is now waited out (up to a minute) and
  the change made.
- **Auto quality scaling now steps back up.** It used to only step down: one bad patch
  early on and the stream stayed at a third of its quality for the rest of the day unless
  someone pressed *Restore full quality* (which jumps straight to 100%, more than a weak
  line can take). Now, with *Auto quality scaling* on, it climbs one step at a time once
  the line has been clean for 10 minutes and is really carrying the current bitrate, and
  only early in the gap between overs or in the first minutes of a pause (each step
  restarts the stream for a few seconds: never as a ball is bowled, or while a replay
  is showing). A step up the
  line can't take is undone within about a minute, and the wait before the next try
  doubles, up to two hours. The panel's Stream quality card shows what it's waiting for.
  All of this is stress-tested: whole match days simulated on many kinds of line, OBS
  refusing requests at random, an operator pressing the buttons — and on a real OBS on a
  throttled line (`internal/integration`, opt-in).
- **Fixed: a server that froze stayed frozen.** The launcher restarted a server that
  crashed, but one still running and no longer answering (stuck, say) never exited: no
  graphics or replays for the rest of the match. Once it has answered, four missed checks
  in a row (20 seconds apart) get it restarted. Measured on a VM: a frozen server was
  replaced and answering again in under two minutes. And crashes hours apart no longer
  add up to the restart limit: a server that ran ten minutes before it died was working.
- **Fixed: last match's score could go on air before the scorer started.** NV Play's file
  stays in its folder between matches. It was read whatever its age, so yesterday's final
  score went on the scorebar and into today's ball log, scorecard and match report. A file
  unchanged for 12 hours is now neither shown nor recorded until the scorer writes to it.
  The first write the server sees counts, whatever the scorer's laptop clock says (a clock
  a day out must not hide the whole match).
- **Fixed: a replay with OBS's replay buffer stopped cut to the previous clip.** The replay
  scene showed the last clip saved (or nothing), on air. Now no cut is made, the buffer is
  started for the next replay, and the Activity log says so. A slow disk gets up to ten
  seconds to write the clip, and only a clip written since the replay was asked for is used.
- **Fixed: an OBS crash-reopen that was slow to answer was taken for a normal close.** The
  guard then stopped watching, and a match that was on air stayed off. It now keeps
  trying until the reopened OBS answers, then puts the scene and the stream back, asking
  OBS to start streaming again over the next few checks before handing over to a person.
- OBS's Overlay source now points at `http://127.0.0.1:5000/overlay` instead of
  `localhost`. On a Mac, `localhost` can resolve to IPv6 first, where AirPlay Receiver
  answers on port 5000: no scorebar, while every check said the server was fine. Existing
  installs are switched over by OBS setup on the next match day.
- Fixed: **no scorebar on air after a fresh match-day start.** The launcher opens OBS
  before the server, so OBS's Overlay source loaded while nothing was listening, showed an
  error page and never tried again — no graphics, and nothing reached the ball database,
  the scorecard or the match report (the Python edition did the same). The server now
  notices when OBS is open but the overlay hasn't asked for the score in 30 seconds and
  reloads it (at most three times; then it says to check the Overlay's URL). `/health`
  shows it under `overlay`. Found end to end on a fresh Windows VM.
- **Clubhouse screen (optional).** A touch screen in the clubhouse — a Raspberry Pi running
  `cricketstream clubhouse` — that switches the streaming laptop on with Wake-on-LAN,
  starts match day, shows the match-day checklist with **Go live**, sets the YouTube title
  and privacy, finds and adds cameras and cuts between two, shows the score large enough
  to read across the bar with a picture of the stream in the corner (tap for full screen:
  YouTube's own player), and at the end stops the stream, ends match day, closes OBS and
  switches the laptop off — a minute's countdown, with **Keep it on**. A PIN locks the
  controls; the score and the stream stay on show. The launcher's questions (the match
  report, a leftover hand-scoring session) come up on the screen as well as the laptop.
  Off unless switched on from the laptop's match-day screen (*Clubhouse screen*), which
  also shows the pairing key, whether a screen has been in touch, and whether the laptop
  has the network cable a wake needs. The screen reaches only the match-day buttons and
  reads, on an allowlist, with the laptop's own login — never Settings or the club's keys.
  Setup: [`CLUBHOUSE_SCREEN.md`](CLUBHOUSE_SCREEN.md), with an installer for the Pi
  (`scripts/clubhouse/install-pi.sh`). Releases now include `CricketStream-linux-arm64`.
- New server routes for it, login-gated: `GET /preview.jpg` (what's on air, small, at most
  one OBS screenshot every 1.5s however many ask), `GET /youtube/live` (the live
  broadcast's video id, cached), and the checklist action `stop_stream`.
- **Scorecard, Overs and Table on the clubhouse screen.** Beside the big score: both
  innings' batters, bowlers and fall of wickets (the scorer's own figures, the same the
  result card uses), the last six overs ball by ball, and the league table with the club's
  row picked out. Public like the score — no PIN — and back to the score after a minute and
  a half untouched. New read-only route `GET /match/scorecard`; `/league/table` also gives
  the whole table (`rows`, `home_index`) alongside what the overlay uses.
- **Test the camera cut** (control panel, next to *Automatic cut at over boundary*): before
  a match with two cameras, it checks both are in every scene (Main, the bowler's end,
  Replay — a camera missing from one reconnects at each cut and drifts behind the score),
  cuts to the bowler's end and back exactly as the automatic cut does, and watches both
  pictures the whole way. It won't run while the stream is live, and always puts OBS back
  on the scene it was showing.
- **The pre-match check says whether the clubhouse screen can switch the laptop on**:
  a network cable in, Windows letting the port wake it, Fast Startup off, automatic
  sign-in, CricketStream opening at sign-in — and when the screen last did it, and how
  long the laptop took to answer (the screen reports each wake that works). ⚠ until it
  has worked once; never ✗, since a laptop on wifi at home days before isn't wrong.
- Fixed: a VirtualBox (or other virtual) network adapter counted as the laptop's network
  cable — Windows calls VirtualBox's "Ethernet 3" — so the Clubhouse card said a cable was
  in when it wasn't, and pairing gave the screen a card no wake can reach. Windows'
  adapter description is checked too, and a card with a made-up address is never counted
  as wired.
- **The CPU warning works on Windows.** The control panel's health bar (now **CPU**, was
  *Mac*) and the watchdog say when Windows is holding the laptop's CPU back — its
  "% Performance Limit" below 95% — which happens when it's too hot, and also when it's
  come off its charger, so the warning says to check the charger first. Read straight from
  Windows' performance counters every few seconds at most; no admin rights needed.

---

## v3.0.0-beta.1 — the Go edition (2026-10-18)

CricketStream rewritten in Go as a single app. Everything the overlay, control panel and
scoring page do is unchanged; what changed is how it's installed and run.

- **Pictures tab** in the control panel: club badges (ours, today's opposition, any club by
  ID), player photos (with the squad roster's players who still need one), sponsor logos
  and match photos (per team) are added, previewed, renamed and removed there — from the
  laptop or a phone. No folders to find, no files to rename.
- **Update now** (Windows): when a newer release is out, the window downloads it, checks
  it — the release's published checksum, Windows' own signature check, signed by the same
  publisher as the copy running, and the version inside the file — swaps it in and
  restarts. Settings and pictures stay; anything wrong leaves the old copy as it was.
- **Find cameras on this network** (Setup → Cameras): IP cameras answer ONVIF discovery;
  pick one, give its login, and its stream address is asked of the camera itself (or the
  usual one for its make) and saved — the password never comes back to the browser.
  `cricketstream cameras` lists them from a terminal.
- **OBS missing?** The match-day screen says so before match day and installs it with
  Windows' own installer (winget, OBS's official package), or links to obsproject.com.
- **Pairing code** on the scorer's laptop (K8Q2-7WMX): typed into the panel, it connects
  where the automatic search is blocked (guest wifi, some club routers). It's the address
  in a form that's easy to read out, with a check character that catches any typo.
- **Move to another laptop / back up:** Settings → Export settings makes one file with the
  setup answers, the panel's settings, the squad and every picture; Import settings (also
  on the first screen of a new laptop) applies it. Passwords and keys only if ticked; each
  laptop keeps its own OBS password and folders; the old settings are backed up first.
- **Pre-match check on the match-day screen**, before match day starts: every login and
  connection tried for real, with what to fix.
- **Three new scorebar styles, with new type.** *Franchise* (royal purple and gold, a
  gold score plate, condensed capitals — the big-league T20 look), *Neon* (a black bar, a
  glowing lime score, outlined ball markers that light up for a four, a six or a wicket —
  for evening matches) and *Block* (flat colour blocks and heavy type; the striker's whole
  block turns black). Franchise is set in Barlow Condensed, which the app now serves to the
  overlay itself (`/fonts/`), so it looks the same on every laptop; Neon uses Windows'
  Bahnschrift and Block Segoe UI Black, each falling back to Barlow Condensed or Arial
  Black elsewhere. Each is the whole look, not just the bar: the wicket and milestone
  straps, the over summary, partnership and win predictor, the scorecard, player cards and
  the boundary flash take on the same type, colours and corners. Pick one under Graphics →
  Scorebar style (live preview), or in setup. `go run ./scripts/renderscorebar -panels`
  renders the panels for each style.
- **Closing CricketStream closes everything it started.** The window's X (or the icon's
  Close) now stops match day *and* closes CricketStream in one go, after the match report
  question; a "Close OBS too" box does OBS as well — never while it's streaming or
  recording (the replay buffer is stopped first, since OBS otherwise asks "exit anyway?").
  The Stop buttons still only stop match day.
- **The control panel's header** shows the club: its badge (the one the scorebar uses),
  its name, and CricketStream above, on a panel washed with the club's colour.
- **Tiles in your own order.** Drag a tile by the grip in its title (it appears on hover)
  to put each tab's tiles in the order you like; kept on that computer, with "Reset tile
  layout" at the bottom of Setup. Phones keep the standard layout.
- **Fixed: "Test replay now"** cut straight to the replay without the "Instant REPLAY"
  screen and the club's motto. It now goes through the overlay, exactly like a real one.
- **Fixed: no badge for an opposition without a club ID** (no fixture fetched). Its badge
  can be uploaded by team name in Pictures, and the scorebar finds it by name. "Add
  badge…" asks for the club ID before opening the file picker, not after.
- **Fixed: an unscannable QR code** in the start-up log (each row of the text QR became
  its own line in the window). The log now points to the panel's "This machine" button,
  which shows a real one.
- **Quieter Security log.** A control panel left open in another tab from before
  CricketStream restarted retried every few seconds with its old login, filling the log
  with rejections. It now stops after the first and asks to sign in again, and the
  Security view groups repeats ("Rejected ×12") and says where they usually come from.
- **An icon by the clock, and notifications** (Windows): CricketStream stays reachable
  when its window is behind OBS — click for the window, right-click for the activity log,
  the control panel or Close. A Windows notification when something needs someone: the
  scorer's feed gone quiet mid-match (once, and once more when it's back — a tea break is
  two, not forty), OBS crashing and being reopened, the server restarting, the streaming
  laptop no longer collecting the score (on the scorer's laptop), a new version. Each goes
  in the activity log too, and none pops up during Windows' do-not-disturb.
- **Signed Windows builds.** Code signing by SignPath Foundation, built and signed only by
  the repository's release workflow, each signing approved by hand; the release checks
  both signatures and runs the signed build before publishing. The README has the code
  signing policy, a privacy statement (every service the app talks to, and when) and what
  it changes on the computer and how to remove it.
- **Security: requests saying `Origin: null` are refused.** The cross-site check let
  through a request whose Origin or Referer named no host — which is what a sandboxed
  iframe or a `file://` page sends — so any web page could post to the panel (when no club
  password is set) or the setup page. Now only this server's own pages and clients that
  send no Origin at all (curl, scripts on the laptop) get through. The Python edition has
  the same check.
- **Pre-releases.** v3 ships as `-beta.N` pre-releases until it has had real matches, so
  neither edition's update check offers a beta; the update check now knows a release is
  newer than its own betas (it used to read `3.0.0-beta.1` as 3.0.0.1).
- **Phones and tablets need a club password** everywhere, not just in the server: setup
  only records it with one, and the match-day screen explains why it's unavailable.

- **Its own window.** Double-clicked, CricketStream opens a window (no console window, no
  browser tabs): **which computer is this?** — the streaming laptop or the scorer's laptop
  — then the setup questions for that one, then its job, without a restart. The streaming
  laptop gets a match-day screen (who uses the panel today, how the match is scored,
  **Start match day**), the steps ticking off as they happen, and the control panel in the
  same window, already logged in, with **Activity** and **Stop** buttons. The scorer's
  laptop shows whether NV Play is writing, whether the streaming laptop is collecting it,
  and its own address, with **Browse…** for NV Play's folder. Questions come up in the
  window, closing it asks before stopping anything, a second double-click brings the open
  window forward, and everything it does is in **Activity** and `logs/`. The window is
  titled with the club (or "Scorer's laptop"), opens where it was left, and shows a line
  with a download link when a newer release is out. On a Mac the same screens open in the
  browser for now.

- **One download, nothing to install.** `CricketStream.exe` (Windows x64 or Arm),
  `CricketStream-mac.zip` (one universal binary for Apple Silicon and Intel) or
  `CricketStream-linux`. No Python, no packages, no installer, no project folder. Every
  page, font and the NV Play scoreboard template are built in; a file of the same name
  beside the app overrides the built-in copy, so panel edits still show on refresh.
- **The same file on every machine.** The scorer's laptop (agent) and the bridge machine
  run the same download — the separate `CricketStreamScorerAgent.exe` and the copy-a-script
  setup for the bridge are gone. A folder dropped onto the app starts the agent on it.
- **Settings page.** Everything setup asked, from the control panel (Setup → Open
  settings), behind the club password. Saved changes reach the overlay at once.
- **See your stream before you save.** The setup and settings pages show the real overlay
  at full size over a drawn ground (or a photo of your ground), in the name, colours and
  scorebar style being typed, with buttons to play the wicket card, four, six, end of
  over, fifty and partnership graphics.
- **Check buttons** try the PlayCricket key and club ID, the AI key and the NV Play folder
  on the spot. Saved keys show as "Saved" and can be removed.
- **Practice match** in the control panel: a simulated match through the real overlay,
  with the score source put back and every trace removed afterwards.
- **Your files** on the settings page opens the badges, player photos, sponsor logos,
  match photos and replays folders.
- **Desktop shortcut** (Windows), offered by setup.
- **The control panel opens by itself** once match day is up, and double-clicking
  CricketStream again while it's running brings the panel back instead of starting a
  second copy.
- **Setup in the browser.** The first run opens a setup page: what this computer is for,
  club details with a colour picker, scorebar style with a live preview, PlayCricket, OBS
  replay folder, stream key, AI key, control-panel password. `cricketstream setup` reopens
  it with the answers filled in; secrets left blank are kept.
- **Your data lives beside the app**, so one folder is the whole install and the whole
  backup.
- **Every tool is a subcommand:** `server`, `agent`, `bridge`, `simulate`, `obs-setup`,
  `telemetry`, `camera-encoder`, `refresh-cam`, `quality-test` (`cricketstream help`).
- **`CRICKETSTREAM_PORT`** moves the server off port 5000 consistently (server, launcher,
  OBS overlay source, simulator, tools) — for a Mac whose AirPlay Receiver can't be
  switched off.
- The Windows app carries the CricketStream icon and version information.
- Ported tests run on Windows, macOS and Linux in CI (with the race detector on Linux),
  and differential tests check the port's output against the Python original byte for
  byte. An opt-in end-to-end test drives a real (portable) OBS.

---

## v2.12 — 2026-10-02

- **New: automatic match page.** About a minute after the stream ends, CricketStream builds
  a one-page match report to share: the result, the result card, the AI match report, a
  runs-by-over chart, both scorecards and fall of wickets (from the scorer's own figures),
  a "Watch the full stream" link to today's YouTube video, and the sponsors. It's a single
  self-contained HTML file in `match_pages/` (no outside links needed), ready for the club
  website or a WhatsApp group; After the match → **Match page** rebuilds or opens it.

- **New (optional): spoken commentary.** Graphics → AI commentary → **Speak the end-of-over
  commentary** reads each end-of-over line aloud on the stream, in the computer's own voice
  (British English where available — Microsoft Hazel on Windows, Daniel on a Mac). Free and
  offline. Off by default: the voices are serviceable, not broadcast quality. OBS setup now
  routes the overlay's audio into the stream ("Control audio via OBS").
- **New: live win predictor.** After each over, a Win Predictor panel shows both teams'
  chances (and "Need 26 off 24 balls" in a chase, or the projected score in the first
  innings). It's built from how *this season's* matches have actually gone — the PlayCricket
  scorecards the season stats already download, using the match's own format (40-over,
  50-over…) when there are enough games of it — and a DLS-style model of how much batting
  is left (balls and wickets). Backtested on this season's 64 completed matches: the start-
  of-chase favourite won 66% of the time; it's weakest in 50-over games. Graphics → Win
  predictor turns it off.
- **New: AI camera spotter.** Match day → Cameras → **AI camera spotter**. While the stream
  is live, Claude Haiku looks at each camera every few minutes (5 by default) and warns —
  in the Cameras card and with a red camera badge in the panel's top bar — about a fogged,
  wet or dirty lens, a knocked camera, glare, a picture that's too dark or blocked, or a
  black/test picture. A frozen picture is caught without AI. Off by default because it uses
  the club's AI credit: about 10–15p for a 5-hour match. "Check cameras now" tries it any
  time. Tested on fogged and tilted match photos (both caught) and a normal one (no alarm).
- **New: social clips.** After the match, After the match → **Make social clips** turns
  every wicket, six, four and milestone replay into a vertical video for YouTube Shorts,
  Instagram Reels and TikTok: the replay (with the scorebar) in the middle, a big headline
  ("SIX!"), a line about the moment, the club badge and your handle — plus a caption ready
  to paste, written by Claude Haiku (under 1p a match; without an AI key the replay's own
  tag is used). Download each from the panel, phone included. Made after the match on
  purpose: encoding video while streaming would compete with OBS. Needs FFmpeg.
- **Fixed (found in a full code review):**
  - A boundary on the last ball of an over could be replayed twice, and the next over's
    first-ball boundary then missed. When NV Play does show an over's final ball on the
    write that completes it (it usually doesn't), the overlay read the whole over as new.
  - A wicket on the last ball of an over was counted towards the NEXT bowler's hat-trick
    (and could miss the real one) when NV Play kept showing the over without it — its
    usual behaviour. It's now credited on that write, to the bowler who bowled it.
  - The result line in captions said the first five letters of the club name ("BRIDE
    WIN…") instead of the abbreviation set in the panel.
  - Two-laptop mode: replay clips were captioned without the batter or score, so the
    highlights reel and social clips lost them.
  - The match page no longer builds (and spends an AI report) when the stream drops for a
    moment mid-match, such as a quality step-down's restart.
  - "Copy caption" on social clips no longer shows the red error banner on a phone
    using the panel over the club wifi.

## v2.11 — 2026-10-02

- **New: pre-match check.** Control panel → Setup → **Run pre-match check**, meant for a
  few days before a match. It tries every login and connection for real — YouTube (and
  that it's signed in to the club's channel), the PlayCricket key, the AI key, OBS, the
  scorer feed and the disk space for replays — all at once, and answers ✓ / ⚠ / ✗ with
  what to do. Nothing is changed. Built after a YouTube login on a club laptop turned out
  to have expired with no sign until it was needed. It also checks:
  - **a quality downshift left in OBS** from a previous match (it bit twice last season),
    read from OBS's settings file so it works days before with OBS closed;
  - **the YouTube login's age** — a warning before a Testing-mode login's 7 days run out;
  - **the cameras** answer on the network (⚠, not ✗, away from the ground);
  - **players sharing a surname** whose season stats won't show until the Squad Roster
    has their shirt numbers;
  - **today's fixture** on PlayCricket and **the opposition's badge**;
  - **upload speed** against the stream bitrate, and how old that test is;
  - **a newer version** on GitHub;
  - **the scorer's laptop or NV Play bridge**, for two-laptop setups.
  The server also runs it by itself shortly after starting and every 6 hours; a red
  "✗ N problems" badge appears in the panel's pinned bar when anything needs fixing.
- **The camera buttons are in the panel's pinned bar.** Wide and Bowler-end now sit next to
  Save on every tab (when a bowler-end camera is set up), instead of only in a card below
  the fold on the Match day tab. Cutting cameras is the most frequent thing an operator
  does during play.

## v2.10 — 2026-10-02

- **Fixed: an expired YouTube login now says so.** Google rejects a stored YouTube login
  once it's revoked, or after 7 days if the club's Google Cloud app is still in "Testing"
  mode. That used to crash every YouTube call with an error, so title updates (and now
  viewer-minutes) quietly stopped. It now says the login has expired and how to reconnect:
  press "Update YouTube broadcast now" on the streaming laptop, which opens the Google
  login. A network blip is no longer mistaken for an expired login, so it never pops a
  login up mid-match. To stop the weekly expiry, set the app to "In production" in Google
  Cloud (OAuth consent screen).
- **New: sponsor viewer-minutes.** While the stream is live and YouTube is connected, the
  server reads YouTube's live viewer count once a minute, and the sponsor airtime line adds
  an estimate: "…on screen for 4 min 30 s of the live stream, across 31 appearances — an
  estimated 1,240 viewer-minutes". Seconds on screen × people watching at the time. Only
  the live broadcast is ever counted, a count more than 3 minutes old is never used, and if
  only part of the airtime had a count the line says so rather than scaling it up. Shows in
  the control panel and in the file quickstart saves after the match. Uses about 300 of
  YouTube's 10,000 free daily API units for a long match.
- **Fixed: a sponsor no longer appears twice on the Instagram result card.** Making a
  logo's background transparent keeps the original (so Undo works), and the card showed
  every logo in the folder — original and copy. Copies are now recorded against their
  original, and the card shows one per sponsor: the one in use, else the newest copy.
- **Removed: the per-ball AI commentary lower third.** It had no switch in the control
  panel (the end-of-over AI commentary panel replaced it), but its trigger still ran on
  every update. The panel's commentary preview now shows the latest end-of-over line as it
  goes on air, and "Generate test commentary" waits for the real answer instead of
  sometimes showing "Generating..." for good.

## v2.9 — 2026-10-02

- **New: a much better post-match Instagram graphic.** Rebuilt from scratch in the style
  of county and league result cards: the photo in full colour fading into a club-colour
  panel, a huge WIN / DEFEAT with the margin beside it, both clubs' badges with big scores
  (the winner bright, the other dimmed), and the top batter and bowler as big stat numbers.
  Set in Barlow Condensed (free SIL Open Font License, bundled in `fonts/`), so it looks the
  same on every laptop. Without a photo it uses the club colour and a large crest watermark.
  - Fixed on the old card: the key performers were hidden under the sponsor strip, long
    results ran off the edge, and the footer said "Home CC".
  - The result is PlayCricket's own, so DLS wins ("WIN ON DLS"), conceded matches, ties,
    draws and abandonments are right, and pairs (softball) matches are won by runs.
  - The streamed-match card no longer asks the AI for its numbers — they come from the
    PlayCricket scorecard if it's up, else the ball-by-ball log. Only the caption uses AI.
    If the scorer's team names don't identify which side is ours, the card shows the
    scores without claiming a win or defeat.

- **Rehearsals now behave like the real NV Play feed at the end of an over.** The match
  simulator used to clear the ball ticker when an over completed; real NV Play keeps
  showing it until the next ball. That gap is why the ball logger's missing-final-ball bug
  never showed up in a rehearsal. `--clearing-ticker` keeps the old behaviour available.
- **Fixed: a match no longer splits in two when its id changes mid-innings** — pressing
  "Fetch today's match" after the first ball, or correcting the opposition name during
  play. The data logged so far moves with it (an earlier rehearsal never does), so the
  report, result card and CSV export cover the whole match.
- The ball logger also copes if NV Play ever does show an over's final ball in the ticker:
  it's logged once, in its own over.
- **Fixed (found in a code review):**
  - The ball-by-ball database was missing the last ball of most overs, and at the end of
    each innings kept a copy of the final over under an over that was never bowled. NV
    Play keeps showing a finished over until the next ball, and the logger expected it
    to clear. Ball counts, CSV exports and per-over figures are now complete.
  - The match report and result card now use the scorer's own running figures (saved as
    the match goes, so they survive a restart) for scores, top scorers, bowling figures
    and who was out. The ball-by-ball log put every ball of an over against one batter.
  - The result card no longer declares a result mid-chase when PlayCricket's live
    scorecard has no result yet, never claims a WIN or DEFEAT when it can't tell which
    side is the club's, and ends a chase on the match's real overs limit rather than the
    panel's default of 50.
  - Conceded matches with no innings on PlayCricket, and pairs (softball) innings with 10+
    wickets, show correctly.
  - "Fetch today's match" set the opposition to PlayCricket's team label ("1st XI")
    instead of the club name, which then showed on the overlay and in the report.
- **Fixed (found in a full match-day rehearsal):**
  - The match report, social post and Instagram graphic no longer make up a result after
    the server restarts. They were written from a match log held only in memory, so after
    a restart (including quickstart's automatic one after a crash) the AI was handed just
    the two team names and wrote a confident "victory" anyway. The facts are now rebuilt
    from the ball-by-ball database (innings totals, wickets, top scorers, fifties), and with
    no match data at all the panel says so instead of generating anything.
  - "Show player cards" now shows them even with the automatic "Player card on new batter"
    toggle off. It used to report "showing" while nothing appeared.
  - The Stream Health "Check now" button works straight after opening the panel. The panel's
    own read of the cached result was starting the 5-minute cooldown.
  - The match report and the social post have separate cooldowns, so making one no longer
    blocks the other for 2 minutes.
  - "Reconcile latest" explains a match that isn't linked to a PlayCricket fixture instead of
    showing "HTTP Error 404".

- **New: nothing to switch on in OBS.** Quickstart now gets OBS ready itself, before
  anything else: it switches on OBS's WebSocket server with a random password (and writes
  that into `config.ini`), turns on the replay buffer and points it at the replay folder,
  then opens OBS. This removes three manual steps from first-time setup: switching on the
  WebSocket server and copying its password into setup, restarting OBS once before replays
  would work, and having to open OBS before running quickstart. The setup wizard no
  longer asks for an OBS password, and offers a default replay folder.
  - OBS's settings files can only be changed while OBS is closed (it saves over them on
    exit), so if OBS is open with its WebSocket server off, quickstart asks you to close it
    and carries on. A WebSocket server that's already set up is left alone and its
    password reused.
  - After a crash, a power cut or a force-close, OBS is reopened without stopping on its
    "Run in Safe Mode?" prompt, which nobody is there to answer on a match day and which,
    if Safe Mode is picked, switches off the WebSocket server. OBS marks an unclean exit
    with a file in its `.sentinel` folder, and quickstart clears it before opening OBS.
    An OBS that's already open but not answering (sat on that prompt, or running in Safe
    Mode) is no longer reported as ready; the operator is asked to close it so it can be
    reopened properly.
  - `[OBS] manage_obs = no` in `config.ini` turns all of this off, for OBS on another
    computer or a hand-tuned setup.
  - Verified against a real OBS 32.1.1 (a separate portable copy, so no real install was
    touched): a never-opened OBS came up with the WebSocket server on and accepting the
    password; the replay buffer was running at launch with no restart and saved a clip to
    the replay folder. For Safe Mode, the check is OBS's own log, not whether the WebSocket
    answers, since a person clicking the prompt makes it answer too. Across five
    force-kill-and-relaunch cycles with the marker cleared, OBS logged no crash and no
    prompt; with it left in place, it prompted every time. OBS's own
    `--disable-shutdown-check` option, which looks like the obvious fix, does nothing on
    OBS 32. Not yet tried on a Mac.
- **New: OBS is reopened automatically if it crashes mid-match.** The server checks on OBS
  every 5 seconds. If OBS crashes (or is force-closed), it reopens it without the Safe
  Mode prompt, switches back to the Main scene, and restarts the stream if it was live
  when OBS went down. It never goes on air by itself if the stream wasn't already live.
  - Closing OBS normally (at the end of the match, say) leaves it closed. OBS's own crash
    marker tells the two apart, so this isn't a guess.
  - It only looks after an OBS it has seen running this session, gives up after 3 crashes
    in 30 minutes (a crash loop needs a person), and is off with `manage_obs = no`. Status
    is in `/health` under `obs_recovery`.
  - Verified against a real OBS 32.1.1 (portable copy): force-killed on the Replay scene,
    it was back in about 6 seconds on Main with the replay buffer running, and OBS's log
    showed no crash prompt. Closed normally, it stayed closed. Restarting the stream
    itself was only tested with OBS's responses mocked, since a test stream needs
    somewhere to stream to.
- **New: a frozen OBS is closed and reopened too (Windows).** If OBS stops responding for
  a minute and the stream isn't getting out, it's closed and goes through the same
  recovery as a crash. A frozen OBS *window* over a stream that's still sending is left
  alone, with a warning: OBS encodes separately from its window, so viewers may not
  notice anything wrong, and closing OBS would stop the stream.
  - Verified on a real OBS 32.1.1 frozen by suspending its process: detected, closed and
    reopened, responsive again with no crash prompt. A dialog box sitting open (OBS's
    own crash prompt, in that test) was correctly not treated as a freeze.
  - Windows' own "Not Responding" check turned out to be unreliable for this: it only
    notices once something is waiting on the window, so a frozen OBS that nobody touches
    went unnoticed for two minutes. The check now pings OBS's window directly.
  - Not on Mac or Linux, which have no equivalent check; there, only crashes are handled.
- **New: OBS's video settings and bitrate are set for you.** Every time quickstart opens
  OBS it sets the canvas to 1920×1080 (the size the overlay is drawn at; a fresh OBS
  sizes its canvas to the laptop's screen, which put the graphics in the wrong place on
  anything else), and the output resolution, frame rate and bitrate from your last
  upload-speed test: the same recommendation the Stream Health Check already showed but
  nothing applied. 720p at 30fps until there's been a test. `[Stream] output_resolution`,
  `fps` and `bitrate_kbps` in `config.ini` pin your own values; `manual` leaves OBS alone.
  - **Changed:** a blank `bitrate_kbps` used to mean "leave OBS's bitrate alone". It now
    means "use the recommendation", which also undoes a leftover downshift from the last
    match for clubs that never filled it in. `bitrate_kbps = manual` keeps the old
    behaviour.
  - Verified on a real OBS 32.1.1: 720p before a speed test, 1080p after a good one, 25
    and 30fps both applied, and a 1366×768 canvas corrected to 1920×1080. The first
    attempt at the frame rate wrote a value OBS accepted, saved, and then ignored (it ran
    at 30fps when told 25); it now uses the setting OBS actually honours.
  - The encoder is still chosen by hand (or by OBS's own setup wizard); the Stream Health
    Check says which works best.
- **Fixed: adding a camera hid the graphics and broke replays.** OBS puts a newly added
  source on top of everything in its scene, at its own size in the top-left corner. So the
  control panel's "Add camera to OBS" put the camera over the scorebar in Main and over the
  replay clip in Replay (a replay showed the live camera instead), and a 720p camera filled
  only a quarter of the picture. Unless someone had rearranged OBS by hand, a club
  following the setup steps got no graphics and no replays. Now:
  - cameras fill the frame and sit under the graphics, and quickstart puts the graphics
    back on top every match day, which also repairs a setup the old code already broke;
  - the bowler-end camera's scene gets the scorebar too (it was created with cameras only,
    so cutting to it at the end of an over hid the scorebar);
  - replay clips fill the frame (they're recorded at the stream's resolution, 720p by
    default, so they played in a corner);
  - a camera someone has positioned by hand (picture-in-picture, say) is left where it is.
  - Verified on a real OBS 32.1.1 with test videos standing in for cameras, including
    screenshots of each scene and the two-camera setup, which had never been run against a
    real OBS before. Not yet with two live RTSP cameras.
- **New: NV Play's output folder and template are set up for you.**
  - Setup finds NV Play's output folder itself (including when Documents lives in
    OneDrive, the Windows 11 default on many laptops) and asks you to confirm it, instead
    of asking you to type the path.
  - The scoreboard template no longer has to be copied into NV Play's Templates folder by
    hand. Setup does it when NV Play is on the same laptop, and the scorer agent does it on
    the scoring laptop: `CricketStreamScorerAgent.exe` now carries the template inside it.
    An older copy is kept as `scoreboard.template.old`. Choosing the template inside NV
    Play is still a one-time step for the scorer.
  - Verified by building the agent exe and running it, on its own in an empty folder,
    against a fake scorer's laptop: installed an exact copy, left it alone the second time,
    and replaced an older one keeping the original. The release build now checks the
    template really is inside the exe.
- **Fixed: the Stream Health Check could leave a test clip in your recordings folder**, and
  its second test (the x264 comparison) was usually skipped as "a recording was already
  active". OBS reports a recording stopped before it has finished closing the file; the
  check now waits for it.
- **Removed: the Stream Health Check's encoder comparison.** Testing it against a real OBS
  showed it never compared anything: changing the encoder setting over OBS's remote
  control doesn't switch the encoder OBS uses (OBS only builds encoders when it starts),
  so its "hardware vs x264" result was the same encoder measured twice. The upload-speed
  test, and the bitrate and resolution it recommends, stay.
- **New: quickstart picks OBS's video encoder.** If OBS is on CPU encoding (x264) and the
  laptop has a hardware encoder (NVIDIA, AMD, Intel or Apple), quickstart switches to it,
  using the list of encoders OBS itself reports as working on that laptop. A hardware
  encoder you've chosen is never changed; `[Stream] encoder = manual` turns it off.
  Verified with OBS's own log naming the encoder it actually ran: x264 before, NVENC after.
- **New: no "New update available" box during matches.** Quickstart pauses OBS's update
  check for the match and puts it back when OBS is closed afterwards (a crash keeps it
  paused, so the box can't appear when OBS is reopened mid-match). A club that had it off
  already is left off. Measured on OBS 32.1.1: the box appeared on 4 of 6 launches
  normally, and none of 4 with the check paused.
- **Fixed: a fresh OBS stopped on a "No Sources" question at first launch.** Starting the
  replay buffer from the command line before the scenes exist makes OBS ask whether to
  carry on; nobody's there to answer. The buffer is now started that way only once the
  scenes have been built (first time, the setup script starts it after building them).
- **New: the control panel's checklist does the steps, not just lists them.** The
  Match-day checklist at the top of the panel now ticks itself from what's actually true,
  and every item that isn't ready has a button that does it: **Start OBS** (the same
  preparation quickstart does, then the scenes and overlay), **Add camera to OBS** /
  **Reconnect**, **Start replay buffer**, **Fetch today's match**, **Find scorer laptop**,
  and **Go live** (asks first). The old manual tick-boxes are gone, along with items that
  could never be false ("server.py is running"). Works from a phone too, so OBS can be
  started without being at the laptop.
  - Verified in a real browser against a freshly installed OBS: one press of Start OBS,
    and about ten seconds later OBS was open, set up, and holding replays, with no
    dialogs left on screen.
- **New: a brand-new OBS no longer needs restarting by hand.** The replay buffer can't
  run until OBS has restarted once after it's switched on; quickstart and Start OBS now
  close OBS cleanly and reopen it themselves, the first time only. OBS's own first-run
  Auto-Configuration Wizard is skipped (it's another window nobody answers, and it
  stopped OBS closing); everything it sets is set by CricketStream already.
- **Fixed (before release): match-day setup moved sponsor logos under the scorebar.** An
  unreleased version of the "graphics above the camera" repair lifted the scorebar to
  the very top of the scene. It now moves only cameras and other video down beneath the
  graphics, leaving anything placed above the scorebar where it was.
- **New: upload the sponsor's logo from the control panel.** "Upload logo…" in the
  sponsor section sends an image from whatever device the panel is open on (a phone at the
  ground, say) to the streaming laptop, saves it under the next free image number, and
  makes it the sponsor image straight away, with a preview. PNG, JPEG, WebP or GIF up to
  8 MB, checked by what the file actually is rather than its name. No more copying files
  into the sponsors/ folder by hand.
- **New: a refreshed control panel.** Organised by when you need things, in four tabs —
  **Match day** (today's match, cameras, replays, on-screen extras, stream quality, system
  health, the live data feed, YouTube), **Graphics & sponsor**, **After the match** (report,
  Instagram graphic, highlights, match data) and **Setup** (OBS, cameras, scoring source,
  accounts and keys, health check, folders, squad roster) — instead of one 6,800-pixel page.
  The live status and the Save button are pinned to the top of every tab, and the
  checklist stays above the tabs. A new look throughout: readable hint text (much of it was
  too dim), consistent cards and controls, and the accent colour taken from your club's
  home kit colour, adjusted so it always reads on the dark panel (a navy club gets a
  readable club blue; a yellow club gets dark text on its buttons). Works at phone width:
  the pinned bar stays one line and the tabs fit. Your last tab is remembered per device.
  Every control and setting is where the panel's code expects it — checked by a new test
  that every saved field and every button handler survived the move.
- **Fixed: the scorebar style preview was always blank.** The overlay draws the scorebar
  at the bottom of a full 1080-pixel canvas and the preview frame was only 72 pixels tall,
  so it showed the empty top strip. It now shows the real scorebar in the chosen style.
- **New: make a sponsor logo's background transparent.** Most logos arrive on a white box,
  which shows as a hard rectangle on the stream. "Make background transparent…" in the
  sponsor section (offered automatically after an upload, when the logo has a plain
  background) shows two versions over the strap's dark background and you pick the one
  that looks right: **Around the logo** (for badges and round logos: keeps white inside
  them) or **Everywhere** (for lettering: clears the insides of letters too). It saves a new
  image and keeps the original, with an Undo. Works on solid-colour backgrounds; a photo or
  gradient is refused with an explanation, as is a logo that's already transparent.
  Checked on a real club's sponsor logos: a gold wordmark and a round badge, both on white.
- **Fixed: saving settings from two places at once could fail.** Every save writes
  through one temporary file, and two at the same moment collided on Windows ("Permission
  denied"), dropping one request — found when two logo uploads landed together. Saves are
  now one at a time, and also ride out Windows briefly refusing to replace the settings
  file while it's being read.
- **New: sponsor airtime.** How long the weekend sponsor's strap was actually on screen
  while the stream was live, ready to pass on to the sponsor: shown in the control
  panel's sponsor card, printed and saved by quickstart after the match
  (`sponsor_airtime_<date>.txt`, and below the match report if you make one), and at
  `/sponsor/airtime`. Timed by the server from the overlay's show/hide reports; time on
  screen before going live (a rehearsal) is shown separately and never counted. The
  server-side timing is tested end to end; the overlay's reporting is checked in its
  source but hasn't yet been watched in OBS during a real match.
- **Fixed: the scorer agent could pick an old scoreboard folder over the live one.** Its
  "prefer the folder being written right now" check ignored the file's age for the
  standard NV Play filenames, so a folder holding last season's scoreboard counted as live.

## v2.8 — 2026-09-24

- **Changed: camera cuts are ~3.6x quicker, and the control panel is built for flicking.**
  `/camera/scene` went through `_obs_call`, which opens a connection, waits for Hello,
  authenticates and sends Identify before every single request — four round trips of setup
  per cut. That's the right trade for the health checks and bitrate ladder it was written
  for (seconds or minutes apart), and the wrong one for switching between camera angles
  while following the play. Measured against a live OBS 32.2.2: **31.9 ms median per cut,
  36 ms worst case, against 8.8 ms / 16.6 ms** once one socket is held open.
  - New `_obs_fast_call()` keeps a single OBS socket open, used **only** by camera cuts;
    everything else still uses the per-call connection, which is deliberate.
  - The robustness that connection-per-call was protecting is kept a different way —
    reconnect on any error — and was verified rather than assumed: killing OBS mid-session
    returns cleanly in ~2s with no hang, and once OBS is back the next cut reconnects by
    itself in 63 ms and returns to ~14 ms. An early version retried *connect* failures too,
    which made "OBS not running" take ~14s and timed out an HTTP test; it now retries only
    a socket it was reusing, since a refused connection means OBS simply isn't there.
  - Control panel: the live angle is highlighted and the highlight moves **on click**, not
    on the server's reply, so the panel never feels laggy; **press `C`** to flick between
    angles without aiming at a button (ignored while typing); and rapid presses coalesce
    rather than queue, so mashing the key can't leave OBS working through a backlog of
    stale switches after you've stopped.
- **Docs: OBS Safe Mode disables the WebSocket server.** If OBS didn't shut down cleanly it
  offers Safe Mode on startup, which turns WebSockets off — so replays, scene switching and
  auto-setup all stop working, with "cannot connect to OBS" as the only symptom. Now called
  out in both setup guides' troubleshooting. Found by killing OBS in the test VM.

- **Changed: one download per machine, and the host one does everything.** The streaming
  laptop needed two executables — `CricketStreamSetup.exe` to configure, then
  `CricketStreamQuickstart.exe` on match day, which had to be placed next to `quickstart.py`
  by hand and gave no readable error when it wasn't. Now there is **`CricketStream.exe`**
  (`CricketStream.command` on Mac): one file, run the same way every time, which works out
  for itself what still needs doing —
  *in the project folder? → Python installed? → packages installed? → `config.ini` exists?
  → start the match.* Satisfied steps are skipped silently, so the first run configures and
  every later run goes straight to the match. New `cricketstream.py`; it implements none of
  those steps itself, calling the `setup_wizard.py` function that already did each job, so
  `setup.bat`/`setup.sh` keep working against the same code.
  - Dependency checking is new: it asks the interpreter that will actually run the server
    which packages it can import, and pip-installs only if some are missing. (The first
    version of that probe used `import importlib` and silently reported "nothing missing"
    forever — `importlib.util` is a submodule and needs importing by name. Now pinned by a
    test.)
  - **The scorer's laptop was already a single self-contained exe** —
    `CricketStreamScorerAgent.exe` freezes `scorer_agent.py` whole, which is stdlib-only, so
    that machine needs no Python, no project folder and no config. It gained the same
    never-exit-silently treatment (a taken port used to close the window with the reason in
    it) and the console-codepage fix, so its em-dashes stop arriving as `â€”`.
  - `quickstart_launcher.py` is deleted, superseded by `cricketstream.py`. The build workflow
    is renamed `build-executables.yml` and now smoke-tests each frozen binary in CI — a bad
    freeze fails the build rather than a club's match morning.
  - **Both exes were built and run locally on Windows before this shipped**, which the
    previous attempt at this could never do: verified out-of-project (readable error, exit 1),
    in-project (skips setup, hands over, passes arguments through), and dropped in the
    `Windows\` sub-folder (finds the project one level up).

- **Added: live scorebar-style preview in the control panel, and the setup wizard now asks
  which one you want.** The picker existed but you chose blind from a text dropdown whose
  hint pointed at an `examples/` folder you had to go find in Explorer — and a first-time
  user following the setup guide was never told the styles existed at all. The Graphics card
  now embeds the **real overlay** in an iframe via a new `?preview=1&style=<name>` mode,
  scaled to fit, using your own team names and colours, updating as you change the dropdown
  and before you save. It's the actual CSS rather than a mock-up that could drift.
  Preview mode renders exactly ONE static frame and starts neither timer: `/live` is a
  mutating GET and `GET /commands` pops the queue, so a preview left open mid-match would
  otherwise eat the OBS overlay's events and commands. Verified by queueing a command,
  leaving a preview open for 12s and confirming the command survived.
  `scorebar_style` is now also written to `config.ini` (new `[Graphics]` section, documented
  in `config.example.ini`) and seeded into state like the other settings.
- **Docs:** README, both setup guides, `ARCHITECTURE.md` and `CLAUDE.md` brought up to date
  for this release's work — the four scorebar styles and where to pick them, the render
  script, the preview-mode rule alongside the existing `/live` single-consumer gotcha, the
  installer's never-exit-silently rule, and the test count (216 → ~250).

- **Fixed: the installer closed its own window before you could read the error.** Reported
  as "run it in the wrong place and it auto-exits without an error you can read" — two
  separate causes, both fixed.
  - **Nothing paused before exiting.** A double-clicked `.exe` owns its console window, so
    every `sys.exit()` in `setup_wizard.py` (= `CricketStreamSetup.exe`) closed the window
    with the reason inside it. That included unhandled exceptions — the traceback flashed
    past for a few frames, which is both the least useful thing to show someone and exactly
    the text needed to diagnose it. Every fatal path in `setup_wizard.py`, `quickstart.py`
    and `quickstart_launcher.py` now goes through a `die()` that prints a framed, plain-English
    problem + what to do about it, and waits. Crashes are caught and held on screen with a
    link to report them. `CRICKETSTREAM_NO_PAUSE=1` switches the pauses off for automation;
    `quickstart.py` also only pauses when there's a real console attached, so the wizard's
    own "launch the server now" subprocess and the test suite never block.
  - **Three of the four Windows launchers could never have worked as shipped.**
    `Windows/quickstart.bat`, `install.bat` and `start_server.bat` did `cd /d %~dp0` (the
    `Windows\` folder) and then looked for `quickstart.py` / `requirements.txt` / `server.py`,
    which live in the repo root — so they failed 100% of the time with `can't open file` or
    `Could not open requirements file`. Same bug in `Mac/quickstart.sh`, `install.sh` and
    `start_server.sh`. They all now search their own folder then the parent, the way
    `start_scorer_agent.bat` already did, and say plainly which folders they looked in when
    they still can't find it.
  - **`CricketStreamSetup.exe` dropped in the wrong folder** failed deep inside pip and
    vanished; worse, one that got past that wrote `config.ini` next to itself, where
    `server.py` — which only ever reads `config.ini` from its own folder — would never find
    it. It now locates the project (own folder, then parent, then cwd), reports the folder
    it settled on, and refuses to half-configure an install nobody can use.
  - **Ordering:** `quickstart.py` asked two interactive questions about today's match before
    checking `config.ini` existed, so a first-timer answered both and was then told setup had
    never been run. Checked upfront now.
  - **Mojibake:** reconfiguring Python's streams to UTF-8 only fixes half the problem on
    Windows — the console still renders through its own codepage, so the banner and the
    ✓/⚠/✗ icons arrived as `â€”` on a default cp850/cp1252 console. Both entry points now set
    the console codepage too, which is the only half available to the frozen `.exe` (it has
    no `.bat` wrapper to run `chcp 65001` for it), and the `.bat` files set it as well.
  - New `tests/test_installer.py` guards all of it: every launcher searching the parent
    folder, every launcher pausing, no bare fatal `sys.exit(1)` outside `die()`, a crash
    handler in all three entry points, and an end-to-end run of the wizard from a wrong
    folder asserting it exits non-zero with an explanation and no traceback.

- **Changed: "Modern" scorebar rebuilt, plus two new styles ("Impact", "Minimal").** The
  first Modern was Classic's layout with each segment floated as its own rounded dark pill,
  which read as a row of unrelated buttons with a hole punched through the middle (because
  `#seg-spacer` went transparent). All three alternate styles now follow the rule Classic
  got right: the bar is ONE object, divided by hairlines rather than gaps, with the spacer
  part of the bar. Score is the hero everywhere (40–42px against 19px batter names) instead
  of barely larger than the detail around it.
  - **Modern** — dark broadcast slab, team-colour rule along the top edge, on-strike batter
    highlighted with a team-colour edge and a lift out of the bar.
  - **Impact** — the loud one, T20-broadcast style: angled clip-path cuts, a white score
    plate, heavier type, thick team-colour footer. Reads best on a phone.
  - **Minimal** — clean white sheet, no dividers at all, structure from type weight and
    space. The only light option besides Classic; sits better under a bright daytime picture.
  - `applyColours()` now publishes `--bat`/`--bowl`/`--bat-lift`/`--bowl-lift` on `#scorebar`,
    so styles can carry team identity past the two end blocks without more per-element JS.
    The `-lift` pair runs through the existing luminance-aware `wormColour()` — a club colour
    like a near-black navy is invisible as a 3px rule on a dark bar, which is the same problem
    the run-rate worm already solved rather than a new one.
  - `renderScorebar()` marks the on-strike segment with a `striker` class (not just the 15px
    icon inside it), so a style can highlight the whole block. Done in JS rather than CSS
    `:has()` on purpose — OBS 30 still ships a CEF build without it.
  - Classic is untouched and remains the default.
- **Added: `scripts/render_scorebar.py`** — renders every scorebar style to `examples/` in
  headless Chrome/Edge with fixed mock data, no server or npm packages needed. The scorebar
  failure mode is always visual and never a syntax error, so none of it showed up in the
  existing checks; this pass found two real bugs that way (Minimal's bowler name was
  white-on-white because `applyColours()` sets `color:#fff` inline, and Impact's full-width
  footer rule painted straight over the striker/bowler underlines). New
  `tests/test_scorebar_styles.py` covers the part that *can* run without a browser: the
  style list in overlay.html's `SCOREBAR_STYLES`, its CSS blocks, and the control panel's
  picker all having to agree, plus the shared 72px bar height that the graphic panels line
  up against.

- **Added: automatic camera cut at the over boundary — opt-in, UNTESTED against real
  two-camera hardware.** New `graphics_camera_auto_cut` toggle (control panel, defaults
  off — a camera cut is a real, visible on-air action, same reasoning as
  `stream_auto_downshift`); a no-op unless a second (bowler-end) camera is also configured.
  Keys off the same over-transition signal `overlay.html` already detects for
  over-summary/partnership: cuts to the bowler-end scene, then back to the main scene ~8s
  later, via the existing `/camera/scene` endpoint (now loopback-trusted for the overlay,
  same carve-out `/replay` uses). Deliberately skips itself around an instant replay: never
  cuts while a replay could still be on screen, and stands down its own revert-to-main if a
  replay starts during the bowler-end window, so the two scene transitions never fight each
  other. New `tests/test_camera_autocut.py` (real JS execution, same approach as the
  bowler-milestone tests) covers both gates and all three replay-timing cases. **Not
  independently verified:** no OBS/second camera was reachable from this machine — confirm
  the actual cut behaves correctly on a real two-camera setup before relying on it match
  day, same caveat as the manual-cut backend this builds on. See TODO.md.

- **Added: scorebar style picker — Classic (existing look) or Modern (dark glass, rounded
  segments).** CSS-only skin toggled by `scorebar_style` in the control panel's Graphics
  card, applied instantly on the overlay's next poll (`body.style-modern` in
  `overlay.html`). Deliberately scoped to the scorebar only, not the graphic panels — see
  TODO.md's note on keeping alternate styles restrained so future scorebar features don't
  have to be built twice.
- **Added: bigger new-batter player card.** The photo (72px → 132px) and text (name 28px →
  42px, stats 22px → 30px) are noticeably more legible, scoped to `#player-card`/
  `#player-card-right` specifically so the shared `.pc-headshot`/`.pc-name` classes the
  pregame form-guide panels also use are unaffected.
- **Added: league-table context graphic (`/league/table` + overlay panel).** Given a
  competition_id for today's match, fetches PlayCricket's `league_table.json` (cached
  once/day, same pattern as season stats) and returns the home club's row plus the row
  above it. Verified against BBCC's real Division 1 table. `competition_id` is now
  captured alongside `competition_name` wherever `fetch_todays_match()` runs
  (`quickstart.py` and `server.py`'s `/match/fetch`). The overlay panel (`#league-table-panel`
  in `overlay.html`, new `graphics_league_table` toggle in the control panel's Graphics
  card, defaults on) shows position/points/played and "a win today moves them above
  X" — once pre-match in the dead-time rotation alongside the season-form panels, and once
  more per innings in the live end-of-over rotation (not every over — the table can't
  change mid-match, and showing it every over would crowd out over-summary/partnership).
  Cleanly skips itself when `usable: false` (cup/friendly fixture with no real table) or
  when the daily fetch hasn't completed yet. New pure-logic tests in
  `tests/test_league_table.py` cover `league_table_home_row()`'s name matching and the
  "wrong table returned instead of erroring" defensive case, plus `fetch_league_table()`'s
  no-competition_id/API-failure/cache branches.
- **Added: second-camera (bowler-end) support — backend only, UNTESTED against real
  hardware.** `obs_add_camera()` now takes `extra_scenes` and auto-creates a missing target
  scene, so a second camera's scene (e.g. "Main-Bowler") no longer has to be created by
  hand in OBS first; both cameras end up placed in Main, the bowler-end scene, and Replay,
  matching the existing camera-source gotcha generalized across more scenes. New control
  panel fields (bowler-end camera URL/name/scene) and two buttons: "Add bowler-end camera
  to OBS" and manual cut buttons ("Cut to bowler-end" / "Cut to wide angle") calling a new
  `/camera/scene` endpoint — the same `SetCurrentProgramScene` call `/replay` already uses.
  No automatic cut at the over boundary yet (see TODO.md). This machine has no second
  camera to test against — confirm scene creation and cross-presence on a real two-camera
  setup before relying on it match day.
- **Fixed: a bitrate downshift from a previous match's quality ladder silently carried over
  into the next one.** The stream-quality ladder writes `VBitrate` straight into the OBS
  profile on disk when it downshifts for congestion, and that value persists after the
  server exits — only the ladder's own step counter is in-memory and resets to 0 on restart.
  Nothing ever put the bitrate back, so a match that ended on a downshifted step handed the
  *next* match day a silently-crippled stream from the first ball. This has now bitten twice
  for real (`diagnostics/STREAM_FREEZE_2026-08-15.md`, `diagnostics/SEASON_END_2026-09-19.md`
  — both a leftover 875 kbps against a >2,700 kbps recommendation). `/health`'s pre-flight
  sanity check already flagged this, but flagging it wasn't enough — the manual checklist
  item didn't catch it a second time. `obs_setup()` now resets `SimpleOutput/VBitrate` to a
  configured baseline (`bitrate_kbps` in `config.ini`'s `[Stream]` section) every time it
  runs, i.e. every `quickstart.py` start — undoing whatever the last match's ladder left
  behind, regardless of when that happened. Skipped while a stream is actually live, and
  only applies in Simple output mode, same guards as the existing stream-key setup step.
- **Fixed: `certifi` missing from the active Python environment despite being listed in
  `requirements.txt`**, causing real `CERTIFICATE_VERIFY_FAILED` errors on the PlayCricket
  season-stats fetch (also found in `diagnostics/SEASON_END_2026-09-19.md`). `server.py`'s
  own certifi patch silently falls back to system certs when the import fails, which masked
  the gap instead of surfacing it. Re-installed properly against the Python `server.py`
  actually runs under on this machine.

---

## v2.7.3 — 2026-09-19

- **Fixed: the one-click "add camera" setup (`obs_add_camera()`) could silently drop the
  camera source from Replay, and could fail outright on a re-run.** Found while wiring up a
  real new camera: it removed the existing input before recreating it, but a real
  two-machine OBS test showed `RemoveInput` doesn't fully delete a source that's still
  referenced by a scene item in ANOTHER scene — it just detaches one reference, leaving the
  input in a broken state where even a fresh `CreateSceneItem` fails ("Failed to create the
  scene item") until every remaining reference is individually removed. It also only ever
  placed the camera in one scene, contradicting this project's own camera-source gotcha
  (a source left out of even one live scene deactivates and drifts on reconnect). Re-running
  it now updates the existing source's settings in place instead of removing it, and ensures
  it's present in both the main and replay scenes — verified against real OBS, including the
  exact re-run-after-multi-scene-placement case that broke before.

---

## v2.7.2 — 2026-09-19

- **Fixed: a Windows console (or any redirected/piped stdout) could crash the request thread
  that was mid-response, the moment this project's own console output printed a checkmark or
  arrow.** `server.py` and every other top-level script use characters like `✓`/`✗`/`→`
  throughout their console output; a console that isn't a genuine UTF-8 terminal often
  reports a legacy single-byte codepage instead, and `print()` on one of those characters
  raised `UnicodeEncodeError` right there in the thread doing the printing — inside an
  HTTP request handler, that took the in-flight response down with it. Found by 14 automated
  HTTP tests failing with `RemoteDisconnected` on this exact Windows setup. Every top-level
  script with any non-ASCII console output now force-reconfigures `stdout`/`stderr` to UTF-8
  (replacing anything that still can't be represented) right after its imports, best-effort
  and never allowed to block startup.

---

## v2.7.1 — 2026-09-19

*A thin launcher for match day, a crash-recovery gap found by deliberately trying to break
it, a broadened CI compile check after nine of thirteen top-level scripts turned out to have
zero syntax coverage, and a friendlier recovery when `scorer_agent.py` can't find the
scoreboard folder on its own.*

- **`scorer_agent.py` now ships as a standalone Windows exe** (`CricketStreamScorerAgent.exe`),
  same rationale as the setup wizard's own — the scoring laptop is often a club's spare
  machine with no Python installed. No Mac build: NV Play doesn't run natively on Mac, so a
  "Mac scoring laptop" isn't a real scenario.
- **A thin exe for match day too** (`quickstart_launcher.py` → `CricketStreamQuickstart.exe`):
  finds the Python the setup wizard already installed and runs `quickstart.py` exactly as
  `quickstart.bat` does today — a nicer double-click experience with zero change to the
  actual match-day code path. An earlier attempt froze `server.py` and `quickstart.py`
  themselves into standalone exes with no Python needed at all — it worked, but was reverted
  in favour of this simpler, lower-risk version once it turned out the machine was never
  going to be Python-free anyway (the setup wizard installs it regardless).
- **Fixed: a crashed server took the whole launcher down with it, no recovery.** Found by a
  real resilience test against the new launcher: `quickstart.py` had no restart loop at all
  — an unhandled exception, OOM, anything, and the match-day session was simply over.
  `quickstart.py` now retries up to 3 times with a short backoff before giving up, logging
  each attempt. Verified with real kill tests, including on real Windows hardware, and
  (once extracted into its own function for testability) 3 new unit tests covering the
  restart-then-give-up, immediate-Ctrl+C, and Ctrl+C-after-a-restart paths.
- **`stream_quality_test.py`** automates the manual "does a quality shift survive a real
  broadcast" test — watches the stream through the ~5-10s reconfigure gap and confirms it
  actually stayed live, rather than trusting the API call succeeded. Deliberately never
  starts or stops the stream itself; that stays the operator's call.
- **CI's compile check now covers all 13 top-level scripts, not just `server.py`.** Nine of
  them — `scorer_agent.py`, `setup_wizard.py`, and every diagnostic tool among them — had no
  syntax coverage at all, incidental or otherwise; a broken standalone script would go green
  in CI and only surface when someone actually tried to run it. New
  `scripts/compile_check_all.py`, plus two more regression tests pinning behavior found live
  this run: the connection-backlog fix staying above the stdlib default, and that undoing
  right after a bowler pick reverts the pick, not the previous ball (correct by design, easy
  to assume otherwise).
- **The non-technical setup guide now offers a Claude-assisted path.**
  `FOR_NON_TECHNICAL_USERS.md`'s new Option A walks a volunteer through the whole install
  conversationally via Claude Code, alongside the existing written Option B walkthrough.
- **Fixed: `scorer_agent.py` gave up instead of asking, when it couldn't find the
  scoreboard folder.** If auto-detection failed, it printed instructions to re-run from the
  command line with the path as an argument and exited — awkward for the exe build, which
  most scoring laptops are launched by double-click, with no easy way to add an argument.
  It now prompts for the folder path right there in the console window, validates it, and
  remembers it for next time, the same as a folder found any other way.

---

## v2.7 — 2026-08-19

*Two real match-day failures drove most of this: a streaming Mac overheating and crashing
the scorer's VM mid-match (two independent ways to run NV Play off the streaming machine,
plus an early-warning thermal check), and an afternoon broadcast stuck at a third of its
intended bitrate with nothing in the panel showing it (a pre-flight bitrate sanity check).
Camera/telemetry tooling and CI hardening came out of the same run of match days. Both
separate-hardware options were verified tonight on genuine two-machine hardware, not just
simulated on one laptop.*

- **NV Play can now run on separate hardware from the streaming machine — two ways.**
  `nvplay_bridge.py` is a standalone, stdlib-only script for the scorer's machine, for when
  the two machines AREN'T on the same network — it serves NV Play's output file over HTTP,
  gated by a token, reached over Tailscale; the server mirrors it into a local cache every
  ~2s, at which point it's an ordinary local file to `/live`, `/health`, the watchdog, and AI
  commentary, all unchanged. Configure it from the control panel's new "NV Play on separate
  hardware" fields (URL + token) instead of the PCS output folder.
  `scorer_agent.py` is the simpler alternative for two laptops already on the SAME club wifi
  — no address or token to type, found automatically via a UDP broadcast. Verified tonight
  against a real second machine: held the last known score gracefully when the agent was
  deliberately stopped mid-match (simulating the crash that started all this), then
  auto-recovered on restart with no re-pairing needed. One real gap found and worked around:
  Windows Firewall can allow the HTTP port while still silently blocking the UDP discovery
  broadcast — the control panel's manual `host:port` field is the documented fallback.
  See `TWO_LAPTOP_SETUP.md` (agent) and `BRIDGE.md` (bridge) for setup guides.
- **Fixed: the server could reset connections under a burst of simultaneous pollers.**
  Found by load-testing the two-laptop dry run — the stdlib `ThreadingHTTPServer` default
  connection backlog of 5 was too small once the overlay, control panel, `/scoring`, and a
  post-wifi-blip reconnect all landed at once (every request here is a fresh HTTP/1.0
  connection, no keep-alive). Raised to 64; verified clean at 300 requests, concurrency 50.
- **`/health` now reports Mac thermal throttling before it becomes a crash.** A new `thermal`
  block reads `pmset -g therm` — macOS's own throttle signal, and a better one than a raw
  temperature since it fires the moment the OS starts limiting CPU speed for heat, ahead of
  any crash. The watchdog logs a warning on the transition into throttling, and the control
  panel's health strip gets a red "Mac" indicator.
- **Match-day diagnostic and camera tooling**, written while commissioning a Reolink RTSP
  camera over a season: `stream_telemetry.py` passively logs OBS/server/scorer-feed samples
  to a CSV for post-match analysis (now auto-started by `quickstart.py`), plus an opt-in
  headroom probe that measures spare upload capacity passive monitoring can't see;
  `camera_encoder.py` reads the camera's own encoder settings, since OBS re-encoding a
  low-bitrate camera source can't recover detail that was never captured; `refresh_cam.py`
  reloads an OBS media source on a timer to stop long RTSP sessions drifting out of sync.
  None are imported by `server.py`.
- **A leftover downshifted bitrate can no longer hide.** A real 15 August broadcast ran an
  entire match at 875 kbps instead of 2500 — invisible in the panel, because the quality
  ladder's downshift persists in the OBS profile across a server restart while its own step
  counter resets to 0. `/health`'s new `obs_bitrate` check compares OBS's currently
  configured bitrate against the last network test's recommendation and flags a mismatch
  before the operator goes live, surfaced as a new "Bitrate" dot in the health strip.
- **Fixed: the scorebar's over ticker lagged a full over behind.** It stayed on the
  finished over's balls until the first delivery of the next one, disagreeing with the
  end-of-over graphics for the whole gap between overs — the clear was gated on NV Play's
  ticker field going empty, which a full match's captured feed showed doesn't reliably
  happen (801 of 857 over-completions still carried the stale ticker). Now keyed off the
  over boundary itself.
- **CI now runs on Windows as well as Ubuntu.** Every Windows-only bug fixed recently
  (a Unix-only import crashing `/health`, a certifi failure in quickstart, two cp1252
  encoding faults) was invisible to CI before this, despite Windows being the primary
  target platform. Four such failures fixed alongside the matrix change.
- **`.gitignore` hardened against secret leaks via backup files.** Entries like `config.ini`
  only matched the bare filename, so a hand-made backup (`config.ini.bak`,
  `match_data.db.bak-20260801`) fell straight through — closed by globbing every
  secret-holding entry. Also ignores the scorer's live output if the output folder ever
  points at the repo directory, and the `diagnostics/` folder the tools above write to.

---

## v2.6.1 — 2026-07-10

*Ten bugs found by a deep code review of everything shipped between v2.4 and v2.6, all
confirmed against the code and fixed with regression tests (suite now 211 tests). Verified
end-to-end with a full simulator rehearsal against the live server.*

- **Over-final wickets were credited to the wrong bowler.** On the write that completes an
  over, NV Play has already rotated `bowler` to the next over's bowler (and swapped the
  batter pair) — the same timing quirk as the ticker clearing. Three places trusted that
  write's names and paid for it:
  - the overlay's **hat-trick chain** could fire a false "3 IN 3" for the incoming bowler
    and miss a genuine hat-trick for the outgoing one;
  - a **five-wicket haul** taken on an over's final ball never fired its graphic (no later
    poll ever shows the completed figures) — now synthesized from the pre-rotation snapshot;
  - the **ball DB's recovered final delivery** was logged against the new over's bowler and
    a swapped batter pair — wrong clip captions, wrong per-bowler exports, on 1 in 6 rows.
- **Manual scoring: "Edit a ball" could poison undo and restart-recovery.** Correcting a
  wicket into runs leaves follow-on events (a next-batter pick) that only replay leniently;
  `undo` and the restart restore replayed them strictly, so an undo could truncate the live
  innings and a server restart discarded the whole saved match as "unreadable". Both now
  replay leniently, matching the edit path.
- **Manual scoring: a mid-over bowler change corrupted maiden counts.** The replaced
  bowler's conceded-this-over count was never reset, suppressing a genuine maiden when they
  returned — and the finisher of a shared over could be credited a maiden that isn't theirs
  (a shared over is nobody's maiden).
- **A live manual session now counts as a healthy feed everywhere.** AI over-commentary
  built its context from the PCS file even mid-manual-session (narrating a 0-0 non-match or
  a stale previous game), and `/health` + the watchdog reported the feed stale all match on
  a manual scoring day. All three now apply the same manual-outranks-PCS precedence as
  `/live`; `/health` gains `pcs.manual_scoring`.
- **The panel's automatic stream health check ran before login.** With a club password set,
  opening the panel in a fresh tab 401'd the check, replaced the login prompt with a
  misleading "Session expired — log in again", and burned its once-per-session flag so the
  advertised auto-check never ran. It now waits for login and runs right after it.
- **Quickstart wiped a panel-set weather API key on every run** — the one secret its state
  merge didn't preserve. Weather then silently reported "unconfigured" on match day.
- **A panel poll could drop the overlay's pinned-match cache.** `/live/view` is documented
  as side-effect-free, but clearing a pinned match URL took effect on whichever poll saw it
  first — including the panel's — rebinding the cache out from under the overlay
  mid-stream. Cache maintenance now belongs to the overlay's `/live` poll alone.

## v2.6 — 2026-07-09

*Manual-scoring improvements and YouTube broadcast controls, shaped by live testing
against a real stream. 203 automated tests; manually verified before release.*

- **YouTube broadcast manager** (was "YouTube Title"). Streaming with a stream key
  (recommended) removes OBS's "Manage Broadcast" panel, so the control panel now sets the
  broadcast's **title, description, privacy (public/unlisted/private), and category** over
  the YouTube Data API — most of what that panel did. One button pushes the lot to the
  active (or upcoming) broadcast; each part is a separate call so one failing doesn't sink
  the others, and the result reports exactly what applied. Uses the same one-time Google
  OAuth as the old title updater; the title-only path still works. **"Made for kids" is
  set in YouTube Studio when you create the broadcast** — YouTube's API rejects changing
  it afterwards, so the panel points you there rather than pretending to control it.
  Credential handling hardened for remote use: `yt_credentials.json` git-ignored (was
  not), token written 0600, remote first-run auth refused with a "do it on the streaming
  laptop" message instead of a hung browser, and paths resolved relative to server.py.

- **End-of-over recap on the scoring page.** When an over completes, the scorer sees a
  banner with the over's runs and ball-by-ball tokens, and a choice: confirm and pick the
  next bowler, or step back into the over ("Undo last ball") to fix a mistake before
  moving on.
- **Edit any ball, not just the last one.** An "Edit a ball" button lists recent
  deliveries by over and ball; pick one and the next outcome tap corrects it. Built on the
  event-sourced log — the innings is replayed around the correction, exactly, and any
  follow-on bowler/batter choice invalidated by the change is skipped rather than wedging
  the session. A rejected correction rolls back with the session left fully usable.
- **Scorecard export for Play-Cricket.** A "Scorecard" button (and one at match end)
  produces a full plain-text card — both innings, batting with dismissals, bowling
  figures, extras, and the result — to copy or download. Play-Cricket's API is read-only,
  so results still can't be submitted automatically, but this turns the after-match entry
  into a quick transcription rather than a reconstruction.
- **Fixed:** the session rebuild left the event log clobbered if a replay raised midway
  (e.g. a rejected edit), which could corrupt a live scoring session — the rebuild is now
  exception-safe.

### Fixed during live testing

- **YouTube "made for kids" 403.** Sending `selfDeclaredMadeForKids` on an update — even
  its current value — is rejected by YouTube (it's only settable at broadcast creation).
  It's no longer sent; the panel directs you to set it in Studio.
- **YouTube broadcast targeting.** The finder no longer refuses when YouTube's status
  isn't "active" this instant — with a stream key a broadcast can be ready/testing or a
  persistent "Stream now" broadcast can read as "complete" while OBS is happily streaming.
  It now targets the newest real broadcast and names which one it updated.
- **Stale control panel.** The panel, scoring page and overlay were served with no
  `Cache-Control`, so a browser could run old JS against a new server (a toggle looking
  "stuck", etc.). They're now `no-store`. *(One-time: hard-refresh to clear the old cache.)*
- **OBS Dynamic Bitrate** is enabled automatically and verified live in the panel — the
  seamless first line of defence for a poor connection, distinct from the manual quality
  ladder.

## v2.5 — 2026-07-09

*Manually tested against a live NV Play feed on 2026-07-09 — replays and auto-tagging,
the full graphics run including bowler milestones, and the quality ladder (which found
and fixed the connected-account issue below). The manual scoring page and the match
simulator carry full automated coverage but await their first human outing.*

### New features

- **Manual scoring page (`/scoring`).** Score a match ball-by-ball from a phone or tablet
  with big tap-friendly buttons — no NV Play/PCS Pro needed — and the entire overlay,
  graphics, ball database and highlights pipeline works identically (manual frames render
  through the same parser as the scorer's feed, and outrank the file while a session is
  live). Event-sourced with exact-replay undo (even across the innings break), wicket-type
  / fielder / run-out-end pickers, per-over bowler prompts, next-batter override, and a
  session file that survives server restarts and dead phone batteries. Same club-password
  login as the control panel; selectable as the data source in quickstart. Also the plan B
  if the scorer's feed drops mid-match.
- **YouTube stream key managed by setup.** The wizard now asks for your stream key
  (stored in git-ignored config.ini, redacted like every other secret) and OBS setup
  applies it automatically — making key-based streaming, which survives restarts and
  quality changes, the default path. Never touched while a stream is live.
- **Adaptive stream quality** for grounds with poor internet, two tiers: OBS's built-in
  **Dynamic Bitrate** is now enabled automatically (seamless encoder-level flexing on
  congestion — no disconnects) and its status is verified live in the panel with a
  one-click enable; plus a **stream sentinel** that polls congestion/dropped frames every
  15s while live and can step the bitrate down a 100/70/50/35% ladder — manual panel
  buttons, or an off-by-default auto mode with a 60s evidence window and 150s anti-flap
  cooldown that never raises quality on its own. (A ladder step briefly restarts the
  stream; the YouTube broadcast survives with a few seconds of buffering.)
- **Match simulator (`simulate_match.py`).** Rehearse the whole broadcast without a
  scorer: a deterministic ball-by-ball engine writes NV Play-style frames to a fake PCS
  folder, faithful to the real feed's trickiest behaviours (ticker clearing on the
  over-completing write, blank pre-match names, `runs_required`-driven innings detection).
  Scenarios: full / chase / century / collapse; `--configure` points the running server at
  it; `--chaos` injects mid-write and stall failures.
- **Auto-tagged highlights.** Every replay clip is tagged at capture with why it fired and
  the match context; manually saved clips are tagged by correlating file times against the
  ball log. The highlights compiler burns captions in as lower-thirds, skips test clips,
  and writes a YouTube-ready description with chapter timestamps. The panel now reports
  the compile's real outcome instead of fire-and-forget.
- **Bowler milestone graphics**: five-wicket hauls (re-firing for the 6th/7th) and
  hat-tricks — including cross-over hat-tricks, with run outs breaking (not extending) the
  chain and wides/no-balls neutral.
- **Automated test suite**: 159 tests (stdlib unittest, no dependencies), wired into CI
  (which now also runs on `dev` pushes). Parsing, season stats, auth, quickstart merge,
  simulator invariants, highlights, manual scoring, stream-quality decisions, JS logic
  executed in a real engine, and HTTP integration against a live in-process server.

### Fixed

- **The ball-by-ball database was silently losing the final delivery of every over.**
  NV Play clears the ticker on the same write that completes an over, so ball 6 never
  appears in any ticker — the overlay always compensated via the score delta, but the DB
  logger just skipped it. Every over in `match_data.db` (and every CSV export) had at most
  five balls. The logger now recovers the invisible delivery from the score/wicket delta,
  and a new full-match soak test drives a complete simulated game through the real server
  and reconciles the DB against the engine's book, ball for ball, both innings.
- **The quality ladder could leave the stream down while reporting success** — OBS stops
  outputs asynchronously, so firing StartStream straight after StopStream could be
  rejected unnoticed. Each step is now verified: stop confirmed, bitrate set, restart
  retried, and honest failure messages if OBS misbehaves (concurrent shifts serialized).
  Found live in testing: **OBS's connected-YouTube-account mode ends the broadcast on
  StopStream** — the shift now detects a restart into a dead broadcast and says so, and
  the panel states the plain-stream-key requirement up front.
- **Milestone cards were hidden by their own replay** — the fifty/century replay switched
  OBS to the Replay scene while the gold card was still airing. The replay is now delayed
  (as wicket replays already were) so the card plays first.
- **Clip tagging was invisible** — tags live in the database, not filenames, so the panel
  now shows "N clips saved · M tagged for highlights" live.
- **Replay captions during manual scoring used stale PCS data** — the tagger now uses the
  same source precedence as the live feed (manual session first).
- **A leftover manual-scoring session silently outranked the scorer's feed** — quickstart
  now warns and offers to clear it when NV Play is the chosen source, and the panel shows
  an unmissable amber MANUAL badge whenever the manual session is driving the overlay.
- **State reads cached** — `load_state()` was re-reading and re-parsing the settings file
  from disk several times per overlay poll (thousands of reads per match); it's now
  mtime-cached (16× faster, zero steady-state disk I/O).
- **quickstart no longer wipes panel-entered state** (squad roster, sponsor fields, away
  colour, toggle edits, a manually entered opposition) — it merges over the existing file
  instead of rewriting it.
- **A non-numeric badge pick no longer kills the overlay** — `/live` crashed on every poll
  if `home_club_id` was set to a logo filename.
- **Weather now uses the ground's own coordinates** (saved from PlayCricket) instead of
  hardcoded ones — other clubs were getting the original club's weather, which also drove
  the DLS rain threshold.
- **Wickets were never reaching the event buffer or fall-of-wickets log** unless the AI
  ball-commentary toggle (off by default) was on — the detection baseline was only seeded
  inside that toggled path. Match reports were missing FOW data because of this.
- **CSV export worked only without a club password** (the panel used `window.open`, which
  can't send the auth header); **the prematch scorer line never displayed** (operator
  precedence bug); the ball-event commentary trigger compared state against an
  already-updated baseline (never fired); a missing `control_token` line was appended into
  the wrong config.ini section; the highlights concat file mis-declared every clip as
  0.5s long; plus removed dead routes and duplicate dict keys.

### Changed

- **The control panel now lives in `control.html`** (was a 2,100-line Python string inside
  server.py) — normal JS escaping, edits show on refresh without a server restart, and the
  historical backslash-doubling bug class is gone. Importing server.py no longer has side
  effects (token generation moved to startup).
- **`/live` split**: the overlay's poll drives the match pipeline and consumes wicket
  events; the panel polls a side-effect-free `/live/view`, so it can no longer eat the
  overlay's events or triple-run the ball logger.

## v2.4 — 2026-07-06

*(Tagged without a changelog entry at the time — backfilled.)*

- Weekend sponsor strap overlaid on the end-of-over graphics sequence; a long-standing
  over-transition timing bug fixed (end-of-over graphics fired one poll late); startup
  update check against the latest GitHub release.
- Pre-match and crediting fixes: split opening-batter cards no longer collapse to one,
  pre-match graphics persist until play actually starts (not until the match is merely
  configured), over commentary/summary credits the bowler who actually bowled the over,
  and the real cause of replays never firing (a hardcoded origin mismatch in
  overlay.html) resolved.

## v2.3 — 2026-07-02

- **Remote access, phase 3.** A QR code — printed as ASCII art in the terminal at startup
  and shown in the control panel — lets you pair a phone or tablet without typing an IP
  address. The panel shows a small pill ("This machine" / "Same network" / "Tailscale
  remote" / "Cloudflare remote") so whoever's looking at it always knows which kind of
  connection they're on. Added **Cloudflare Tunnel** as a public-URL fallback
  (`cloudflare_tunnel` in `config.ini [Network]`) for operators who can't install
  Tailscale — it refuses to start unless `club_password` is set, since that URL would
  otherwise be reachable with no login.
- **Self-healing watchdog.** A background check every 90 seconds fixes what it safely can
  and just logs what it can't: resets the season-stats build if it ever gets stuck (this
  also fixed the underlying bug — an unexpected error mid-build used to leave it wedged
  until a manual server restart), restarts the Cloudflare Tunnel if it dies (capped
  retries so a real problem doesn't loop forever), trims old rate-limit timestamps, and
  logs when the scorer's feed goes stale or recovers. Status visible at `GET /health`.
- **README rewrite.** Leads with the problem and what the project does, instead of a
  "Version 2.1 highlights" recap that had gone stale relative to this changelog.
- **Landing page polish.** The GitHub Pages site got scroll-in animations, hover lift on
  the feature cards, and a pulsing "LIVE" badge on the hero screenshot — all skipped
  automatically for visitors who've asked their browser for reduced motion.

## v2.2.2 — 2026-07-01

*`v2.2` and `v2.2.1` were superseded by this release and their tags/GitHub releases
removed — everything they contained is included below.*

- **Standalone setup wizard.** `CricketStreamSetup.exe` (Windows) and
  `CricketStreamSetup-mac.zip` (Mac, universal2 — works on both Apple Silicon and Intel) let
  a new club get started without installing Python first — the wizard installs Python
  itself if it's missing (via `winget` on Windows, the official installer plus the
  SSL-certificate fix on Mac), then walks through the same club setup as running
  `setup_wizard.py` from source. (The first build of this was accidentally Apple-Silicon-only
  and crashed with "bad CPU type in executable" on Intel Macs — no Rosetta-equivalent runs
  `arm64` code the other way round — fixed by building a proper `universal2` binary.)
- **Fixed a blank pre-game player card.** NV Play renders the scoreboard template as soon as
  a match starts, so batter names come through as genuinely empty (not missing) until the
  scorer actually selects the openers — the overlay used to treat that as a real new batter
  and show a card with nothing on it.
- **New pre-game "season form" panel** fills that same waiting period with something useful:
  each team's own top run-scorer and leading wicket-taker this season, styled like the
  player card (photo + stat row), cycling alongside the existing competition/umpires panel.
- **Made the project genuinely club-agnostic.** What had been a single club's private tool
  had BBCC's own identity (club name, PlayCricket ID, home ground, AI prompt text, error
  messages, even the control panel's page title) hardcoded as fallback defaults throughout —
  invisible to BBCC's own use since the "wrong" default happened to be their own real data,
  but broken for any other club. Renamed `bbcc_scoreboard.template` to `scoreboard.template`
  and rebranded "BBCC Stream Overlay" to "CricketStream Overlay" throughout.
- **Redacted the camera RTSP URL from `GET /state`.** Most IP cameras embed credentials
  directly in the URL (`rtsp://user:pass@host/stream`); this was being sent in plaintext to
  anything that could reach the control panel, including over plain HTTP Wi-Fi when using
  the phone/tablet control panel. It now redacts the same way the OBS password and API keys
  already did.
- **Docs:** consolidated `RELEASE_NOTES_v2.1.md` and `WHATS_NEW_V2.md` into this
  `CHANGELOG.md`, documented Intel Mac support in the setup guides, and updated the stale
  version badge.

## v2.1 — Broadcast intelligence & your own data

This release builds on the v2.0 broadcast layer with match intelligence, a dataset of your
own, and easier setup for non-technical operators.

**Highlights**
- **Ball-by-ball database.** Every delivery is logged to a local SQLite file (`match_data.db`)
  as you stream — your own season-long dataset. The current over is rewritten live so scorer
  edits and deletions are captured; completed overs freeze. A **Reconcile** button pulls
  PlayCricket's published scorecard as the authoritative record, and any match can be
  **exported to CSV**.
- **Result posts for any match.** A "Load results" picker pulls your recent PlayCricket
  results — home or away, streamed or not — and builds a polished Instagram result graphic,
  working out the result and your top batter and bowler straight from the scorecard. Per-team
  photo subfolders are supported (`socials/1st`, `socials/2nd`, `socials/3rd`), falling back
  to the main folder; all age-group sides route to `socials/youth`, using club stock photos
  and a discreet first-name + initial for player names — a safeguarding-conscious default
  for juniors.
- **Match-day sponsors.** Every logo in `sponsors/` now appears on result posts, scaled to
  share the width — add a one-off sponsor by dropping in a file.
- **One-click camera.** Enter your camera's RTSP URL in the control panel and "Add camera to
  OBS" creates the media source for you over the WebSocket connection, with auto-reconnect
  if the feed drops.

**Broadcast graphics**
- **Auto-detected moments** — season-best scores and team milestones fire automatically on
  the over summary and are woven into the AI commentary.
- **"At this stage"** — in the second innings, every over summary compares the chase to the
  first innings at the same point.
- **Full innings scorecard** at the break — all eleven batters with dismissals plus bowling
  figures, broadcast-card style. Requires the v2.1 `scoreboard.template`.
- **Bowler spell tracker** — "This spell: 5-1-18-2" once a bowler has bowled consecutive
  overs from the same end.
- **DLS par pill** above the scorebar when rain is forecast (Standard Edition
  approximation, intended as a guide).
- Broadcast animation polish: spring panel entries, sweeping boundary banners, milestone
  count-ups.

**Reliability & security**
- Threaded server so a slow AI or PlayCricket call never freezes the overlay.
- Atomic state writes with a last-good fallback; resilient PCS file reads.
- Secrets are redacted from browser-facing responses; scorer-controlled names are escaped.
- A control-panel health strip and a quickstart pre-flight self-test.
- Reworked event detection for the tricky Saturday cases: boundaries and wickets on the last
  ball of an over, quick wickets, scorer corrections, retirements, mid-match overlay refreshes.
- A player-stats diagnostic (`/player/stats?name=SURNAME&debug=1`) lists everyone sharing a
  surname and which record will be used, so ambiguous names are easy to spot.

**Control panel improvements (post-release patches)**
- **Responsive control panel.** The panel stacks into a single column on narrow screens
  (≤ 768px) with larger, touch-friendly buttons, so a phone operator on Wi-Fi can run the
  stream without pinching and zooming.
- **`config.ini` auto-seeding.** `server.py` reads all sections of `config.ini` on startup
  and pre-populates any `match_state.json` fields still at their defaults — API keys, club
  name, kit colour, folder paths, and YouTube title template all load automatically, no
  need to re-enter them after a fresh install.

**Upgrading from v2.0**
1. Replace `server.py` and `overlay.html`.
2. Deploy the v2.1 `scoreboard.template` to the scorer's NV Play / PCS Pro machine —
   required for the full innings scorecard and shirt-number features. Restart PCS Pro and
   re-select the scoreboard in Tools → Configuration.
3. Install Pillow if you haven't: `pip install Pillow` (used for social-post images).
4. Optional: create `socials/1st`, `socials/2nd`, `socials/3rd`, `socials/youth` and the
   `sponsors/` folder; set your camera's RTSP URL in the control panel.

## v2.0 — Player cards, squad rosters, and AI features

A big step up from v1: the scorebar and core graphics are still there, but the broadcast
feels far closer to professional cricket coverage, plus new tools for after the final ball.

**On-screen during the match**
- **Player cards with photos and stats.** When a new batter walks out, a card slides in
  showing their photo and season batting stats (innings, average, high score). At the start
  of an innings, both openers get a card — left and right of screen. Stats are aggregated
  live from PlayCricket for both your club and the opposition. Photos live in a `headshots/`
  folder, matched by surname or shirt number, with several filename patterns accepted; if no
  photo is found the card shows initials instead — it never breaks.
- **Squad roster.** NV Play sends surnames only, so two brothers both read as "Smith", and a
  player with more than one PlayCricket account can show up twice. The Squad Roster in the
  control panel maps shirt numbers to full names, so the overlay picks the right player —
  and therefore the right photo and stats.
- **Worm chart.** The run-rate panel is a proper worm — each innings drawn as a cumulative
  runs-by-over line in its own team colours, with red wicket markers and the running total
  labelled at the head of each worm.
- **Full dismissal detail on the wicket card**, spelled out in full words — *Caught Jones
  Bowled Smith*, *LBW Bowled Patel*, *Run Out*, *Stumped Wood Bowled Khan* — rather than the
  scorer's shorthand.
- **Kit colours that follow the batting team**, both innings.
- **AI over commentary.** An optional fourth panel shows a single line of analysis written
  live by Claude from the real match situation, at a fraction of a penny per over.
- **Drinks-break weather.** At an over you choose (default 25), the weather widget appears
  automatically for the interval and clears on the next ball.
- **Smarter graphics timing.** The over summary is suppressed when a wicket falls on the
  last ball; over runs come from the score itself so a ball bowled as the over rolls over is
  never dropped; each part of the update cycle is isolated so a hiccup in one graphic can't
  knock out the others mid-match.
- **Automatic club badges**, matched by PlayCricket club ID and detected from the day's
  fixture, with a manual dropdown fallback if anything doesn't match.

**After the match**
- **AI match report** — one click generates a full written report from the ball-by-ball log:
  result, key partnerships, standout performances, turning points — in seconds.
- **AI social media posts** — ready-to-paste posts summarising the match, bundled with
  photos from a folder for an easy match-day round-up.

**Under the hood**
- A faithful test harness simulates real match sequences so tricky edge cases stay fixed.
- Cleaner, more reliable server with all AI features sharing a single Anthropic key.

**Upgrading from v1**
1. Replace `server.py`, `overlay.html`, and `quickstart.py`.
2. Copy the updated `scoreboard.template` into NV Play's Templates folder and restart NV
   Play so it picks up the new dismissal-detail and shirt-number fields.
3. Create `headshots/` (player photos) and `socials/` (match photos) next to `server.py` if
   you want the new features — `logos/` for club badges is unchanged from v1.
4. Add your Anthropic API key in the control panel to enable commentary, reports, and posts.
5. Optional: fill in the Squad Roster for any players who share a surname or have duplicate
   PlayCricket accounts.

Existing `config.ini` and club settings carry over unchanged.

**What you need for the AI features:** a single Anthropic API key (console.anthropic.com)
powers over commentary, match report, and social posts — a few pence for a whole match.
Everything else works without one; AI features simply stay switched off until a key is set.

## v1.0 — Initial release

The first version: live scorebar, fall-of-wicket card, boundary flash, over summary, and
the OBS/NV Play integration that everything since has built on.
