// The revised Chapter 5 check scene: seven sprites, six overlaps.
package main

import (
	"fmt"
	"image"

	"github.com/go-gl/gl/v3.3-core/gl"
)

var order7 = [7]int{0, 1, 2, 3, 2, 1, 0}

func scene7() {
	const size, half = 256, 128
	area := image.Rect(64, 300, 64+half*6+size, 300+size)
	xs := func(i int) float32 { return float32(64 + half*i) }
	clear := func() {
		gl.ClearColor(0.08, 0.09, 0.14, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)
	}
	clear()
	sp := make([]Sprite, 7)
	for i := range sp {
		sp[i] = Sprite{X: xs(i), Y: 300, Pic: order7[i]}
	}
	(&slow{way: "uniforms"}).draw(sp, size)
	want := grab(area)
	save("scene7-right", want)

	// draw the sprites grouped by picture, the groups in the order given.
	grouped := func(groups []int) *image.NRGBA {
		clear()
		b := &Batch{mode: "atlas", max: 100}
		b.begin()
		for _, p := range groups {
			for i := range order7 {
				if order7[i] == p {
					b.add(xs(i), 300, size, p, 0)
				}
			}
		}
		b.flush()
		return grab(area)
	}
	overlaps := func(got *image.NRGBA) (wrong int, pixels [6]int) {
		for i := range 6 {
			r := image.Rect(64+half*(i+1), want.Rect.Min.Y, 64+half*(i+1)+half, want.Rect.Max.Y)
			_, n := diff(want.SubImage(r).(*image.NRGBA), got.SubImage(r).(*image.NRGBA))
			pixels[i] = n
			if n > 0 {
				wrong++
			}
		}
		return
	}
	got := grouped([]int{0, 1, 2, 3})
	save("scene7-grouped", got)
	n, px := overlaps(got)
	fmt.Printf("grouped ghost, flame, slime, bat: %d of 6 overlaps wrong, pixels %v\n", n, px)
	counts := map[int]int{}
	var perm func(left, done []int)
	perm = func(left, done []int) {
		if len(left) == 0 {
			n, _ := overlaps(grouped(done))
			counts[n]++
			return
		}
		for i := range left {
			rest := append(append([]int{}, left[:i]...), left[i+1:]...)
			perm(rest, append(done, left[i]))
		}
	}
	perm([]int{0, 1, 2, 3}, nil)
	fmt.Printf("all 24 group orders, wrong overlaps -> how many orders: %v\n", counts)
}
