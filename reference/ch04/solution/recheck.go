// Checks added for the revised Chapter 4.
package main

import (
	"fmt"
	"image"
	"time"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// twice compares letters at double size with the font image's own pixels doubled.
func twice(f *image.RGBA) {
	for _, filter := range []int32{gl.LINEAR, gl.NEAREST} {
		gl.BindTexture(gl.TEXTURE_2D, fontTex)
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, filter)
		clear(0)
		for i, r := range "Frame 123 mill" {
			glyph(r, float32(10+32*i), 100, 2, white)
		}
		got := read()
		worst, soft, ink := 0, 0, 0
		for n, r := range "Frame 123 mill" {
			i := int(r - 32)
			// Only the 16 middle columns, clear of the neighbouring cell's quad.
			for y := 0; y < 64; y++ {
				for x := 4; x < 36; x++ {
					want := int(f.RGBAAt(i%16*20+x/2, i/16*32+y/2).A)
					have := int(got.NRGBAAt(10+32*n+x, H-1-(100+63-y)).R)
					d := max(want-have, have-want)
					worst = max(worst, d)
					if want > 0 || have > 0 {
						ink++
					}
					if d > 16 {
						soft++
					}
				}
			}
		}
		name := "linear"
		if filter == gl.NEAREST {
			name = "nearest"
		}
		fmt.Printf("2x %-7s against the image doubled: worst %3d, inked pixels off by >16: %d of %d\n", name, worst, soft, ink)
		save("twice-" + name)
	}
	gl.BindTexture(gl.TEXTURE_2D, fontTex)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
}

// counterCost follows the chapter: average ms a frame, printed once a second.
func counterCost(win *glfw.Window) {
	glfw.SwapInterval(0)
	c := counter{label: " 120 fps   8.33 ms  worst  16.70"}
	for round := range 8 {
		show := round%2 == 0
		n, start := 0, time.Now()
		for time.Since(start) < time.Second {
			clear(0)
			quad(ghostTex, 100, 100, 64, 64, 0, 0, 1, 1, white)
			if show {
				c.draw()
			}
			win.SwapBuffers()
			glfw.PollEvents()
			n++
		}
		if round > 0 {
			fmt.Printf("counter shown %-5v: %.4f ms a frame\n", show, time.Since(start).Seconds()*1000/float64(n))
		}
	}
}
