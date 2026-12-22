// Headless solution and experiments for Chapter 4.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"slices"
	"time"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"lekarium/reference/window"
)

const (
	ghostPath = "/Users/jnwhiteh/src/lekarium/course/assets/ghost.png"
	fontPath  = "/Users/jnwhiteh/src/lekarium/reference/probes/text/atlas/out/font.png"
	out       = "/Users/jnwhiteh/src/lekarium/reference/ch04/out/"
)

const vs = `#version 330 core
layout (location = 0) in vec2 corner;
uniform vec2 at, size, screen, from, span;
out vec2 place;
void main() {
	gl_Position = vec4((at + corner * size) / screen * 2.0 - 1.0, 0.0, 1.0);
	place = from + vec2(corner.x, 1.0 - corner.y) * span;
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

var (
	prog   uint32
	W, H   = 640, 360
	locs   = map[string]int32{}
	byName bool // look uniforms up on every draw, as a first version might
)

func u(n string) int32 {
	if byName {
		return gl.GetUniformLocation(prog, gl.Str(n+"\x00"))
	}
	l, ok := locs[n]
	if !ok {
		l = gl.GetUniformLocation(prog, gl.Str(n+"\x00"))
		locs[n] = l
	}
	return l
}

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

func load(path string) *image.RGBA {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	d := image.NewRGBA(img.Bounds())
	draw.Draw(d, d.Rect, img, img.Bounds().Min, draw.Src)
	return d
}

func upload(img *image.RGBA) uint32 {
	var t uint32
	gl.GenTextures(1, &t)
	gl.BindTexture(gl.TEXTURE_2D, t)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, int32(img.Rect.Dx()), int32(img.Rect.Dy()), 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(img.Pix))
	return t
}

type rgba struct{ r, g, b, a float32 }

var white = rgba{1, 1, 1, 1}

// quad draws the part of texture t starting at u0,v0 (top left) with its bottom left at x,y.
func quad(t uint32, x, y, w, h, u0, v0, uw, vh float32, c rgba) {
	gl.BindTexture(gl.TEXTURE_2D, t)
	gl.Uniform2f(u("at"), x, y)
	gl.Uniform2f(u("size"), w, h)
	gl.Uniform2f(u("screen"), float32(W), float32(H))
	gl.Uniform2f(u("from"), u0, v0)
	gl.Uniform2f(u("span"), uw, vh)
	gl.Uniform4f(u("tint"), c.r, c.g, c.b, c.a)
	gl.DrawArrays(gl.TRIANGLE_FAN, 0, 4)
}

var fontTex, ghostTex, whiteTex uint32

func glyph(r rune, x, y, scale float32, c rgba) {
	if r < 32 || r > 126 {
		r = '?'
	}
	i := int(r - 32)
	quad(fontTex, x, y, 20*scale, 32*scale, float32(i%16*20)/320, float32(i/16*32)/192, 20.0/320, 32.0/192, c)
}

// text draws s with the top left of its first cell at x, y (y up).
func text(s string, x, y float32, c rgba) {
	i := 0
	for _, r := range s {
		glyph(r, x+float32(16*i), y-32, 1, c)
		i++
	}
}

type counter struct {
	sum, worst float64
	n          int
	label      string
}

func (c *counter) add(dt float64) {
	c.sum += dt
	c.n++
	c.worst = max(c.worst, dt)
	if c.sum >= 0.5 {
		c.label = fmt.Sprintf("%4.0f fps %6.2f ms  worst %6.2f", float64(c.n)/c.sum, 1000*c.sum/float64(c.n), 1000*c.worst)
		c.sum, c.worst, c.n = 0, 0, 0
	}
}

func (c *counter) draw() {
	n := len([]rune(c.label))
	quad(whiteTex, 4, float32(H-40), float32(16*n+8), 36, 0, 0, 1, 1, rgba{0, 0, 0, 0.6})
	text(c.label, 8, float32(H-6), white)
}

func clear(v float32) {
	gl.ClearColor(v, v, v, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
}

func read() *image.NRGBA {
	pix := make([]byte, W*H*4)
	gl.ReadPixels(0, 0, int32(W), int32(H), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pix))
	img := image.NewNRGBA(image.Rect(0, 0, W, H))
	for y := 0; y < H; y++ {
		copy(img.Pix[(H-1-y)*img.Stride:], pix[y*W*4:(y+1)*W*4])
	}
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	return img
}

func save(name string) {
	f, err := os.Create(out + name + ".png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, read()); err != nil {
		log.Fatal(err)
	}
}

// layout checks the claims about the font image against its pixels.
func layout(f *image.RGBA) {
	fmt.Println("font size", f.Rect.Size())
	minL, minR, minT, minB := 99, 99, 99, 99
	widest, empties := 0, []int{}
	var touching []string
	for i := 0; i < 96; i++ {
		x0, y0 := i%16*20, i/16*32
		box := image.Rectangle{}
		for y := 0; y < 32; y++ {
			for x := 0; x < 20; x++ {
				if f.RGBAAt(x0+x, y0+y).A > 0 {
					box = box.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if box.Empty() {
			empties = append(empties, i+32)
			continue
		}
		minL, minR = min(minL, box.Min.X), min(minR, 20-box.Max.X)
		minT, minB = min(minT, box.Min.Y), min(minB, 32-box.Max.Y)
		widest = max(widest, box.Dx())
		if box.Min.X == 0 || box.Min.Y == 0 || box.Max.X == 20 || box.Max.Y == 32 {
			touching = append(touching, string(rune(i+32)))
		}
	}
	fmt.Printf("empty cells (codes) %v; widest ink %d; smallest margins l %d r %d t %d b %d; touching edge %q\n", empties, widest, minL, minR, minT, minB, touching)
}

func main() {
	// "screen" runs only the counter-cost experiment, in a small unfocused window.
	screen := len(os.Args) > 1 && os.Args[1] == "screen"
	win, err := window.Open(320, 180, screen)
	if err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	if screen {
		W, H = win.GetFramebufferSize()
		gl.Viewport(0, 0, int32(W), int32(H))
	} else if err := window.Offscreen(W, H); err != nil {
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
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA)

	f := load(fontPath)
	layout(f)
	fontTex, ghostTex = upload(f), upload(load(ghostPath))
	one := image.NewRGBA(image.Rect(0, 0, 1, 1))
	one.Set(0, 0, color.White)
	whiteTex = upload(one)
	// Premultiplied translucent black for the panel: the tint scales a white texel.

	if screen {
		counterCost(win)
		return
	}
	twice(f)

	// A at 1x and 4x; do neighbours show? Compare against the letter cut out alone.
	for _, r := range "ARg_|MW@j" {
		for _, scale := range []float32{1, 4} {
			clear(0)
			glyph(r, 40, 40, scale, white)
			a := read()
			i := int(r - 32)
			alone := image.NewRGBA(image.Rect(0, 0, 20, 32))
			draw.Draw(alone, alone.Rect, f, image.Pt(i%16*20, i/16*32), draw.Src)
			t := upload(alone)
			clear(0)
			quad(t, 40, 40, 20*scale, 32*scale, 0, 0, 1, 1, white)
			b := read()
			worst := 0
			for k := range a.Pix {
				worst = max(worst, int(a.Pix[k])-int(b.Pix[k]), int(b.Pix[k])-int(a.Pix[k]))
			}
			gl.DeleteTextures(1, &t)
			if worst > 0 {
				fmt.Printf("neighbour bleed for %q at %vx: %d\n", r, scale, worst)
			}
		}
	}
	fmt.Println("neighbour check done")
	clear(0)
	glyph('A', 40, 100, 1, white)
	glyph('A', 100, 100, 4, white)
	glyph('R', 220, 100, 4, white)
	glyph('g', 340, 100, 4, white)
	save("letters")

	// Text placed between pixels, as centring on an odd width would do.
	clear(0)
	glyph('A', 40, 40, 1, white)
	p := read()
	clear(0)
	glyph('A', 40.5, 40.5, 1, white)
	q := read()
	worst := 0
	for k := range p.Pix {
		d := int(p.Pix[k]) - int(q.Pix[k])
		worst = max(worst, d, -d)
	}
	fmt.Printf("half-pixel letter vs whole-pixel: worst difference %d\n", worst)

	// Every bleed case for every character at 4x.
	worstAll, who := 0, ' '
	for r := rune(32); r < 127; r++ {
		clear(0)
		glyph(r, 40, 40, 4, white)
		a := read()
		i := int(r - 32)
		alone := image.NewRGBA(image.Rect(0, 0, 20, 32))
		draw.Draw(alone, alone.Rect, f, image.Pt(i%16*20, i/16*32), draw.Src)
		t := upload(alone)
		clear(0)
		quad(t, 40, 40, 80, 128, 0, 0, 1, 1, white)
		b := read()
		for k := range a.Pix {
			if d := int(a.Pix[k]) - int(b.Pix[k]); max(d, -d) > worstAll {
				worstAll, who = max(d, -d), r
			}
		}
		gl.DeleteTextures(1, &t)
	}
	fmt.Printf("all 95 at 4x, worst difference from cell alone: %d (%q)\n", worstAll, who)

	// All 95 in order, then 16 apart sentences, over black, white and ghost.
	all := make([]rune, 95)
	for i := range all {
		all[i] = rune(32 + i)
	}
	clear(0)
	for row := 0; row < 6; row++ {
		text(string(all[row*16:min(95, row*16+16)]), 16, float32(H-16-row*32), white)
	}
	text("The quick brown fox jumps over a lazy dog", 0, 130, white)
	text("illiterate WWMM @@## {[(|)]} é ☃ naïve", 0, 90, rgba{1, 0.8, 0.2, 1})
	save("all95")

	c := counter{label: " 120 fps   8.33 ms  worst  16.70"}
	for _, bg := range []struct {
		n string
		v float32
	}{{"black", 0}, {"white", 1}, {"ghost", 0.3}} {
		clear(bg.v)
		if bg.n == "ghost" {
			for x := 0; x < W; x += 60 {
				quad(ghostTex, float32(x), float32(H-60), 64, 64, 0, 0, 1, 1, white)
			}
		}
		c.draw()
		text("no panel: score 12345", 8, float32(H-50), white)
		save("counter-" + bg.n)
	}

	// An average hides a once-a-second stutter.
	var s counter
	for i := 0; i < 61; i++ {
		dt := 1.0 / 120
		if i == 30 {
			dt = 0.05
		}
		s.add(dt)
	}
	fmt.Printf("stutter sample label: %q\n", s.label)

	// Cost of the counter.
	gl.Disable(gl.SCISSOR_TEST)
	frame := func(show bool) {
		clear(0)
		quad(ghostTex, 100, 100, 64, 64, 0, 0, 1, 1, white)
		if show {
			c.draw()
		}
	}
	median := func(show bool, finish bool) float64 {
		var ts []float64
		for i := 0; i < 600; i++ {
			t := time.Now()
			frame(show)
			if finish {
				gl.Finish()
			} else {
				win.SwapBuffers()
			}
			ts = append(ts, time.Since(t).Seconds()*1000)
		}
		slices.Sort(ts)
		return ts[len(ts)/2]
	}
	glfw.SwapInterval(0)
	for _, named := range []bool{false, true} {
		byName = named
		for _, fin := range []bool{true, false} {
			median(false, fin)
			fmt.Printf("counter cost (uniforms by name %v, finish %v): hidden %.4f ms, shown %.4f ms, %d letters\n",
				named, fin, median(false, fin), median(true, fin), len(c.label))
		}
	}
	fmt.Printf("gl error %#x\n", gl.GetError())
}
