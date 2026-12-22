// T1 and T2: fringes from the decode/upload/blend route and from hidden colours.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/go-gl/gl/v3.3-core/gl"

	"lekarium/reference/probes/ch03/sprite"
	"lekarium/reference/probes/ch03/window"
)

var (
	white = color.NRGBA{255, 255, 255, 255}
	black = color.NRGBA{0, 0, 0, 255}
)

func premul(n *image.NRGBA) *image.RGBA {
	r := image.NewRGBA(n.Rect)
	draw.Draw(r, r.Rect, n, image.Point{}, draw.Src)
	return r
}

// render draws one sprite centred on a patch.
func render(pix []byte, size int, filter int32, b window.Blend, bg color.NRGBA, scale, off float32) *image.NRGBA {
	side := int(float32(size)*scale) + 16
	t := window.NewTarget(side, side)
	t.Clear(bg.R, bg.G, bg.B)
	tex := window.Texture(pix, size, size, filter)
	d := float32(size) * scale
	// image row 0 at t=0 goes to the top edge: upright
	t.Draw(tex, 8+off, 8+off, d, d, 1, 0, b)
	return t.Read()
}

type stats struct {
	max, n8, n32 int
	mean         float64
}

// compare reports the worst channel error, how many pixels are off by more than
// 8 and 32 levels, and the mean error over those off by more than 2.
func compare(got, want *image.NRGBA) (s stats) {
	sum, cnt := 0, 0
	for i := 0; i < len(got.Pix); i += 4 {
		d := 0
		for k := range 3 {
			d = max(d, int(math.Abs(float64(int(got.Pix[i+k])-int(want.Pix[i+k])))))
		}
		s.max = max(s.max, d)
		if d > 8 {
			s.n8++
		}
		if d > 32 {
			s.n32++
		}
		if d > 2 {
			sum += d
			cnt++
		}
	}
	if cnt > 0 {
		s.mean = float64(sum) / float64(cnt)
	}
	return
}

func (s stats) String() string {
	return fmt.Sprintf("max %3d  >8: %4d px  >32: %4d px  mean(>2) %.0f", s.max, s.n8, s.n32, s.mean)
}

// sheet lays images in a grid, each pixel repeated zoom times.
func sheet(rows [][]*image.NRGBA, zoom int) *image.NRGBA {
	cw, ch := rows[0][0].Rect.Dx()*zoom, rows[0][0].Rect.Dy()*zoom
	gap := 6
	out := image.NewNRGBA(image.Rect(0, 0, len(rows[0])*(cw+gap)+gap, len(rows)*(ch+gap)+gap))
	draw.Draw(out, out.Rect, image.NewUniform(color.NRGBA{120, 0, 160, 255}), image.Point{}, draw.Src)
	for j, row := range rows {
		for i, m := range row {
			for y := range ch {
				for x := range cw {
					out.SetNRGBA(gap+i*(cw+gap)+x, gap+j*(ch+gap)+y, m.NRGBAAt(x/zoom, y/zoom))
				}
			}
		}
	}
	return out
}

// edgeRow prints pixels along the middle row crossing the left edge.
func edgeRow(img *image.NRGBA, from, n int) string {
	s := ""
	y := img.Rect.Dy() / 2
	for x := from; x < from+n; x++ {
		c := img.NRGBAAt(x, y)
		s += fmt.Sprintf(" (%3d,%3d,%3d)", c.R, c.G, c.B)
	}
	return s
}

func main() {
	defer window.Open()()
	sx, sy := window.Win.GetContentScale()
	fw, fh := window.Win.GetFramebufferSize()
	ww, wh := window.Win.GetSize()
	fmt.Println("content scale", sx, sy, "window", ww, wh, "framebuffer", fw, fh)

	worked()

	colours := []struct {
		name string
		c    color.NRGBA
	}{
		{"white", white}, {"yellow", color.NRGBA{255, 210, 40, 255}},
		{"red", color.NRGBA{255, 0, 0, 255}}, {"navy", color.NRGBA{30, 50, 140, 255}},
	}
	const size = 32
	fmt.Println("\n== T1: draw into image.RGBA, SRC_ALPHA blend, against the correct result")
	for _, soft := range []float64{0, 1, 4} {
		if soft == 0 {
			// supersampled hard disc still has about 1px of antialiasing
			soft = 0.001
		}
		var rows1, rows4 [][]*image.NRGBA
		for _, col := range colours {
			src := sprite.RoundTrip(sprite.Blob(size, col.c, soft, color.NRGBA{}))
			pm := premul(src)
			var r1, r4 []*image.NRGBA
			for _, bg := range []struct {
				n string
				c color.NRGBA
			}{{"white", white}, {"black", black}} {
				for _, v := range []struct {
					scale  float32
					filter int32
					fn     string
				}{{1, gl.NEAREST, "nearest"}, {4, gl.NEAREST, "nearest"}, {4, gl.LINEAR, "linear"}} {
					want := render(pm.Pix, size, v.filter, window.Premul, bg.c, v.scale, 0)
					got := render(pm.Pix, size, v.filter, window.Tutorial, bg.c, v.scale, 0)
					fmt.Printf("soft %.0f %-6s on %-5s %gx %-7s %v\n", soft, col.name, bg.n, v.scale, v.fn, compare(got, want))
					if v.scale == 1 {
						r1 = append(r1, want, got)
						if col.name == "yellow" || col.name == "white" {
							fmt.Println("    correct:", edgeRow(want, 7, 8))
							fmt.Println("    buggy:  ", edgeRow(got, 7, 8))
						}
					} else if v.filter == gl.LINEAR {
						r4 = append(r4, want, got)
					}
				}
			}
			rows1, rows4 = append(rows1, r1), append(rows4, r4)
		}
		n := fmt.Sprintf("t1-soft%.0f", soft)
		// columns: white correct, white buggy, black correct, black buggy
		window.Save(n+"-1x-actual.png", sheet(rows1, 1))
		window.Save(n+"-1x-zoom.png", sheet(rows1, 6))
		window.Save(n+"-4x.png", sheet(rows4, 1))
	}

	t2()
}

// worked draws the single half-covered red texel the chapter would compute by hand.
func worked() {
	fmt.Println("\n== one half-covered red pixel (alpha 128)")
	straight := []byte{255, 0, 0, 128}
	pm := []byte{128, 0, 0, 128}
	for _, bg := range []struct {
		n string
		c color.NRGBA
	}{{"white", white}, {"black", black}} {
		for _, v := range []struct {
			n string
			p []byte
			b window.Blend
		}{
			{"straight + SRC_ALPHA (correct)", straight, window.Tutorial},
			{"premul + ONE (correct)", pm, window.Premul},
			{"premul + SRC_ALPHA (double)", pm, window.Tutorial},
			{"straight + ONE (other mismatch)", straight, window.Premul},
		} {
			t := window.NewTarget(1, 1)
			t.Clear(bg.c.R, bg.c.G, bg.c.B)
			t.Draw(window.Texture(v.p, 1, 1, gl.NEAREST), 0, 0, 1, 1, 1, 0, v.b)
			fmt.Printf("on %-5s %-32s %v\n", bg.n, v.n, t.Read().Pix[:3])
		}
	}
}

func t2() {
	fmt.Println("\n== T2: image.NRGBA bytes, SRC_ALPHA blend; reference is premultiplied + ONE with the same filter")
	const size = 32
	body := color.NRGBA{255, 210, 40, 255}
	hiddens := []struct {
		name string
		c    color.NRGBA
	}{
		{"black", color.NRGBA{0, 0, 0, 0}}, {"white", color.NRGBA{255, 255, 255, 0}},
		{"magenta", color.NRGBA{255, 0, 255, 0}}, {"same-as-body", color.NRGBA{255, 210, 40, 0}},
	}
	for _, soft := range []float64{0, 1} {
		for _, bg := range []struct {
			n string
			c color.NRGBA
		}{{"white", white}, {"black", black}} {
			var sh [][]*image.NRGBA
			for _, h := range hiddens {
				src := sprite.RoundTrip(sprite.Blob(size, body, soft, h.c))
				pm := premul(src)
				var row []*image.NRGBA
				for _, v := range []struct {
					n      string
					filter int32
					scale  float32
					off    float32
				}{
					{"1x nearest", gl.NEAREST, 1, 0},
					{"4x nearest", gl.NEAREST, 4, 0},
					{"1x linear aligned", gl.LINEAR, 1, 0},
					{"1x linear +0.25", gl.LINEAR, 1, 0.25},
					{"1x linear +0.5", gl.LINEAR, 1, 0.5},
					{"2.5x linear", gl.LINEAR, 2.5, 0},
					{"4x linear", gl.LINEAR, 4, 0},
				} {
					got := render(src.Pix, size, v.filter, window.Tutorial, bg.c, v.scale, v.off)
					want := render(pm.Pix, size, v.filter, window.Premul, bg.c, v.scale, v.off)
					fmt.Printf("soft %.0f hidden %-12s on %-5s %-18s %v\n", soft, h.name, bg.n, v.n, compare(got, want))
					if v.n == "4x linear" {
						row = append(row, want, got)
					}
				}
				sh = append(sh, row)
			}
			// rows: hidden black, white, magenta, body; columns: correct, straight
			window.Save(fmt.Sprintf("t2-soft%.0f-on-%s-4x.png", soft, bg.n), sheet(sh, 1))
		}
	}
	// half-pixel 1x, hidden black on white, at actual size and zoomed
	var sh []*image.NRGBA
	for _, h := range hiddens {
		src := sprite.RoundTrip(sprite.Blob(size, body, 0, h.c))
		sh = append(sh, render(src.Pix, size, gl.LINEAR, window.Tutorial, white, 1, 0.5))
	}
	window.Save("t2-1x-half-actual.png", sheet([][]*image.NRGBA{sh}, 1))
	window.Save("t2-1x-half-zoom.png", sheet([][]*image.NRGBA{sh}, 6))
}
