// Headless solution and experiments for Chapter 3.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math"
	"os"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"lekarium/reference/window"
)

const (
	ghostPath = "/Users/jnwhiteh/src/lekarium/course/assets/ghost.png"
	out       = "/Users/jnwhiteh/src/lekarium/reference/ch03/out/"
	W, H      = 320, 200
)

const vs = `#version 330 core
layout (location = 0) in vec2 corner;
uniform vec2 at, size, screen;
uniform bool upsideDown;
out vec2 place;
void main() {
	gl_Position = vec4((at + corner * size) / screen * 2.0 - 1.0, 0.0, 1.0);
	place = upsideDown ? corner : vec2(corner.x, 1.0 - corner.y);
}
`

const fs = `#version 330 core
uniform sampler2D picture;
uniform vec4 tint;
in vec2 place;
out vec4 color;
void main() {
	color = texture(picture, place) * tint;
}
`

var prog uint32

func compile(kind uint32, src string) uint32 {
	s := gl.CreateShader(kind)
	text, free := gl.Strs(src + "\x00")
	gl.ShaderSource(s, 1, text, nil)
	free()
	gl.CompileShader(s)
	var ok int32
	gl.GetShaderiv(s, gl.COMPILE_STATUS, &ok)
	if ok == gl.FALSE {
		var buf [1024]byte
		gl.GetShaderInfoLog(s, int32(len(buf)), nil, &buf[0])
		log.Fatal(gl.GoStr(&buf[0]))
	}
	return s
}

func u(n string) int32 { return gl.GetUniformLocation(prog, gl.Str(n+"\x00")) }

type tex struct {
	id   uint32
	w, h int
}

func upload(pix []byte, w, h int, filter int32) tex {
	var t uint32
	gl.GenTextures(1, &t)
	gl.BindTexture(gl.TEXTURE_2D, t)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, filter)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, filter)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, int32(w), int32(h), 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pix))
	return tex{t, w, h}
}

// premult is what the chapter's advice produces; straight keeps the colours.
func premult(img image.Image) []byte {
	d := image.NewRGBA(img.Bounds())
	draw.Draw(d, d.Bounds(), img, img.Bounds().Min, draw.Src)
	return d.Pix
}

func straight(img image.Image) []byte {
	d := image.NewNRGBA(img.Bounds())
	draw.Draw(d, d.Bounds(), img, img.Bounds().Min, draw.Src)
	return d.Pix
}

// quad draws t with its bottom left at x,y in framebuffer pixels.
func quad(t tex, x, y, w, h float32, a float32, flip bool) {
	gl.BindTexture(gl.TEXTURE_2D, t.id)
	gl.Uniform2f(u("at"), x, y)
	gl.Uniform2f(u("size"), w, h)
	gl.Uniform2f(u("screen"), W, H)
	gl.Uniform4f(u("tint"), a, a, a, a)
	b := int32(0)
	if flip {
		b = 1
	}
	gl.Uniform1i(u("upsideDown"), b)
	gl.DrawArrays(gl.TRIANGLE_FAN, 0, 4)
}

// halves paints the left black and the right white.
func halves() {
	gl.ClearColor(0, 0, 0, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.Enable(gl.SCISSOR_TEST)
	gl.Scissor(W/2, 0, W/2, H)
	gl.ClearColor(1, 1, 1, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.Disable(gl.SCISSOR_TEST)
}

func read() *image.NRGBA {
	pix := make([]byte, W*H*4)
	gl.ReadPixels(0, 0, W, H, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pix))
	img := image.NewNRGBA(image.Rect(0, 0, W, H))
	for y := 0; y < H; y++ {
		copy(img.Pix[(H-1-y)*img.Stride:], pix[y*W*4:(y+1)*W*4])
	}
	return img
}

func at(x, y int) [4]uint8 {
	var got [4]uint8
	gl.ReadPixels(int32(x), int32(y), 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&got[0]))
	return got
}

// save writes r, enlarged by k with hard edges, with alpha forced solid.
func save(name string, img image.Image, r image.Rectangle, k int) {
	d := image.NewNRGBA(image.Rect(0, 0, r.Dx()*k, r.Dy()*k))
	for y := 0; y < d.Rect.Dy(); y++ {
		for x := 0; x < d.Rect.Dx(); x++ {
			c := color.NRGBAModel.Convert(img.At(r.Min.X+x/k, r.Min.Y+y/k)).(color.NRGBA)
			c.A = 255
			d.SetNRGBA(x, y, c)
		}
	}
	f, err := os.Create(out + name + ".png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, d); err != nil {
		log.Fatal(err)
	}
}

func maxDiff(a, b *image.NRGBA, r image.Rectangle) (worst, n1, n8 int) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			p, q := a.NRGBAAt(x, y), b.NRGBAAt(x, y)
			d := max(abs(int(p.R)-int(q.R)), abs(int(p.G)-int(q.G)), abs(int(p.B)-int(q.B)))
			worst = max(worst, d)
			if d > 1 {
				n1++
			}
			if d > 8 {
				n8++
			}
		}
	}
	return
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

type recipe struct {
	name     string
	data     func(image.Image) []byte
	src, dst uint32
	blend    bool
}

var recipes = []recipe{
	{"no blending (RGBA data)", premult, 0, 0, false},
	{"RGBA data + SRC_ALPHA (natural)", premult, gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA, true},
	{"RGBA data + ONE", premult, gl.ONE, gl.ONE_MINUS_SRC_ALPHA, true},
	{"NRGBA data + SRC_ALPHA", straight, gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA, true},
	{"NRGBA data + ONE", straight, gl.ONE, gl.ONE_MINUS_SRC_ALPHA, true},
}

func (r recipe) use() {
	if !r.blend {
		gl.Disable(gl.BLEND)
		return
	}
	gl.Enable(gl.BLEND)
	gl.BlendFunc(r.src, r.dst)
}

func load(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	return img
}

func analyse(img image.Image) {
	fmt.Printf("ghost decodes as %T\n", img)
	n := image.NewNRGBA(img.Bounds())
	draw.Draw(n, n.Rect, img, image.Point{}, draw.Src)
	hidden := map[color.NRGBA]int{}
	left, right, top, bottom, minA, edgeA, border := 0, 0, 0, 0, 256, 0, 0
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			c := n.NRGBAAt(x, y)
			if c.A == 0 {
				hidden[c]++
				continue
			}
			minA = min(minA, int(c.A))
			if x == 0 || y == 0 || x == 63 || y == 63 {
				border = max(border, int(c.A))
			}
			for _, d := range []image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				p := image.Pt(x, y).Add(d)
				if p.In(n.Rect) && n.NRGBAAt(p.X, p.Y).A == 0 {
					edgeA = max(edgeA, int(c.A))
				}
			}
			if x < 32 {
				left += int(c.A)
			} else {
				right += int(c.A)
			}
			if y < 32 {
				top += int(c.A)
			} else {
				bottom += int(c.A)
			}
		}
	}
	fmt.Printf("transparent pixel colours: %d distinct %v\n", len(hidden), trim(hidden))
	fmt.Printf("smallest visible alpha %d; largest alpha touching a transparent pixel %d; largest on the border %d\n", minA, edgeA, border)
	fmt.Printf("alpha weight left %d right %d top %d bottom %d\n", left, right, top, bottom)
}

func trim(m map[color.NRGBA]int) map[color.NRGBA]int {
	if len(m) > 5 {
		return nil
	}
	return m
}

func main() {
	win, err := window.Open(W, H, false)
	if err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	ww, wh := win.GetSize()
	fw, fh := win.GetFramebufferSize()
	fmt.Printf("window %dx%d framebuffer %dx%d\n", ww, wh, fw, fh)
	if err := window.Offscreen(W, H); err != nil {
		log.Fatal(err)
	}
	prog = gl.CreateProgram()
	gl.AttachShader(prog, compile(gl.VERTEX_SHADER, vs))
	gl.AttachShader(prog, compile(gl.FRAGMENT_SHADER, fs))
	gl.LinkProgram(prog)
	gl.UseProgram(prog)
	corners := []float32{0, 0, 1, 0, 1, 1, 0, 1}
	var vao, vbo uint32
	gl.GenVertexArrays(1, &vao)
	gl.BindVertexArray(vao)
	gl.GenBuffers(1, &vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(corners)*4, gl.Ptr(corners), gl.STATIC_DRAW)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 8, 0)
	gl.EnableVertexAttribArray(0)

	ghost := load(ghostPath)
	analyse(ghost)
	all := image.Rect(0, 0, W, H)

	// Natural orientation, and no blending, over the chapter 1 clear colour.
	g := upload(premult(ghost), 64, 64, gl.LINEAR)
	gl.ClearColor(0.08, 0.09, 0.14, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	quad(g, 128, 68, 64, 64, 1, true)
	save("natural-noblend", read(), image.Rect(118, 58, 202, 142), 6)

	// Red pixel and ghost under every recipe.
	red := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	draw.Draw(red, red.Rect, image.NewUniform(color.NRGBA{255, 0, 0, 128}), image.Point{}, draw.Src)
	// The reference picture: the sum done in Go, in the right order.
	ref := func(x0 int, bg float64) *image.NRGBA {
		n := image.NewNRGBA(all)
		draw.Draw(n, all, image.Black, image.Point{}, draw.Src)
		draw.Draw(n, image.Rect(W/2, 0, W, H), image.White, image.Point{}, draw.Src)
		for y := 0; y < 64; y++ {
			for x := 0; x < 64; x++ {
				c := color.NRGBAModel.Convert(ghost.At(x, y)).(color.NRGBA)
				a := float64(c.A) / 255
				b := float64(n.NRGBAAt(x0+x, 68+y).R)
				f := func(s uint8) uint8 { return uint8(math.Round(float64(s)*a + b*(1-a))) }
				n.SetNRGBA(x0+x, 68+y, color.NRGBA{f(c.R), f(c.G), f(c.B), 255})
			}
		}
		return n
	}
	positions := []struct {
		name string
		x    int
	}{{"black", 48}, {"middle", 128}, {"white", 208}}
	for i, r := range recipes {
		r.use()
		t := upload(r.data(red), 16, 16, gl.LINEAR)
		halves()
		quad(t, 40, 40, 8, 8, 1, false)
		quad(t, 200, 40, 8, 8, 1, false)
		fmt.Printf("%-34s red over black %v over white %v\n", r.name, at(44, 44), at(204, 44))
		t = upload(r.data(ghost), 64, 64, gl.LINEAR)
		for _, p := range positions {
			halves()
			quad(t, float32(p.x), 68, 64, 64, 1, false)
			got := read()
			box := image.Rect(p.x, 68, p.x+64, 132)
			w, n1, n8 := maxDiff(got, ref(p.x, 0), box)
			fmt.Printf("    ghost %-6s worst diff %3d, pixels off by >1: %4d, by >8: %4d\n", p.name, w, n1, n8)
			save(fmt.Sprintf("r%d-%s", i, p.name), got, box.Inset(-4), 6)
		}
	}
	// Orientation of the finished picture.
	recipes[2].use()
	g = upload(premult(ghost), 64, 64, gl.LINEAR)
	halves()
	quad(g, 128, 68, 64, 64, 1, false)
	save("whole", read(), all, 3)

	// Fractional positions, as when following a mouse.
	halves()
	quad(g, 208, 68, 64, 64, 1, false)
	a := read()
	halves()
	quad(g, 208.5, 68.5, 64, 64, 1, false)
	b := read()
	w, n1, n8 := maxDiff(a, b, image.Rect(200, 60, 280, 140))
	fmt.Printf("half-pixel position vs whole: worst %d, >1 %d, >8 %d\n", w, n1, n8)
	save("halfpixel", b, image.Rect(204, 64, 276, 136), 6)

	// Two ghosts: does order matter?
	order := func(first, second int) *image.NRGBA {
		halves()
		quad(g, float32(first), 68, 64, 64, 1, false)
		quad(g, float32(second), 68, 64, 64, 1, false)
		return read()
	}
	w, n1, n8 = maxDiff(order(40, 72), order(72, 40), all)
	fmt.Printf("two ghosts, order swapped: worst %d, >1 %d, >8 %d\n", w, n1, n8)

	// Half strength, both conventions.
	halves()
	quad(g, 208, 68, 64, 64, 0.5, false)
	save("half-strength", read(), image.Rect(204, 64, 276, 136), 6)

	// Following the pointer: synthetic cursor positions, two window shapes.
	for _, win := range [][2]int{{960, 540}, {400, 900}} {
		for _, c := range [][2]float64{{0, 0}, {float64(win[0]), float64(win[1])}, {float64(win[0]) / 2, float64(win[1]) / 2}} {
			x, y := follow(c[0], c[1], win[0], win[1], 2*win[0], 2*win[1])
			fmt.Printf("window %v cursor %v -> bottom left %.0f,%.0f in a %dx%d framebuffer\n", win, c, x, y, 2*win[0], 2*win[1])
		}
	}

	// Without the two FILTER lines.
	var bare uint32
	gl.GenTextures(1, &bare)
	gl.BindTexture(gl.TEXTURE_2D, bare)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, 64, 64, 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(premult(ghost)))
	for _, s := range []float32{32, 64, 128} {
		halves()
		quad(tex{bare, 64, 64}, 208, 68, s, s, 1, false)
		fmt.Printf("no FILTER lines, size %.0f: centre pixel over white %v, gl error %#x\n", s, at(208+int(s)/2, 68+int(s)/2), gl.GetError())
	}

	hidden(ghost)
	crunchy()
	glow(ghost)
	hardEdged(ghost)
	rounded()
	fmt.Printf("gl error %#x\n", gl.GetError())
}

// follow gives the sprite's bottom left, in framebuffer pixels from the bottom
// left, so that its middle sits under the pointer, snapped to whole pixels.
func follow(cx, cy float64, ww, wh, fw, fh int) (float64, float64) {
	x := cx * float64(fw) / float64(ww)
	y := float64(fh) - cy*float64(fh)/float64(wh)
	return math.Round(x - 32), math.Round(y - 32)
}

// hidden runs the "Hidden colours" extra.
func hidden(ghost image.Image) {
	orig := straight(ghost)
	mk := func() *image.NRGBA {
		n := image.NewNRGBA(ghost.Bounds())
		draw.Draw(n, n.Rect, ghost, image.Point{}, draw.Src)
		return n
	}
	m := mk()
	count := 0
	for i := 0; i < len(m.Pix); i += 4 {
		if m.Pix[i+3] == 0 {
			copy(m.Pix[i:], []byte{255, 0, 255, 0})
			count++
		}
	}
	// Does the obvious image.RGBA version of the program keep the colour?
	r := image.NewRGBA(ghost.Bounds())
	draw.Draw(r, r.Rect, ghost, image.Point{}, draw.Src)
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			if _, _, _, a := r.At(x, y).RGBA(); a == 0 {
				r.Set(x, y, color.NRGBA{255, 0, 255, 0})
			}
		}
	}
	kept := func(img image.Image) int {
		f, err := os.CreateTemp("", "hid*.png")
		if err != nil {
			log.Fatal(err)
		}
		defer os.Remove(f.Name())
		if err := png.Encode(f, img); err != nil {
			log.Fatal(err)
		}
		f.Close()
		n := 0
		p := straight(load(f.Name()))
		for i := 0; i < len(p); i += 4 {
			if p[i] == 255 && p[i+1] == 0 && p[i+2] == 255 && p[i+3] == 0 {
				n++
			}
		}
		return n
	}
	back := 0
	s := straight(m)
	for i := 0; i < len(s); i += 4 {
		if s[i] == 255 && s[i+2] == 255 && s[i+3] == 0 {
			back++
		}
	}
	fmt.Printf("hidden: %d transparent; magenta survives save via NRGBA %d, via RGBA %d; survives draw.Draw to NRGBA %d; differs from orig bytes %v\n",
		count, kept(m), kept(r), back, string(orig) != string(s))
	for _, rc := range recipes[1:] {
		for _, f := range []int32{gl.LINEAR, gl.NEAREST} {
			for _, size := range []float32{64, 192, 512} {
				rc.use()
				x, y := float32((W-int(size))/2), float32((H-int(size))/2)
				worst, over8 := 0, 0
				// A big quad is cropped by the framebuffer, so pan across it.
				for _, off := range [][2]float32{{0, 0}, {-150, -150}, {150, 150}, {-150, 150}, {150, -150}} {
					var imgs [2]*image.NRGBA
					for k, src := range []image.Image{ghost, m} {
						t := upload(rc.data(src), 64, 64, f)
						halves()
						quad(t, x+off[0], y+off[1], size, size, 1, false)
						imgs[k] = read()
					}
					w, _, n8 := maxDiff(imgs[0], imgs[1], image.Rect(0, 0, W, H))
					worst, over8 = max(worst, w), over8+n8
				}
				filter := "linear"
				if f == gl.NEAREST {
					filter = "nearest"
				}
				fmt.Printf("  %-34s %-7s size %3.0f: worst diff %3d, pixels >8: %d\n", rc.name, filter, size, worst, over8)
			}
		}
	}
}

// crunchy runs the "Crunchy pixels" extra with a 16x16 face.
func crunchy() {
	face := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 2; y < 14; y++ {
		for x := 2; x < 14; x++ {
			face.SetNRGBA(x, y, color.NRGBA{255, 220, 80, 255})
		}
	}
	for _, x := range []int{5, 10} { // one-pixel eyes
		face.SetNRGBA(x, 6, color.NRGBA{0, 0, 0, 255})
	}
	recipes[2].use()
	t := upload(premult(face), 16, 16, gl.NEAREST)
	for _, scale := range []float32{3, 2.5} {
		seen := map[string]int{}
		for i := 0; i < 40; i++ {
			x := 40 + float32(i)*0.13
			halves()
			quad(t, x, 80, 16*scale, 16*scale, 1, false)
			img := read()
			// Count black runs on the row through the eyes.
			row := H - 1 - (80 + int(9.5*scale))
			runs, n := "", 0
			for px := 40; px < 110; px++ {
				c := img.NRGBAAt(px, row)
				dark := c.R == 0 && c.G == 0 && px > int(x+2.5*scale) && px < int(x+13*scale)
				if dark {
					n++
				} else if n > 0 {
					runs += fmt.Sprintf("%d ", n)
					n = 0
				}
			}
			seen[runs]++
			if i == 3 {
				save(fmt.Sprintf("crunchy-%.1f", scale), img, image.Rect(36, 70, 100, 134), 8)
			}
		}
		fmt.Printf("crunchy x%.1f: eye widths seen while drifting: %v\n", scale, seen)
	}
}
