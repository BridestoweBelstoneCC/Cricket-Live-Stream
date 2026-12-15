# AI camera operator — research (branch `autocam-research`)

The idea: one fixed, high-resolution camera sees the whole ground, and software crops a
moving, zooming 1080p "virtual camera" out of it that follows play like a person on a
fluid head would. Nobody has to operate it, and nothing moves on the mast.

This folder is research tooling in Python, kept off `main`. Nothing here runs on match
day. The footage it was tried on (last season's streams, `old-streams/`) and everything it
writes (`autocam/work/`) are git-ignored: they're big, and they're real people.

## Phases

| # | Phase | Needs | Status |
|---|---|---|---|
| 0 | Branch, tooling, test clips from last season | — | done |
| 1 | **Seeing**: find every player (off-the-shelf detector + tracker), and try for the ball | GPU | players yes, ball no (below) |
| 2 | **Directing**: rules that choose the shot from what's seen, smoothed like a camera operator; render it | — | first version; needs busy clips to tune |
| 3 | **Training**: label events from our own footage (the burnt-in scorebar says when each ball was bowled and what happened), train a "what's happening now" model and a cricket-ball detector | GPU, labelled footage | not started |
| 4 | **The right camera**: a fixed 4K (or two-camera panoramic) view from the new position, so a crop is still sharp at 1080p | a camera decision, footage from it | waiting for next season |
| 5 | **Live**: run it on the streaming PC in real time, feeding OBS | — | **built, beta** (below): no neural net, pure Go; off by default; unseen at a real match |
| 6 | **Trust**: fall back to the wide shot when unsure, a panel switch to turn it off, the fault test, a real match | — | not started |

## What we've learned (2026-12-14, last season's 720p side-on streams)

- **Players: good.** YOLO11-L finds ~11 people a frame in the wide shot at 32 fps on an
  RTX 3070 Ti, so real time is easy on a GPU. On the work party footage (new angle)
  people mid-field are ~44px tall and found at 0.8 confidence; far-side ones ~13px, found
  only weakly at 720p (about 40px from a 4K camera).
- **Ball: not seen.** The off-the-shelf "sports ball" class found nothing real. A cricket
  ball at the pitch is about 2px across at 720p, so no model will track it from these
  streams; from a 4K camera it's about 6px, which ball trackers for tennis and badminton
  manage (TrackNet-style, several frames at once). That's phase 3, and it needs footage
  from the real camera.
- **Crop quality.** Framing the pitch is about a 2.1x zoom. From 720p that's a 610px-wide
  window blown up: soft but watchable. From 4K it's 1830px wide, sharper than the 720p or
  1080p stream it goes out on. **The camera's resolution decides the quality**, not the AI.
- **Coverage.** Last season's camera doesn't see the whole outfield, so a shot behind
  square leaves the picture and no virtual camera can follow it. The source has to see the
  entire ground (wide lens or two cameras stitched).
- **Directing from players' movement** works on paper but needs real shots to tune. On a
  dot ball the fielders only walk in (~1 body height a second), so it rightly stays on
  the pitch; the first thresholds fired on tracker id swaps, now filtered. The 4-minute
  clips held almost no real shots, so `motionscan.py` finds the busiest moments in a
  whole match to test on.
- Last season's streams have replays and full-screen cards burnt in; `director.py`
  recognises them (background compared with the clip's median) and ignores them. The
  scorebar's changes (`scoreticks.py`) line up with those cards: free "a ball was just
  recorded" labels for training.

## Delivery mode (the default): bowler, then striker

The user's idea, 2026-12-14: zoom on the bowler running in, and at release cut to the
batter on strike, who plays the shot.

- **The bowler** is whoever runs along the line of the pitch from well beyond one set of
  stumps toward the other (0.5s of it, >=1.5 body heights a second), while the rest of
  the field is still. **The striker** is at the end they run toward.
- The sequence (the user's, 2026-12-14): **run-up** (cut to the bowler, follow them in)
  -> **bowl** -> **cut to the batter**, who plays the shot (batter and keeper, 3s) ->
  **wide**, the whole picture, until the next run-up.
- **Release** is the bowler reaching the bowling crease, a stride before the stumps. They
  often vanish behind the umpire just then, so a hidden bowler is carried on at the speed
  they were running, and reaching the crease that way counts. A new track near where they
  should be is taken as them (the tracker re-numbers people as they pass each other);
  never one that's been there all along, or the non-striker gets taken for the bowler.
- **Look-ahead 2s**: we're only sure it's a run-up half a second in, and last season's
  bowlers from the right came into the picture from its edge about a second before
  release. Holding the picture back 2s lets the cut to the bowler go in where the run
  began. YouTube's own delay is far longer, so nobody watching would notice.
- **Results**: Cullompton clip 7 of 8 balls (bowler shot, then release cut to the
  striker, who's seen playing the shot); North Devon all its balls plus two false
  run-ups at the change of ends (fielders jogging across along the pitch's line), which
  the scorer's feed would rule out live. Torquay: unreliable, because the stumps were
  placed by eye from a 720p frame.
- **Setup per match**: the two sets of stumps' positions (`--stumps`). The strip moves
  match to match, so this needs a click on each set of stumps before the start, or
  finding them automatically (a later job).
- The striker shot is about a 4x zoom: from 720p it's very soft, but the shot can be
  seen. From 4K it would be roughly as sharp as today's wide 720p picture.

## Next season's cameras (the user, 2026-12-14)

- **Wide: Reolink RLC-811A** (8MP 4K, 5x optical zoom). The "work party" video is this
  view. Every crop here would come from its 4K picture: the batter shot would be ~3x
  sharper than in these tests. Still to check: its real RTSP resolution, frame rate and
  bitrate (a 4K picture at a camera's usual few Mbps may show blocking once cropped 4x).
- **Bowler's arm: Reolink RLC-810A** (8MP 4K, fixed lens), at one end.
- Two cameras change the plan for phase 4. The arm camera sees the striker face on when
  the bowling is from its end, and sees the bowler running straight at it when the
  bowling is from the other end. So the director could pick, per over: the run-up from
  whichever camera shows it best, and the batter from the arm camera when they face it.
  CricketStream already has a second-camera scene and cuts to it at the change of ends
  (`camhold.go`), which this would build on.

## Running it

```
py -3.11 -m venv %LOCALAPPDATA%\cricketstream-autocam\venv
...\venv\Scripts\pip install torch torchvision --index-url https://download.pytorch.org/whl/cu128
...\venv\Scripts\pip install ultralytics opencv-python numpy

python detect.py work/clips/cullompton.mp4
python director.py work/clips/cullompton.det.jsonl --stumps 0.398,0.452,0.816,0.482 --render
python director.py work/clips/cullompton.det.jsonl --mode follow --pitch 0.38,0.42,0.84,0.52 --render
```

`--stumps` is the base of each set of stumps, `--pitch` the pitch's box, both as fractions of the frame.

## The live version (in the app, beta)

`internal/autocam` is the director the server runs (`internal/server/autocam.go`), with a
card on the control panel's Match day tab under a WARNING — BETA sticker. Switched on, it:

- reads camera 1's **sub-stream** through FFmpeg at 640x360 grey, ten frames a second:
  about 1ms a frame, around 1% of one core, nothing on the graphics card, so it fits on
  the mini PC's Radeon 780M beside OBS (320x180 scored the same on the old footage; 640
  leaves room for a camera further back). The sub-stream is the one the camera named
  when Find cameras found it (ONVIF: the smallest profile at least 640 wide), else the
  usual makes' sub-stream in place of their main one (Reolink `_main` → `_sub`,
  Hikvision `101` → `102`, Dahua/Amcrest `subtype=0` → `1`, Tapo `stream1` → `stream2`,
  Uniview `s0` → `s1`). The card warns if it's watching a full-size stream, if the
  sub-stream sends under 10 frames a second, or if frames arrive in bursts;
- times each frame by its place in the stream, not when it arrived: a camera on wifi
  stalls and then sends several at once, which (timed by arrival) put the cut to the
  batter 1.4s early or missed the ball. The director is kept for the match through
  reconnects and settings changes, so the bowlers' marks and the bowling end aren't
  forgotten each time the stream drops, and each bowler's mark is their own (by the
  scorer's feed's name): a spinner back for a second spell is known from their first ball;
- measures how busy the field is only in a corridor around the pitch, and after taking
  out any change in the whole picture's brightness: a cloud, the camera's exposure or a
  patch of shade on the outfield used to block real deliveries;
- finds who's moving along the pitch's line (background subtraction), follows them by
  position and speed (no detector ids to lose), and calls a run-up when someone runs
  steadily toward the stumps from well beyond them while the rest of the field is still.
  A pixel that reads as moving but hasn't changed for half a second goes back into the
  background, or a bowler standing at their mark leaves a "ghost" the tracker follows;
- moves **camera 1's crop in OBS's Main scene** (`SetSceneItemTransform`, 30 a second):
  close on the bowler, a cut to the batter at the bowling crease, 3s, then eases out to
  the whole picture. The crop it found is saved in `autocam_restore.json` first and put
  back when it's switched off, when the server stops, and after a crash at the next start;
- holds off for 30s after the scorer's feed says an over's finished (the change of ends
  is fielders jogging along the same line);
- needs the stumps marked once per match (the strip moves): "Mark the stumps" on the card
  shows a frame from OBS, two clicks.

Rules learnt from last season's three matches:

- **Pace or spin.** A run-up at a pace bowler's speed (1.5 body heights a second or more)
  is shown straight away. Anything slower toward the stumps might be a spinner, or the
  non-striker backing up, or a fielder walking in (about 1 height a second, all of them),
  so it's followed with the picture left wide. When the scorer's feed records a ball
  within 25s of one of those reaching the crease, with no run-up to explain it, the
  place they started from is learnt as that end's **mark**; from then on a slow run-up
  from that mark (within 0.1 of the pitch's length) gets the full treatment. So a spinner's
  first ball of a spell stays wide, and every ball after it is followed.
- **One end per over.** Every ball of an over is bowled from the same end. The end is
  learnt from the balls the feed records (the delivery it showed, or else someone it
  saw reaching the crease) and swapped when the feed's overs go whole (`OverEnd`); a
  run-up from the other end is a fielder walking in and isn't followed. Two balls in a
  row from the other end and it changes its mind (an over's end it missed). Before this,
  20-30% of its deliveries were from the wrong end of their over.
- **Too late to show.** A bowler found under 1.2s from the crease isn't zoomed to (it'd
  be on screen for a blink); the cut to the batter still happens at the release.
- **Stopped short.** A runner who stops more than 0.3 of the pitch's length out was never
  a bowler: back to wide. One who stops close to the crease has merged with the umpire or
  the non-striker as they bowl: that's the release.
- **Nothing for 12s after a release**: the ball's being fielded and thrown back.
- **Out of play**: no batter named in the feed, ten wickets down, or the overs used up
  (the innings break had 29 "run-ups" of practice bowling at North Devon).
- Replays and other cut-aways reset the picture of the field it's learnt (`Rebase`).

**How good it is** (each match's whole stream, tuned defaults, the scorebar's ball-by-ball
changes as the answer key):

| Match | Balls | Precision | Recall |
|---|---|---|---|
| Cullompton | 430 | 0.88 | 0.68 |
| North Devon | 353 | 0.76 | 0.68 |
| Torquay & Kingskerswell | 630 | 0.76 | 0.67 |

Precision is how many of its striker cuts came at a real ball; recall is how many balls it
caught. A missed ball isn't a bad shot: the picture just stays wide. Read these as
roughly right, no better: the answer key is the scorebar changing a few seconds after
each ball, so a cut a few seconds early (someone walking in before the real run-up)
still counts as a hit. Earlier settings scored f1 0.82 on Cullompton exactly that way; the
pictures showed the cuts were early, and the rule above fixed them at a small cost on paper.
Checked by eye on example clips (`autocam/work/examples/`): the cut comes as the ball's
bowled, pace and spin. Last season's footage is all from the side-on camera, so this
will need re-tuning on next season's footage, from the wide camera's angle.

**How close** (the panel's "How close it zooms": close, medium, wide; `Settings.Zoom`
1, 1.7, 2.6) widens both close shots; medium is the default. Close is as tight as the
picture allows, which on last season's 720p was soft. It changes at the next ball, with
no restart (a restart would forget the bowlers' marks and the end).

A **delay** setting (0–5s) holds each move back to line up with OBS's picture, which is
buffered behind the sub-stream.

`scripts/autocamsim` runs the same director over a recording:

```
go build -o autocam/work/autocamsim.exe ./scripts/autocamsim
autocamsim -stumps 0.398,0.452,0.816,0.482 -from 600 -dur 120 -side -out clip.mp4 match.mp4
autocamsim -grid -json grid.json -truth match.truth.json -stumps ... match.mp4   # tuning
python scoreticks_full.py match.mp4 match.truth.json     # the answer key: scorebar changes
python evaluate.py grid.json match.truth.json            # each setting scored against it
```

## Licence note

The detector library used for the research (Ultralytics YOLO) is AGPL-3.0. CricketStream
is GPL-3.0, which may be combined with AGPL code, but the combination then carries the
AGPL's network clause. Before anything ships, decide that on purpose or switch to an
Apache-licensed detector (RT-DETR, YOLOX) exported to ONNX.
