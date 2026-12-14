"""Find the busy moments in a whole match: where the outfield moves most.

Fielders chasing a ball is what the director has to follow, and a 4-minute clip of
blocked balls doesn't test it. This scans a full stream cheaply (4 frames a second at
160x90) and cuts the busiest moments out as short test clips.

    python motionscan.py "old-streams/<match>.mp4" work/clips/busy --top 12
"""
import argparse
import pathlib
import subprocess

import numpy as np

W, H, FPS = 160, 90, 4


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("video")
    ap.add_argument("outdir")
    ap.add_argument("--top", type=int, default=12)
    ap.add_argument("--pre", type=float, default=15)
    ap.add_argument("--post", type=float, default=25)
    a = ap.parse_args()
    cmd = ["ffmpeg", "-v", "error", "-hwaccel", "cuda", "-i", a.video, "-an",
           "-vf", f"fps={FPS},scale={W}:{H},format=gray", "-f", "rawvideo", "-"]
    # Streamed, a frame at a time: a whole match held in memory was several GB.
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE)
    bands, moving = [], []
    prev = None
    while True:
        b = p.stdout.read(W * H)
        if len(b) < W * H:
            break
        f = np.frombuffer(b, np.uint8).reshape(H, W)
        # Background band (trees, cars), kept tiny: tells the live wide shot from
        # cards and replays once the whole match's median is known.
        band = f[int(H * .12):int(H * .35)]
        bands.append(band[::3, ::4].copy())
        # Field band: grass between the trees and the scorebar.
        field = f[int(H * .38):int(H * .92)].astype(np.int16)
        moving.append(0.0 if prev is None else float((np.abs(field - prev) > 14).mean()))
        prev = field
    p.wait()
    bands = np.stack(bands).astype(np.float32)
    ref = np.median(bands[::20], axis=0)
    live = np.abs(bands - ref).mean(axis=(1, 2)) < 18
    moving = np.array(moving)
    ok = live & np.concatenate([[False], live[:-1]])
    moving[~ok] = 0
    n_frames = len(moving)
    # A shot is a few seconds of movement: smooth over 3s.
    k = np.ones(3 * FPS) / (3 * FPS)
    score = np.convolve(moving, k, mode="same")
    order = np.argsort(score)[::-1]
    picks = []
    for i in order:
        t = i / FPS
        if all(abs(t - q) > a.pre + a.post for q in picks):
            picks.append(t)
        if len(picks) >= a.top:
            break
    out = pathlib.Path(a.outdir)
    out.mkdir(parents=True, exist_ok=True)
    print(f"{n_frames / FPS / 60:.0f} minutes scanned, {live.mean():.0%} live wide shot")
    for n, t in enumerate(sorted(picks)):
        dst = out / f"busy{n:02d}_{int(t)}.mp4"
        subprocess.run(["ffmpeg", "-v", "error", "-y", "-ss", str(max(t - a.pre, 0)), "-i", a.video,
                        "-t", str(a.pre + a.post), "-an", "-c:v", "libx264", "-preset", "fast",
                        "-crf", "16", str(dst)], check=True)
        print(f"{dst.name}: busiest moment {t:.0f}s into the stream, score {score[int(t * FPS)]:.4f}")


if __name__ == "__main__":
    main()
