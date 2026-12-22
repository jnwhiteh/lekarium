// Probe T3: step towards a clicked point. What happens on arrival?
package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

type V struct{ X, Y float64 }

func dist(a, b V) float64 { return math.Hypot(b.X-a.X, b.Y-a.Y) }

type mover func(p, t V, step float64) V

func along(p, t V, s float64) V {
	dx, dy := t.X-p.X, t.Y-p.Y
	l := math.Sqrt(dx*dx + dy*dy)
	return V{p.X + dx/l*s, p.Y + dy/l*s}
}

func naive(p, t V, s float64) V { return along(p, t, s) }
func guardZero(p, t V, s float64) V {
	if dist(p, t) == 0 {
		return p
	}
	return along(p, t, s)
}
func threshold(th float64) mover {
	return func(p, t V, s float64) V {
		if dist(p, t) > th {
			return along(p, t, s)
		}
		return p
	}
}
func perAxis(p, t V, s float64) V {
	if p.X < t.X {
		p.X += s
	} else if p.X > t.X {
		p.X -= s
	}
	if p.Y < t.Y {
		p.Y += s
	} else if p.Y > t.Y {
		p.Y -= s
	}
	return p
}
func fraction(p, t V, s float64) V {
	k := s / 40
	return V{p.X + (t.X-p.X)*k, p.Y + (t.Y-p.Y)*k}
}
func intTrunc(p, t V, s float64) V {
	if p == t {
		return p
	}
	q := along(p, t, s)
	return V{p.X + float64(int(q.X-p.X)), p.Y + float64(int(q.Y-p.Y))}
}
func intRound(p, t V, s float64) V {
	if p == t {
		return p
	}
	q := along(p, t, s)
	return V{math.Round(q.X), math.Round(q.Y)}
}
func f32(p, t V, s float64) V {
	px, py := float32(p.X), float32(p.Y)
	dx, dy := float32(t.X)-px, float32(t.Y)-py
	l := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	return V{float64(px + dx/l*float32(s)), float64(py + dy/l*float32(s))}
}

// classify the behaviour after plenty of time to arrive
func run(m mover, start, target V, s float64) (kind string, swing, worst float64) {
	p := start
	n := int(dist(start, target)/s) + 400
	for range n {
		p = m(p, target, s)
		if math.IsNaN(p.X) || math.IsNaN(p.Y) {
			return "NaN", 0, 0
		}
	}
	q := p
	for range 20 {
		r := m(q, target, s)
		if math.IsNaN(r.X) {
			return "NaN", 0, 0
		}
		swing = math.Max(swing, dist(q, r))
		worst = math.Max(worst, dist(r, target))
		q = r
	}
	switch {
	case swing >= 0.5:
		return "moving", swing, worst
	case worst < 0.5:
		return "rest on target", swing, worst
	}
	return "rest off target", swing, worst
}

func survey(name string, m mover, targets []V, start V, s float64) {
	counts := map[string]int{}
	var swings []float64
	offMax := 0.0
	for _, t := range targets {
		k, sw, w := run(m, start, t, s)
		counts[k]++
		if k == "moving" {
			swings = append(swings, sw)
		}
		if k != "NaN" {
			offMax = math.Max(offMax, w)
		}
	}
	sort.Float64s(swings)
	fmt.Printf("  %-18s", name)
	for _, k := range []string{"moving", "rest on target", "rest off target", "NaN"} {
		fmt.Printf(" %s %6.2f%% |", k, 100*float64(counts[k])/float64(len(targets)))
	}
	if len(swings) > 0 {
		fmt.Printf(" step-to-step jump min/median/max %.2f/%.2f/%.2f |", swings[0], swings[len(swings)/2], swings[len(swings)-1])
	}
	fmt.Printf(" farthest %.1f\n", offMax)
}

func main() {
	start := V{480, 270}
	r := rand.New(rand.NewSource(1))
	var clicks, fl []V
	for range 20000 {
		clicks = append(clicks, V{float64(r.Intn(960)), float64(r.Intn(540))})
		fl = append(fl, V{r.Float64() * 960, r.Float64() * 540})
	}
	var horiz, vert []V
	for x := 0; x < 960; x++ {
		if x != 480 {
			horiz = append(horiz, V{float64(x), 270})
		}
	}
	for y := 0; y < 540; y++ {
		if y != 270 {
			vert = append(vert, V{480, float64(y)})
		}
	}
	movers := []struct {
		n string
		m mover
	}{{"naive", naive}, {"guard len==0", guardZero}, {"stop if <=0.5", threshold(0.5)}, {"stop if <=1", threshold(1)},
		{"stop if <=2", threshold(2)}, {"stop if <=5", threshold(5)}, {"stop if <=12", threshold(12)}, {"per axis", perAxis},
		{"fraction of gap", fraction}, {"int, truncate", intTrunc}, {"int, round", intRound}, {"float32", f32}}
	for _, tps := range []float64{60, 10, 120} {
		s := 240 / tps
		fmt.Printf("=== tps %v step %v: random integer clicks from centre\n", tps, s)
		for _, v := range movers {
			survey(v.n, v.m, clicks, start, s)
		}
		fmt.Println(" naive, non-integer targets:")
		survey("naive", naive, fl, start, s)
		fmt.Println(" naive, click exactly level with / directly above or below:")
		survey("naive horizontal", naive, horiz, start, s)
		survey("naive vertical", naive, vert, start, s)
	}

	fmt.Println("=== trace, naive, target (700,400), 60 tps: distance to target near arrival")
	p, t := start, V{700, 400}
	for i := 1; i <= 72; i++ {
		p = naive(p, t, 4)
		if i >= 62 {
			fmt.Printf("  update %d dist %.3f pos %.2f,%.2f\n", i, dist(p, t), p.X, p.Y)
		}
	}
	fmt.Println("=== snapshot sampling: what a reader of every Nth update sees (60 tps)")
	for n := 1; n <= 4; n++ {
		q := p
		seen := 0.0
		prev := q
		for i := 1; i <= 120; i++ {
			q = naive(q, t, 4)
			if i%n == 0 {
				seen = math.Max(seen, dist(prev, q))
				prev = q
			}
		}
		fmt.Printf("  every %d: max visible jump %.2f\n", n, seen)
	}
	fmt.Println("=== velocity fixed at click time, never recomputed, 60 tps")
	d := dist(start, t)
	v := V{(t.X - start.X) / d * 4, (t.Y - start.Y) / d * 4}
	q := start
	for range 600 {
		q = V{q.X + v.X, q.Y + v.Y}
	}
	fmt.Printf("  after 10s: distance past target %.0f\n", dist(q, t))
	fmt.Println("=== uneven real-time dt (10-20 ms), naive")
	q = start
	mn, mx := math.Inf(1), 0.0
	for i := range 600 {
		n := naive(q, t, 240*(0.010+0.010*r.Float64()))
		if i > 300 {
			mn, mx = math.Min(mn, dist(q, n)), math.Max(mx, dist(q, n))
		}
		q = n
	}
	fmt.Printf("  jump between updates %.2f..%.2f, distance now %.2f\n", mn, mx, dist(q, t))
}
