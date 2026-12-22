// Package sprite generates the probe artwork.
package sprite

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
)

// Blob is a round character, straight alpha. soft is the width of the edge
// feather in texels. Fully transparent texels get the hidden colour.
func Blob(size int, body color.NRGBA, soft float64, hidden color.NRGBA) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, size, size))
	c := float64(size) / 2
	rad := c - 1 - soft/2
	for y := range size {
		for x := range size {
			// coverage by 8x8 supersampling of the feathered disc
			sum := 0.0
			for j := range 8 {
				for i := range 8 {
					d := math.Hypot(float64(x)+(float64(i)+.5)/8-c, float64(y)+(float64(j)+.5)/8-c)
					if soft == 0 {
						if d <= rad {
							sum++
						}
					} else {
						sum += max(0, min(1, (rad+soft/2-d)/soft))
					}
				}
			}
			p := body
			// two eyes, well inside the edge
			for _, ex := range []float64{c - rad*.35, c + rad*.35} {
				if math.Hypot(float64(x)+.5-ex, float64(y)+.5-(c-rad*.2)) < rad*.16 {
					p = color.NRGBA{30, 30, 40, 255}
				}
			}
			p.A = uint8(sum/64*255 + .5)
			if p.A == 0 {
				p = hidden
				p.A = 0
			}
			m.SetNRGBA(x, y, p)
		}
	}
	return m
}

// RoundTrip writes m as a PNG and decodes it again, as a loaded file would be.
func RoundTrip(m image.Image) *image.NRGBA {
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		log.Fatal(err)
	}
	d, err := png.Decode(&b)
	if err != nil {
		log.Fatal(err)
	}
	return d.(*image.NRGBA)
}
