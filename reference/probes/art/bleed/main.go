// Command bleed packs the four tiles side by side with no gap and draws each
// one's exact cell at fractional positions and several scales.
package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"log"
	"os"

	w "lekarium/reference/probes/ch03/window"

	"github.com/go-gl/gl/v3.3-core/gl"
)

func main() {
	names := []string{"red", "green", "blue", "yellow"}
	atlas := image.NewRGBA(image.Rect(0, 0, 256, 64))
	var ground [4][3]uint8
	for i, n := range names {
		f, err := os.Open("../out/tile_" + n + ".png")
		if err != nil {
			log.Fatal(err)
		}
		im, err := png.Decode(f)
		if err != nil {
			log.Fatal(err)
		}
		f.Close()
		draw.Draw(atlas, image.Rect(i*64, 0, i*64+64, 64), im, image.Point{}, draw.Src)
		r, g, b, _ := im.At(0, 0).RGBA()
		ground[i] = [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
	}
	defer w.Open()()
	t := w.NewTarget(320, 320)
	for _, f := range []struct {
		name string
		f    int32
	}{{"nearest", gl.NEAREST}, {"linear", gl.LINEAR}} {
		tex := w.Texture(atlas.Pix, 256, 64, f.f)
		for _, scale := range []float32{1, 2.5, 4} {
			for i, n := range names {
				worst := 0
				for step := range 16 {
					off := float32(step) / 16
					t.Clear(0, 0, 0)
					side := 64 * scale
					t.DrawUV(tex, 8+off, 8+off, side, side, float32(i)/4, 1, float32(i+1)/4, 0, w.Off)
					im := t.Read()
					// a row through the flat ground near the top of the tile
					y := 320 - 8 - int(side) + int(4*scale)
					for x := range 320 {
						c := im.NRGBAAt(x, y)
						if c.R == 0 && c.G == 0 && c.B == 0 {
							continue // not covered by the tile
						}
						for k, v := range []uint8{c.R, c.G, c.B} {
							d := int(v) - int(ground[i][k])
							worst = max(worst, d, -d)
						}
					}
				}
				fmt.Printf("%-7s scale %-3v %-6s worst leak %d\n", f.name, scale, n, worst)
			}
		}
	}
}
