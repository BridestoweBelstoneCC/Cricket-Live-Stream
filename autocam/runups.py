"""List everyone running along the line of the pitch: how the run-up rules were tuned.

    python runups.py cullompton 0.38,0.42,0.84,0.52   (clip name, pitch box)
"""
import sys, json, numpy as np
from collections import defaultdict
sys.path.insert(0, ".")
import director as d
clip, pitch = sys.argv[1], [float(v) for v in sys.argv[2].split(",")]
meta, frames = d.load(f"work/clips/{clip}.det.jsonl")
W,H,fps = meta["w"],meta["h"],meta["fps"]
px1,py1,px2,py2 = pitch[0]*W,pitch[1]*H,pitch[2]*W,pitch[3]*H
L = px2-px1; pyc=(py1+py2)/2; ph=py2-py1
tr = defaultdict(list)
for f in frames:
    for tid,c,p,x1,y1,x2,y2 in f["d"]:
        if c==0 and tid>=0: tr[tid].append((f["i"], (x1+x2)/2, y2, y2-y1))
for tid,pts in tr.items():
    a = np.array(pts)
    if len(a) < 30: continue
    # x velocity over 0.5s windows, in body heights/s
    n=15
    for j in range(n, len(a)-n, 5):
        pass
    vx = np.zeros(len(a))
    for j in range(len(a)):
        lo,hi = max(0,j-7), min(len(a)-1,j+7)
        dt=(a[hi,0]-a[lo,0])/fps
        vx[j] = (a[hi,1]-a[lo,1])/dt/np.median(a[lo:hi+1,3]) if dt>0 else 0
    near = np.abs(a[:,2]-pyc) < 1.5*ph + 0.5*a[:,3]
    fast = (np.abs(vx) > 1.2) & near
    # runs of fast frames
    j=0
    while j < len(a):
        if fast[j]:
            k=j
            while k+1<len(a) and fast[k+1] and np.sign(vx[k+1])==np.sign(vx[j]): k+=1
            if (a[k,0]-a[j,0])/fps >= 0.6:
                print(f"track {tid}: {a[j,0]/fps:6.1f}-{a[k,0]/fps:6.1f}s x {a[j,1]:.0f}->{a[k,1]:.0f} (pitch {px1:.0f}-{px2:.0f}) vx~{np.median(vx[j:k+1]):+.1f} h{np.median(a[j:k+1,3]):.0f}")
            j=k+1
        else: j+=1
