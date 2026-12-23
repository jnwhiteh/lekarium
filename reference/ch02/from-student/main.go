// The student's loop, GameState and RunTick, with Chapter 2 added. Headless:
// every frame goes to an offscreen framebuffer the size of the window's.
// Also runs the corner check against a set of plausible mistakes.
package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"time"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"lekarium/reference/window"
)

// ---- copied from the student's program ----

type GameState struct {
	tickRate time.Duration
	gravity  float64
	boxWidth float64

	xOffset   float64
	yOffset   float64
	xVelocity float64
	yVelocity float64
}

func (s *GameState) RunTick(width float64, height float64) {
	xDelta := s.xVelocity * s.tickRate.Seconds()
	yDelta := s.yVelocity * s.tickRate.Seconds()
	xTarget := s.xOffset + xDelta
	yTarget := s.yOffset + yDelta
	if xTarget >= width {
		remainder := xTarget - width
		xTarget = width - remainder
		s.xVelocity = s.xVelocity * -1
	} else if xTarget <= 0 {
		remainder := 0 - xTarget
		xTarget = remainder
		s.xVelocity = s.xVelocity * -1
	}
	if yTarget <= 0 {
		remainder := 0 - yTarget
		yTarget = remainder
		s.yVelocity = s.yVelocity * -1
	}
	s.xOffset = xTarget
	s.yOffset = yTarget
	s.yVelocity += s.gravity * s.tickRate.Seconds()
}

// ---- chapter ----

const whiteVS = `#version 330 core
layout (location = 0) in vec2 position;

void main() {
	gl_Position = vec4(position, 0.0, 1.0);
}
`

const whiteFS = `#version 330 core
out vec4 color;

void main() {
	color = vec4(1.0, 1.0, 1.0, 1.0);
}
`

const boxVS = `#version 330 core
layout (location = 0) in vec2 corner;
layout (location = 1) in vec3 tint;
uniform vec2 offset, screen;
uniform float size, angle, grow, shift;
uniform int mistake;
out vec3 shade;
vec2 turn(vec2 p) {
	float c = cos(angle), s = sin(angle);
	return vec2(p.x*c - p.y*s, p.x*s + p.y*c);
}
void main() {
	vec2 centre = offset + vec2(size * shift);
	vec2 p = turn(corner * size * grow) + centre;
	if (mistake == 1) p = turn((corner + 0.5) * size) + offset;       // turns about bottom left
	if (mistake == 2) p = turn(corner * size + centre);               // turns about the origin
	vec2 q = corner * size;
	float c = cos(angle), s = sin(angle);
	if (mistake == 4) p = turn(q + centre - screen / 2.0) + screen / 2.0;  // turns about window middle
	if (mistake == 5) { float nx = q.x*c - q.y*s; p = vec2(nx, nx*s + q.y*c) + centre; }  // reuses new x
	if (mistake == 6) p = vec2(q.x*c - q.y*s, q.y*c - q.x*s) + centre;     // one sign wrong
	gl_Position = vec4(p / screen * 2.0 - 1.0, 0.0, 1.0);
	if (mistake == 3) {                                               // turns in clip space
		vec2 mid = centre / screen * 2.0 - 1.0;
		gl_Position = vec4(turn(corner * size / screen * 2.0) + mid, 0.0, 1.0);
	}
	shade = tint;
}
`

const boxFS = `#version 330 core
in vec3 shade;
out vec4 color;
void main() { color = vec4(shade, 1.0); }
`

func compile(kind uint32, source string) uint32 {
	shader := gl.CreateShader(kind)
	text, free := gl.Strs(source + "\x00")
	gl.ShaderSource(shader, 1, text, nil)
	free()
	gl.CompileShader(shader)
	var ok int32
	gl.GetShaderiv(shader, gl.COMPILE_STATUS, &ok)
	if ok == gl.FALSE {
		var buf [1024]byte
		gl.GetShaderInfoLog(shader, int32(len(buf)), nil, &buf[0])
		log.Fatal("shader: ", gl.GoStr(&buf[0]))
	}
	return shader
}

func link(vertex, fragment uint32) uint32 {
	program := gl.CreateProgram()
	gl.AttachShader(program, vertex)
	gl.AttachShader(program, fragment)
	gl.LinkProgram(program)
	var ok int32
	gl.GetProgramiv(program, gl.LINK_STATUS, &ok)
	if ok == gl.FALSE {
		var buf [1024]byte
		gl.GetProgramInfoLog(program, int32(len(buf)), nil, &buf[0])
		log.Fatal("program: ", gl.GoStr(&buf[0]))
	}
	return program
}

func buffer(data []float32, stride int32, colour bool) uint32 {
	var layout, buf uint32
	gl.GenVertexArrays(1, &layout)
	gl.BindVertexArray(layout)
	gl.GenBuffers(1, &buf)
	gl.BindBuffer(gl.ARRAY_BUFFER, buf)
	gl.BufferData(gl.ARRAY_BUFFER, len(data)*4, gl.Ptr(data), gl.STATIC_DRAW)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, stride, 0)
	gl.EnableVertexAttribArray(0)
	if colour {
		gl.VertexAttribPointerWithOffset(1, 3, gl.FLOAT, false, stride, 8)
		gl.EnableVertexAttribArray(1)
	}
	return layout
}

// one way of getting the box wrong (or right)
type variant struct {
	name         string
	grow, shift  float32
	mistake      int32
	windowPixels bool // convert using window size, not framebuffer size
	startupSize  bool // convert using the size at startup
}

var variants = []variant{
	{name: "correct", grow: 1, shift: .5},
	{name: "centred on offset", grow: 1, shift: 0},
	{name: "side doubled, centre ok", grow: 2, shift: .5},
	{name: "side doubled, corner ok", grow: 2, shift: 1},
	{name: "side halved, corner ok", grow: .5, shift: .25},
	{name: "window size, not fb", grow: 1, shift: .5, windowPixels: true},
	{name: "startup size", grow: 1, shift: .5, startupSize: true},
	{name: "pivot bottom left", grow: 1, shift: .5, mistake: 1},
	{name: "pivot window origin", grow: 1, shift: .5, mistake: 2},
	{name: "turned in clip space", grow: 1, shift: .5, mistake: 3},
	{name: "pivot window middle", grow: 1, shift: .5, mistake: 4},
	{name: "second line reuses new x", grow: 1, shift: .5, mistake: 5},
	{name: "one sign wrong", grow: 1, shift: .5, mistake: 6},
}

type renderer struct {
	win                  *glfw.Window
	program, layout, fbo uint32
	rb                   uint32
	startW, startH       int
}

func (r *renderer) resize(w, h int) (int, int) {
	r.win.SetSize(w, h)
	for range 10 {
		glfw.PollEvents()
		time.Sleep(5 * time.Millisecond)
	}
	fw, fh := r.win.GetFramebufferSize()
	gl.BindRenderbuffer(gl.RENDERBUFFER, r.rb)
	gl.RenderbufferStorage(gl.RENDERBUFFER, gl.RGBA8, int32(fw), int32(fh))
	return fw, fh
}

func (r *renderer) frame(v variant, s *GameState, fw, fh int, angle float64) []byte {
	gl.Viewport(0, 0, int32(fw), int32(fh))
	gl.ClearColor(0, 0, 0, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.UseProgram(r.program)
	gl.BindVertexArray(r.layout)
	u := func(n string) int32 { return gl.GetUniformLocation(r.program, gl.Str(n+"\x00")) }
	sw, sh := fw, fh
	if v.windowPixels {
		sw, sh = r.win.GetSize()
	}
	if v.startupSize {
		sw, sh = r.startW, r.startH
	}
	gl.Uniform2f(u("offset"), float32(s.xOffset), float32(s.yOffset))
	gl.Uniform2f(u("screen"), float32(sw), float32(sh))
	gl.Uniform1f(u("size"), float32(s.boxWidth))
	gl.Uniform1f(u("angle"), float32(angle))
	gl.Uniform1f(u("grow"), v.grow)
	gl.Uniform1f(u("shift"), v.shift)
	gl.Uniform1i(u("mistake"), v.mistake)
	gl.DrawArrays(gl.TRIANGLE_FAN, 0, 4)
	pix := make([]byte, fw*fh*4)
	gl.ReadPixels(0, 0, int32(fw), int32(fh), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pix))
	if e := gl.GetError(); e != gl.NO_ERROR {
		log.Fatalf("gl error %#x", e)
	}
	return pix
}

// describe gives the bounding box of lit pixels, and whether it reaches each edge.
func describe(pix []byte, w, h int) string {
	minx, miny, maxx, maxy, n := w, h, -1, -1, 0
	for y := range h {
		for x := range w {
			p := pix[(y*w+x)*4:]
			if p[0] != 0 || p[1] != 0 || p[2] != 0 {
				minx, miny, maxx, maxy, n = min(minx, x), min(miny, y), max(maxx, x), max(maxy, y), n+1
			}
		}
	}
	if n == 0 {
		return "nothing visible"
	}
	return fmt.Sprintf("x %d..%d y %d..%d (%dx%d, area %d; gaps L%d B%d R%d T%d)",
		minx, maxx, miny, maxy, maxx-minx+1, maxy-miny+1, n, minx, miny, w-1-maxx, h-1-maxy)
}

func save(name string, pix []byte, w, h int) {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		copy(img.Pix[(h-1-y)*img.Stride:], pix[y*w*4:(y+1)*w*4])
	}
	f, err := os.Create("out/" + name + ".png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}

func start(w, h int) *GameState {
	return &GameState{gravity: -1800, tickRate: time.Second / 60, boxWidth: 50,
		xOffset: float64(w) * 0.1, yOffset: float64(h) * 0.75, xVelocity: 800}
}

func main() {
	win, err := window.Open(960, 540, false)
	if err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	if err := os.MkdirAll("out", 0o755); err != nil {
		log.Fatal(err)
	}
	r := &renderer{win: win}
	gl.GenFramebuffers(1, &r.fbo)
	gl.BindFramebuffer(gl.FRAMEBUFFER, r.fbo)
	gl.GenRenderbuffers(1, &r.rb)
	gl.BindRenderbuffer(gl.RENDERBUFFER, r.rb)
	fw, fh := r.resize(960, 540)
	gl.FramebufferRenderbuffer(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.RENDERBUFFER, r.rb)
	r.startW, r.startH = fw, fh
	fmt.Println("framebuffer", fw, fh, "status ok", gl.CheckFramebufferStatus(gl.FRAMEBUFFER) == gl.FRAMEBUFFER_COMPLETE)

	// 1. The white triangle after the box's clear, scissor left as the student leaves it.
	white := link(compile(gl.VERTEX_SHADER, whiteVS), compile(gl.FRAGMENT_SHADER, whiteFS))
	tri := buffer([]float32{-0.5, -0.5, 0.5, -0.5, 0.0, 0.5}, 8, false)
	gl.Viewport(0, 0, int32(fw), int32(fh))
	gl.ClearColor(0.08, 0.09, 0.14, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.UseProgram(white)
	gl.BindVertexArray(tri)
	gl.DrawArrays(gl.TRIANGLES, 0, 3)
	pix := make([]byte, fw*fh*4)
	gl.ReadPixels(0, 0, int32(fw), int32(fh), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pix))
	n := 0
	for i := 0; i < len(pix); i += 4 {
		if pix[i] == 255 && pix[i+1] == 255 && pix[i+2] == 255 {
			n++
		}
	}
	fmt.Printf("triangle: %d white pixels (expected %d), err %#x\n", n, fw*fh/8, gl.GetError())
	save("triangle", pix, fw, fh)

	// 2. The printed loop over a five-number buffer.
	corners := []float32{-0.5, -0.5, 1, 0, 0, 0.5, -0.5, 0, 1, 0, 0.0, 0.5, 0, 0, 1}
	for i, number := range corners {
		fmt.Println("byte", i*4, "holds", number)
	}

	// 3. Turning, as written in Go.
	rot := func(x, y, a float64) (float64, float64) {
		return x*math.Cos(a) - y*math.Sin(a), x*math.Sin(a) + y*math.Cos(a)
	}
	for _, p := range [][2]float64{{1, 0}, {0, 1}, {3, 2}} {
		for _, deg := range []float64{30, 90} {
			x, y := rot(p[0], p[1], deg*math.Pi/180)
			fmt.Println("turn", p, deg, "->", x, y)
		}
	}

	// 4. The corner check.
	r.program = link(compile(gl.VERTEX_SHADER, boxVS), compile(gl.FRAGMENT_SHADER, boxFS))
	r.layout = buffer([]float32{-.5, -.5, 1, 0, 0, .5, -.5, 0, 1, 0, .5, .5, 0, 0, 1, -.5, .5, 1, 1, 0}, 20, true)
	if len(os.Args) > 1 && os.Args[1] == "standing" {
		standing(r)
		return
	}
	sizes := []struct {
		name string
		w, h int
	}{{"960x540", 960, 540}, {"tall", 320, 800}, {"wide", 1200, 250}}
	for _, v := range variants {
		fmt.Println("==", v.name)
		for _, sz := range sizes {
			fw, fh := r.resize(sz.w, sz.h)
			s := start(fw, fh)
			s.xOffset, s.yOffset = 0, 0
			p := r.frame(v, s, fw, fh, 0)
			fmt.Printf("  %-8s fb %dx%d BL: %s\n", sz.name, fw, fh, describe(p, fw, fh))
			s.xOffset, s.yOffset = float64(fw)-s.boxWidth, float64(fh)-s.boxWidth
			p = r.frame(v, s, fw, fh, 0)
			fmt.Printf("  %-8s             TR: %s\n", sz.name, describe(p, fw, fh))
			// held turned, mid-window
			s.xOffset, s.yOffset = float64(fw)/2, float64(fh)/2
			p = r.frame(v, s, fw, fh, math.Pi/6)
			fmt.Printf("  %-8s        mid 30deg: %s\n", sz.name, describe(p, fw, fh))
			if v.name == "correct" {
				save("correct-"+sz.name, p, fw, fh)
			}
		}
	}

	// 5. Bounce and resize mid-run with the unchanged RunTick.
	s := start(1920, 1080)
	w, h := 1920.0, 1080.0
	report := func(label string, ticks int) {
		maxx, maxy, above, right := 0.0, 0.0, 0, 0
		for range ticks {
			s.RunTick(w, h)
			maxx, maxy = max(maxx, s.xOffset), max(maxy, s.yOffset)
			if s.yOffset >= h {
				above++
			}
			if s.xOffset+s.boxWidth > w {
				right++
			}
		}
		fmt.Printf("%s %.0fx%.0f: max x %.0f, max y %.0f, wholly above window %d%%, past right wall %d%%\n",
			label, w, h, maxx, maxy, 100*above/ticks, 100*right/ticks)
	}
	report("start", 600)
	w, h = 640, 1600
	report("then tall", 600)
	w, h = 2400, 500
	report("then short wide", 600)
	// shrink while the box is far to the right
	for _, x := range []float64{700, 1200, 1800, 2300} {
		for _, vx := range []float64{800, -800} {
			s = start(1920, 1080)
			s.xOffset, s.xVelocity = x, vx
			outside := 0
			for range 600 {
				s.RunTick(640, 1600)
				if s.xOffset > 640 || s.xOffset < 0 {
					outside++
				}
			}
			fmt.Printf("shrunk to 640 with x=%.0f vx=%.0f: ticks outside %d of 600, final x %.0f\n", x, vx, outside, s.xOffset)
		}
	}
}
