// Offline physics over recorded or ideal frame times.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
)

const g = 1800.0

func step(order, floor string, y, v, dt float64) (float64, float64) {
	switch order {
	case "vel-first":
		v -= g * dt
		y += v * dt
	case "pos-first":
		y += v * dt
		v -= g * dt
	case "half-term":
		y += v*dt - 0.5*g*dt*dt
		v -= g * dt
	}
	switch floor {
	case "flip-only":
		if y <= 0 {
			v = -v
		}
	case "clamp-flip":
		if y <= 0 {
			y, v = 0, -v
		}
	case "mirror":
		if y < 0 {
			y, v = -y, -v
		}
	case "flip-if-falling":
		if y <= 0 && v < 0 {
			v = -v
		}
	case "clamp-abs":
		if y <= 0 {
			y, v = 0, math.Abs(v)
		}
	}
	return y, v
}

func run(order, floor string, dts []float64, h, secs float64) (apex []float64, endY float64, hits int) {
	y, v, t := h, 0.0, 0.0
	max := y
	prevV := 0.0
	for i := 0; t < secs; i++ {
		dt := dts[i%len(dts)]
		t += dt
		y, v = step(order, floor, y, v, dt)
		if v > 0 {
			if prevV <= 0 {
				hits++
				max = y
			}
			max = math.Max(max, y)
		} else if prevV > 0 {
			apex = append(apex, math.Max(max, y))
		}
		prevV = v
	}
	return apex, y, hits
}

func main() {
	src := map[string][]float64{}
	names := []string{"normal", "i0", "slow", "60Hz", "120Hz", "60ms"}
	for _, n := range []string{"normal", "i0", "slow"} {
		b, err := os.ReadFile("bin/v_" + n + ".json")
		if err != nil {
			panic(err)
		}
		var d []float64
		json.Unmarshal(b, &d)
		src[n] = d
	}
	src["60Hz"] = []float64{1.0 / 60}
	src["120Hz"] = []float64{1.0 / 120}
	src["60ms"] = []float64{0.0625}
	for _, h := range []float64{810, 405} {
		for _, o := range []string{"vel-first", "pos-first", "half-term"} {
			for _, f := range []string{"flip-only", "clamp-flip", "clamp-abs", "mirror", "flip-if-falling"} {
				fmt.Printf("h=%v %s/%s\n", h, o, f)
				for _, n := range names {
					a, _, hits := run(o, f, src[n], h, 10)
					var s []string
					for _, x := range a {
						if len(s) == 8 {
							s = append(s, "...")
							break
						}
						s = append(s, fmt.Sprintf("%+.0f", x-h))
					}
					fmt.Printf("   %-6s hits=%-3d n=%-3d %s\n", n, hits, len(a), strings.Join(s, " "))
					if len(a) > 8 {
						fmt.Printf("          last %+.0f\n", a[len(a)-1]-h)
					}
				}
			}
		}
	}
}
