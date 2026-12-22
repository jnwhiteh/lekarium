// T4 and T5: pixel art at fractional scale, and which way up images arrive.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"sort"
	"strings"

	"github.com/go-gl/gl/v3.3-core/gl"

	"lekarium/reference/probes/ch03/window"
)

const n = 16

// stripes: every column has its own red value, so runs can be counted.
func stripes(vertical bool) []byte {
	m := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := range n {
		for x := range n {
			i := x
			if !vertical {
				i = y
			}
			m.SetNRGBA(x, y, color.NRGBA{uint8(10 + 15*i), uint8(255 * (i & 1)), 128, 255})
		}
	}
	return m.Pix
}

// runs reads a line of pixels through the sprite and returns the width of each texel.
func runs(img *image.NRGBA, horizontal bool, at int) string {
	var w [n]int
	l := img.Rect.Dx()
	if !horizontal {
		l = img.Rect.Dy()
	}
	for i := range l {
		var c color.NRGBA
		if horizontal {
			c = img.NRGBAAt(i, at)
		} else {
			c = img.NRGBAAt(at, i)
		}
		if c.B == 128 {
			w[(int(c.R)-10)/15]++
		}
	}
	s := make([]string, n)
	for i, v := range w {
		s[i] = fmt.Sprint(v)
	}
	return strings.Join(s, "")
}

func main() {
	defer window.Open()()
	cols := window.Texture(stripes(true), n, n, gl.NEAREST)
	rows := window.Texture(stripes(false), n, n, gl.NEAREST)

	for _, scale := range []float32{2.5, 5} {
		size := n * scale
		t := window.NewTarget(128, 128)
		at := func(tex uint32, x, y float32) *image.NRGBA {
			t.Clear(0, 0, 0)
			t.Draw(tex, x, y, size, size, 1, 0, window.Off)
			return t.Read()
		}
		fmt.Printf("\n== scale %g: width in pixels of each of the 16 columns\n", scale)
		for i := 0; i <= 20; i++ {
			off := float32(i) * 0.125
			img := at(cols, 10+off, 10)
			// every scanline inside the sprite should agree
			seen := map[string]int{}
			for y := 128 - 10 - int(size) + 1; y < 128-10-1; y++ {
				seen[runs(img, true, y)]++
			}
			fmt.Printf("x=10+%.3f  %v\n", off, seen)
		}
	}

	fmt.Println("\n== scale 2.5, whole-pixel positions across a 1920x1080 target")
	big := window.NewTarget(1920, 1080)
	for _, axis := range []string{"x", "y"} {
		seen := map[string][]int{}
		ragged := 0
		limit := 1880
		if axis == "y" {
			limit = 1040
		}
		for p := 0; p < limit; p++ {
			big.Clear(0, 0, 0)
			var lines [2]string
			if axis == "x" {
				big.Draw(cols, float32(p), 10, 40, 40, 1, 0, window.Off)
				img := big.Read()
				lines = [2]string{runs(img, true, 1080-10-5), runs(img, true, 1080-10-35)}
			} else {
				big.Draw(rows, 10, float32(p), 40, 40, 1, 0, window.Off)
				img := big.Read()
				lines = [2]string{runs(img, false, 10+5), runs(img, false, 10+35)}
			}
			if lines[0] != lines[1] {
				ragged++
			}
			seen[lines[0]] = append(seen[lines[0]], p)
		}
		keys := []string{}
		for k := range seen {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Printf("%s: %d positions, %d distinct patterns, %d positions where two scanlines disagree\n", axis, limit, len(keys), ragged)
		for _, k := range keys {
			fmt.Printf("   %s  %4d positions, first %v\n", k, len(seen[k]), seen[k][:min(5, len(seen[k]))])
		}
	}

	visual()
	upright()
}

// visual renders a tiny pixel figure with even-width stripes, moving by quarter pixels.
func visual() {
	art := []string{
		"................",
		".....######.....",
		"....#oooooo#....",
		"...#oooooooo#...",
		"...#o#oooo#o#...",
		"...#o#oooo#o#...",
		"...#oooooooo#...",
		"....#oooooo#....",
		".....######.....",
		"...#+#+#+#+#+...",
		"...#+#+#+#+#+...",
		"...#+#+#+#+#+...",
		"...#+#+#+#+#+...",
		"....##....##....",
		"....##....##....",
		"................",
	}
	pal := map[byte]color.NRGBA{'.': {90, 160, 90, 255}, '#': {20, 20, 30, 255}, 'o': {250, 210, 170, 255}, '+': {240, 240, 250, 255}}
	m := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y, r := range art {
		for x := range n {
			m.SetNRGBA(x, y, pal[r[x]])
		}
	}
	tex := window.Texture(m.Pix, n, n, gl.NEAREST)
	t := window.NewTarget(48, 48)
	strip := image.NewNRGBA(image.Rect(0, 0, 48*6, 48))
	for i, v := range []struct{ off, scale float32 }{{0, 2}, {0, 2.5}, {0.25, 2.5}, {0.5, 2.5}, {0.75, 2.5}, {1, 2.5}} {
		t.Clear(90, 160, 90)
		s := n * v.scale
		t.Draw(tex, 4+v.off, 4, s, s, 1, 0, window.Off)
		draw.Draw(strip, image.Rect(i*48, 0, i*48+48, 48), t.Read(), image.Point{}, draw.Src)
	}
	window.Save("t4-actual.png", strip)
	window.Save("t4-zoom.png", zoom(strip, 6))
}

func zoom(m *image.NRGBA, z int) *image.NRGBA {
	o := image.NewNRGBA(image.Rect(0, 0, m.Rect.Dx()*z, m.Rect.Dy()*z))
	for y := range o.Rect.Dy() {
		for x := range o.Rect.Dx() {
			o.SetNRGBA(x, y, m.NRGBAAt(x/z, y/z))
		}
	}
	return o
}

// upright draws an image with a red top and an F under both texture-coordinate habits.
func upright() {
	art := []string{"rrrrrrrr", "........", "..####..", "..#.....", "..###...", "..#.....", "..#.....", "........"}
	m := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y, r := range art {
		for x := range 8 {
			c := map[byte]color.NRGBA{'r': {220, 30, 30, 255}, '.': {255, 255, 255, 255}, '#': {0, 0, 0, 255}}[r[x]]
			m.SetNRGBA(x, y, c)
		}
	}
	tex := window.Texture(m.Pix, 8, 8, gl.NEAREST)
	out := image.NewNRGBA(image.Rect(0, 0, 3*80, 80))
	t := window.NewTarget(80, 80)
	put := func(i int, img image.Image) {
		draw.Draw(out, image.Rect(i*80, 0, i*80+80, 80), img, image.Point{}, draw.Src)
	}
	t.Clear(90, 90, 160)
	t.Draw(tex, 8, 8, 64, 64, 0, 1, window.Off) // bottom corner t=0, top corner t=1
	a := t.Read()
	t.Clear(90, 90, 160)
	t.Draw(tex, 8, 8, 64, 64, 1, 0, window.Off) // top corner t=0
	b := t.Read()
	ref := image.NewNRGBA(image.Rect(0, 0, 80, 80))
	draw.Draw(ref, ref.Rect, image.NewUniform(color.NRGBA{90, 90, 160, 255}), image.Point{}, draw.Src)
	draw.Draw(ref, image.Rect(8, 8, 72, 72), zoom(m, 8), image.Point{}, draw.Src)
	put(0, ref)
	put(1, a)
	put(2, b)
	window.Save("t5-file-vs-bottom0-vs-top0.png", zoom(out, 3))
	fmt.Println("\n== T5: top screen row of the sprite (file's top row is red)")
	fmt.Println("t=0 at bottom: screen top", a.NRGBAAt(40, 10), "screen bottom", a.NRGBAAt(40, 69))
	fmt.Println("t=0 at top:    screen top", b.NRGBAAt(40, 10), "screen bottom", b.NRGBAAt(40, 69))
}
