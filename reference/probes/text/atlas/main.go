// Command atlas renders printable ASCII in Go Mono into a 16x6 grid of fixed
// cells: white, straight alpha.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const cols, rows = 16, 6

func main() {
	size := flag.Float64("size", 26, "em size in pixels")
	cw := flag.Int("cw", 20, "cell width")
	ch := flag.Int("ch", 32, "cell height")
	flag.Parse()

	f, err := opentype.Parse(gomono.TTF)
	if err != nil {
		log.Fatal(err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: *size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		log.Fatal(err)
	}

	// Ink box of all glyphs relative to the origin on the baseline.
	var ink image.Rectangle
	adv := fixed.Int26_6(0)
	for r := rune(32); r <= 126; r++ {
		b, a, ok := face.GlyphBounds(r)
		if !ok {
			log.Fatalf("no glyph %q", r)
		}
		adv = a
		if r == 32 {
			continue
		}
		ink = ink.Union(image.Rect(b.Min.X.Floor(), b.Min.Y.Floor(), b.Max.X.Ceil(), b.Max.Y.Ceil()))
	}
	m := face.Metrics()
	fmt.Printf("size %v: advance %v ascent %v descent %v ink %v (%dx%d)\n",
		*size, adv, m.Ascent, m.Descent, ink, ink.Dx(), ink.Dy())

	// One origin for every cell: centre the advance horizontally and the ink box vertically.
	ox := (*cw - adv.Round()) / 2
	oy := (*ch-ink.Dy())/2 - ink.Min.Y

	mask := image.NewAlpha(image.Rect(0, 0, cols**cw, rows**ch))
	clearL, clearR, clearT, clearB := *cw, *cw, *ch, *ch
	for i := range 95 {
		r := rune(32 + i)
		cell := image.NewAlpha(image.Rect(0, 0, *cw, *ch))
		d := font.Drawer{Dst: cell, Src: image.Opaque, Face: face, Dot: fixed.P(ox, oy)}
		// draw on a larger canvas too, to detect anything clipped by the cell
		big := image.NewAlpha(image.Rect(-8, -8, *cw+8, *ch+8))
		bd := d
		bd.Dst, bd.Dot = big, fixed.P(ox, oy)
		d.DrawString(string(r))
		bd.DrawString(string(r))
		for y := -8; y < *ch+8; y++ {
			for x := -8; x < *cw+8; x++ {
				if big.AlphaAt(x, y).A == 0 {
					continue
				}
				clearL, clearR = min(clearL, x), min(clearR, *cw-1-x)
				clearT, clearB = min(clearT, y), min(clearB, *ch-1-y)
			}
		}
		at := image.Pt(i%cols**cw, i/cols**ch)
		draw.Draw(mask, cell.Bounds().Add(at), cell, image.Point{}, draw.Src)
	}
	fmt.Printf("cell %dx%d origin (%d,%d): minimum clear texels left %d right %d top %d bottom %d\n",
		*cw, *ch, ox, oy, clearL, clearR, clearT, clearB)

	out := image.NewNRGBA(mask.Bounds())
	soft := 0
	for y := range out.Bounds().Dy() {
		for x := range out.Bounds().Dx() {
			a := mask.AlphaAt(x, y).A
			if a > 0 && a < 255 {
				soft++
			}
			out.SetNRGBA(x, y, color.NRGBA{255, 255, 255, a})
		}
	}
	fmt.Printf("image %v, %d partly transparent texels\n", out.Bounds().Size(), soft)

	save := func(name string, im image.Image) {
		w, err := os.Create(name)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(w, im); err != nil {
			log.Fatal(err)
		}
		if err := w.Close(); err != nil {
			log.Fatal(err)
		}
	}
	if err := os.MkdirAll("out", 0o755); err != nil {
		log.Fatal(err)
	}
	save("out/font.png", out)

	// A preview over black with the cell grid, enlarged, for looking at.
	const k = 4
	pv := image.NewNRGBA(image.Rect(0, 0, out.Bounds().Dx()*k, out.Bounds().Dy()*k))
	for y := range pv.Bounds().Dy() {
		for x := range pv.Bounds().Dx() {
			v := mask.AlphaAt(x/k, y/k).A
			c := color.NRGBA{v, v, v, 255}
			if x%(*cw*k) == 0 || y%(*ch*k) == 0 {
				c = color.NRGBA{200, 0, 0, 255}
			}
			pv.SetNRGBA(x, y, c)
		}
	}
	save("out/preview_4x.png", pv)
}
