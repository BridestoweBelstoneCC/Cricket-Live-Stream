"""The answer key for a whole match, from the stream's own graphics:

- ticks: when the burnt-in scorebar changed for a ball (a dot added to this over's row,
  a digit of the score), which the scorer enters a few seconds after it's bowled;
- replays: the "INSTANT REPLAY" tag in the top corner (the same camera replayed, so it
  looks like live play, and a replayed run-up looks like a real one);
- dims: the end-of-over card, which dims the whole picture: an over's end;
- cutaways: all three of those and the graphic wipes, padded: time that isn't live play
  as the camera saw it. The camera's own stream, which the live version reads, has none
  of them.

Streams the video through FFmpeg at 4 frames a second, so a 5-hour match takes a few
minutes and very little memory.

    python scoreticks_full.py "<match>.mp4" work/full/cullompton.truth.json
"""
import json
import os
import subprocess
import sys

import numpy as np

FPS = 4
TAG = np.load(os.path.join(os.path.dirname(os.path.abspath(__file__)), "work", "replay_tag.npy"))
TAG_AT = (slice(26, 54), slice(1080, 1250))


def stretches(flags, least=0.0, join=0.0):
    out, start = [], None
    for k, o in enumerate(list(flags) + [False]):
        if o and start is None:
            start = k
        if not o and start is not None:
            s, e = start / FPS, k / FPS
            if out and s - out[-1][1] <= join:
                out[-1][1] = e
            else:
                out.append([s, e])
            start = None
    return [[round(s, 2), round(e, 2)] for s, e in out if e - s >= least]


def main(src, out):
    W = 1280
    cmd = ["ffmpeg", "-v", "error", "-hwaccel", "cuda", "-i", src, "-an", "-vf",
           f"fps={FPS},scale={W}:720,format=gray", "-f", "rawvideo", "-"]
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, bufsize=W * 720 * 4)
    frame = W * 720
    prev, ticks, i = None, [], 0
    level, tagged, wipes = [], [], []
    while True:
        b = p.stdout.read(frame)
        if len(b) < frame:
            break
        g = np.frombuffer(b, np.uint8).reshape(720, W)
        cur = g[680:712].astype(np.int16)
        level.append(float(g[86:640:8, ::16].mean()))
        w = g[TAG_AT] > 190
        tagged.append((w & TAG).sum() / max(1, (w | TAG).sum()) > 0.35)
        wipe = False
        if prev is not None:
            # Pixels that changed a lot: a ball changes a few hundred (a digit, a dot in
            # this over's row), a graphic wiping across the bar tens of thousands.
            ch = np.abs(cur - prev) > 40
            score, dots, every = ch[:, 100:310].sum(), ch[:, 455:600].sum(), ch.sum()
            t = i / FPS
            wipe = every >= 5000
            if (dots > 80 or score > 40) and not wipe and (not ticks or t - ticks[-1] > 8):
                ticks.append(round(t, 2))
        wipes.append(wipe)
        prev = cur
        i += 1
    p.wait()
    level = np.array(level)
    dims = stretches(level < 0.62 * float(np.median(level)), least=3, join=2)
    replays = stretches(tagged, least=2, join=3)
    cuts = sorted([[s - 3, e + 1] for s, e in replays] + [[s, e + 1] for s, e in dims] +
                  [[s - 0.5, e + 0.5] for s, e in stretches(wipes)])
    merged = []
    for s, e in cuts:
        if merged and s <= merged[-1][1]:
            merged[-1][1] = max(merged[-1][1], e)
        else:
            merged.append([max(0, s), e])
    merged = [[round(s, 2), round(e, 2)] for s, e in merged]
    json.dump({"ticks": ticks, "replays": replays, "dims": dims, "cutaways": merged,
               "seconds": i / FPS}, open(out, "w"))
    print(f"{out}: {i / FPS / 60:.0f} minutes, {len(ticks)} scorebar changes, {len(replays)} replays, "
          f"{len(dims)} dimmed cards, {sum(e - s for s, e in merged) / 60:.0f} minutes cut away")


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
