// T1: rotate a square's corners in clip space, rasterise, and measure in pixels.
package main

import (
	"fmt"
	"log"
	"math"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"

	"lekarium/reference/probes/ch02/glx"
	"lekarium/reference/window"
)

const W, H = 960, 540

func main() {
	if _, err := window.Open(W, H, false); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	if err := window.Offscreen(W, H); err != nil {
		log.Fatal(err)
	}
	fmt.Println(gl.GoStr(gl.GetString(gl.RENDERER)), "|", gl.GoStr(gl.GetString(gl.VERSION)))
	v, _, _ := glx.Compile(gl.VERTEX_SHADER, "#version 330 core\nlayout(location=0) in vec2 p; layout(location=1) in vec3 c; out vec3 col; void main(){col=c; gl_Position=vec4(p,0,1);}")
	f, _, _ := glx.Compile(gl.FRAGMENT_SHADER, "#version 330 core\nin vec3 col; out vec4 o; void main(){o=vec4(col,1);}")
	p, ok, lg := glx.Link(v, f)
	if !ok {
		log.Fatal(lg)
	}
	gl.UseProgram(p)
	var vao, vbo uint32
	gl.GenVertexArrays(1, &vao)
	gl.BindVertexArray(vao)
	gl.GenBuffers(1, &vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 20, 0)
	gl.VertexAttribPointerWithOffset(1, 3, gl.FLOAT, false, 20, 8)
	gl.EnableVertexAttribArray(0)
	gl.EnableVertexAttribArray(1)
	gl.PointSize(7)

	cols := [4][3]float32{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}, {1, 1, 0}}
	fmt.Println("deg | side01 side12 side23 side30 (px) | corner angle at 0 and 1 (deg) | filled px")
	for _, deg := range []float64{0, 15, 30, 45, 60, 75, 90, 135, 180} {
		var data []float32
		for i := 0; i < 4; i++ {
			// half-side 0.5 in clip units
			a := (deg + 45 + 90*float64(i)) * math.Pi / 180
			r := 0.5 * math.Sqrt2
			data = append(data, float32(r*math.Cos(a)), float32(r*math.Sin(a)), cols[i][0], cols[i][1], cols[i][2])
		}
		gl.BufferData(gl.ARRAY_BUFFER, len(data)*4, gl.Ptr(data), gl.STATIC_DRAW)
		gl.ClearColor(0, 0, 0, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)
		gl.DrawArrays(gl.TRIANGLE_FAN, 0, 4)
		area := 0
		px := glx.Pixels(W, H)
		for i := 0; i < len(px); i += 4 {
			if px[i] != 0 || px[i+1] != 0 || px[i+2] != 0 {
				area++
			}
		}
		gl.Clear(gl.COLOR_BUFFER_BIT)
		gl.DrawArrays(gl.POINTS, 0, 4)
		px = glx.Pixels(W, H)
		var c [4][2]float64
		for k := range cols {
			var sx, sy, n float64
			for y := 0; y < H; y++ {
				for x := 0; x < W; x++ {
					q := px[(y*W+x)*4:]
					if q[0] == byte(cols[k][0]*255) && q[1] == byte(cols[k][1]*255) && q[2] == byte(cols[k][2]*255) {
						sx += float64(x) + .5
						sy += float64(y) + .5
						n++
					}
				}
			}
			c[k] = [2]float64{sx / n, sy / n}
		}
		side := func(i, j int) float64 { return math.Hypot(c[j][0]-c[i][0], c[j][1]-c[i][1]) }
		ang := func(i int) float64 {
			a, b := c[(i+1)%4], c[(i+3)%4]
			ux, uy, vx, vy := a[0]-c[i][0], a[1]-c[i][1], b[0]-c[i][0], b[1]-c[i][1]
			return math.Acos((ux*vx+uy*vy)/math.Hypot(ux, uy)/math.Hypot(vx, vy)) * 180 / math.Pi
		}
		fmt.Printf("%3.0f | %6.1f %6.1f %6.1f %6.1f | %5.1f %5.1f | %d\n", deg, side(0, 1), side(1, 2), side(2, 3), side(3, 0), ang(0), ang(1), area)
	}
	fmt.Println("errors:", glx.Errors())
}
