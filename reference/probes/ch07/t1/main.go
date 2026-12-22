// Foot slide of an in-place walk cycle: 8 frames, 64 px per full cycle, stance = 4 frames.
package main

import (
	"fmt"
	"math"
)

func main() {
	const frames, fps, stride = 8, 10.0, 64.0
	const perFrame = stride / frames
	for _, hz := range []float64{60, 120} {
		for _, byDist := range []bool{false, true} {
			for _, v := range []float64{80, 160, 240} {
				// one stance: track the planted foot's screen position at each refresh
				dur := 4 / fps
				if byDist {
					dur = 4 * perFrame / v
				}
				n := int(math.Round(dur * hz))
				lo, hi, first, last, back := math.Inf(1), math.Inf(-1), 0.0, 0.0, 0.0
				prev := 0.0
				for i := 0; i < n; i++ {
					t := float64(i) / hz
					var f int
					if byDist {
						f = int(math.Floor(v*t/perFrame + 1e-9))
					} else {
						f = int(math.Floor(t*fps + 1e-9))
					}
					x := v*t + 16 - float64(f)*perFrame
					if i == 0 {
						first = x
					} else {
						back = math.Min(back, x-prev)
					}
					prev, last = x, x
					lo, hi = math.Min(lo, x), math.Max(hi, x)
				}
				net := v*dur - stride/2
				fmt.Printf("hz=%3.0f byDistance=%-5v v=%3.0f stance=%.3fs net=%5.1f range=%5.1f snapback=%5.1f seen=%5.1f\n",
					hz, byDist, v, dur, net, hi-lo, back, last-first)
			}
		}
	}
}
