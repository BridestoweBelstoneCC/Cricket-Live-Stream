// Command autocamsim runs the AI camera operator (internal/autocam) over a video file,
// the way the server runs it over a camera: small greyscale frames ten times a second
// for the director, and the full picture cropped to its window. It prints each delivery
// it saw and, with -out, writes the directed video.
//
//	go run ./scripts/autocamsim -stumps 0.398,0.452,0.816,0.482 clip.mp4
//	go run ./scripts/autocamsim -stumps ... -out directed.mp4 clip.mp4
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"cricketstream/internal/autocam"
)

const afps = 10

// aw, ah: the analysis size (-size), as the server reads the camera's sub-stream.
var aw, ah = 640, 360

func main() {
	stumps := flag.String("stumps", "", "lx,ly,rx,ry: the base of each set of stumps, fractions of the picture")
	out := flag.String("out", "", "write the directed video here")
	debug := flag.Bool("debug", false, "print how busy the field is, every second")
	grid := flag.Bool("grid", false, "try a grid of settings in one pass (tuning); needs -json")
	gridSpec := flag.String("gridspec", "", `the grid's values, e.g. {"MinSpeed":[1,1.2],"Gap":[12,20]} (Gap in seconds)`)
	jsonOut := flag.String("json", "", "write each setting's deliveries here")
	truth := flag.String("truth", "", "answer-key JSON from autocam/scoreticks_full.py: its cut-aways are skipped")
	from := flag.Float64("from", 0, "start this many seconds in")
	dur := flag.Float64("dur", 0, "only this many seconds (0: to the end)")
	holdFor = flag.Float64("hold", 30, "seconds the server holds off after an over's end (a dimmed card stands in for the feed)")
	warmFor := flag.Float64("warm", 0, "with -from: watch this many seconds before it first, unrendered (live, it's watched all match)")
	side := flag.Bool("side", false, "with -out: the directed picture beside the whole one, with the window drawn on it")
	size := flag.String("size", "640x360", "analysis frame size")
	setJSON := flag.String("settings", "", "the director's settings as JSON, e.g. {\"MinSpeed\":1.8}")
	flag.Parse()
	fmt.Sscanf(*size, "%dx%d", &aw, &ah)
	seek, aseek = nil, nil
	warm = math.Min(*warmFor, *from)
	if *from > 0 {
		seek = append(seek, "-ss", strconv.FormatFloat(*from, 'f', 2, 64))
		aseek = append(aseek, "-ss", strconv.FormatFloat(*from-warm, 'f', 2, 64))
	}
	if *dur > 0 {
		seek = append(seek, "-t", strconv.FormatFloat(*dur, 'f', 2, 64))
		aseek = append(aseek, "-t", strconv.FormatFloat(*dur+warm, 'f', 2, 64))
	}
	sideBySide = *side
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: autocamsim -stumps lx,ly,rx,ry [-out directed.mp4] video")
		os.Exit(2)
	}
	src := flag.Arg(0)
	var v [4]float64
	parts := strings.Split(*stumps, ",")
	if len(parts) != 4 {
		fmt.Fprintln(os.Stderr, "-stumps needs four numbers")
		os.Exit(2)
	}
	for i, p := range parts {
		v[i], _ = strconv.ParseFloat(strings.TrimSpace(p), 64)
	}
	st := autocam.Stumps{LX: v[0], LY: v[1], RX: v[2], RY: v[3]}
	if !st.Valid() {
		fmt.Fprintln(os.Stderr, "those stumps don't look like a pitch")
		os.Exit(2)
	}
	if *grid {
		runGrid(src, st, *jsonOut, *truth, *gridSpec)
		return
	}
	var set autocam.Settings
	if *setJSON != "" {
		if err := json.Unmarshal([]byte(*setJSON), &set); err != nil {
			fmt.Fprintln(os.Stderr, "-settings:", err)
			os.Exit(2)
		}
	}
	d := autocam.New(st, set)
	if *debug {
		autocam.Trace = func(f string, a ...any) { fmt.Printf(f+"\n", a...) }
	}

	ana := exec.Command("ffmpeg", inputA(src, "-vf",
		fmt.Sprintf("fps=%d,scale=%d:%d,format=gray", afps, aw, ah), "-f", "rawvideo", "-")...)
	ar, _ := ana.StdoutPipe()
	if err := ana.Start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	abuf := bufio.NewReaderSize(ar, aw*ah*4)
	frame := make([]byte, aw*ah)
	n := 0
	// With -truth: the scorer's feed as the scorebar showed it (balls recorded, overs'
	// ends), as the server tells the director live.
	_, dims, ticks := cutaways(*truth)
	di, ti := 0, 0
	feedTo := func(t time.Duration) bool {
		for time.Duration(n)*time.Second/afps <= t {
			if _, err := io.ReadFull(abuf, frame); err != nil {
				return false
			}
			at := time.Duration(n) * time.Second / afps
			abs := *from - warm + at.Seconds()
			for ti < len(ticks) && ticks[ti] <= abs {
				if ticks[ti] > *from-warm {
					d.Ball(at, "")
				}
				ti++
			}
			for di < len(dims) && dims[di][0] <= abs {
				if dims[di][0] > *from-warm {
					d.Hold(at + time.Duration(*holdFor*float64(time.Second)))
					d.OverEnd()
				}
				di++
			}
			d.Feed(frame, aw, ah, at)
			if *debug && n%(afps*10) == 0 {
				fmt.Printf("%6.1fs busy %.3f shot %s\n", at.Seconds(), d.Busy(), d.Shot())
			}
			n++
		}
		return true
	}

	if *out == "" {
		for feedTo(time.Duration(n) * time.Second / afps) {
			d.Step(time.Duration(n) * time.Second / afps)
		}
	} else {
		render(src, *out, d, feedTo)
	}
	ana.Wait()
	for _, e := range d.Events() {
		rel := "not seen"
		if e.Release > 0 {
			rel = fmt.Sprintf("%.2fs", e.Release.Seconds()-warm)
		}
		fmt.Printf("run-up from the %s at %.2fs, release %s\n", e.FromEnd, e.RunUp.Seconds()-warm, rel)
	}
}

// render crops every full-size frame to the director's window.
func render(src, out string, d *autocam.Director, feedTo func(time.Duration) bool) {
	w, h, fps := probe(src)
	dec := exec.Command("ffmpeg", input(src, "-f", "rawvideo", "-pix_fmt", "rgb24", "-")...)
	dr, _ := dec.StdoutPipe()
	ow := w
	if sideBySide {
		ow = w * 2
	}
	enc := exec.Command("ffmpeg", "-v", "error", "-y", "-f", "rawvideo", "-pix_fmt", "rgb24",
		"-s", fmt.Sprintf("%dx%d", ow, h), "-r", strconv.FormatFloat(fps, 'f', -1, 64), "-i", "-",
		"-c:v", "libx264", "-preset", "fast", "-crf", "18", "-pix_fmt", "yuv420p", out)
	ew, _ := enc.StdinPipe()
	dec.Start()
	enc.Start()
	in := make([]byte, w*h*3)
	o := make([]byte, w*h*3)
	both := make([]byte, ow*h*3)
	rd := bufio.NewReaderSize(dr, w*h*3*2)
	for i := 0; ; i++ {
		if _, err := io.ReadFull(rd, in); err != nil {
			break
		}
		t := time.Duration((warm + float64(i)/fps) * float64(time.Second))
		feedTo(t)
		win := d.Step(t)
		crop(in, o, w, h, win)
		frameOut := o
		if sideBySide {
			for y := 0; y < h; y++ {
				copy(both[y*ow*3:], o[y*w*3:(y+1)*w*3])
				copy(both[(y*ow+w)*3:], in[y*w*3:(y+1)*w*3])
			}
			box(both, ow, w, h, win, d.Shot())
			frameOut = both
		}
		if _, err := ew.Write(frameOut); err != nil {
			break
		}
	}
	ew.Close()
	enc.Wait()
	dec.Wait()
}

// crop scales the window up to the whole frame (bilinear).
func crop(in, out []byte, w, h int, win autocam.Window) {
	cw, ch := win.W*float64(w), win.W*float64(h)
	x0, y0 := win.X*float64(w)-cw/2, win.Y*float64(h)-ch/2
	for y := 0; y < h; y++ {
		sy := y0 + (float64(y)+0.5)*ch/float64(h) - 0.5
		iy := int(math.Floor(sy))
		fy := sy - float64(iy)
		iy0, iy1 := clampI(iy, h), clampI(iy+1, h)
		for x := 0; x < w; x++ {
			sx := x0 + (float64(x)+0.5)*cw/float64(w) - 0.5
			ix := int(math.Floor(sx))
			fx := sx - float64(ix)
			ix0, ix1 := clampI(ix, w), clampI(ix+1, w)
			for c := 0; c < 3; c++ {
				a := float64(in[(iy0*w+ix0)*3+c])*(1-fx) + float64(in[(iy0*w+ix1)*3+c])*fx
				b := float64(in[(iy1*w+ix0)*3+c])*(1-fx) + float64(in[(iy1*w+ix1)*3+c])*fx
				out[(y*w+x)*3+c] = byte(a*(1-fy) + b*fy + 0.5)
			}
		}
	}
}

func clampI(v, n int) int {
	if v < 0 {
		return 0
	}
	if v >= n {
		return n - 1
	}
	return v
}

func probe(src string) (int, int, float64) {
	b, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "v:0", "-show_entries",
		"stream=width,height,r_frame_rate", "-of", "csv=p=0", src).Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ffprobe:", err)
		os.Exit(1)
	}
	f := strings.Split(strings.TrimSpace(string(b)), ",")
	w, _ := strconv.Atoi(f[0])
	h, _ := strconv.Atoi(f[1])
	num, den, _ := strings.Cut(f[2], "/")
	a, _ := strconv.ParseFloat(num, 64)
	c, _ := strconv.ParseFloat(den, 64)
	if c == 0 {
		c = 1
	}
	return w, h, a / c
}

// cutaways reads the stretches of a recording that aren't live play, and when each
// over's card came up (the over's end, as the scorer's feed would say it).
func cutaways(path string) (cuts, dims [][2]float64, ticks []float64) {
	if path == "" {
		return nil, nil, nil
	}
	var t struct {
		Cutaways [][2]float64 `json:"cutaways"`
		Dims     [][2]float64 `json:"dims"`
		Ticks    []float64    `json:"ticks"`
		OverEnds []float64    `json:"overends"` // overends.py: read off the scorebar's ball dots
	}
	b, err := os.ReadFile(path)
	if err == nil {
		json.Unmarshal(b, &t)
	}
	if len(t.OverEnds) > 0 {
		var ends [][2]float64
		for _, e := range t.OverEnds {
			ends = append(ends, [2]float64{e, e})
		}
		return t.Cutaways, ends, t.Ticks
	}
	return t.Cutaways, overEnds(t.Dims, t.Ticks), t.Ticks
}

// overEnds picks the over's-end cards out of the dimmed cards (a wicket or a milestone
// dims the picture too): 20s or longer, with four balls or more since the last. Live, the
// feed's overs say it exactly.
func overEnds(dims [][2]float64, ticks []float64) [][2]float64 {
	var out [][2]float64
	last := math.Inf(-1)
	for _, dm := range dims {
		if dm[1]-dm[0] < 20 {
			continue
		}
		n := 0
		for _, k := range ticks {
			if k > last && k <= dm[0]+2 {
				n++
			}
		}
		if n >= 4 {
			out = append(out, dm)
			last = dm[0] + 2
		}
	}
	return out
}

type result struct {
	Settings autocam.Settings `json:"settings"`
	Events   []autocam.Event  `json:"events"`
}

// runGrid feeds every setting in the grid the same frames, in parallel.
func runGrid(src string, st autocam.Stumps, out, truth, spec string) {
	g := map[string][]float64{
		"MinSpeed": {1.2, 1.5, 1.8}, "Beyond": {0.04, 0.08, 0.15}, "MaxBusy": {0.02, 0.03, 0.05},
		"FgThreshold": {12, 16, 22}, "Gap": {6, 15}, "PeakSpeed": {1.5}, "FastSpeed": {1.5}, "EndSwitch": {2},
	}
	if spec != "" {
		var o map[string][]float64
		if err := json.Unmarshal([]byte(spec), &o); err != nil {
			fmt.Fprintln(os.Stderr, "-gridspec:", err)
			os.Exit(2)
		}
		for k, v := range o {
			g[k] = v
		}
	}
	var sets []autocam.Settings
	for _, sp := range g["MinSpeed"] {
		for _, by := range g["Beyond"] {
			for _, mb := range g["MaxBusy"] {
				for _, fg := range g["FgThreshold"] {
					for _, gap := range g["Gap"] {
						for _, pk := range g["PeakSpeed"] {
							for _, fs := range g["FastSpeed"] {
								for _, es := range g["EndSwitch"] {
									sets = append(sets, autocam.Settings{MinSpeed: sp, Beyond: by, MaxBusy: mb, FgThreshold: fg,
										Gap: time.Duration(gap * float64(time.Second)), PeakSpeed: pk, FastSpeed: fs, EndSwitch: int(es)})
								}
							}
						}
					}
				}
			}
		}
	}
	ds := make([]*autocam.Director, len(sets))
	for i, s := range sets {
		ds[i] = autocam.New(st, s)
	}
	cuts, dims, ticks := cutaways(truth)
	di, ti := 0, 0
	ana := exec.Command("ffmpeg", input(src, "-vf",
		fmt.Sprintf("fps=%d,scale=%d:%d,format=gray", afps, aw, ah), "-f", "rawvideo", "-")...)
	ar, _ := ana.StdoutPipe()
	if err := ana.Start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	rd := bufio.NewReaderSize(ar, aw*ah*8)
	frame := make([]byte, aw*ah)
	ci, away := 0, false
	started := time.Now()
	for n := 0; ; n++ {
		if _, err := io.ReadFull(rd, frame); err != nil {
			break
		}
		at := time.Duration(n) * time.Second / afps
		sec := at.Seconds()
		for ci < len(cuts) && cuts[ci][1] < sec {
			ci++
		}
		// The scorer's feed recording a ball, as the scorebar showed it.
		for ti < len(ticks) && ticks[ti] <= sec {
			for _, d := range ds {
				d.Ball(at, "")
			}
			ti++
		}
		// The server holds off for 40s when the feed says an over's finished.
		for di < len(dims) && dims[di][0] <= sec {
			for _, d := range ds {
				d.Hold(at + time.Duration(*holdFor*float64(time.Second)))
				d.OverEnd()
			}
			di++
		}
		inCut := ci < len(cuts) && sec >= cuts[ci][0]-0.5 && sec <= cuts[ci][1]+0.5
		if inCut {
			away = true
			continue
		}
		var wg sync.WaitGroup
		for _, d := range ds {
			wg.Add(1)
			go func(d *autocam.Director) {
				defer wg.Done()
				if away {
					d.Rebase()
				}
				d.Feed(frame, aw, ah, at)
				d.Step(at)
			}(d)
		}
		wg.Wait()
		away = false
		if n%(afps*600) == 0 && n > 0 {
			fmt.Fprintf(os.Stderr, "%.0f minutes in, %.0fx real time\n", sec/60, sec/time.Since(started).Seconds())
		}
	}
	ana.Wait()
	res := make([]result, len(ds))
	for i, d := range ds {
		res[i] = result{sets[i], d.Events()}
	}
	b, _ := json.Marshal(res)
	os.WriteFile(out, b, 0o644)
	fmt.Printf("%d settings tried, written to %s\n", len(ds), out)
}

// seek is the -ss/-t pair for reading the video to render, aseek for the director's
// frames (which start warm seconds earlier); sideBySide is -side.
var (
	holdFor     *float64
	seek, aseek []string
	warm        float64
	sideBySide  bool
)

func inputA(src string, rest ...string) []string {
	a := append([]string{"-v", "error"}, aseek...)
	a = append(a, "-i", src, "-an")
	return append(a, rest...)
}

func input(src string, rest ...string) []string {
	a := append([]string{"-v", "error"}, seek...)
	a = append(a, "-i", src, "-an")
	return append(a, rest...)
}

// box draws the director's window on the right-hand (whole) picture, coloured by shot.
func box(b []byte, stride, w, h int, win autocam.Window, shot autocam.Shot) {
	col := [3]byte{255, 255, 255}
	switch shot {
	case autocam.ShotRunUp:
		col = [3]byte{255, 200, 0}
	case autocam.ShotStriker:
		col = [3]byte{255, 60, 60}
	}
	cw, ch := win.W*float64(w), win.W*float64(h)
	x0, y0 := int(win.X*float64(w)-cw/2), int(win.Y*float64(h)-ch/2)
	x1, y1 := x0+int(cw)-1, y0+int(ch)-1
	put := func(x, y int) {
		if x >= 0 && x < w && y >= 0 && y < h {
			i := (y*stride + w + x) * 3
			b[i], b[i+1], b[i+2] = col[0], col[1], col[2]
		}
	}
	for t := 0; t < 4; t++ {
		for x := x0; x <= x1; x++ {
			put(x, y0+t)
			put(x, y1-t)
		}
		for y := y0; y <= y1; y++ {
			put(x0+t, y)
			put(x1-t, y)
		}
	}
}
