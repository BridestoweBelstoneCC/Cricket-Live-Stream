"""Over ends for the simulator, from the scorebar's "this over" dots: an over ends when
its sixth dot fills (the scorer's sixth ball goes in, the feed's overs go whole: the
moment the server swaps the bowling end). Live, the feed's overs say it exactly.

    python overends.py match.mp4 match.truth.json   (adds "overends" to the json)
"""
import json, subprocess, sys
import numpy as np

XS = [0.3724, 0.3885, 0.4047, 0.4208, 0.4375, 0.4536]  # the six dots' centres
Y = 0.975
FPS = 2


def counts(video):
    y = int(Y * 720)
    cmd = ["ffmpeg", "-v", "error", "-hwaccel", "cuda", "-i", video, "-vf",
           f"fps={FPS},scale=1280:720,format=gray,crop=1280:5:0:{y - 2}", "-f", "rawvideo", "-"]
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE)
    out = []
    while True:
        b = p.stdout.read(1280 * 5)
        if len(b) < 1280 * 5:
            break
        row = np.frombuffer(b, np.uint8).reshape(5, 1280)
        out.append(sum(1 for x in XS if row[:, int(x * 1280) - 2:int(x * 1280) + 3].mean() < 170))
    return out


def main(video, truth_path):
    t = json.load(open(truth_path))
    c = counts(video)
    ends, prev, last = [], 0, -1e9
    for i in range(2, len(c)):
        # Six, steadily, after five (a new over's first ball shows one: never jumps to six).
        if c[i] == 6 and c[i - 1] == 6 and c[i - 2] == 5:
            s = (i - 1) / FPS
            if s - last > 60:
                ends.append(s)
                last = s
    t["overends"] = ends
    json.dump(t, open(truth_path, "w"))
    print(len(ends), "over ends")


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
