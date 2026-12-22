// Follow-ups: stability of 2.5x at fixed sub-pixel offsets, hard-edged alpha,
// and hidden colour from a paletted file.
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"

	"github.com/go-gl/gl/v3.3-core/gl"

	"lekarium/reference/probes/ch03/window"
)

func main() {
	defer window.Open()()
	m := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := range 16 {
		for x := range 16 {
			m.SetNRGBA(x, y, color.NRGBA{uint8(10 + 15*x), 0, 128, 255})
		}
	}
	tex := window.Texture(m.Pix, 16, 16, gl.NEAREST)
	t := window.NewTarget(1920, 64)
	for _, frac := range []float32{0, 0.125, 0.25, 0.375, 0.5, 0.75} {
		seen := map[[16]int]int{}
		for p := 0; p < 1870; p++ {
			t.Clear(0, 0, 0)
			t.Draw(tex, float32(p)+frac, 10, 40, 40, 1, 0, window.Off)
			img := t.Read()
			var w [16]int
			for x := range 1920 {
				c := img.NRGBAAt(x, 64-30)
				if c.B == 128 {
					w[(int(c.R)-10)/15]++
				}
			}
			seen[w]++
		}
		fmt.Printf("scale 2.5 at whole+%.3f, 1870 positions: %d distinct column patterns\n", frac, len(seen))
	}

	// Hard-edged art: alpha only 0 or 255, hidden colour black.
	h := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y := 2; y < 6; y++ {
		for x := 2; x < 6; x++ {
			h.SetNRGBA(x, y, color.NRGBA{255, 210, 40, 255})
		}
	}
	p := image.NewRGBA(h.Rect)
	draw.Draw(p, p.Rect, h, image.Point{}, draw.Src)
	for _, f := range []int32{gl.NEAREST, gl.LINEAR} {
		for _, scale := range []float32{1, 4} {
			var out [2]*image.NRGBA
			for i, pix := range [][]byte{h.Pix, p.Pix} {
				s := window.NewTarget(40, 40)
				s.Clear(255, 255, 255)
				s.Draw(window.Texture(pix, 8, 8, f), 4, 4, 8*scale, 8*scale, 1, 0, window.Tutorial)
				out[i] = s.Read()
			}
			name := "nearest"
			if f == gl.LINEAR {
				name = "linear"
			}
			fmt.Printf("hard alpha %s %gx: RGBA route identical to NRGBA route: %v\n", name, scale, bytes.Equal(out[0].Pix, out[1].Pix))
		}
	}

	// Paletted file with a coloured transparent entry, converted two ways.
	pal := image.NewPaletted(image.Rect(0, 0, 2, 1), color.Palette{color.NRGBA{200, 40, 10, 128}, color.NRGBA{255, 0, 255, 0}})
	pal.SetColorIndex(1, 0, 1)
	var b bytes.Buffer
	png.Encode(&b, pal)
	d, _ := png.Decode(&b)
	n := image.NewNRGBA(d.Bounds())
	draw.Draw(n, n.Rect, d, image.Point{}, draw.Src)
	fmt.Printf("paletted -> %T, palette %v, draw.Src into NRGBA %v\n", d, d.(*image.Paletted).Palette, n.Pix)
}
