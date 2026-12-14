"""Phase 1: find the people (and, if it can, the ball) in every frame of a clip.

Off-the-shelf COCO detector with a tracker, so each player keeps an id across frames.
Detections under the burnt-in graphics of last season's streams (the sponsor box and the
scorebar) are dropped: they're the overlay, not the field. Writes one JSON line a frame.

    python detect.py work/clips/cullompton.mp4 [--model yolo11l.pt] [--stride 1]
"""
import argparse
import json
import pathlib
import time

import cv2
from ultralytics import YOLO

PERSON, BALL = 0, 32

# Last season's overlay at 1280x720: the sponsor logo top left and the scorebar along
# the bottom. Fractions of the frame so a different size still works.
MASKS = [(0.0, 0.0, 0.33, 0.105), (0.0, 0.93, 1.0, 1.0)]


def masked(cx, cy, w, h):
    for x1, y1, x2, y2 in MASKS:
        if x1 * w <= cx <= x2 * w and y1 * h <= cy <= y2 * h:
            return True
    return False


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("video")
    ap.add_argument("--model", default="yolo11l.pt")
    ap.add_argument("--stride", type=int, default=1)
    ap.add_argument("--imgsz", type=int, default=1280)
    ap.add_argument("--out")
    a = ap.parse_args()

    src = pathlib.Path(a.video)
    out = pathlib.Path(a.out or src.with_suffix(".det.jsonl"))
    model = YOLO(a.model)
    cap = cv2.VideoCapture(str(src))
    fps = cap.get(cv2.CAP_PROP_FPS) or 30
    W = int(cap.get(cv2.CAP_PROP_FRAME_WIDTH))
    H = int(cap.get(cv2.CAP_PROP_FRAME_HEIGHT))
    n = int(cap.get(cv2.CAP_PROP_FRAME_COUNT))
    t0 = time.time()
    persons = balls = done = 0
    with out.open("w") as f:
        f.write(json.dumps({"video": str(src.resolve()), "fps": fps, "w": W, "h": H, "frames": n,
                            "stride": a.stride, "model": a.model}) + "\n")
        i = -1
        while True:
            i += 1
            # Skipped frames are only grabbed, not decoded into a picture: a full match
            # at stride 3 spends most of its time otherwise converting frames it drops.
            if i % a.stride:
                if not cap.grab():
                    break
                continue
            ok, frame = cap.read()
            if not ok:
                break
            r = model.track(frame, persist=True, classes=[PERSON, BALL], imgsz=a.imgsz,
                            conf=0.15, verbose=False, tracker="bytetrack.yaml")[0]
            dets = []
            b = r.boxes
            if b is not None and len(b):
                ids = b.id.int().tolist() if b.id is not None else [-1] * len(b)
                for (x1, y1, x2, y2), c, p, tid in zip(b.xyxy.tolist(), b.cls.int().tolist(),
                                                     b.conf.tolist(), ids):
                    if masked((x1 + x2) / 2, (y1 + y2) / 2, W, H):
                        continue
                    dets.append([tid, c, round(p, 3), round(x1, 1), round(y1, 1),
                                 round(x2, 1), round(y2, 1)])
                    persons += c == PERSON
                    balls += c == BALL
            f.write(json.dumps({"i": i, "d": dets}) + "\n")
            done += 1
            if done % 500 == 0:
                print(f"{i}/{n} frames, {done / (time.time() - t0):.1f} fps", flush=True)
    dt = time.time() - t0
    print(f"{out.name}: {done} frames in {dt:.0f}s ({done / dt:.1f} fps); "
          f"{persons / max(done, 1):.1f} people a frame, ball in {balls} detections")


if __name__ == "__main__":
    main()
