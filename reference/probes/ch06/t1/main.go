// Probe T1: speed by direction, and how long various "races" take.
package main

import (
	"fmt"
	"math"
)

type mover func(x, y, kx, ky float64, dt float64) (float64, float64)

const speed = 240.0

func naive(x, y, kx, ky, dt float64) (float64, float64) {
	return x + kx*speed*dt, y + ky*speed*dt
}

func normalised(x, y, kx, ky, dt float64) (float64, float64) {
	l := math.Hypot(kx, ky)
	if l == 0 {
		return x, y
	}
	return x + kx/l*speed*dt, y + ky/l*speed*dt
}

// one axis wins: an if / else-if chain
func elseIf(x, y, kx, ky, dt float64) (float64, float64) {
	if kx != 0 {
		return x + kx*speed*dt, y
	}
	return x, y + ky*speed*dt
}

// integer positions, per-axis step truncated
func intNaive(x, y, kx, ky, dt float64) (float64, float64) {
	return float64(int(x) + int(kx*speed*dt)), float64(int(y) + int(ky*speed*dt))
}

func intNorm(x, y, kx, ky, dt float64) (float64, float64) {
	l := math.Hypot(kx, ky)
	return float64(int(x) + int(kx/l*speed*dt)), float64(int(y) + int(ky/l*speed*dt))
}

// hold the keys until the goal is met; w,h is the travel area, clamped.
func race(m mover, w, h, kx, ky, tps float64) float64 {
	x, y := 0.0, 0.0
	for n := 1; n < 100000; n++ {
		x, y = m(x, y, kx, ky, 1/tps)
		x, y = math.Min(x, w), math.Min(y, h)
		if (kx == 0 || x >= w-1e-6) && (ky == 0 || y >= h-1e-6) {
			return float64(n) / tps
		}
	}
	return math.NaN()
}

func main() {
	movers := []struct {
		name string
		m    mover
	}{{"naive", naive}, {"normalised", normalised}, {"else-if", elseIf}, {"int naive", intNaive}, {"int normalised", intNorm}}
	for _, tps := range []float64{60, 10} {
		fmt.Printf("--- tps %v\n", tps)
		for _, v := range movers {
			sx, sy := 0.0, 0.0
			dx, dy := 0.0, 0.0
			for range int(tps) {
				sx, sy = v.m(sx, sy, 1, 0, 1/tps)
				dx, dy = v.m(dx, dy, 1, 1, 1/tps)
			}
			fmt.Printf("%-15s 1s straight %.1f  diagonal %.1f  ratio %.3f\n", v.name, math.Hypot(sx, sy), math.Hypot(dx, dy), math.Hypot(dx, dy)/math.Hypot(sx, sy))
		}
	}
	for _, size := range [][2]float64{{960, 540}, {928, 508}, {540, 540}} {
		w, h := size[0], size[1]
		fmt.Printf("--- race area %vx%v, diagonal length %.0f (60 tps)\n", w, h, math.Hypot(w, h))
		for _, v := range movers[:3] {
			fmt.Printf("%-11s across %.2fs  down %.2fs  corner-to-corner %.2fs\n", v.name,
				race(v.m, w, h, 1, 0, 60), race(v.m, w, h, 0, 1, 60), race(v.m, w, h, 1, 1, 60))
		}
	}
}
