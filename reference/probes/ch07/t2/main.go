// Facing by nearest of eight under mouse tremble. Integer mouse coordinates.
package main

import (
	"fmt"
	"math"
	"math/rand"
)

const hz = 60.0

func facing(dx, dy float64) int {
	return (int(math.Round(math.Atan2(dy, dx)/(math.Pi/4))) + 8) % 8
}

type tremble func(r *rand.Rand, tick int, cur [2]float64) [2]float64

// every tick an independent offset of -1,0,+1 on each axis (worst case)
func noisy(r *rand.Rand, _ int, _ [2]float64) [2]float64 {
	return [2]float64{float64(r.Intn(3) - 1), float64(r.Intn(3) - 1)}
}

// one pixel back and forth across the boundary, 10 changes a second
func slow(_ *rand.Rand, t int, _ [2]float64) [2]float64 {
	k := float64((t / 6) % 2)
	return [2]float64{-k, k}
}

func still(*rand.Rand, int, [2]float64) [2]float64 { return [2]float64{} }

func flips(mx, my, px, py, vx, vy float64, tr tremble, secs float64, r *rand.Rand) float64 {
	prev, n := -1, 0
	var off [2]float64
	ticks := int(secs * hz)
	for t := 0; t < ticks; t++ {
		off = tr(r, t, off)
		f := facing(mx+off[0]-px, my+off[1]-py)
		if prev >= 0 && f != prev {
			n++
		}
		prev = f
		px += vx / hz
		py += vy / hz
	}
	return float64(n) / secs
}

func main() {
	r := rand.New(rand.NewSource(1))
	b := math.Pi / 8
	fmt.Println("A: mouse on the integer pixel nearest the boundary, character standing / walking to it")
	for _, d := range []float64{10, 20, 50, 100, 200, 400} {
		mx, my := math.Round(d*math.Cos(b)), math.Round(d*math.Sin(b))
		off := math.Abs(-math.Sin(b)*mx + math.Cos(b)*my)
		walk := math.Min(10, 0.8*d/80)
		fmt.Printf("d=%3.0f offset=%.2fpx still=%.1f noisy=%.1f slow=%.1f walkTowardNoisy(80px/s,%.2fs)=%.1f\n", d, off,
			flips(mx, my, 0, 0, 0, 0, still, 60, r), flips(mx, my, 0, 0, 0, 0, noisy, 60, r), flips(mx, my, 0, 0, 0, 0, slow, 60, r),
			walk, flips(mx, my, 0, 0, 80*mx/math.Hypot(mx, my), 80*my/math.Hypot(mx, my), noisy, walk, r))
	}
	fmt.Println("B: mouse at a random angle near the boundary (aimed by hand), noisy tremble")
	for _, spread := range []float64{2, 5} {
		for _, d := range []float64{10, 20, 50, 100, 200, 400} {
			const N = 4000
			sum, any := 0.0, 0
			for i := 0; i < N; i++ {
				a := b + (r.Float64()*2-1)*spread*math.Pi/180
				x := flips(math.Round(d*math.Cos(a)), math.Round(d*math.Sin(a)), 0, 0, 0, 0, noisy, 3, r)
				sum += x
				if x >= 3 {
					any++
				}
			}
			fmt.Printf("within +-%.0fdeg d=%3.0f meanFlips=%.1f/s trialsWith>=3/s=%.0f%% bandHalfWidth=%.2fdeg\n",
				spread, d, sum/N, 100*float64(any)/N, math.Asin(math.Min(1, 1/d))*180/math.Pi)
		}
	}
	fmt.Println("C: walking in a key direction (east) past a still or trembling mouse 100px off the path")
	for _, v := range []float64{80, 240} {
		for name, tr := range map[string]tremble{"still": still, "noisy": noisy} {
			tot := flips(400, 100, 0, 0, v, 0, tr, 800/v, r) * 800 / v
			fmt.Printf("v=%3.0f %s total flips over 800px=%.0f\n", v, name, tot)
		}
	}
	fmt.Println("D: facing from movement; 8 key directions (with normalising) distance in degrees from nearest boundary")
	for _, k := range [][2]float64{{1, 0}, {1, 1}, {0, 1}, {-1, 1}} {
		a := math.Atan2(k[1], k[0]) * 180 / math.Pi
		fmt.Printf("  key %v angle %.0f margin %.1f\n", k, a, 22.5-math.Abs(a-45*math.Round(a/45)))
	}
	fmt.Println("E: click-to-move, facing from each step's displacement, 2000 targets within 0.3deg of the boundary")
	worst := 0
	for i := 0; i < 2000; i++ {
		a := b + (r.Float64()*2-1)*0.3*math.Pi/180
		tx, ty := 400+math.Round(300*math.Cos(a)), 200+math.Round(300*math.Sin(a))
		x, y, prev, n := 400.0, 200.0, -1, 0
		for math.Hypot(tx-x, ty-y) > 4 {
			dx, dy := tx-x, ty-y
			l := math.Hypot(dx, dy)
			sx, sy := dx/l*4, dy/l*4
			x, y = x+sx, y+sy
			f := facing(sx, sy)
			if prev >= 0 && f != prev {
				n++
			}
			prev = f
		}
		worst = max(worst, n)
	}
	fmt.Println("  max flips on any path:", worst)
	fmt.Println("F: arrival overshoot (naive step toward target, 240px/s), facing from the step")
	x, prev, n := 0.0, -1, 0
	for t := 0; t < 180; t++ {
		s := math.Copysign(4, 101-x)
		x += s
		f := facing(s, 0)
		if prev >= 0 && f != prev && t > 60 {
			n++
		}
		prev = f
	}
	fmt.Println("  half-turns per second after arriving:", float64(n)/2)
}
