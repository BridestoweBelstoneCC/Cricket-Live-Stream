"""Scores the live director's deliveries against a match's answer key.

Every ball changes the burnt-in scorebar a few seconds after it's bowled (the scorer
enters it), so a delivery the director saw should have its release followed by a
scorebar change within half a minute, and every scorebar change should have a delivery
before it. Not perfect: the scorebar also changes for a new batter, and a scorer who's
slow (or catching up two balls at once) moves the change. It's the same yardstick for
every setting, which is what tuning needs.

    python evaluate.py work/full/cullompton.grid.json work/full/cullompton.truth.json
"""
import json
import sys

LAG = (1.0, 30.0)  # a scorebar change this long after a release belongs to it


def score(events, truth):
    # Every scorebar change counts (the over's last ball is entered just as the over's
    # card comes up), but only once play has started: the first ball recorded, less a
    # minute. A change during a replay is still a ball bowled before it.
    ticks = truth["ticks"]
    if truth.get("dims"):
        live = [t for t in ticks if not any(s - 2 <= t <= e + 2 for s, e in truth["dims"])]
        start = (live[0] if live else 0) - 60
        ticks = [t for t in ticks if t >= start]
    # Live, the scorer's feed holds the director while no innings is under way (before
    # the openers are named, at the innings break): copied here as no scorebar change in
    # the five minutes before or the two after.
    def in_play(t):
        return any(t - 300 <= k <= t + 120 for k in truth["ticks"])

    events = [e for e in events if in_play(e["RunUp"] / 1e9)]
    rel = sorted(e["Release"] / 1e9 for e in events if e["Release"])
    abandoned = sum(1 for e in events if not e["Release"])
    used, hit, lags = set(), 0, []
    for r in rel:
        best = None
        for k, t in enumerate(ticks):
            if k in used:
                continue
            if r + LAG[0] <= t <= r + LAG[1]:
                best = k
                break
        if best is not None:
            used.add(best)
            hit += 1
            lags.append(ticks[best] - r)
    # A run-up given up before the crease was a zoom on someone who wasn't bowling (or a
    # bowler lost): as bad on screen as a false cut, so it counts against precision.
    prec = hit / (len(rel) + abandoned) if rel else 0
    rec = hit / len(ticks) if ticks else 0
    lags.sort()
    return {"lag": lags[len(lags) // 2] if lags else 0, "ticks": len(ticks), "releases": len(rel), "abandoned": abandoned, "hit": hit,
            "precision": prec, "recall": rec,
            "f1": 2 * prec * rec / (prec + rec) if prec + rec else 0}


def main(grid_path, truth_path, top=12):
    grid = json.load(open(grid_path))
    truth = json.load(open(truth_path))
    rows = []
    for g in grid:
        s = score(g["events"] or [], truth)
        s["set"] = {k: v for k, v in g["settings"].items() if k in
                    ("MinSpeed", "FastSpeed", "EndSwitch", "Beyond", "FgThreshold", "Gap")}
        rows.append(s)
    rows.sort(key=lambda r: -r["f1"])
    for r in rows[:top]:
        print(f"f1 {r['f1']:.3f}  precision {r['precision']:.2f}  recall {r['recall']:.2f}  lag {r['lag']:.1f}s  "
              f"({r['hit']}/{r['releases']} releases, {r['ticks']} balls, {r['abandoned']} given up)  {r['set']}")
    return rows


if __name__ == "__main__":
    main(*sys.argv[1:3])
