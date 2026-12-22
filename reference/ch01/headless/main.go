// Runs the world with no screen and prints exact state; also long-run apex drift.
package main

import (
	"fmt"
	"math"

	"lekarium/reference/ch01/physics"
)

func main() {
	b := physics.New(1080)
	for i := int64(0); i < 10e9/physics.TickNS; i++ {
		b.Step(1920)
	}
	fmt.Printf("x=%.17g y=%.17g bits %x %x %x %x\n", b.X, b.Y, math.Float64bits(b.X), math.Float64bits(b.Y), math.Float64bits(b.VX), math.Float64bits(b.VY))
}
