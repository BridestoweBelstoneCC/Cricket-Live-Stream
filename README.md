<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/logo-dark-bg.png">
    <img src="brand/logo-light-bg.png" alt="CricketStream" width="420">
  </picture>
</p>

# CricketStream Overlay

<img width="1889" height="1080" alt="A club match streamed with CricketStream: the scorebar along the bottom, with the score, both batters, the bowler and this over's balls" src="https://github.com/user-attachments/assets/9477ebc9-37aa-4f9f-ac28-f6baab3fd130" />

**Professional live stream overlays for grassroots cricket clubs — free, open source, and built for volunteers.**

[![CI](https://github.com/BridestoweBelstoneCC/Cricket-Live-Stream/actions/workflows/ci.yml/badge.svg)](https://github.com/BridestoweBelstoneCC/Cricket-Live-Stream/actions/workflows/ci.yml)
[![Licence: GPL v3](https://img.shields.io/badge/Licence-GPLv3-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Built%20with-Go-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Platform: Windows & Mac](https://img.shields.io/badge/Platform-Windows%20%7C%20macOS-lightgrey?logo=windows&logoColor=white)](README.md)
[![Version](https://img.shields.io/github/v/release/BridestoweBelstoneCC/Cricket-Live-Stream?include_prereleases&label=Version&color=orange)](CHANGELOG.md)
[![OBS Studio](https://img.shields.io/badge/Works%20with-OBS%20Studio-purple?logo=obs-studio&logoColor=white)](https://obsproject.com)
[![Discord](https://img.shields.io/badge/Discord-Join%20the%20chat-5865F2?logo=discord&logoColor=white)](https://discord.gg/2nuBPj9rH7)

**[Download →](https://bridestowebelstonecc.github.io/Cricket-Live-Stream/#download)** &nbsp;·&nbsp; **[Project website →](https://bridestowebelstonecc.github.io/Cricket-Live-Stream/)** &nbsp;·&nbsp; **[Join the Discord →](https://discord.gg/2nuBPj9rH7)**

CricketStream puts a proper broadcast on your club's YouTube stream: a live scorebar, wicket
cards, replays, breaks, a result and a match report, all driven by the scoring software your
scorer already uses. **All you need is a camera, a laptop and an internet connection.**

It's one file. Double-click it and it sets itself up: no installer, no Python, no command
windows.

| | |
|---|---|
| ![The two clubs, full screen before the match](docs/images/readme/versus.jpg) | ![A wicket: who's out, how, and the score](docs/images/readme/wicket.jpg) |
| ![Thanks for watching: the result, a sponsor and a QR code](docs/images/readme/thanks-for-watching.jpg) | ![The control panel's On air page, with the picture going out and what to put on screen](docs/images/readme/on-air.jpg) |

> **CricketStream 3.0 is in beta** while it gets its first real matches. The older Python
> edition (v2.12) stays on the [`python` branch](../../tree/python).

## Get help / chat

Questions, match-day problems, or just want to show off your club's stream? **[Join the
CricketStream Discord](https://discord.gg/2nuBPj9rH7)**: it's the quickest way to reach the
maintainer and other clubs using it. Bugs are best raised as a [GitHub issue](../../issues),
so they don't get lost in the chat.

## Contents

- [What's new](#whats-new)
- [What it does](#what-it-does)
- [How it works](#how-it-works)
- [No scoring software? Manual scoring](#no-scoring-software-manual-scoring)
- [NV Play on separate hardware](#nv-play-on-separate-hardware)
- [Running the stream on a second laptop](#running-the-stream-on-a-second-laptop)
- [A touch screen in the clubhouse](#a-touch-screen-in-the-clubhouse-optional)
- [Requirements](#requirements)
- [Quick start](#quick-start)
- [Control panel](#control-panel)
- [What each feature needs](#what-each-feature-needs)
- [Player photos](#player-photos), [squad roster](#squad-roster), [player sponsors](#player-sponsors) and [club badges](#club-badges)
- [Platform support](#platform-support)
- [File structure](#file-structure)
- [Cost comparison](#cost-comparison)
- [Version history](#version-history)
- [Contributing](#contributing)
- [Code signing policy](#code-signing-policy)
- [Privacy](#privacy)
- [What CricketStream changes on your computer](#what-cricketstream-changes-on-your-computer)

---

## What's new

The latest betas, newest first. [`CHANGELOG.md`](CHANGELOG.md) has everything.

- **An ending for the match**: the result full screen, player of the match, and Thanks for
  watching with your next home game, your sponsor and a QR code.
- **One look for every graphic**, in your club's colours, from the versus card before play
  to the scorecard after it.
- **A new control panel** that follows the day (*Before the match*, *On air*, *After the
  match*), saves each setting as you change it, and has a **Simple** view for volunteers.
- **It says what's wrong, in plain words**: no internet, OBS closed, a frozen camera, no
  sound or a missing score comes up across the top of every page, on a phone too.
- **It copes with a bad line**: the stream is back within seconds of the internet, Go live
  waits for a line that's down, and the match is recorded on the laptop as well.
- **Badges and squad from PlayCricket**, and a sponsor for each player.

---

## What it does

### The scorebar

Always on: the score, overs, both batters, the bowler's figures, the run rate or what's
needed, and each ball of the over, with both clubs' badges.

**Nine styles**: *Classic*, *Modern*, *Impact* and *Franchise* (the easiest to read on a
phone), *Minimal* and *Block* (best in bright sun), *Neon* (for evenings), *Scoreboard* (the
old ground scoreboard) and *TV* (two rows, like a broadcaster's). Three sizes. The bar,
highlight and text colours are yours to choose in **Settings** on the laptop, beside a
full-size preview.

| | |
|---|---|
| Classic | ![Classic scorebar](examples/scorebar-classic.png) |
| Franchise | ![Franchise scorebar](examples/scorebar-franchise.png) |
| Scoreboard | ![Scoreboard scorebar](examples/scorebar-scoreboard.png) |
| TV | ![TV scorebar](examples/scorebar-tv.png) |

### Before the match

- **Pre-match show**: go live before play and there's something to watch. The two clubs, a
  countdown, the league table, the head to head, each side's form, the season's leaders,
  both XIs as entered on PlayCricket, and the weather.

### During play

- **Fall of wicket**, with how they were out spelled out (*Caught Jones Bowled Smith*).
- **Player cards** for each new batter: photo, season figures and appearances for the club;
  and again at a wicket, a fifty or a hundred. Each player can have a sponsor.
- **Fours and sixes, fifties and hundreds, five-fors and hat-tricks**, each with its own
  graphic.
- **The end of the over**: the runs, the bowler's figures and spell, the partnership, what's
  needed in a chase, how the other side stood at this stage, and the moments worth a
  mention (*"Smith 67\* — best score of the season!"*).
- **A new bowler's** card before their first over.
- **Win predictor**, built from how this season's matches in your league have gone. Tested on
  a real season of 64 matches: the favourite at the start of the chase won 66% of them.
- **Worm chart**, **innings summary** and a **DLS par score** when rain is about (Standard
  Edition: a guide, not an official calculation).
- **Club milestones** when a home player passes 1,000 runs, 100 wickets or 50 catches for the
  club, from every past PlayCricket scorecard.
- **AI over commentary** *(optional)*: a line of analysis at the end of the over, written by
  Claude from the match itself, and read aloud in the computer's own voice if you like.
- **The weekend sponsor** on the end-of-over graphics, with its time on screen added up.

### Breaks

- **Drinks, the innings break and rain** start and end by themselves, or from the panel: the
  score, the scorecard, the runs in each over, the league table, your QR code and the best
  moments so far replayed. In a rain delay there's a rain radar.

### Replays and cameras

- **Instant replay** of wickets, boundaries and milestones, by itself or on a button.
- **A second camera** *(optional)*: cuts at the change of over, the new batter walking out,
  and a side-on view of each wicket.
- **Every replay is kept**, named by what happened, from both cameras.
- **Finds the club's cameras** on the network, or [use a phone as the camera](#requirements).
- **AI camera spotter** *(optional)*: warns about a wet lens, a knocked camera or glare. About
  10–15p for a long match.
- **AI camera operator** *(beta, off by default)*: follows the play by itself.
- **Commentary from a phone**: scan a QR code and ask to go on air, with nothing to install.
  You choose who's heard. See [`CLUBHOUSE_SCREEN.md`](CLUBHOUSE_SCREEN.md).

### After the match

- **The result**, player of the match, the scorecard, then **Thanks for watching**.
- **Match page**: a one-page report with the scorecards, a runs chart and, with YouTube signed
  in, a link from every wicket and milestone to that moment in the video. One file, ready for
  the club website or the WhatsApp group.
- **AI match report and social posts**, from the scorer's own figures.
- **Result card** for Instagram, for today's match or any recent PlayCricket result.
- **Highlights reel** with captions and chapters, and **vertical clips** for Shorts, Reels and
  TikTok.
- **Chapters and a thumbnail** on the YouTube video.
- **Sponsor airtime**: how long each sponsor was on screen, and roughly how many saw it.
- **Ball-by-ball database**, checked against PlayCricket's scorecard and exported to CSV.

### Junior matches

**Junior match mode** is on by itself for an age-group fixture. Players are shown by first
name and initial (**Patrick E**) everywhere, and photos, player cards, club records, AI and
the automatic highlights upload are off.

### Running the day

- **Match-day checklist**: every step is detected, none is ticked by hand, and each has a
  button.
- **Ready for the match?** tries every login and connection for real, days ahead, and says
  what to do about anything wrong.
- **Practice match**: a made-up match through every graphic and replay, with no scorer. Pick
  five overs a side or more to see the runs-in-each-over chart. Nothing is kept.
- **PlayCricket** fills in today's fixture, the opposition and their badge. **YouTube**'s
  title, description and privacy are set from the panel.
- **Start by itself** *(optional)*: OBS and the pre-match show come up before the fixture.
  Nothing goes live until someone presses Go live.
- **Hold the graphics back** *(optional)* to match a camera whose picture arrives late.

### When things go wrong

- **The internet drops**: the stream restarts within seconds of the line coming back, and a
  backup recording on the laptop has the part YouTube missed. See
  [`SLOW_INTERNET.md`](SLOW_INTERNET.md).
- **The line is slow**: OBS eases the bitrate by itself, and **auto quality** *(off by
  default)* steps it down and back up. Use it with a stream key, not OBS's "Connect account",
  where a step would end the broadcast.
- **OBS or CricketStream crashes**: it's reopened, and the stream and score carry on.
- **The scorer's laptop drops off the wifi**: the last score stays up until it's back.
- **You hear about it**: on every page of the panel, as a Windows notification, and in your
  club's own Discord channel if you add one.

---

## How it works

```
Scorer's laptop          Streaming laptop           YouTube
────────────────         ──────────────────         ───────
NV Play / PCS Pro  ───>  CricketStream       ───>  OBS Studio  ───>  Live Stream
(scoring software)       reads output file          + Overlay
                         every 2-3 seconds          browser source
```

The scoring software writes a file on every ball. The server reads it and sends the data to an overlay running inside OBS. OBS mixes the overlay with your camera and streams to YouTube.

No scoring software? A phone at `/scoring` takes the place of the scorer's laptop — same overlay, same graphics. See the next section.

Interested in the internals? [`ARCHITECTURE.md`](ARCHITECTURE.md) has the full picture —
data sources, the journey of a single ball, module map and security model — with diagrams
that render right on GitHub.

---

## No scoring software? Manual scoring

Not every club uses NV Play or PCS Pro — and even for clubs that do, the scorer's feed
occasionally isn't available. **You can still stream with the full broadcast overlay.**

Open **`http://localhost:5000/scoring`** on a phone or tablet and score the match ball by
ball with big, tap-friendly buttons. Every press drives exactly the same pipeline the
scoring software would — the scorebar and ticker, wicket cards with dismissals spelled out,
milestones, boundary flashes, instant replays, the worm chart, the ball-by-ball database,
and the highlights compiler all work identically.

<b>Setup takes a minute:</b> enter the two team names, paste each XI (one name per line —
or leave it blank and players are named automatically), set the overs, pick who bats first,
and start scoring.

- **Big buttons** — dot, 1, 2, 3, 4, 6, and 5 for overthrows; wides, no-balls, byes and leg
  byes with the runs taken; a wicket flow that asks how out and who by. A run out asks for the
  runs completed, who's out and who faces next. For a wicket off a wide, no-ball or bye, press
  that button first: the ways to be out are at the bottom of it.
- **Retire a batter** — not out (hurt, or at a junior's limit), who can come back in, or out.
- **Undo anything** — the button says what it will take back. Every ball is recorded as an event, and undo replays the innings
  without the last entry, so the book is always exactly right — even undoing back across
  the innings break.
- **Rain** — "Rain: overs / target" changes the overs in the innings and, in the chase, the
  target the umpires give you. The graphics and the result follow it.
- **Bowler and batter prompts** — at the end of each over the page asks who bowls next;
  when a wicket falls it names the next batter in, with a one-tap change if the order
  differs on the day.
- **Restart-safe** — the session saves after every ball. If the laptop restarts or the
  phone battery dies, reopen the page and carry on from the same delivery.
- **Bad wifi** — taps made with no signal wait on the phone and go in order when it's back.
  The page shows how many are waiting. Keep it open until they've gone: a page refreshed
  with no signal can't load again until the signal's back, though the taps are kept.
- **Score from the boundary** — with remote access enabled (Tailscale, or
  `bind_host = 0.0.0.0` on club Wi-Fi), a volunteer can score from a deckchair while the
  laptop streams. The page is protected by the same club password as the control panel.

On match day, CricketStream asks how the game is being scored — choose **Manual
scoring** and it shows a QR code that opens the page on a phone. If your scorer does run NV Play, the file feed
remains the better option (zero extra effort on your side) — but the manual page is also
a ready-made **plan B if the scorer's feed drops out mid-match**.

> PlayCricket-powered extras (auto fixture detection, season stats on player cards, club
> badge matching) are optional either way — manual scoring works with none of them
> configured, which also makes it the quickest way for clubs **outside the ECB/PlayCricket
> ecosystem** to use this project.

---

## NV Play on separate hardware

If NV Play has to run inside a Windows VM (common on a Mac), keeping that VM on the same
machine that's also running OBS and the server can push it past its thermal limit — a VM
crash mid-match takes the scorer's progress with it.

**The bridge** lets NV Play run on a second, cheap machine instead (an old laptop, a
mini PC — anything that can run NV Play). Run CricketStream there and choose *Scorer's
machine, elsewhere* on its setup page — it asks for the NV Play output folder and shows a
connection token — then paste that machine's URL and token into
the control panel's "NV Play on separate hardware" fields instead of the PCS output folder.
Works over the same Tailscale connection used for remote access.

Full setup steps, a security rundown, and troubleshooting: **[`BRIDGE.md`](BRIDGE.md)**.

---

## Running the stream on a second laptop

Keep the scorer's laptop scoring and nothing else — the streaming laptop runs OBS, the
server and the overlay, and can be restarted or fiddled with mid-match without reaching
across to the scorer. The scoring laptop runs the same CricketStream download, set up as
*The scorer's laptop*, and the streaming laptop finds it on the club wifi
automatically (no address to type). This is the option for two laptops already on the
same local network; use the NV Play bridge above instead if they aren't (e.g. reached
over Tailscale).

Full setup steps and troubleshooting: **[`TWO_LAPTOP_SETUP.md`](TWO_LAPTOP_SETUP.md)**.

---

## A touch screen in the clubhouse *(optional)*

A Raspberry Pi with a touch screen, on the clubhouse wall, can run the whole stream: **Start
the stream** switches the streaming laptop on (Wake-on-LAN), opens OBS and gets match day
ready; the match-day checklist, **Go live**, the YouTube title and the cameras are big
buttons; the score fills the screen for the bar, with a picture of the stream in the
corner that goes full screen when tapped; and **Finish** ends the stream and switches the
laptop off again. A PIN keeps the controls to the people who should have them.

Between matches it shows **the club's stats**: every player's record from PlayCricket,
filtered by club (before and after a merger) and by men's, ladies' and junior cricket,
with a search for your own name. It's off unless you switch it on (the streaming laptop's match-day screen → *Clubhouse
screen*), and nothing about it is specific to one club. Setup, including the laptop's
Wake-on-LAN: **[`CLUBHOUSE_SCREEN.md`](CLUBHOUSE_SCREEN.md)**.

---

## Requirements

**Hardware:**
- Any laptop or PC running Windows or macOS, ideally with a hardware video encoder (most recent AMD, Intel and NVIDIA graphics have one). A mini PC of about £400 is plenty: [Tested computers](TESTED_COMPUTERS.md) has the measurements
- A camera (HDMI camera via capture card, USB webcam, an IP camera, or a phone — see below)
- An internet connection at the ground with at least 1 Mbps upload (2-4 Mbps for a clean
  720p): a 4G router is fine. A slow line? See [`SLOW_INTERNET.md`](SLOW_INTERNET.md)

**No camera? Use a phone.** A spare phone makes a good first camera, and at least one club
streams this way. An app such as [DroidCam](https://droidcam.app) (Android and iPhone)
turns the phone into a camera for the laptop, over the wifi or a USB cable:

1. Install the app on the phone and DroidCam's client or its OBS plugin on the streaming
   laptop, and connect them as DroidCam's own instructions say. USB is steadier than wifi,
   and keeps the phone charged.
2. In OBS, add it to the **Main** scene: **Sources → + → Video Capture Device** (pick
   DroidCam), or **DroidCam OBS** if you use the plugin.

That's all. With no camera address in the control panel's Cameras card, CricketStream looks
after the camera you've added: it keeps it below the scorebar, fits it to the screen
(unless you've sized it yourself), adds it to the **Replay** scene so the picture doesn't
lag after a replay, and watches it for a frozen picture. The match-day checklist and the
pre-match check say what it's sending.

- **Turn the phone sideways** (landscape), mount it on a tripod and plug it in.
- **Stop it sleeping, and silence calls** (Do Not Disturb): either freezes the picture.
  If the picture does freeze, CricketStream says so, with what to check on a phone.
- **Picture quality:** DroidCam's free version sends 640x480, which looks soft on a
  stream; DroidCam Pro sends 720p or 1080p. The pre-match check tells you which you have.

**Software (all free):**
- [OBS Studio](https://obsproject.com) — streaming software
- CricketStream — one file, nothing else to install (see Quick start)
- [NV Play](https://www.play-cricket.com/website/np_downloads) — scoring software (Windows) or PCS Pro
  *(optional — the [manual scoring page](#no-scoring-software-manual-scoring) replaces it entirely)*

**Optional:**
- A PlayCricket API key — for automatic match detection
- An Anthropic API key — for AI over commentary, match reports, and social posts (a few pence per match)
- [FFmpeg](https://ffmpeg.org/download.html) — only for the highlights reel and social clips

---

## Quick start

New to this? Read your platform's quick start first:

- **Windows:** [`SETUP_GUIDE_WINDOWS.md`](SETUP_GUIDE_WINDOWS.md)
- **macOS:** [`SETUP_GUIDE_MAC.md`](SETUP_GUIDE_MAC.md)
- **No coding experience at all?** [`FOR_NON_TECHNICAL_USERS.md`](FOR_NON_TECHNICAL_USERS.md) walks you through every step in plain English.

**One file. You run the same one every time — on every machine.**

1. Download it from the [website](https://bridestowebelstonecc.github.io/Cricket-Live-Stream/#download) or the [releases page](https://github.com/BridestoweBelstoneCC/Cricket-Live-Stream/releases) — `CricketStream.exe` (Windows) or `CricketStream-mac.zip` (Mac, one download covers both Apple Silicon and Intel) — and put it in a folder of its own (say, Documents → CricketStream).
2. Double-click it. That's the whole job.

It works out for itself what still needs doing:

| | |
|---|---|
| **First run** | CricketStream opens in its own window and asks **which computer is this?** — the streaming laptop, or the scorer's laptop — then the setup questions for that one: your club details, a preview of your stream in your colours with every graphic · writes `config.ini` |
| **Every run after** | Opens on this computer's job — on the streaming laptop the match-day screen (**Start match day**: OBS, today's fixture, season stats, pre-flight check, then the control panel in the same window, logged in); on the scorer's laptop, sharing the score, with a green light when the streaming laptop is collecting it |

Nothing to install first, no files to edit, no console window and no browser tabs, and nothing to remember on a Saturday morning beyond "double-click the thing I double-clicked last time". Questions it needs answering come up in the window, an **Activity** view shows everything it did (and saves it in `logs/` beside the app), and closing the window asks before it stops anything that's running. Everything setup asked can be changed later from **Settings** in the control panel, live. Everything it keeps — settings, match data, badges, sponsor logos — lives in the folder beside it, so one folder is the whole install (and the whole backup).

> **Two laptops?** The scorer's machine runs the very same file; on its first screen click
> *The scorer's laptop* (or *Set this computer up as an NV Play bridge* when the scorer is
> elsewhere). See [`TWO_LAPTOP_SETUP.md`](TWO_LAPTOP_SETUP.md).
>
> **On a Mac** the same screens open in the browser for now, with a Terminal window behind
> them; the control panel is a web page on every platform, so phones and tablets can use it.

If anything goes wrong, it tells you what and waits — these windows never close on an error you haven't read.

<details>
<summary>Every command, for the curious</summary>

Double-clicking runs the job this machine was set up for. From a terminal, each part can
also be run directly:

```
CricketStream setup            the setup page again (change the club's details or this machine's role)
CricketStream start            match day on the streaming laptop (--remote/--local, --manual/--nvplay)
CricketStream server           just the server: overlay, control panel, scoring page
CricketStream agent [folder]   scorer's laptop on the same wifi
CricketStream bridge           scorer's machine elsewhere (token-gated, over Tailscale)
CricketStream simulate         rehearse with a simulated match (--list for scenarios)
CricketStream obs-setup        build OBS's scenes and sources (OBS must be open)
CricketStream telemetry        log bandwidth, drops and match context to diagnostics/
CricketStream camera-encoder   read a Reolink camera's own encoder settings
CricketStream refresh-cam      reload the OBS camera source on a timer (RTSP drift)
CricketStream quality-test     drive the quality ladder down and back while live
```
</details>

---

## Control panel

On the streaming laptop the control panel opens in CricketStream's own window when match day
starts, already signed in. It's also at `http://localhost:5000/control` in any browser.

**From a phone or tablet:** choose **Phones and tablets too** on the match-day screen (it
needs a club password), then click **This machine** in the panel for a QR code to scan.

The pages down the side follow the day, then the club's set-up:

| Page | What's there |
|---|---|
| **Before the match** | The match-day checklist, **Ready for the match?**, today's match, the practice match |
| **On air** | What's going out, the cameras, **Play it again**, what to put on screen, breaks, the stream's quality now, ending the stream |
| **After the match** | The match report and social posts, match page, social clips, highlights, match data |
| **Scoring** | Where the score comes from: the scorer's laptop on the same wifi, this laptop's own folder, or the scorer's machine elsewhere |
| **Cameras & replays** | Connecting and checking the cameras, replays, camera cuts, the AI camera spotter and operator |
| **Graphics** | The scorebar's style and size, which graphics show, team colours, the QR code, AI commentary |
| **Players & sponsors** | The squad roster, the weekend sponsor, each player's sponsor |
| **Pictures** | Club badges, player photos, sponsor logos and match photos, from a phone too |
| **YouTube & sharing** | The broadcast's title, description and privacy; the video's chapters and thumbnail |
| **This laptop** | Settings, OBS, the stream's usual quality and the upload test, accounts and keys |

- **Every setting saves itself.** The top bar says Saved, Saving or Not saved.
- **Find a setting** (Ctrl K) looks across every page.
- **Simple or Everything** (This laptop): Simple hides what a club sets once, so a volunteer
  sees only what running a match needs.
- **Back to normal** puts camera 1 on and takes down the weather and any break.
- Keys from `config.ini` load by themselves; you don't type them again.

---

## What each feature needs

The scorebar and the graphics drawn from the score need only a score: NV Play, PCS Pro, or
[a phone](#no-scoring-software-manual-scoring). The rest:

| To get | You need |
|---|---|
| Today's fixture, opposition, badges, XIs, head to head, league table, season figures, club milestones, win predictor, starting by itself | A PlayCricket API key (free) |
| Instant replays, the replays in breaks, camera cuts, crash recovery | OBS on the streaming laptop (set up for you) |
| Highlights, social clips, side-on wicket replays | [FFmpeg](https://ffmpeg.org/download.html) (free); side-on also needs a second camera |
| AI commentary, match reports, social posts, the camera spotter | An Anthropic API key |
| YouTube's title and settings, chapters, links into the video, viewer figures | Signing in to YouTube |
| Commentary from a phone | A phone on the same wifi |
| Alerts on Discord | A webhook link from your club's Discord |
| Weather, manual scoring, practice matches, junior mode, the match page | Nothing extra |

---

## Player photos

Player cards show a circular headshot next to the batter's name and season stats.

**Setup:** control panel → **Pictures** → Player photos → **Add photos…**, naming each
after the player. With the squad roster entered, the page lists who still needs a photo,
with an **Add photo…** button beside each. Because NV Play provides surnames only, the
overlay matches names loosely, so you don't have to be exact — any of these names will
match a batter shown as "Smith":

```
Smith.jpg
smith.png
J_Smith.jpg
JOHN_SMITH.png
```

Square images around 400x400 work best. Supported formats: JPG, PNG, WebP. No restart
needed — add a photo and it appears the next time that batter comes in. If no photo is
found, the card simply shows initials instead.

The photos are kept in `headshots/` beside CricketStream; a club that keeps them elsewhere
can point This laptop → **Where pictures are kept** at that folder.

For players who share a surname (brothers are common at club level), you can also name a
photo by **shirt number** — `21.png`, `28.jpg` — and the squad roster (below) will pin it
to the right player.

---

## Squad roster

NV Play only sends surnames, so two brothers both show as "Smith", and a player with two
PlayCricket accounts can appear twice in the stats. The squad roster solves both.

In the control panel, **Players & sponsors → Squad roster → Fill from PlayCricket** lists
everyone who's played for the club in the last year: tick who to add. PlayCricket has no
shirt numbers, so they go in as `? = Name`; put a number to anyone who shares a surname.
Or type them in, one player per line, **shirt number** to **full name**:

```
21 = Steve Smith
28 = John Smith
14 = Paul Smith
```

The PCS Pro template sends each batter's shirt number alongside their name, so the overlay
uses the number to look up the correct full name — and from there the correct photo and the
correct season stats. Brothers no longer get mixed up, and where a player has more than one
PlayCricket account the stats use their most-played (regular) account automatically.

You only need to do this once per season, and only for players whose surname is shared or
ambiguous. Everyone else resolves fine by surname alone. For this to work, the scorer's
NV Play / PCS Pro squad must have shirt numbers assigned, and NV Play has to be using CricketStream's
`scoreboard.template` (the scorer's laptop's window says whether it is, and how to choose it).

**Checking a player's stats match.** If a card shows a photo but no stats (or you suspect
the wrong record), open this in a browser while the server is running:

```
http://localhost:5000/player/stats?name=SURNAME&debug=1
```

It lists every player sharing that surname in the season data, how many innings each has,
and which record the overlay will use — making it obvious when a name is ambiguous (add
those players to the roster) or when someone has a duplicate PlayCricket account.

---

## Player sponsors

Each player can have their own sponsor for the season, shown as **Sponsored by** and the
sponsor's logo at the foot of that player's card.

1. Put the sponsors' logos in **Pictures → Sponsor logos** (or straight into the
   `sponsors/` folder beside the app). A PNG with a transparent or white background looks
   best: it sits on a small white plate. Name each file after the sponsor
   (`Acme Builders.png`) and it's found by itself; **Rename** there changes a logo's name
   everywhere it's used.
2. In **Players & sponsors → Player sponsors**, add a row per player: their full name
   (the squad roster's names are offered), the sponsor's name, and the logo if it wasn't
   found by name. Each row saves itself.

The sponsor's name shows instead when there's no logo, or the logo won't load. Only our
own side's cards carry one, never in a junior match, and not when the scorebar's name could
be two players (two Smiths, one sponsored): add shirt numbers to the squad roster and
it's settled. Every second on screen goes into the sponsor airtime report as
"Acme Builders (Peter Smith's player card)".

---

## Club badges

Club badges appear beside the team names, matched by PlayCricket club ID. **Most arrive by
themselves**: fetching today's match brings in the badge of a club that hasn't got one yet,
from its public PlayCricket page, and **Pictures → Get this season's badges from PlayCricket**
does the whole season at once. Add or change any badge on the **Pictures** page, which shows
how each will look on the stream. See [`CLUB_LOGOS.md`](CLUB_LOGOS.md).

---

## Platform support

| | Windows | macOS |
|---|---|---|
| Full feature set | yes | yes |
| NV Play native | yes | Via VMware Fusion (free) |
| OBS streaming | yes | yes |
| Download | `CricketStream.exe` (x64; `CricketStream-arm64.exe` for Arm) | `CricketStream-mac.zip` (Apple Silicon + Intel) |

A Linux build (`CricketStream-linux`) is published too, for the scorer agent or bridge on
a spare machine, or for running the server headless.

For Mac users running NV Play: see [`MAC_VM_SETUP.md`](MAC_VM_SETUP.md) for running NV Play
inside a free Windows virtual machine while streaming natively from macOS.

---

## File structure

What you download is one file. Everything below it is created as you use it, beside the app:

```
CricketStream/
├── CricketStream.exe          The whole app (CricketStream + CricketStream.command on a Mac)
├── config.ini                 Your setup answers, API keys, OBS password, and the club
│                              password as a hash, never the password itself (written by setup)
├── match_state.json           Control-panel settings (made on first run)
├── match_data.db              Ball-by-ball database
├── backups/                   Copies of it, config.ini and match_state.json, the last 10 days used
├── logos/                     Club badges (Pictures page)
├── headshots/                 Player photos (Pictures page)
├── socials/                   Match photos for social posts (Pictures page)
│   ├── 1st/ 2nd/ 3rd/         Optional per-team photo folders
│   └── youth/                 Stock photos for youth posts (safeguarding)
├── sponsors/                  Sponsor logos (Pictures page)
├── logs/                      The activity log, one file a day (the last 60)
└── diagnostics/               Match-day telemetry CSVs
```

**Forgotten the club password?** `config.ini` only holds a scrambled copy, so it can't be
read back. Type a new one after `club_password =` in `config.ini` and start CricketStream
again: it's scrambled at the next start.

The overlay, control panel, scoring page, fonts and NV Play's scoreboard template are all
built into the app. **Put a file of the same name beside it and that copy is used
instead** — so `overlay.html` or `control.html` can still be edited and picked up with a
browser refresh, no rebuild and no restart.

The source repository:

```
/
├── cmd/cricketstream/         The app's entry point: role dispatch and subcommands
├── internal/
│   ├── server/                The stream server: every HTTP route, PCS parsing, OBS ops, the ball DB
│   ├── app/                   The window: first screen, match-day screen, alerts, scheduled start
│   ├── launcher/              Match day on the streaming laptop: fixture, OBS, server, pre-flight
│   ├── setup/                 The first-run setup page
│   ├── scoring/               The scorer's-book engine behind /scoring and the simulator
│   ├── simulate/              Match simulator — rehearse the whole broadcast, no scorer needed
│   ├── obs/ obsws/            OBS prep (config while closed), setup (scenes over WebSocket), the client
│   ├── agent/ bridge/         The scorer's-laptop agent and the token-gated NV Play bridge
│   ├── clubhouse/             The optional clubhouse touch screen (the laptop's link, the Pi's page)
│   ├── tools/                 Telemetry, camera encoder read-out, camera refresher, quality-ladder test
│   ├── resultcard/ matchpage/ socialclips/ winpredict/ voice/ logobg/   Post-match and extras
│   └── …                      Shared helpers (INI, Python-compatible formatting, assets)
├── overlay.html               OBS browser source overlay (1920x1080), built in
├── control.html               Operator control panel (served at /control), built in
├── scoring.html               Manual ball-by-ball scoring page (served at /scoring), built in
├── talk.html talk_out.html    Commentary from a phone: the phone's page, and OBS's source
├── scoreboard.template        NV Play output template, built in
├── fonts/ brand/ graphics/    Built-in fonts, brand assets and OBS graphics
├── scripts/                   makebrand (brand assets), renderscorebar (scorebar screenshots)
├── config.example.ini         Every config.ini setting, documented
├── match_state.example.json   Settings template
└── docs/                      GitHub Pages landing page
```

> **`config.ini` and `match_state.json`** are git-ignored — they hold your API keys and
> OBS password once configured. The repo ships `config.example.ini` and
> `match_state.example.json` as safe templates; the setup page writes `config.ini` for you.

---

## Cost comparison

| Provider | Annual cost |
|---|---|
| Professional broadcast graphics | £2,000–£10,000+ |
| **CricketStream Overlay** | **Free** |
| Optional AI features (commentary, reports, posts) | a few pence per match |
| Optional PlayCricket API | Free |

The only costs are what you're likely already paying: a camera, a laptop, and a YouTube account.

---

## Version history

**v3.0.0 (beta)** — the whole app rewritten in Go as one download, then built on: see
[What's new](#whats-new). It stays in beta until it has been through real matches.

**v2.x** — the Python edition, on the [`python` branch](../../tree/python). It brought
player cards, the ball-by-ball database, manual scoring, social clips and the win predictor.

**v1.0** — the first release: a live scorebar, wicket cards, replays and highlights.

Every version in full: [`CHANGELOG.md`](CHANGELOG.md). How the Go edition was ported:
[`PORTING.md`](PORTING.md).

---

## Contributing

Contributions are welcome — see [`CONTRIBUTING.md`](CONTRIBUTING.md) for how to get started. If you add support for additional scoring software, fix bugs, or improve the overlay design, please open a pull request. If your club uses this and improves it for your own needs, please share the changes so other clubs can benefit.

---

## Acknowledgements

Built by Bridestowe & Belstone CC, Devon Cricket League.
Scoring data via NV Play and the PlayCricket API (ECB).
AI features powered by Claude (Anthropic).
Weather data via Open-Meteo.
Streaming via OBS Studio.

---

## Code signing policy

**The Windows downloads aren't code signed yet**, so Windows asks once before the first
run (More info → Run anyway). CricketStream has applied to the
[SignPath Foundation](https://signpath.org) for its free code signing for open-source
projects. The first application (December 2026) was turned down because the project was
too new to be widely known; it will apply again once more clubs use it.

Once accepted: free code signing provided by [SignPath.io](https://about.signpath.io),
certificate by [SignPath Foundation](https://signpath.org). The Windows downloads
(`CricketStream.exe`, `CricketStream-arm64.exe`) will then be signed, and Windows will
show **SignPath Foundation** as the publisher; the file's own details name Bridestowe &
Belstone CC. They are built only by this repository's
[release workflow](.github/workflows/build-executables.yml), on GitHub's own build machines,
from the source code here — nothing built anywhere else will be signed. Every signing
request will be approved by hand by an approver before anything is signed.

| Role | Who |
|---|---|
| Committers and reviewers | [@BridestoweBelstoneCC](https://github.com/BridestoweBelstoneCC) |
| Approvers | [@BridestoweBelstoneCC](https://github.com/BridestoweBelstoneCC) |

Changes from anyone not listed as a committer are reviewed by a reviewer before they're
merged — including Dependabot's dependency updates, which go through the same tests as
any other change. Everyone listed uses two-factor sign-in for GitHub and SignPath.

## Privacy

CricketStream doesn't collect anything about you or your club, and sends nothing to its
authors, to SignPath, or to anyone else on its own account: no analytics, no tracking.
Everything it keeps — settings, match data, photos, logs — stays in the folder beside
the app (and its window's cache in `%LOCALAPPDATA%\CricketStream`).

It talks to these services, only to do what you've asked it to:

| Service | When | What it sends |
|---|---|---|
| PlayCricket (play-cricket.com, resultsvault.co.uk) | Fetching today's match, scorecards, season stats | Your club ID and API key |
| YouTube (Google) | Only if you sign in to YouTube from the control panel | The stream title and settings you choose |
| Anthropic (Claude) | Only if you add an AI key and use the AI features | Match facts and figures for commentary and reports; with the camera spotter switched on, camera snapshots |
| Open-Meteo | The weather graphic | Your ground's location |
| Cloudflare | The upload speed test; a Cloudflare Tunnel only if you switch one on | Test data; the control panel's traffic through the tunnel |
| GitHub | Checking for a newer version | Nothing beyond the request itself |
| Discord | Only if you paste a webhook link into Settings → Alerts on Discord | The alert's words and your club's name |
| RainViewer, OpenStreetMap | The rain radar, when it's shown | Your ground's location (as map tiles) |

Each service's own privacy policy covers what it does with what it receives.

## What CricketStream changes on your computer

CricketStream is a single file with no installer. Everything it does to the computer is said
in its window (and the activity log in `logs/`) as it happens:

- **OBS** (on the streaming laptop, when it starts match day): switches on OBS's WebSocket
  server with a password, the replay buffer and the video settings for your connection;
  picks a hardware encoder if OBS is using the software one; adds its scenes and sources
  (Main, Replay, the Overlay); pauses OBS's update check during match day, switching it
  back on afterwards; and, unless the backup recording is switched off, records the match
  into `match-recordings` in the replay folder (the oldest recordings go when the drive is
  under 20 GB free, never today's). `[OBS] manage_obs = no` in `config.ini` leaves OBS alone.
- **NV Play**: puts `scoreboard.template` in NV Play's Templates folder (an older copy is
  kept as `scoreboard.template.old`).
- **A desktop shortcut**, if you leave that ticked on the first setup.
- **An icon by the clock** while it's open, and its notifications (Windows keeps its own
  note of whether you've dragged the icon onto the taskbar).
- **Windows Firewall**: Windows itself asks whether CricketStream may use the network; you
  choose.
- **Only if you switch on the clubhouse screen**: it listens for the screen on port 5096,
  and *Open CricketStream when Windows starts* adds it to Windows' startup apps (Settings →
  Apps → Startup lists it; untick the box to remove it).
- **Only while commentary from a phone is switched on**: it listens for the phones on port
  5095, and adds a `Commentary` source to its OBS scenes and a filter to each camera's
  sound (so the ground dips under a voice).

**Removing it:** close CricketStream, then delete its folder, the desktop shortcut and
`%LOCALAPPDATA%\CricketStream`. Its OBS scenes stay in OBS until you delete them there, and
NV Play's template until you delete it from NV Play's Templates folder.

---

## Licence

See the [`LICENSE`](LICENSE) file in the repository. Free to use, modify, and distribute for your club.
