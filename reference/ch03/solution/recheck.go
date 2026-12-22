// Checks added for the revised Chapter 3.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"github.com/go-gl/gl/v3.3-core/gl"
)

func luma(c color.NRGBA) int {
	return (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000
}

// glow walks outwards from the body along every row and reports how far the
// brightness turns back on itself: it should only fall on black, only rise on white.
func glow(ghost image.Image) {
	for _, rc := range recipes[1:] {
		rc.use()
		t := upload(rc.data(ghost), 64, 64, gl.LINEAR)
		for _, bg := range []struct {
			name string
			x    int
		}{{"black", 48}, {"white", 208}} {
			halves()
			quad(t, float32(bg.x), 68, 64, 64, 1, false)
			img := read()
			worst, rows := 0, 0
			for y := 0; y < 64; y++ {
				for _, dir := range []int{-1, 1} {
					x := 32 - 32*dir // start at the far side and find the body's edge
					for x >= 0 && x < 64 {
						if _, _, _, a := ghost.At(x, y).RGBA(); a>>8 >= 250 {
							break
						}
						x += dir
					}
					if x < 0 || x > 63 {
						continue
					}
					x, step := x-dir, -dir
					best := -1
					rowWorst := 0
					for ; x >= 0 && x < 64; x += step {
						l := luma(img.NRGBAAt(bg.x+x, H-1-(68+63-y)))
						if bg.name == "white" {
							l = 255 - l
						}
						// l should now only fall.
						if best >= 0 {
							rowWorst = max(rowWorst, l-best)
						}
						if best < 0 || l < best {
							best = l
						}
					}
					worst = max(worst, rowWorst)
					if rowWorst > 4 {
						rows++
					}
				}
			}
			fmt.Printf("glow %-34s over %s: biggest turn back %3d levels, rays turning back >4: %d\n", rc.name, bg.name, worst, rows)
		}
	}
}

// hardEdged runs the revised "Hidden colours" extra.
func hardEdged(ghost image.Image) {
	mk := func(hidden func(c color.NRGBA) color.NRGBA) *image.NRGBA {
		n := image.NewNRGBA(ghost.Bounds())
		for y := 0; y < 64; y++ {
			for x := 0; x < 64; x++ {
				c := color.NRGBAModel.Convert(ghost.At(x, y)).(color.NRGBA)
				if c.A < 128 {
					c = hidden(c)
				} else {
					c.A = 255
				}
				n.SetNRGBA(x, y, c)
			}
		}
		return n
	}
	magenta := mk(func(color.NRGBA) color.NRGBA { return color.NRGBA{255, 0, 255, 0} })
	firsts := []struct {
		name string
		img  *image.NRGBA
	}{
		{"first copy keeps colours", mk(func(c color.NRGBA) color.NRGBA { c.A = 0; return c })},
		{"first copy zeroes them", mk(func(color.NRGBA) color.NRGBA { return color.NRGBA{} })},
	}
	for i, rc := range recipes[1:] {
		for _, f := range []int32{gl.LINEAR, gl.NEAREST} {
			for _, first := range firsts {
				rc.use()
				var shots [2]*image.NRGBA
				for k, src := range []*image.NRGBA{first.img, magenta} {
					t := upload(rc.data(src), 64, 64, f)
					gl.ClearColor(1, 1, 1, 1)
					gl.Clear(gl.COLOR_BUFFER_BIT)
					// 256 is taller than the framebuffer, so show the upper part.
					quad(t, 32, -56, 256, 256, 1, false)
					shots[k] = read()
				}
				w, _, n8 := maxDiff(shots[0], shots[1], image.Rect(0, 0, W, H))
				filter := "linear"
				if f == gl.NEAREST {
					filter = "nearest"
				}
				fmt.Printf("hard-edged %-34s %-7s %-24s worst %3d, pixels >8: %d\n", rc.name, filter, first.name, w, n8)
				if f == gl.LINEAR && first.name == "first copy keeps colours" {
					save(fmt.Sprintf("hard%d-magenta", i+1), shots[1], image.Rect(32, 0, 288, 200), 3)
					save(fmt.Sprintf("hard%d-first", i+1), shots[0], image.Rect(32, 0, 288, 200), 3)
				}
			}
		}
	}
}

// rounded checks the one-pixel eyes when the drawing code snaps positions to
// whole pixels, and when it does not.
func rounded() {
	for _, cols := range [][2]int{{5, 10}, {4, 11}, {5, 9}, {4, 10}} {
		face := image.NewNRGBA(image.Rect(0, 0, 16, 16))
		draw.Draw(face, image.Rect(2, 2, 14, 14), image.NewUniform(color.NRGBA{255, 220, 80, 255}), image.Point{}, draw.Src)
		for _, x := range cols {
			face.SetNRGBA(x, 6, color.NRGBA{0, 0, 0, 255})
		}
		recipes[2].use()
		t := upload(premult(face), 16, 16, gl.NEAREST)
		for _, snap := range []bool{true, false} {
			seen := map[string]int{}
			for i := 0; i < 80; i++ {
				x := 40 + float32(i)*0.13
				if snap {
					x = float32(int(x + 0.5))
				}
				halves()
				quad(t, x, 80, 40, 40, 1, false)
				img := read()
				row := H - 1 - (80 + 23)
				runs, n := "", 0
				for px := int(x) + 6; px < int(x)+36; px++ {
					c := img.NRGBAAt(px, row)
					if c.R == 0 && c.G == 0 {
						n++
					} else if n > 0 {
						runs += fmt.Sprintf("%d ", n)
						n = 0
					}
				}
				seen[runs]++
			}
			fmt.Printf("eyes in columns %v at 2.5x, position snapped %v: widths seen %v\n", cols, snap, seen)
		}
	}
}
