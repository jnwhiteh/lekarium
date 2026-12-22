// Measures the bottom edge of a coloured, spinning triangle turned in clip space,
// with no turn and after a quarter turn.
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

const W, H = 1920, 1080 // the framebuffer of Chapter 1's 960x540 window on Retina

const vs = `#version 330 core
layout (location = 0) in vec2 position;
layout (location = 1) in vec3 tint;
uniform float angle;
out vec3 shade;
void main() {
	float c = cos(angle), s = sin(angle);
	gl_Position = vec4(position.x*c - position.y*s, position.x*s + position.y*c, 0.0, 1.0);
	shade = tint;
}
`

const fs = `#version 330 core
in vec3 shade;
out vec4 color;
void main() { color = vec4(shade, 1.0); }
`

func compile(kind uint32, src string) uint32 {
	s := gl.CreateShader(kind)
	text, free := gl.Strs(src + "\x00")
	gl.ShaderSource(s, 1, text, nil)
	free()
	gl.CompileShader(s)
	return s
}

func main() {
	if _, err := window.Open(320, 180, false); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	if err := window.Offscreen(W, H); err != nil {
		log.Fatal(err)
	}
	p := gl.CreateProgram()
	gl.AttachShader(p, compile(gl.VERTEX_SHADER, vs))
	gl.AttachShader(p, compile(gl.FRAGMENT_SHADER, fs))
	gl.LinkProgram(p)
	gl.UseProgram(p)
	// Bottom left red, bottom right green, top blue.
	v := []float32{-.5, -.5, 1, 0, 0, .5, -.5, 0, 1, 0, 0, .5, 0, 0, 1}
	var vao, vbo uint32
	gl.GenVertexArrays(1, &vao)
	gl.BindVertexArray(vao)
	gl.GenBuffers(1, &vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(v)*4, gl.Ptr(v), gl.STATIC_DRAW)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 20, 0)
	gl.VertexAttribPointerWithOffset(1, 3, gl.FLOAT, false, 20, 8)
	gl.EnableVertexAttribArray(0)
	gl.EnableVertexAttribArray(1)
	for i, a := range []float64{0, math.Pi / 2} {
		gl.ClearColor(0.08, 0.09, 0.14, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)
		gl.Uniform1f(gl.GetUniformLocation(p, gl.Str("angle\x00")), float32(a))
		gl.DrawArrays(gl.TRIANGLES, 0, 3)
		pix := make([]byte, W*H*4)
		gl.ReadPixels(0, 0, W, H, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pix))
		img := image.NewNRGBA(image.Rect(0, 0, W, H))
		// The ends of the edge are the reddest and greenest pixels.
		var ends [2]image.Point
		var best [2]int
		for y := 0; y < H; y++ {
			for x := 0; x < W; x++ {
				q := pix[(y*W+x)*4:]
				copy(img.Pix[((H-1-y)*W+x)*4:], q[:4])
				for k := range 2 {
					score := int(q[k]) - int(q[1-k]) - int(q[2])
					if score > best[k] {
						best[k], ends[k] = score, image.Pt(x, y)
					}
				}
			}
		}
		d := ends[1].Sub(ends[0])
		fmt.Printf("turn %d quarters: edge %.0f pixels (red %v, green %v)\n", i, math.Hypot(float64(d.X), float64(d.Y)), ends[0], ends[1])
		f, err := os.Create(fmt.Sprintf("/Users/jnwhiteh/src/lekarium/reference/ch02/out/spin%d.png", i))
		if err != nil {
			log.Fatal(err)
		}
		png.Encode(f, img)
		f.Close()
	}
}
