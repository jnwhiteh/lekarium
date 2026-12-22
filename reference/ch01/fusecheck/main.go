// Same fixed-step run with and without fused multiply-add (stand-in for another CPU).
package main

import "fmt"

func run(h float64, hz int, fused bool) float64 {
	dt := 1.0 / float64(hz)
	y, v := h, 0.0
	for i := 0; i < 10*hz; i++ {
		v -= 1800 * dt
		if fused {
			y += v * dt
		} else {
			y += float64(v * dt)
		}
		if y <= 0 {
			y, v = 0, -v
		}
	}
	return y
}

func main() {
	for _, hz := range []int{50, 60, 100, 120, 240} {
		for _, h := range []float64{810, 405} {
			a, b := run(h, hz, true), run(h, hz, false)
			fmt.Printf("hz=%d h=%v fused=%.6f unfused=%.6f diff=%g\n", hz, h, a, b, a-b)
		}
	}
}
