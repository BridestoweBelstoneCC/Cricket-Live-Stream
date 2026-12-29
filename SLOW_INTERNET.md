# Streaming on a slow line

A club ground's internet is often a 4G or 5G router, or a long copper line to the
pavilion. What matters for a stream is the **upload** speed (the laptop sending video
out), which is usually far lower than the download speed a provider advertises. This page
says what CricketStream does about a slow line by itself, and what a club can do, cheapest
first.

**Ready for the match?** at the top of the control panel's **Before the match** page (and the
pre-match check on the match-day screen) tells you how your line looks: the **Upload
speed** and **Wifi or cable** rows, with what to do. Each has a **Go there** button.

---

## What the upload speed gets you

CricketStream streams at about three-quarters of the measured upload, leaving room for the
line to dip:

| Upload (measured) | What CricketStream streams | What viewers see |
|---|---|---|
| under 1 Mbps | — | Not reliably. Something below has to change first. |
| 1 – 2 Mbps | 720p, 800 – 1,500 kbps | Fine on a phone, soft on a TV; a dip makes it pause |
| 2 – 3.7 Mbps | 720p, 1,500 – 2,800 kbps | A clean 720p |
| 3.7 – 6 Mbps | 1080p, 2,800 – 4,000 kbps | Good 1080p |
| 6 Mbps and over | 1080p, up to 6,000 kbps | As good as YouTube shows it |

Measure it at the ground, on the streaming laptop, **at about the time of a match**:
**This laptop → Stream quality → Test the upload now**. A mobile line is busiest (slowest) at
weekends and in the evening, so a test on a Tuesday morning flatters it, and a test taken
at home says nothing about the ground (the pre-match check says when it was taken on a
different network).

Then set the **Usual bitrate** in the same card to what the test suggests: it's the
bitrate every match starts at.

---

## What CricketStream does by itself

- **OBS's Dynamic Bitrate** (switched on by OBS setup) lowers the bitrate for a few
  seconds when the line can't keep up, with no gap in the stream.
- **Auto quality** (This laptop → Stream quality, off by default) steps the bitrate down when
  the line keeps struggling and back up after 10 clean minutes, at a break in play. It
  keeps the picture size (720p or 1080p): it changes only the bitrate. Each step is a gap
  of about 5-10 seconds, so it's worth having on a tight line and not needed on a good one.
  Not with OBS signed in to YouTube ("Connect account"): a step would end the broadcast;
  use a stream key instead.
- **The stream comes back after an outage.** When the line drops out and returns, the
  stream is restarted once the line is really back, even if the first attempt failed.
- **The backup recording** (on by default) records the whole match on the laptop, so a
  long outage loses nothing: upload it afterwards.
- **Replays never use the internet**: they're cut from OBS's own buffer on the laptop.

---

## What you can do, cheapest first

1. **A network cable from the laptop to the router.** Wifi between the laptop and the
   router drops and resends packets under a stream's steady load, which looks just like a
   slow line. If the router is in another room, a long cable or a pair of powerline
   adapters will do. The pre-match check's **Wifi or cable** row says which you're on.
2. **Keep the line for the stream.** Everyone's phones on the clubhouse wifi share the
   same upload: switch off a guest network on match days, or give the streaming laptop
   its own. On the laptop itself, pause Windows Update and cloud backups (OneDrive,
   Dropbox, Google Drive) for the afternoon.
3. **Choose "Normal latency" in YouTube Studio** (the stream's settings). It gives viewers'
   players the most video in hand to ride out a dip. Ultra-low latency buffers at every
   wobble.

**If the internet is a 4G or 5G router:**

4. **Read its signal** in the router's admin page (often `192.168.1.1` or `192.168.0.1`;
   the password is on a sticker underneath). Look for **RSRP** and **SINR**:

   | | Good | Usable | Poor |
   |---|---|---|---|
   | RSRP | above -90 dBm | -90 to -105 dBm | below -105 dBm |
   | SINR | above 13 dB | 0 to 13 dB | below 0 dB |

   Rough guides only, but a poor reading means the next two steps matter more than the
   router.
5. **Move the router**: high up, at a window facing the nearest mast, away from metal
   (a steel roof, a fridge, the scoreboard). Watch RSRP/SINR as you move it, and run the
   upload test again.
6. **An outside aerial.** Many 4G/5G routers have sockets for one (SMA or TS-9). On a weak
   signal this is often the biggest single improvement, for much less than a new router.
7. **Try before you buy.** Before paying for a 5G router or a different network, take a
   phone that has it to the ground at match time, turn on its hotspot, join the streaming
   laptop to it and run **Test the upload now**. The coverage map on a network's website
   is a prediction; the test is what you'll actually get. Buy from somewhere that takes
   returns.

**If nothing gets it above about 1 Mbps:** set a low **Usual bitrate** (800-1,000 kbps at
720p) and expect pauses, or stream nothing and upload the backup recording after the
match.
