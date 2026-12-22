// Probe T3: the same recorded commands, run repeatedly.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"flag"
	"fmt"
	"math"
	"slices"
)

type E struct {
	ID           int
	X, Y, TX, TY float64
	HP           int
}

// run plays 30 s of ticks. push: entities shove each other apart. fight: each hits the first other in range.
func run(store string, n int, push, fight bool) (string, float64) {
	m := map[int]*E{}
	var s []*E
	for i := 1; i <= n; i++ {
		e := &E{ID: i, X: float64(i%4) * 7.3, Y: float64(i/4) * 5.1, HP: 1000}
		m[i] = e
		s = append(s, e)
	}
	ents := func() []*E {
		switch store {
		case "slice":
			return s
		case "sorted":
			ks := make([]int, 0, len(m))
			for k := range m {
				ks = append(ks, k)
			}
			slices.Sort(ks)
			out := make([]*E, len(ks))
			for i, k := range ks {
				out[i] = m[k]
			}
			return out
		}
		out := make([]*E, 0, len(m))
		for _, e := range m {
			out = append(out, e)
		}
		return out
	}
	const dt = 1.0 / 60
	for t := 0; t < 1800; t++ {
		if t%90 == 0 { // recorded command: entity walks to a point
			id := (t/90)%n + 1
			m[id].TX, m[id].TY = float64((t*37)%101)*0.9, float64((t*53)%97)*0.7
		}
		for _, e := range ents() {
			dx, dy := e.TX-e.X, e.TY-e.Y
			if d := math.Sqrt(dx*dx + dy*dy); d > 0.5 {
				e.X += dx / d * 40 * dt
				e.Y += dy / d * 40 * dt
			}
		}
		if push {
			for _, a := range ents() {
				for _, b := range ents() {
					dx, dy := a.X-b.X, a.Y-b.Y
					if d := math.Sqrt(dx*dx + dy*dy); a != b && d < 8 && d > 0 {
						a.X += dx / d * (8 - d) / 2
						a.Y += dy / d * (8 - d) / 2
					}
				}
			}
		}
		if fight && t%30 == 0 {
			for _, a := range ents() {
				if a.HP <= 0 {
					continue
				}
				for _, b := range ents() {
					if a != b && b.HP > 0 && math.Hypot(a.X-b.X, a.Y-b.Y) < 30 {
						b.HP -= 100
						break
					}
				}
			}
		}
	}
	h := sha256.New()
	for i := 1; i <= n; i++ {
		e := m[i]
		for _, v := range []uint64{math.Float64bits(e.X), math.Float64bits(e.Y), uint64(e.HP)} {
			binary.Write(h, binary.LittleEndian, v)
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)[:6]), m[1].X
}

func main() {
	brief := flag.Bool("brief", false, "one hash per scenario, slice store")
	flag.Parse()
	if *brief {
		for _, n := range []int{2, 8} {
			h, x := run("slice", n, true, true)
			fmt.Printf("n=%d hash=%s x1=%.17g\n", n, h, x)
		}
		return
	}
	const R = 200
	for _, store := range []string{"slice", "sorted", "map"} {
		for _, n := range []int{2, 4, 8, 20} {
			for _, sc := range []struct {
				name        string
				push, fight bool
			}{{"move only", false, false}, {"push", true, false}, {"fight", false, true}} {
				c := map[string]int{}
				for range R {
					h, _ := run(store, n, sc.push, sc.fight)
					c[h]++
				}
				top := 0
				for _, v := range c {
					top = max(top, v)
				}
				fmt.Printf("%-6s n=%2d %-9s distinct=%3d most-common=%d/%d\n", store, n, sc.name, len(c), top, R)
			}
		}
	}
	// order of a list built by ranging a map, frame to frame
	for _, n := range []int{2, 5, 8, 20} {
		m := map[int]bool{}
		for i := range n {
			m[i] = true
		}
		var last []int
		changed := 0
		for range 6000 {
			var l []int
			for k := range m {
				l = append(l, k)
			}
			if last != nil && !slices.Equal(l, last) {
				changed++
			}
			last = l
		}
		fmt.Printf("map-built list n=%d: order differs from previous frame %.0f%%\n", n, float64(changed)/60)
	}
}
