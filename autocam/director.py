"""Phase 2: a rule-based director that decides where the virtual camera points.

It reads detect.py's output and, for every frame, chooses a 16:9 window of the wide
picture to show, then (with --render) cuts that window out of the video.

The rules, for a camera watching the whole ground:
  * Between balls and while the bowler runs in, frame the pitch (a box drawn once per
    ground, like the setup page would ask for: --pitch x1,y1,x2,y2 as fractions).
  * When players away from the pitch start running, the ball has gone somewhere: frame
    the runners (the fielders chase the ball, so they're where the ball is).
  * When they stop, drift back to the pitch.
  * Movement is smoothed like a person on a fluid head: no jumps, limited pan speed,
    zoom changes slower than pans.

Speeds are measured in body heights a second, so a fielder far away and one close by
running equally fast read the same.

--lookahead S lets it see S seconds ahead, which a live stream can afford if the picture
is delayed by that much (the graphics delay already holds the overlay back).

    python director.py work/clips/cullompton.det.jsonl --pitch 0.38,0.42,0.86,0.58 --render
"""
import argparse
import json
import math
import pathlib
import subprocess
from collections import defaultdict, deque

import cv2
import numpy as np

PERSON, BALL = 0, 32
ASPECT = 16 / 9


def load(path):
    lines = pathlib.Path(path).read_text().splitlines()
    meta = json.loads(lines[0])
    v = pathlib.Path(meta["video"])
    if not v.exists():  # written relative to wherever detect.py ran
        v = pathlib.Path(path).parent / v.name
    meta["video"] = str(v)
    frames = [json.loads(l) for l in lines[1:]]
    return meta, frames


def speeds(meta, frames, window_s=0.7, min_age_s=1.0):
    """Per frame: [(tid, cx, cy, h, speed in heights/s)] for every tracked person.

    A track younger than min_age_s reads as standing still: a new id is often the
    tracker swapping two players, and the jump between them looked like a sprint.
    """
    fps = meta["fps"]
    hist = defaultdict(deque)  # tid -> deque[(i, cx, foot_y, h)]
    born = {}
    out = []
    for fr in frames:
        i = fr["i"]
        cur = []
        for tid, c, p, x1, y1, x2, y2 in fr["d"]:
            if c != PERSON or tid < 0:
                continue
            cx, fy, h = (x1 + x2) / 2, y2, max(y2 - y1, 1.0)
            born.setdefault(tid, i)
            q = hist[tid]
            q.append((i, cx, fy, h))
            while q and i - q[0][0] > window_s * fps:
                q.popleft()
            sp = 0.0
            if i - born[tid] >= min_age_s * fps and len(q) >= window_s * fps / max(meta.get("stride", 1), 1) * 0.6:
                di = (q[-1][0] - q[0][0]) / fps
                if di > 0:
                    dist = math.hypot(q[-1][1] - q[0][1], q[-1][2] - q[0][2])
                    sp = dist / di / np.median([e[3] for e in q])
            cur.append((tid, cx, fy - h / 2, h, sp))
        out.append(cur)
    return out


def cutaways(video, n, band=(0.12, 0.35)):
    """Frames that aren't the live wide shot: a dimmed full-screen card, or the picture
    zoomed or moved. Compares a band of background (trees, cars) with the clip's median.
    Last season's streams have these burnt in; a live camera feed wouldn't."""
    cap = cv2.VideoCapture(video)
    sm = []
    while True:
        ok, img = cap.read()
        if not ok:
            break
        H = img.shape[0]
        g = cv2.cvtColor(img[int(band[0] * H):int(band[1] * H)], cv2.COLOR_BGR2GRAY)
        sm.append(cv2.resize(g, (96, 24), interpolation=cv2.INTER_AREA).astype(np.float32))
    ref = np.median(np.stack(sm[::15]), axis=0)
    d = [float(np.mean(np.abs(x - ref))) for x in sm]
    return [v > 18 for v in d][:n] + [False] * max(0, n - len(d))


def fit(cx, cy, w, W, H, min_w):
    """Clamp a window (centre, width) to the frame and to the zoom limits."""
    w = min(max(w, min_w), W)
    h = w / ASPECT
    if h > H:
        h = H
        w = h * ASPECT
    cx = min(max(cx, w / 2), W - w / 2)
    cy = min(max(cy, h / 2), H - h / 2)
    return cx, cy, w


def direct(meta, frames, pitch, run=1.8, sprint=2.6, hold_s=2.0, min_zoom_w=0.42, lookahead_s=0.0,
           skip=None, debounce_s=0.4):
    W, H, fps = meta["w"], meta["h"], meta["fps"]
    px1, py1, px2, py2 = pitch[0] * W, pitch[1] * H, pitch[2] * W, pitch[3] * H
    pitch_win = ((px1 + px2) / 2, (py1 + py2) / 2, (px2 - px1) * 1.15)
    min_w = min_zoom_w * W
    sp = speeds(meta, frames)

    def in_pitch(x, y):
        # Wide enough that batters running and the bowler's follow-through stay "pitch".
        mx, my = (px2 - px1) * 0.15, (py2 - py1) * 1.0
        return px1 - mx <= x <= px2 + mx and py1 - my <= y <= py2 + my

    # 1. A raw target for each frame, from that frame alone.
    raw, states = [], []
    follow_until = -1
    deb = max(int(debounce_s * fps / max(meta.get("stride", 1), 1)), 1)
    seen = deque(maxlen=deb)
    for k, people in enumerate(sp):
        i = frames[k]["i"]
        if skip and skip[i]:
            # Not the live picture (a card or a replay): carry on as before.
            raw.append(raw[-1] if raw else pitch_win)
            states.append("cut")
            continue
        movers = [(x, y, h, s) for tid, x, y, h, s in people if s >= run and not in_pitch(x, y)]
        # Something's happening: two fielders running, or one sprinting.
        hot = len(movers) >= 2 or any(m[3] >= sprint for m in movers)
        seen.append(hot)
        movers = [m[:3] for m in movers]
        if hot and (sum(seen) >= 0.7 * deb or states[-1:] in (["follow"], ["hold"])):
            follow_until = i + hold_s * fps
            xs = [m[0] for m in movers]
            ys = [m[1] for m in movers]
            hs = [m[2] for m in movers]
            span = max(max(xs) - min(xs) + 6 * max(hs), (max(ys) - min(ys) + 6 * max(hs)) * ASPECT)
            raw.append((float(np.mean(xs)), float(np.mean(ys)), span))
            states.append("follow")
        elif i < follow_until and raw:
            raw.append(raw[-1])
            states.append("hold")
        else:
            raw.append(pitch_win)
            states.append("pitch")

    # 2. Optionally look ahead: aim at where the action will be, as far ahead as the
    #    picture is delayed. A follow coming up wins over the pitch now.
    if lookahead_s > 0:
        la = int(lookahead_s * fps / max(meta.get("stride", 1), 1))
        ahead = list(raw)
        for k in range(len(raw)):
            seg = states[k:k + la]
            if "follow" in seg and states[k] == "pitch":
                ahead[k] = raw[k + seg.index("follow")]
        raw = ahead

    # 3. Smooth it like a camera operator: a critically damped spring on the centre and
    #    a slower one on the zoom, with a top pan speed.
    dt = max(meta.get("stride", 1), 1) / fps
    out = []
    cx, cy, w = fit(*pitch_win, W, H, min_w)
    vx = vy = vw = 0.0
    wn_pan, wn_zoom = 4.0, 2.0          # natural frequencies (rad/s)
    vmax = 0.6 * W                      # pan speed limit: 60% of the width a second
    for tx, ty, tw in raw:
        tx, ty, tw = fit(tx, ty, tw, W, H, min_w)
        ax = wn_pan ** 2 * (tx - cx) - 2 * wn_pan * vx
        ay = wn_pan ** 2 * (ty - cy) - 2 * wn_pan * vy
        aw = wn_zoom ** 2 * (tw - w) - 2 * wn_zoom * vw
        vx, vy, vw = vx + ax * dt, vy + ay * dt, vw + aw * dt
        s = math.hypot(vx, vy)
        if s > vmax:
            vx, vy = vx * vmax / s, vy * vmax / s
        cx, cy, w = fit(cx + vx * dt, cy + vy * dt, w + vw * dt, W, H, min_w)
        out.append((cx, cy, w))
    return out, states, sp


def direct_delivery(meta, frames, stumps, skip=None, min_zoom_w=0.2, striker_hold_s=3.0,
                    lookahead_s=2.0):
    """Shot by shot, the way a cameraman covers a delivery side-on:

    runup   -> cut to the bowler and follow them in
    striker -> at release (the bowler reaching the stumps at their end), cut to the
               batter on strike at the other end, with the keeper, who plays the shot
    wide    -> after the shot, pull back to the whole picture (the "wide lens") and stay
               there until the next run-up

    The bowler is whoever runs along the line of the pitch toward it from beyond one
    set of stumps; the striker is at the end they run toward. stumps = (lx, ly, rx, ry)
    as fractions of the frame: the base of each set of stumps.
    """
    W, H, fps = meta["w"], meta["h"], meta["fps"]
    st = max(meta.get("stride", 1), 1)
    lx, ly, rx, ry = stumps[0] * W, stumps[1] * H, stumps[2] * W, stumps[3] * H
    L = rx - lx

    def line_y(x):
        return ly + (ry - ly) * (x - lx) / L

    min_w = min_zoom_w * W
    sp = speeds(meta, frames)

    # x velocity per track, body heights a second, over the last 0.5s (causal: live
    # can't see the future).
    hist = defaultdict(deque)
    first_seen = {}
    vx_of = []

    def seen_for(tid, i):
        # Frames since a track first appeared. The bowler often comes into the
        # picture from its edge only a second before release, so this can't wait as
        # long as speeds() does; it only has to outlast an id swap's single jump.
        return i - first_seen.get(tid, i)
    for fr in frames:
        i = fr["i"]
        cur = {}
        for tid, x, y, h, s in sp[len(vx_of)]:
            first_seen.setdefault(tid, i)
            q = hist[tid]
            q.append((i, x, h))
            while q and i - q[0][0] > 0.5 * fps:
                q.popleft()
            if len(q) >= 0.3 * fps / st:
                dt = (q[-1][0] - q[0][0]) / fps
                cur[tid] = (q[-1][1] - q[0][1]) / dt / np.median([e[2] for e in q]) if dt > 0 else 0.0
            else:
                cur[tid] = 0.0
        vx_of.append(cur)

    raw, states, cuts, events = [], [], [], []
    state, bowler, end, t_state = "wide", None, None, 0
    last_b, last_v, missing = None, 0.0, 0
    run_frames = defaultdict(int)  # tid -> consecutive frames looking like a run-up
    run_start = {}                 # tid -> x where that streak began
    wide_win = (W / 2, H / 2, W)   # the whole picture: the "wide lens"

    def window_on(x, y, h, lead_dir):
        # Tight on the bowler, a third of the way in, running into the space ahead.
        w = max(7 * h, min_w)
        return (x + lead_dir * w * 0.17, y, w)

    def striker_win(people, end_x, toward):
        # The batter is the one just in front of the stumps (toward the bowler), the
        # keeper the one just behind. Frame those two and the stumps, nobody else: a
        # fielder at short leg is near too, and pulled the shot off the batter.
        on = [(x, y, h) for tid, x, y, h, s in people if abs(y + h / 2 - line_y(x)) < 2.5 * h]
        front = [p for p in on if 0 <= (p[0] - end_x) * toward < 0.15 * L]
        behind = [p for p in on if 0 < (end_x - p[0]) * toward < 0.15 * L]
        batter = min(front, key=lambda p: abs(p[0] - end_x)) if front else None
        keeper = min(behind, key=lambda p: abs(p[0] - end_x)) if behind else None
        if batter is None:
            return (end_x + toward * 0.05 * L, line_y(end_x) - 0.03 * H, 0.38 * L)
        group = [batter] + ([keeper] if keeper else [])
        xs = [g[0] for g in group] + [end_x]
        h = batter[2]
        # A little room on the side the ball's coming from.
        cx = (min(xs) + max(xs)) / 2 + toward * h * 0.6
        return (cx, batter[1], max(max(xs) - min(xs) + 6 * h, 0.32 * L))

    def predicted(sign):
        # Where the bowler should be by now, at the speed they were running.
        x0, y0, h0 = last_b
        return x0 + sign * last_v * h0 * missing * st / fps, y0, h0

    def reacquire(byid, sign):
        # The tracker often gives the bowler a new id as they pass the umpire or a
        # fielder. Only a NEW track near where they should be can be them: the umpire
        # and the non-striker have been there all along (the non-striker, backing up,
        # was taken for the bowler once).
        x0, y0, h0 = predicted(sign)
        near = [(abs(x - x0), tid) for tid, (x, y, h) in byid.items()
                if seen_for(tid, i) < 0.5 * fps and abs(x - x0) < 2.5 * h0 and abs(y - y0) < 1.0 * h0]
        return min(near)[1] if near else None

    for k, people in enumerate(sp):
        i = frames[k]["i"]
        cut = False
        if skip and skip[i]:
            raw.append(raw[-1] if raw else wide_win)
            states.append("cut")
            cuts.append(False)
            # Whatever was happening is over by the time the live picture's back.
            state, run_frames = "wide", defaultdict(int)
            continue
        byid = {tid: (x, y, h) for tid, x, y, h, s in people}
        vx = vx_of[k]

        # Anyone starting a run-up? Beyond one set of stumps, on the pitch's line,
        # running toward the other end, for half a second.
        cands = []
        for tid, (x, y, h) in byid.items():
            on_line = abs(y + h / 2 - line_y(x)) < 2.5 * h
            v = vx.get(tid, 0.0)
            from_r = x > rx - 0.02 * L and x < rx + 0.9 * L and v < -1.2
            from_l = x < lx + 0.02 * L and x > lx - 0.9 * L and v > 1.2
            if on_line and (from_r or from_l) and seen_for(tid, i) >= 0.4 * fps:
                if run_frames[tid] == 0:
                    run_start[tid] = x
                run_frames[tid] += 1
                # A bowler starts well beyond the stumps. Batters running a single start
                # at the crease, right beside them, and looked just the same otherwise.
                x0 = run_start[tid]
                beyond = x0 > rx + 0.08 * L if from_r else x0 < lx - 0.08 * L
                if run_frames[tid] >= 0.5 * fps / st and beyond and abs(v) >= 1.5:
                    cands.append((abs(v), tid, "R" if from_r else "L"))
            else:
                run_frames[tid] = 0

        # A run-up is one person running while the field stands and waits. At the change
        # of ends half the side jogs across along the same line. (Live, the scorer's
        # feed also says when an over's just finished.)
        busy = sum(1 for tid, x, y, h, s in people if s >= 1.0)
        if cands and busy > 2:
            cands = []

        # 1. Run-up: cut to the bowler and follow them in.
        if state == "wide" and cands:
            _, bowler, end = max(cands)
            state, t_state, cut, missing = "runup", i, True, 0
            last_b, last_v = byid[bowler], abs(vx.get(bowler, 0.0))
            events.append({"runup": round(i / fps, 2), "end": end})
            # Look-ahead: with the picture held back lookahead_s, the cut to the bowler
            # can go in where their run began (or at the top of their mark), not where
            # we became sure of it.
            sign = -1 if end == "R" else 1
            back = k
            while back - 1 >= 0 and (k - back + 1) * st < lookahead_s * fps \
                    and states[back - 1] == "wide" \
                    and bowler in vx_of[back - 1] \
                    and sign * vx_of[back - 1][bowler] > -0.5:  # not walking back to the mark
                back -= 1
            if back < k:
                for j in range(back, k):
                    pos = next((p for p in sp[j] if p[0] == bowler), None)
                    if pos:
                        raw[j] = window_on(pos[1], pos[2], pos[3], sign)
                        states[j] = "runup"
                        cuts[j] = j == back
                cut = False
                events[-1]["runup"] = round(frames[back]["i"] / fps, 2)
        if state == "runup":
            sign = -1 if end == "R" else 1
            if bowler not in byid:
                nb = reacquire(byid, sign)
                if nb is not None:
                    bowler = nb
            b = byid.get(bowler)
            # The ball's let go at the bowling crease, a stride before the stumps.
            release_x = rx + 0.05 * L if end == "R" else lx - 0.05 * L
            if b is None:
                # Hidden, usually behind the umpire, and usually just as they bowl. Carry
                # them on at the speed they were running; reaching the stumps that way
                # counts as the release.
                missing += 1
                x, y, h = predicted(sign)
                if (x - release_x) * sign >= 0:
                    state, t_state, cut = "striker", i, True
                    events[-1]["release"] = round(i / fps, 2)
                elif missing * st > 1.0 * fps:
                    state, t_state = "wide", i
                else:
                    raw.append(window_on(x, y, h, sign))
            else:
                missing, last_b = 0, b
                if abs(vx.get(bowler, 0.0)) > 0.5:
                    last_v = abs(vx[bowler])
                x, y, h = b
                # 2. Bowl: the bowler reaching the stumps at their end.
                if (x - release_x) * sign >= 0:
                    state, t_state, cut = "striker", i, True
                    events[-1]["release"] = round(i / fps, 2)
                elif i - t_state > 4 * fps:
                    state, t_state = "wide", i
                else:
                    raw.append(window_on(x, y, h, sign))
        # 3. Cut to the batter, who plays the shot.
        if state == "striker":
            if i - t_state > striker_hold_s * fps:
                state, t_state = "wide", i
            else:
                end_x = lx if end == "R" else rx
                raw.append(striker_win(people, end_x, 1 if end == "R" else -1))
        # 4. Then the wide lens, the whole ground, until the next run-up.
        if state == "wide":
            raw.append(wide_win)
        states.append(state)
        cuts.append(cut)

    # Smooth between cuts like a camera operator; at a cut, jump.
    dt = st / fps
    out = []
    cx, cy, w = fit(*wide_win, W, H, min_w)
    vx_ = vy_ = vw_ = 0.0
    for (tx, ty, tw), s, c in zip(raw, states, cuts):
        tx, ty, tw = fit(tx, ty, tw, W, H, min_w)
        if c:
            cx, cy, w, vx_, vy_, vw_ = tx, ty, tw, 0.0, 0.0, 0.0
        else:
            # Following a running bowler needs a quick hand; the pull back to wide after
            # the shot is brisk (about a second), so the chase is seen.
            wn = 8.0 if s == "runup" else 5.0
            wz = 4.0 if s in ("runup", "wide") else 2.0
            vmax = (1.5 if s == "runup" else 1.0) * W
            ax = wn ** 2 * (tx - cx) - 2 * wn * vx_
            ay = wn ** 2 * (ty - cy) - 2 * wn * vy_
            aw = wz ** 2 * (tw - w) - 2 * wz * vw_
            vx_, vy_, vw_ = vx_ + ax * dt, vy_ + ay * dt, vw_ + aw * dt
            sp_ = math.hypot(vx_, vy_)
            if sp_ > vmax:
                vx_, vy_ = vx_ * vmax / sp_, vy_ * vmax / sp_
            cx, cy, w = fit(cx + vx_ * dt, cy + vy_ * dt, w + vw_ * dt, W, H, min_w)
        out.append((cx, cy, w))
    return out, states, sp, events


class Encoder:
    """H.264 through ffmpeg (OpenCV's own mp4 writer makes files that won't play)."""

    def __init__(self, path, fps, size):
        self.p = subprocess.Popen(
            ["ffmpeg", "-v", "error", "-y", "-f", "rawvideo", "-pix_fmt", "bgr24",
             "-s", f"{size[0]}x{size[1]}", "-r", str(fps), "-i", "-", "-c:v", "libx264",
             "-preset", "fast", "-crf", "18", "-pix_fmt", "yuv420p", str(path)],
            stdin=subprocess.PIPE)

    def write(self, img):
        self.p.stdin.write(img.tobytes())

    def release(self):
        self.p.stdin.close()
        self.p.wait()


def render(meta, frames, path, states, sp, out_dir, size=(1280, 720)):
    src = cv2.VideoCapture(meta["video"])
    stem = pathlib.Path(meta["video"]).stem
    fps = meta["fps"] / max(meta.get("stride", 1), 1)
    v_out = Encoder(out_dir / f"{stem}.autocam.mp4", fps, size)
    v_dbg = Encoder(out_dir / f"{stem}.debug.mp4", fps, (meta["w"], meta["h"]))
    k = 0
    i = -1
    stills = []
    while k < len(frames):
        ok, img = src.read()
        if not ok:
            break
        i += 1
        if i != frames[k]["i"]:
            continue
        cx, cy, w = path[k]
        h = w / ASPECT
        # Sub-pixel crop then a good scaler: the cut is what a viewer sees.
        M = np.float32([[size[0] / w, 0, -(cx - w / 2) * size[0] / w],
                        [0, size[1] / h, -(cy - h / 2) * size[1] / h]])
        crop = cv2.warpAffine(img, M, size, flags=cv2.INTER_LANCZOS4)
        v_out.write(crop)
        dbg = img.copy()
        for tid, x, y, hh, s in sp[k]:
            col = (0, 0, 255) if s >= 1.6 else (0, 200, 0)
            cv2.rectangle(dbg, (int(x - hh * 0.25), int(y - hh / 2)), (int(x + hh * 0.25), int(y + hh / 2)), col, 1)
        for tid, c, p, x1, y1, x2, y2 in frames[k]["d"]:
            if c == BALL:
                cv2.circle(dbg, (int((x1 + x2) / 2), int((y1 + y2) / 2)), 8, (0, 255, 255), 2)
        cv2.rectangle(dbg, (int(cx - w / 2), int(cy - h / 2)), (int(cx + w / 2), int(cy + h / 2)), (255, 255, 0), 2)
        cv2.putText(dbg, states[k], (20, 110), cv2.FONT_HERSHEY_SIMPLEX, 1.0, (255, 255, 0), 2)
        v_dbg.write(dbg)
        if k % int(fps * 10) == 0:
            stills.append((cv2.resize(dbg, (640, 360)), cv2.resize(crop, (640, 360))))
        k += 1
    v_out.release()
    v_dbg.release()
    if stills:
        rows = [np.hstack(s) for s in stills[:12]]
        cv2.imwrite(str(out_dir / f"{stem}.sheet.jpg"), np.vstack(rows), [cv2.IMWRITE_JPEG_QUALITY, 80])


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("detections")
    ap.add_argument("--pitch", help="mode follow: the pitch's box, x1,y1,x2,y2 as fractions of the frame")
    ap.add_argument("--stumps", help="mode delivery: base of each set of stumps, lx,ly,rx,ry as fractions")
    ap.add_argument("--mode", choices=["follow", "delivery"], default="delivery")
    ap.add_argument("--lookahead", type=float, default=0.0)
    ap.add_argument("--render", action="store_true")
    ap.add_argument("--no-cutaways", action="store_true", help="don't look for replays/cards")
    ap.add_argument("--out", default="work/out")
    a = ap.parse_args()
    meta, frames = load(a.detections)
    skip = None if a.no_cutaways else cutaways(meta["video"], max(f["i"] for f in frames) + 1)
    events = []
    if a.mode == "delivery":
        stumps = [float(v) for v in a.stumps.split(",")]
        path, states, sp, events = direct_delivery(meta, frames, stumps, skip=skip)
    else:
        pitch = [float(v) for v in a.pitch.split(",")]
        path, states, sp = direct(meta, frames, pitch, lookahead_s=a.lookahead, skip=skip)
    n = len(states)
    for e in events:
        print(f"  run-up from the {'right' if e['end'] == 'R' else 'left'} at {e['runup']}s, "
              f"release {e.get('release', 'not seen')}")
    print(f"{n} frames: " + ", ".join(f"{s} {states.count(s) / n:.0%}" for s in
                                      ("wide", "pitch", "runup", "striker", "follow", "hold"))
          + f", cut away {states.count('cut') / n:.0%}; tightest window {min(p[2] for p in path):.0f}px wide "
          f"of {meta['w']}")
    out_dir = pathlib.Path(a.out)
    out_dir.mkdir(parents=True, exist_ok=True)
    json.dump({"path": path, "states": states, "events": events}, open(out_dir / (pathlib.Path(meta["video"]).stem + ".path.json"), "w"))
    if a.render:
        render(meta, frames, path, states, sp, out_dir)


if __name__ == "__main__":
    main()
