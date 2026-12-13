# Tested computers

What a streaming computer needs for CricketStream, from computers that have run match day
under test, and what a club can expect to spend.

**Short version:** what matters is the graphics chip's **video engine** (the part that encodes
the stream and decodes the cameras), not a big processor. A Windows mini PC of about £400,
with a recent AMD Ryzen or Intel Core processor, should be enough for 1080p with two cameras.
A cheaper one (an Intel N100/N150 box, about £300) has the right kind of encoder but much
weaker graphics: plan on 720p, and test it before relying on it.

Prices are UK prices from December 2026.

## Computers tested

| Computer | Paid | Processor / graphics | Result |
|---|---|---|---|
| AZW SER9 mini PC (Bridestowe & Belstone CC's streaming PC) | £699 | AMD Ryzen 7 255 (8 cores, 16 threads), Radeon 780M, 20 GB memory, 1 TB | Passed the fault test and the benchmark, with a lot to spare. Details below. |

Add yours: see [Testing a computer](#testing-a-computer).

## AZW SER9 (December 2026)

Windows 11, OBS 33.0.3 using the AMD hardware H.264 encoder, streaming 1080p at 30 frames a
second and 6000 kbps to a receiver on the same computer.

### Benchmark

Match day as the app runs it (a simulated 50-over match, replays and the replay buffer, the
backup recording, the graphics) with looping 1080p30 camera files decoded on the graphics
chip. Each stage ran for 3 minutes.

| Stage | Frames missed | Stream dropped | Processor busy | OBS's share | Video engine busy | Frame time |
|---|---|---|---|---|---|---|
| 1. Two cameras | 0% | 0% | 6% | 2.7% | 34% | 1.4 ms |
| 2. Four cameras (two shown picture-in-picture) | 0% | 0% | 7% | 3.5% | 31% | 2.2 ms |
| 3. Four cameras, half the processor kept busy by other work | 0% | 0% | 59% | 4.0% | 31% | 2.2 ms |
| 4. Four cameras, all of the processor kept busy | 0.45% | 0% | 100% | 3.7% | 30% | 2.4 ms |

- About 6,180 kbps reached the receiver in every stage.
- The computer never slowed itself down for heat (Windows' performance limit stayed at 100%).
- Stage 4's missed frames are under one in 200, which viewers wouldn't notice. The
  "other work" stands in for things a club might also run: a browser, a scorer's virtual
  machine, or simply a weaker processor.
- A frame has 33 ms to be drawn at 30 frames a second; this one took under 2.5 ms.

### Fault test

`TestMatchDayWithEverythingOn` (about 36 minutes): passed all 13 stages. It kills and hangs
the server, crashes and freezes OBS, drops and slows the line and breaks the scorer's file
while measuring what reaches the receiver. The stream was back 8 seconds after a 10-minute
outage ended, and the backup recording and replays carried on throughout.

### A real practice match

With the installed OBS and the club's own settings: the processor was 2–4% busy (one peak
of 15%) and the graphics 3–7%.

### Verdict

More than a club needs: roughly two-thirds of the video engine and nearly all of the
processor are left over with two cameras. That headroom is fine for a club that wants it,
but other clubs can spend less.

## What other clubs need

These are **not tested**. They're judged from the SER9's numbers: the work is in the
graphics chip's video engine and the processor barely matters, so a cheaper chip from the
same families should cope.

| Budget | Example | About | What to expect |
|---|---|---|---|
| Lowest | Intel N150 mini PC (e.g. Beelink Mini S13 or EQ14) | £300–£330 | Intel's hardware encoder (Quick Sync), but graphics a fraction of the 780M's. Plan on 720p with one or two cameras; test it before match day. |
| Recommended | AMD Ryzen 7 7730U mini PC (e.g. GEEKOM A5) | £380–£450 | Same AMD encoder family as the SER9 with smaller graphics. Should do 1080p with two cameras comfortably. |
| Headroom | AZW SER9 (Ryzen 7 255) | £699 | Tested above. |

What to look for, whatever the make:

- **A hardware video encoder** that OBS can use: AMD (AMF), Intel Quick Sync or NVIDIA
  NVENC. CricketStream switches OBS onto it. Without one the processor does the encoding,
  which is where cheap computers fall over.
- **Windows 11** and **16 GB of memory**.
- **A wired network port**, so the stream can go on a cable, not the ground's wifi.
- **Enough disk for the day:** the backup recording at 6000 kbps is about 2.7 GB an hour.
- A laptop works too. The same rules apply, and it must be plugged in: Windows slows a laptop
  on its battery, and CricketStream warns about it.

## Not covered yet

- **Real network cameras (RTSP).** The benchmark plays video files, so the network side of a
  real camera isn't measured.
- **YouTube and a ground's real internet line.** The stream went to a receiver on the same
  computer.
- **A hot day.** The tests ran indoors in December.
- **The cheaper computers in the table above**, until someone runs the tests on one.

## Testing a computer

Both tests are opt-in Go tests in `internal/integration` (Windows only). They need Go,
[FFmpeg](https://ffmpeg.org/download.html) on the PATH, and a **portable** copy of OBS
(unzip OBS's zip, put an empty `obs_portable_mode.txt` beside `bin`, and start it once on its
own and close it). Close every other OBS first: the tests refuse to run otherwise, and fail
if the installed OBS's settings change. Never point them at the installed OBS.

**Benchmark** (about 15 minutes):

```bat
set CRICKETSTREAM_OBS_PORTABLE=C:\obs-portable
set CRICKETSTREAM_BENCH=1
set CRICKETSTREAM_BENCH_OUT=C:\bench-results
go test ./internal/integration/ -run MatchDayBenchmark -v -count=1 -timeout 60m
```

Each stage prints a `BENCH` line, and `bench.json` in `CRICKETSTREAM_BENCH_OUT` has the
lot. It fails only if stage 1 (two cameras) misses more than 1% of frames: the later stages
show how much is left over. Run it as the signed-in user at the desktop (not over a remote
shell session): OBS needs the desktop.

**Fault test** (about 36 minutes): `CRICKETSTREAM_MATCHDAY=1` with the same OBS setting, and
`-run MatchDayWithEverythingOn -timeout 70m`.

To add a computer here, open a pull request with a row in [Computers tested](#computers-tested),
a section like the SER9's, what you paid, and your `bench.json`.
