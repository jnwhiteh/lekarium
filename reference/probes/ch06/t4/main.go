// Probe T4: followers that all steer to the player. Do they merge?
package main

import (
	"fmt"
	"math"
	"math/rand"
)

type V struct{ X, Y float64 }

func dist(a, b V) float64 { return math.Hypot(b.X-a.X, b.Y-a.Y) }

type follow func(f, p V) V

func constant(speed, keep float64) follow {
	return func(f, p V) V {
		d := dist(f, p)
		if d <= keep || d == 0 {
			return f
		}
		s := speed / 60
		return V{f.X + (p.X-f.X)/d*s, f.Y + (p.Y-f.Y)/d*s}
	}
}

func fraction(k float64) follow {
	return func(f, p V) V { return V{f.X + (p.X-f.X)*k, f.Y + (p.Y-f.Y)*k} }
}

// player paths at 240 px/s, 60 updates a second
func still(i int, p V) V    { return p }
func straight(i int, p V) V { return V{p.X + 4, p.Y} }
func square(i int, p V) V { // loop of 1 s sides
	d := [4]V{{4, 0}, {0, 4}, {-4, 0}, {0, -4}}[(i/60)%4]
	return V{p.X + d.X, p.Y + d.Y}
}
func wander(i int, p V) V { // walk 1.5 s, stop 1 s
	r := rand.New(rand.NewSource(int64(i/150) + 7))
	if i%150 >= 90 {
		return p
	}
	t := V{r.Float64() * 960, r.Float64() * 540}
	d := dist(p, t)
	if d < 4 {
		return p
	}
	return V{p.X + (t.X-p.X)/d*4, p.Y + (t.Y-p.Y)/d*4}
}

func spreadOf(f []V) (mn, mx float64) {
	mn = math.Inf(1)
	for i := range f {
		for j := i + 1; j < len(f); j++ {
			d := dist(f[i], f[j])
			mn, mx = math.Min(mn, d), math.Max(mx, d)
		}
	}
	return
}

func run(name string, m follow, path func(int, V) V, start []V) {
	f := append([]V(nil), start...)
	p := V{480, 270}
	fmt.Printf("  %-34s widest gap between followers at", name)
	first := -1
	for i := 0; i < 1200; i++ {
		p = path(i, p)
		for j := range f {
			f[j] = m(f[j], p)
		}
		_, mx := spreadOf(f)
		if mx < 16 && first < 0 {
			first = i + 1
		}
		switch i + 1 {
		case 60, 120, 300, 600, 1200:
			fmt.Printf(" %gs:%6.1f", float64(i+1)/60, mx)
		}
	}
	mn, _ := spreadOf(f)
	fmt.Printf(" | closest pair at end %.2f", mn)
	if first >= 0 {
		fmt.Printf(" | first all within 16px at %.1fs", float64(first)/60)
	}
	fmt.Println()
}

func main() {
	start := []V{{40, 40}, {920, 60}, {60, 500}, {900, 480}, {480, 20}}
	paths := []struct {
		n string
		f func(int, V) V
	}{{"player still", still}, {"player walks straight", straight}, {"player walks a square", square}, {"player walk/stop", wander}}
	ms := []struct {
		n string
		m follow
	}{{"same speed", constant(240, 0)}, {"slower 180", constant(180, 0)}, {"faster 300", constant(300, 0)},
		{"fraction 0.05", fraction(0.05)}, {"same speed, keep 40", constant(240, 40)}, {"slower 180, keep 40", constant(180, 40)}}
	for _, p := range paths {
		fmt.Println(p.n)
		for _, m := range ms {
			run(m.n, m.m, p.f, start)
		}
	}
	fmt.Println("followers spawned on one spot, player walks a square")
	run("same speed", constant(240, 0), square, []V{{100, 100}, {100, 100}, {100, 100}})
}
