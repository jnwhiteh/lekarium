// Headless solution: a spinning, bouncing, coloured square, plus the play ideas.
package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"lekarium/reference/window"
)

const vertexShader = `#version 330 core
layout (location = 0) in vec2 corner;
layout (location = 1) in vec3 tint;
uniform vec2 centre, screen;
uniform float size, angle;
out vec3 shade;
out vec2 local;
void main() {
	vec2 p = corner * size;
	float c = cos(angle), s = sin(angle);
	p = vec2(p.x*c - p.y*s, p.x*s + p.y*c) + centre;
	gl_Position = vec4(p / screen * 2.0 - 1.0, 0.0, 1.0);
	shade = tint;
	local = corner;
}
`

const fragmentShader = `#version 330 core
in vec3 shade;
in vec2 local;
uniform float time;
uniform int mode;
out vec4 color;
void main() {
	color = vec4(shade, 1.0);
	if (mode == 1) color.rgb *= 0.75 + 0.25*sin(time*6.0);
	if (mode == 2 && fract(local.x*5.0 + time) < 0.5) color.rgb *= 0.3;
	if (mode == 3 && length(local) < 0.25) discard;
	if (mode == 4 && length(local) > 0.5) discard;
}
`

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

// Box holds pixels and radians only.
type Box struct{ X, Y, VX, VY, Size, Angle float64 }

func (b *Box) Step(dt, w float64) {
	h := b.Size / 2
	b.X += b.VX * dt
	b.Y += b.VY*dt - 900*dt*dt
	b.VY -= 1800 * dt
	b.Angle += 2 * math.Pi / 4 * dt
	if b.Y < h {
		b.Y, b.VY = 2*h-b.Y, -b.VY
	}
	if b.X < h {
		b.X, b.VX = 2*h-b.X, -b.VX
	}
	if b.X > w-h {
		b.X, b.VX = 2*(w-h)-b.X, -b.VX
	}
}

var program uint32

func u(name string) int32 { return gl.GetUniformLocation(program, gl.Str(name+"\x00")) }

func draw(b Box, w, h, mode int, t float64) []byte {
	gl.ClearColor(0, 0, 0, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.Uniform2f(u("centre"), float32(b.X), float32(b.Y))
	gl.Uniform2f(u("screen"), float32(w), float32(h))
	gl.Uniform1f(u("size"), float32(b.Size))
	gl.Uniform1f(u("angle"), float32(b.Angle))
	gl.Uniform1f(u("time"), float32(t))
	gl.Uniform1i(u("mode"), int32(mode))
	gl.DrawArrays(gl.TRIANGLE_FAN, 0, 4)
	pix := make([]byte, w*h*4)
	gl.ReadPixels(0, 0, int32(w), int32(h), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pix))
	return pix
}

func save(name string, pix []byte, w, h int) {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		copy(img.Pix[(h-1-y)*img.Stride:], pix[y*w*4:(y+1)*w*4])
	}
	f, err := os.Create("../out/" + name + ".png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}

// measure returns lit area, furthest lit pixel from (cx,cy), and the ratio of
// horizontal to vertical spread (1 for an undistorted square).
func measure(pix []byte, w, h int, cx, cy float64) (area int, far, ratio float64) {
	var xx, yy float64
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := pix[(y*w+x)*4:]
			if p[0] == 0 && p[1] == 0 && p[2] == 0 {
				continue
			}
			dx, dy := float64(x)+.5-cx, float64(y)+.5-cy
			area++
			far = max(far, math.Hypot(dx, dy))
			xx += dx * dx
			yy += dy * dy
		}
	}
	return area, far, xx / yy
}

func main() {
	if _, err := window.Open(960, 540, false); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	program = gl.CreateProgram()
	gl.AttachShader(program, compile(gl.VERTEX_SHADER, vertexShader))
	gl.AttachShader(program, compile(gl.FRAGMENT_SHADER, fragmentShader))
	gl.LinkProgram(program)
	gl.UseProgram(program)
	verts := []float32{
		-.5, -.5, 1, 0, 0,
		.5, -.5, 0, 1, 0,
		.5, .5, 0, 0, 1,
		-.5, .5, 1, 1, 0,
	}
	var vao, vbo uint32
	gl.GenVertexArrays(1, &vao)
	gl.BindVertexArray(vao)
	gl.GenBuffers(1, &vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(verts)*4, gl.Ptr(verts), gl.STATIC_DRAW)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 20, 0)
	gl.VertexAttribPointerWithOffset(1, 3, gl.FLOAT, false, 20, 8)
	gl.EnableVertexAttribArray(0)
	gl.EnableVertexAttribArray(1)

	for _, s := range [][2]int{{960, 540}, {400, 900}, {1200, 300}} {
		w, h := s[0], s[1]
		if err := window.Offscreen(w, h); err != nil {
			log.Fatal(err)
		}
		b := Box{X: float64(w) / 2, Y: float64(h) / 2, Size: 100}
		lo, hi := math.MaxInt, 0
		farLo, farHi, rLo, rHi := 1e9, 0.0, 1e9, 0.0
		for deg := 0; deg < 360; deg += 5 {
			b.Angle = float64(deg) * math.Pi / 180
			a, far, r := measure(draw(b, w, h, 0, 0), w, h, b.X, b.Y)
			lo, hi = min(lo, a), max(hi, a)
			farLo, farHi = min(farLo, far), max(farHi, far)
			rLo, rHi = min(rLo, r), max(rHi, r)
		}
		fmt.Printf("%dx%d: area %d..%d, corner radius %.1f..%.1f, x/y spread %.4f..%.4f\n", w, h, lo, hi, farLo, farHi, rLo, rHi)
		start := .75*float64(h) + 50
		b = Box{X: float64(w) / 4, Y: start, VX: 250, Size: 100}
		top := 0.0
		for i := 0; i < 1200; i++ {
			b.Step(1.0/120, float64(w))
			top = max(top, b.Y)
		}
		save(fmt.Sprintf("box-%dx%d", w, h), draw(b, w, h, 0, 0), w, h)
		fmt.Printf("  after 10s: x %.1f y %.1f, highest centre %.1f (start %.1f), gl error %#x\n", b.X, b.Y, top, start, gl.GetError())
	}

	if err := window.Offscreen(400, 400); err != nil {
		log.Fatal(err)
	}
	b := Box{X: 200, Y: 200, Size: 300, Angle: 0.3}
	for mode := 0; mode <= 4; mode++ {
		a0 := draw(b, 400, 400, mode, 0)
		a1 := draw(b, 400, 400, mode, 0.3)
		diff := 0
		for i := range a0 {
			if a0[i] != a1[i] {
				diff++
			}
		}
		n, _, _ := measure(a0, 400, 400, 200, 200)
		save(fmt.Sprintf("play%d", mode), a0, 400, 400)
		fmt.Printf("mode %d: lit %d, bytes changed with time %d\n", mode, n, diff)
	}
}
