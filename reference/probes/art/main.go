// Command art draws three sprites and four tiles, 64x64 straight alpha, and
// contact sheets of them with the ghost, enlarged and at 32 pixels.
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math"
	"os"
)

const (
	N  = 64
	ss = 4 // samples per pixel side
)

type vec struct{ x, y float64 }

type rgba struct{ r, g, b, a float64 }

func hex(v uint32) rgba {
	return rgba{float64(v>>16&255) / 255, float64(v>>8&255) / 255, float64(v&255) / 255, 1}
}

func mix(a, b rgba, t float64) rgba {
	t = max(0, min(1, t))
	return rgba{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t, a.a + (b.a-a.a)*t}
}

// over puts s (straight) over d (premultiplied).
func over(d, s rgba) rgba {
	k := 1 - s.a
	return rgba{s.r*s.a + d.r*k, s.g*s.a + d.g*k, s.b*s.a + d.b*k, s.a + d.a*k}
}

// path flattens a closed chain of cubics: start, then control, control, end repeated.
func path(p ...vec) []vec {
	var out []vec
	at := p[0]
	for i := 1; i+2 < len(p); i += 3 {
		a, b, c := p[i], p[i+1], p[i+2]
		for k := range 24 {
			t := float64(k) / 24
			u := 1 - t
			out = append(out, vec{
				u*u*u*at.x + 3*u*u*t*a.x + 3*u*t*t*b.x + t*t*t*c.x,
				u*u*u*at.y + 3*u*u*t*a.y + 3*u*t*t*b.y + t*t*t*c.y,
			})
		}
		at = c
	}
	return out
}

// sdf is the distance to the outline, negative inside.
func sdf(poly []vec, p vec) float64 {
	best, inside := math.Inf(1), false
	j := len(poly) - 1
	for i := range poly {
		a, b := poly[j], poly[i]
		ex, ey := b.x-a.x, b.y-a.y
		t := 0.0
		if l := ex*ex + ey*ey; l > 0 {
			t = max(0, min(1, ((p.x-a.x)*ex+(p.y-a.y)*ey)/l))
		}
		best = min(best, math.Hypot(p.x-a.x-t*ex, p.y-a.y-t*ey))
		if (a.y > p.y) != (b.y > p.y) && p.x < a.x+(p.y-a.y)/(b.y-a.y)*ex {
			inside = !inside
		}
		j = i
	}
	if inside {
		return -best
	}
	return best
}

func ellipse(p vec, cx, cy, rx, ry float64) bool {
	return math.Hypot((p.x-cx)/rx, (p.y-cy)/ry) <= 1
}

type look struct {
	body             []vec
	top, bottom, rim rgba
	glow             rgba
	features         func(p vec, under rgba) rgba
}

// eyes draws the family face: dark ovals with a glint, and a small mouth.
func eyes(p vec, under rgba, cx, cy, gap, rx, ry float64, white bool) rgba {
	for _, x := range []float64{cx - gap, cx + gap} {
		if white && ellipse(p, x, cy, rx+1.6, ry+1.6) {
			under = over(under, hex(0xfffdf0))
		}
		if ellipse(p, x, cy, rx, ry) {
			under = over(under, hex(0x231c3c))
		}
		if ellipse(p, x-rx*.25, cy-ry*.4, rx*.42, ry*.32) {
			under = over(under, hex(0xffffff))
		}
	}
	// mouth: lower half of a ring
	d := math.Hypot(p.x-cx, p.y-(cy+ry+0.5))
	if p.y > cy+ry+0.8 && d > 1.8 && d < 3.3 {
		under = over(under, hex(0x231c3c))
	}
	return under
}

func render(l look) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, N, N))
	for y := range N {
		for x := range N {
			var sum rgba
			for j := range ss {
				for i := range ss {
					p := vec{float64(x) + (float64(i)+.5)/ss, float64(y) + (float64(j)+.5)/ss}
					d := sdf(l.body, p)
					var c rgba // premultiplied
					if d > 0 {
						if f := 1 - d/6; f > 0 {
							g := l.glow
							g.a = .7 * f * f
							c = over(c, g)
						}
					} else {
						fill := mix(l.top, l.bottom, (p.y-14)/40)
						if d > -2.2 {
							fill = l.rim
						}
						c = over(c, fill)
						if l.features != nil {
							c = l.features(p, c)
						}
					}
					sum = rgba{sum.r + c.r, sum.g + c.g, sum.b + c.b, sum.a + c.a}
				}
			}
			a := sum.a / (ss * ss)
			// invisible pixels keep the glow's colour
			r, g, b := l.glow.r, l.glow.g, l.glow.b
			if uint8(a*255+.5) > 0 {
				r, g, b = sum.r/sum.a, sum.g/sum.a, sum.b/sum.a
			}
			u := func(v float64) uint8 { return uint8(max(0, min(1, v))*255 + .5) }
			m.SetNRGBA(x, y, color.NRGBA{u(r), u(g), u(b), u(a)})
		}
	}
	return m
}

func flame() *image.NRGBA {
	body := path(vec{38, 6},
		vec{36, 16}, vec{50, 24}, vec{50, 40},
		vec{50, 51}, vec{42, 57}, vec{31, 57},
		vec{20, 57}, vec{13, 50}, vec{13, 40},
		vec{13, 32}, vec{17, 27}, vec{18, 20},
		vec{23, 23}, vec{25, 26}, vec{26, 29},
		vec{32, 23}, vec{30, 13}, vec{38, 6})
	core := path(vec{33, 25},
		vec{34, 33}, vec{44, 36}, vec{43, 45},
		vec{42, 56}, vec{20, 56}, vec{20, 45},
		vec{20, 38}, vec{31, 34}, vec{33, 25})
	return render(look{body: body, top: hex(0xff5a1f), bottom: hex(0xff8a1f), rim: hex(0xc52a12), glow: hex(0xff7a2a),
		features: func(p vec, u rgba) rgba {
			if d := sdf(core, p); d < 0 {
				u = over(u, mix(hex(0xffc93a), hex(0xfff3a0), -d/6))
			}
			return eyes(p, u, 31.5, 41, 6, 2.6, 3.6, false)
		}})
}

func slime() *image.NRGBA {
	body := path(vec{32, 20},
		vec{46, 20}, vec{52, 32}, vec{56, 45},
		vec{60, 55}, vec{52, 56}, vec{32, 56},
		vec{12, 56}, vec{4, 55}, vec{8, 45},
		vec{12, 32}, vec{18, 20}, vec{32, 20})
	return render(look{body: body, top: hex(0x9be84a), bottom: hex(0x2fae3c), rim: hex(0x17702c), glow: hex(0x6fe060),
		features: func(p vec, u rgba) rgba {
			if ellipse(p, 21, 29, 6, 3.4) {
				u = over(u, rgba{1, 1, 1, .65})
			}
			return eyes(p, u, 34, 38, 9, 3.6, 4.6, false)
		}})
}

func bat() *image.NRGBA {
	half := []vec{ // right half, from between the ears to the bottom
		{32, 21},
		{34, 21}, {35, 19}, {40, 12}, // ear
		{42, 17}, {43, 22}, {42, 26},
		{46, 20}, {52, 17}, {58, 18}, // wing top
		{57, 24}, {59, 32}, {57, 43}, // tip
		{54, 37}, {50, 37}, {49, 43},
		{47, 38}, {43, 38}, {41, 42},
		{40, 49}, {36, 51}, {32, 51},
	}
	p := append([]vec{}, half...)
	for i := len(half) - 2; i >= 0; i-- {
		p = append(p, vec{64 - half[i].x, half[i].y})
	}
	return render(look{body: path(p...), top: hex(0xa66bea), bottom: hex(0x7a42c8), rim: hex(0x45207e), glow: hex(0xb47cff),
		features: func(p vec, u rgba) rgba {
			return eyes(p, u, 32, 31, 5.5, 2.6, 3.2, true)
		}})
}

// tile is opaque to every edge: a flat ground with a shape in the middle.
func tile(ground, mark rgba, in func(x, y float64) bool) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, N, N))
	for y := range N {
		for x := range N {
			n := 0.0
			for j := range ss {
				for i := range ss {
					if in(float64(x)+(float64(i)+.5)/ss, float64(y)+(float64(j)+.5)/ss) {
						n++
					}
				}
			}
			c := mix(ground, mark, n/(ss*ss))
			m.SetNRGBA(x, y, color.NRGBA{uint8(c.r*255 + .5), uint8(c.g*255 + .5), uint8(c.b*255 + .5), 255})
		}
	}
	return m
}

func load(path string) *image.NRGBA {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	out := image.NewNRGBA(im.Bounds())
	draw.Draw(out, out.Bounds(), im, image.Point{}, draw.Src)
	return out
}

func save(path string, im image.Image) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, im); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
}

// half averages 2x2 blocks with alpha taken into account.
func half(m *image.NRGBA) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, N/2, N/2))
	for y := range N / 2 {
		for x := range N / 2 {
			var r, g, b, a int
			for j := range 2 {
				for i := range 2 {
					c := m.NRGBAAt(2*x+i, 2*y+j)
					r, g, b, a = r+int(c.R)*int(c.A), g+int(c.G)*int(c.A), b+int(c.B)*int(c.A), a+int(c.A)
				}
			}
			if a > 0 {
				out.SetNRGBA(x, y, color.NRGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(a / 4)})
			}
		}
	}
	return out
}

// sheet shows the images in a row over black and again over white, enlarged k times.
func sheet(k int, ims []*image.NRGBA) *image.NRGBA {
	s := ims[0].Bounds().Dx()
	cell := s + s/8
	small := image.NewNRGBA(image.Rect(0, 0, cell*len(ims), cell*2))
	draw.Draw(small, image.Rect(0, 0, cell*len(ims), cell), image.Black, image.Point{}, draw.Src)
	draw.Draw(small, image.Rect(0, cell, cell*len(ims), 2*cell), image.White, image.Point{}, draw.Src)
	for i, m := range ims {
		for row := range 2 {
			at := image.Pt(i*cell+s/16, row*cell+s/16)
			draw.Draw(small, m.Bounds().Add(at), m, image.Point{}, draw.Over)
		}
	}
	out := image.NewNRGBA(image.Rect(0, 0, small.Bounds().Dx()*k, small.Bounds().Dy()*k))
	for y := range out.Bounds().Dy() {
		for x := range out.Bounds().Dx() {
			out.SetNRGBA(x, y, small.NRGBAAt(x/k, y/k))
		}
	}
	return out
}

func main() {
	if err := os.MkdirAll("out", 0o755); err != nil {
		log.Fatal(err)
	}
	sprites := []*image.NRGBA{load("../../../course/assets/ghost.png"), flame(), slime(), bat()}
	for i, n := range []string{"flame", "slime", "bat"} {
		save("out/"+n+".png", sprites[i+1])
	}
	white := hex(0xffffff)
	tiles := []*image.NRGBA{
		tile(hex(0xe8102a), white, func(x, y float64) bool { return math.Hypot(x-32, y-32) < 17 }),
		tile(hex(0x10d030), hex(0x083c10), func(x, y float64) bool { return x > 18 && x < 46 && y > 18 && y < 46 }),
		tile(hex(0x1430e8), white, func(x, y float64) bool { return y > 16 && y < 46 && math.Abs(x-32) < (y-16)*.6 }),
		tile(hex(0xffe600), hex(0x201800), func(x, y float64) bool {
			return (math.Abs(x-32) < 5 && math.Abs(y-32) < 18) || (math.Abs(y-32) < 5 && math.Abs(x-32) < 18)
		}),
	}
	for i, n := range []string{"tile_red", "tile_green", "tile_blue", "tile_yellow"} {
		save("out/"+n+".png", tiles[i])
	}
	all := append(append([]*image.NRGBA{}, sprites...), tiles...)
	var small []*image.NRGBA
	for _, m := range all {
		small = append(small, half(m))
	}
	save("out/sheet_64px_4x.png", sheet(4, all))
	save("out/sheet_32px_1x.png", sheet(1, small))
	save("out/sheet_32px_4x.png", sheet(4, small))
}
