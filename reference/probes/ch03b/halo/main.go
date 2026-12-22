// Command halo composites course/assets/ghost.png at 1x over a half black, half
// white framebuffer, several ways, at whole and half pixel positions.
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

const W, H = 192, 96

var target *w.Target

// render draws the ghost centred on the black/white boundary and twice more
// wholly on each side, offset by (dx,dy).
func render(tex uint32, b w.Blend, dx, dy float32) *image.NRGBA {
	target.Clear(0, 0, 0)
	gl.Enable(gl.SCISSOR_TEST)
	gl.Scissor(W/2, 0, W/2, H)
	gl.ClearColor(1, 1, 1, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.Disable(gl.SCISSOR_TEST)
	for _, x := range []float32{8, 64, 120} {
		// image row 0 is at t=0, so the top edge of the quad takes t=0
		target.Draw(tex, x+dx, 16+dy, 64, 64, 1, 0, b)
	}
	return target.Read()
}

type diff struct{ worst, over8 int }

func compare(a, ref *image.NRGBA, x0, x1 int) diff {
	var d diff
	for y := range H {
		for x := x0; x < x1; x++ {
			i := a.PixOffset(x, y)
			m := 0
			for c := range 3 {
				v := int(a.Pix[i+c]) - int(ref.Pix[i+c])
				m = max(m, v, -v)
			}
			d.worst = max(d.worst, m)
			if m > 8 {
				d.over8++
			}
		}
	}
	return d
}

// sheet puts pictures side by side with a red gap, enlarged k times.
func sheet(k int, ims ...*image.NRGBA) *image.NRGBA {
	const gap = 4
	out := image.NewNRGBA(image.Rect(0, 0, k*(len(ims)*W+(len(ims)-1)*gap), k*H))
	for i := 0; i < len(out.Pix); i += 4 {
		copy(out.Pix[i:], []byte{220, 0, 0, 255})
	}
	for n, im := range ims {
		for y := range H * k {
			for x := range W * k {
				out.SetNRGBA(x+n*(W+gap)*k, y, im.NRGBAAt(x/k, y/k))
			}
		}
	}
	return out
}

func main() {
	f, err := os.Open("../../../../course/assets/ghost.png")
	if err != nil {
		log.Fatal(err)
	}
	src, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	f.Close()
	straight, ok := src.(*image.NRGBA)
	if !ok {
		log.Fatalf("decoded %T", src)
	}
	pre := image.NewRGBA(straight.Bounds())
	draw.Draw(pre, pre.Bounds(), straight, image.Point{}, draw.Src)

	soft, hidden := 0, map[[3]byte]int{}
	for i := 0; i < len(straight.Pix); i += 4 {
		switch a := straight.Pix[i+3]; {
		case a == 0:
			hidden[[3]byte(straight.Pix[i:i+3])]++
		case a < 255:
			soft++
		}
	}
	fmt.Printf("ghost: %d partly transparent texels, hidden colours %v\n", soft, hidden)

	defer w.Open()()
	target = w.NewTarget(W, H)
	if err := os.MkdirAll("out", 0o755); err != nil {
		log.Fatal(err)
	}

	for _, filt := range []struct {
		name string
		f    int32
	}{{"nearest", gl.NEAREST}, {"linear", gl.LINEAR}} {
		tp := w.Texture(pre.Pix, 64, 64, filt.f)
		ts := w.Texture(straight.Pix, 64, 64, filt.f)
		var atZero *image.NRGBA
		for _, off := range [][2]float32{{0, 0}, {.5, 0}, {0, .5}, {.5, .5}, {.25, .25}, {.781, .313}, {.562, .626}, {1, 0}, {0, 1}, {1, 1}} {
			ref := render(tp, w.Premul, off[0], off[1])
			dbl := render(tp, w.Tutorial, off[0], off[1])
			str := render(ts, w.Tutorial, off[0], off[1])
			if atZero == nil {
				atZero = ref
			}
			// left half is black, right half white
			fmt.Printf("%-7s off=%v  double: black %+v white %+v | straight bytes: black %+v white %+v\n",
				filt.name, off, compare(dbl, ref, 0, W/2), compare(dbl, ref, W/2, W),
				compare(str, ref, 0, W/2), compare(str, ref, W/2, W))
			if off == [2]float32{0, 0} || off == [2]float32{.5, .5} {
				name := fmt.Sprintf("%s_%02.0f_%02.0f", filt.name, off[0]*10, off[1]*10)
				// order: correct, double multiply, straight bytes
				w.Save("out/"+name+"_1x.png", sheet(1, ref, dbl, str))
				w.Save("out/"+name+"_4x.png", sheet(4, ref, dbl, str))
			}
			// does a half pixel offset under nearest land cleanly on one side?
			if filt.f == gl.NEAREST && (off[0] == .5 || off[1] == .5) {
				best, which := 1<<30, [2]float32{}
				for _, o := range [][2]float32{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
					d := compare(render(tp, w.Premul, o[0], o[1]), ref, 0, W)
					if d.over8 < best {
						best, which = d.over8, o
					}
				}
				fmt.Printf("        nearest at %v: closest whole offset %v, %d pixels still differ by >8\n", off, which, best)
			}
		}
	}
}
