// Probe T2: zero-length directions, NaN, and whether it infects followers.
package main

import (
	"encoding/json"
	"fmt"
	"math"
)

type V struct{ X, Y float64 }

const step = 4.0

func dirs() {
	var zx, zy float64
	l := math.Sqrt(zx*zx + zy*zy)
	fmt.Println("length", l, "x/length", zx/l)
	fmt.Println("x*(1/length)", zx*(1/l))
	fmt.Println("x*(speed/length)", zx*(240/l))
	fmt.Println("hypot version", zx/math.Hypot(zx, zy))
	var fx, fy float32
	fmt.Println("float32", fx/float32(math.Sqrt(float64(fx*fx+fy*fy))))
	a := math.Atan2(zy, zx)
	fmt.Println("atan2(0,0) then cos,sin", math.Cos(a), math.Sin(a))
	func() {
		defer func() { fmt.Println("int division:", recover()) }()
		ix, il := 0, 0
		fmt.Println(ix / il)
	}()
}

func clamps() {
	n := math.NaN()
	x := n
	if x < 0 {
		x = 0
	}
	if x > 960 {
		x = 960
	}
	fmt.Println("clamp by if:", x, " builtin min/max:", max(0, min(n, 960.0)), " math.Min/Max:", math.Max(0, math.Min(n, 960)))
	fmt.Println("int(NaN) on this machine:", int(n), " float32:", float32(n))
	_, err := json.Marshal(V{n, n})
	fmt.Println("json:", err)
}

func toward(from, to V) (V, float64) {
	dx, dy := to.X-from.X, to.Y-from.Y
	l := math.Sqrt(dx*dx + dy*dy)
	return V{dx / l, dy / l}, l
}

func isNaN(v V) bool { return math.IsNaN(v.X) || math.IsNaN(v.Y) }

type policy struct {
	name string
	move func(f, t V) V
}

func move(f, t V) V { d, _ := toward(f, t); return V{f.X + d.X*step, f.Y + d.Y*step} }

var policies = []policy{
	{"no guard", move},
	{"move only if dist > 40", func(f, t V) V {
		if _, l := toward(f, t); l > 40 {
			return move(f, t)
		}
		return f
	}},
	{"skip if dist < 40", func(f, t V) V {
		if _, l := toward(f, t); l < 40 {
			return f
		}
		return move(f, t)
	}},
}

// count updates after the player turns NaN until every follower is NaN
func spread(p policy, n int, chain, buffered, playerFirst bool) {
	player := V{480, 270}
	f := make([]V, n)
	for i := range f {
		f[i] = V{100 + 60*float64(i), 100}
	}
	lost := func() (c int) {
		for _, v := range f {
			if isNaN(v) {
				c++
			}
		}
		return
	}
	for u := 1; u <= 100; u++ {
		old := append([]V(nil), f...)
		oldPlayer := player
		nan := V{math.NaN(), math.NaN()}
		if playerFirst {
			player = nan
		}
		for i := range f {
			t := player
			if buffered {
				t = oldPlayer
			}
			if chain && i > 0 {
				t = f[i-1]
				if buffered {
					t = old[i-1]
				}
			}
			f[i] = p.move(f[i], t)
		}
		player = nan
		if lost() == n {
			fmt.Printf("  %-24s chain=%-5v buffered=%-5v playerFirst=%-5v all %d lost after %d update(s)\n", p.name, chain, buffered, playerFirst, n, u)
			return
		}
	}
	fmt.Printf("  %-24s chain=%-5v buffered=%-5v playerFirst=%-5v after 100 updates %d of %d lost\n", p.name, chain, buffered, playerFirst, lost(), n)
}

// keyboard code: when is the first update that breaks the position?
func keyboard(name string, f func(p V, kx, ky float64) V) {
	p := V{480, 270}
	keys := []V{{0, 0}, {0, 0}, {1, 0}, {1, 1}, {0, 0}, {1, 0}}
	for i, k := range keys {
		p = f(p, k.X, k.Y)
		if isNaN(p) {
			fmt.Printf("  %-34s NaN at update %d (keys %v)\n", name, i+1, k)
			return
		}
	}
	fmt.Printf("  %-34s survives, ends at %.1f\n", name, p)
}

func main() {
	dirs()
	clamps()
	fmt.Println("keyboard movement (first two updates have no key held):")
	keyboard("always divide by length", func(p V, x, y float64) V {
		l := math.Hypot(x, y)
		return V{p.X + x/l*step, p.Y + y/l*step}
	})
	keyboard("0.7071 only when two keys", func(p V, x, y float64) V {
		if x != 0 && y != 0 {
			x, y = x*math.Sqrt2/2, y*math.Sqrt2/2
		}
		return V{p.X + x*step, p.Y + y*step}
	})
	keyboard("divide only if length > 0", func(p V, x, y float64) V {
		if l := math.Hypot(x, y); l > 0 {
			x, y = x/l, y/l
		}
		return V{p.X + x*step, p.Y + y*step}
	})
	keyboard("divide only if length > 1", func(p V, x, y float64) V {
		if l := math.Hypot(x, y); l > 1 {
			x, y = x/l, y/l
		}
		return V{p.X + x*step, p.Y + y*step}
	})
	keyboard("atan2 then cos/sin", func(p V, x, y float64) V {
		a := math.Atan2(y, x)
		return V{p.X + math.Cos(a)*step, p.Y + math.Sin(a)*step}
	})
	fmt.Println("followers, player already NaN:")
	for _, pol := range policies {
		for _, c := range [][3]bool{{false, false, true}, {false, true, false}, {true, false, true}, {true, true, false}} {
			spread(pol, 8, c[0], c[1], c[2])
		}
	}
}
