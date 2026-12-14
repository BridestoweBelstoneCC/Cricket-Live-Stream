"""Free labels: when did the scorer record each ball? Read off last season's burnt-in scorebar.

The "THIS OVER" dots (and the score beside them) change when a ball is entered, so a
change there means a delivery happened a few seconds before. That's loose (the scorer
takes a moment), but there are hundreds of them a match, labelled for nothing, which is
what phase 3's training and the director's checks need.

    python scoreticks.py work/clips/cullompton.mp4   -> cullompton.ticks.json
"""
import json
import pathlib
import sys

import cv2
import numpy as np

# At 1280x720: the score and overs (x 110-300) and this over's dots (x 465-595).
REGIONS = [(110, 684, 300, 708), (465, 684, 595, 708)]


def main(path, step_s=0.5, thresh=12.0, min_gap_s=8.0):
    cap = cv2.VideoCapture(path)
    fps = cap.get(cv2.CAP_PROP_FPS) or 30
    W = cap.get(cv2.CAP_PROP_FRAME_WIDTH)
    sx = W / 1280
    step = max(int(round(step_s * fps)), 1)
    prev, ticks, i = None, [], 0
    while True:
        ok = cap.grab()
        if not ok:
            break
        if i % step == 0:
            ok, img = cap.retrieve()
            g = cv2.cvtColor(img, cv2.COLOR_BGR2GRAY)
            cur = np.concatenate([g[int(y1 * sx):int(y2 * sx), int(x1 * sx):int(x2 * sx)].ravel()
                                  for x1, y1, x2, y2 in REGIONS]).astype(np.float32)
            if prev is not None:
                d = float(np.mean(np.abs(cur - prev)))
                t = i / fps
                if d > thresh and (not ticks or t - ticks[-1] > min_gap_s):
                    ticks.append(round(t, 1))
            prev = cur
        i += 1
    out = pathlib.Path(path).with_suffix(".ticks.json")
    out.write_text(json.dumps({"fps": fps, "ticks": ticks}))
    print(f"{out.name}: {len(ticks)} scorebar changes: {ticks}")


if __name__ == "__main__":
    main(sys.argv[1])
