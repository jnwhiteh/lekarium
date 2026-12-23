// The rewritten "check it standing still", run as written.
package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/go-gl/gl/v3.3-core/gl"
)

type shape struct {
	minx, miny, maxx, maxy, area int
	lit                          []bool
}

func look(pix []byte, w, h int) shape {
	s := shape{minx: w, miny: h, maxx: -1, maxy: -1, lit: make([]bool, w*h)}
	for y := range h {
		for x := range w {
			p := pix[(y*w+x)*4:]
			if p[0] != 0 || p[1] != 0 || p[2] != 0 {
				s.lit[y*w+x] = true
				s.minx, s.miny = min(s.minx, x), min(s.miny, y)
				s.maxx, s.maxy = max(s.maxx, x), max(s.maxy, y)
				s.area++
			}
		}
	}
	return s
}

func (s shape) size() (int, int) {
	if s.area == 0 {
		return 0, 0
	}
	return s.maxx - s.minx + 1, s.maxy - s.miny + 1
}

func (s shape) String() string {
	w, h := s.size()
	return fmt.Sprintf("%dx%d at %d,%d area %d", w, h, s.minx, s.miny, s.area)
}

func near(a, b, tol int) bool { return a-b <= tol && b-a <= tol }

// check returns the steps (1, 2, 3 quarter, 3 eighth) that fail. park says where
// step 3 puts the box centre, as a fraction of the window.
func check(r *renderer, v variant, fw, fh int, park float64, show bool) []string {
	s := start(fw, fh)
	s.boxWidth = 400
	var failed []string
	at := func(x, y, angle float64) shape {
		s.xOffset, s.yOffset = x, y
		return look(r.frame(v, s, fw, fh, angle), fw, fh)
	}
	bl := at(0, 0, 0)
	w, h := bl.size()
	if bl.minx != 0 || bl.miny != 0 || w != 400 || h != 400 {
		failed = append(failed, "1")
	}
	tr := at(float64(fw)-400, float64(fh)-400, 0)
	w, h = tr.size()
	if tr.maxx != fw-1 || tr.maxy != fh-1 || w != 400 || h != 400 {
		failed = append(failed, "2")
	}
	x, y := math.Floor(float64(fw)*park)-200, math.Floor(float64(fh)*park)-200
	a := at(x, y, 0)
	q := at(x, y, math.Pi/2)
	differ := 0
	for i := range a.lit {
		if a.lit[i] != q.lit[i] {
			differ++
		}
	}
	if differ != 0 || a.area == 0 {
		failed = append(failed, "3 quarter")
	}
	e := at(x, y, math.Pi/4)
	ew, eh := e.size()
	// a diamond fills half its bounding box; "middle where it was before"
	diamond := e.area > 0 && near(ew, eh, 2) && math.Abs(float64(e.area)/float64(ew*eh)-0.5) < 0.02 &&
		near(e.minx+e.maxx, a.minx+a.maxx, 2) && near(e.miny+e.maxy, a.miny+a.maxy, 2)
	if !diamond {
		failed = append(failed, "3 eighth")
	}
	if show {
		fmt.Printf("    BL %v\n    TR %v\n    0: %v\n    quarter: %v (%d pixels differ)\n    eighth: %v\n", bl, tr, a, q, differ, e)
	}
	return failed
}

func standing(r *renderer) {
	// sizes in framebuffer pixels; this display has two per window unit
	resize := func(w, h int) (int, int) {
		fw, fh := r.resize(w/2, h/2)
		gl.Viewport(0, 0, int32(fw), int32(fh))
		return fw, fh
	}
	sizes := [][2]int{{1920, 1080}, {700, 1600}, {2400, 620}, {600, 1600}, {2400, 600}}
	for _, v := range variants {
		fmt.Println("==", v.name)
		for _, park := range []float64{0.5, 0.3} {
			if park != 0.5 && !strings.HasPrefix(v.name, "pivot window") && v.name != "correct" {
				continue
			}
			for _, sz := range sizes {
				fw, fh := resize(sz[0], sz[1])
				p := park
				if park == 0.3 && (float64(sz[0])*0.3 < 283 || float64(sz[1])*0.3 < 283) {
					continue // diamond would not fit there
				}
				f := check(r, v, fw, fh, p, v.name == "correct" && park == 0.5)
				fmt.Printf("  park %.1f %dx%d: failed [%s]\n", park, fw, fh, strings.Join(f, ", "))
			}
		}
	}
	// windows that only just hold the box
	fmt.Println("== correct, window bigger than the box but under 600")
	for _, sz := range [][2]int{{420, 1600}, {2400, 420}, {2400, 560}} {
		fw, fh := resize(sz[0], sz[1])
		fmt.Printf("  %dx%d: failed [%s]\n", fw, fh, strings.Join(check(r, variants[0], fw, fh, 0.5, false), ", "))
	}
}
