// Which facings are wrong if screen y-down is forgotten.
package main

import (
	"fmt"
	"math"
)

var names = []string{"E", "NE", "N", "NW", "W", "SW", "S", "SE"} // counter-clockwise, y up

func sector(dx, dy float64) int {
	return (int(math.Round(math.Atan2(dy, dx)/(math.Pi/4))) + 8) % 8
}

func main() {
	screen := map[string][2]float64{"E": {1, 0}, "NE": {1, -1}, "N": {0, -1}, "NW": {-1, -1}, "W": {-1, 0}, "SW": {-1, 1}, "S": {0, 1}, "SE": {1, 1}}
	fmt.Println("table written in maths order, screen dy passed to atan2:")
	for _, n := range names {
		d := screen[n]
		fmt.Printf("  move %-2s -> shows %s\n", n, names[sector(d[0], d[1])])
	}
	fmt.Println("table written in screen (clockwise) order, screen dy passed to atan2:")
	cw := []string{"E", "SE", "S", "SW", "W", "NW", "N", "NE"}
	for _, n := range names {
		d := screen[n]
		fmt.Printf("  move %-2s -> shows %s\n", n, cw[sector(d[0], d[1])])
	}
}
