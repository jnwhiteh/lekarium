// Command bleed draws one image out of a packed texture and measures how much
// of its neighbours' colour appears, then saves pictures.
package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"strings"

	"lekarium/reference/window"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

const W, H = 1920, 1080

func compile(vs, fs string) uint32 {
	p := gl.CreateProgram()
	for i, src := range []string{vs, fs} {
		kind := uint32(gl.VERTEX_SHADER)
		if i == 1 {
			kind = gl.FRAGMENT_SHADER
		}
		s := gl.CreateShader(kind)
		c, free := gl.Strs("#version 330 core\n" + src + "\x00")
		gl.ShaderSource(s, 1, c, nil)
		free()
		gl.CompileShader(s)
		var ok int32
		gl.GetShaderiv(s, gl.COMPILE_STATUS, &ok)
		if ok == 0 {
			b := strings.Repeat("\x00", 4096)
			gl.GetShaderInfoLog(s, 4096, nil, gl.Str(b))
			log.Fatal(b)
		}
		gl.AttachShader(p, s)
	}
	gl.LinkProgram(p)
	return p
}

// art is one n by n image, premultiplied. The subject is always green; its two
// neighbours are pure red, so any red on screen came from a neighbour.
func art(kind string, n, x, y int, green bool) [4]byte {
	c := [4]byte{255, 0, 0, 255}
	if green {
		c = [4]byte{0, 255, 0, 255}
	}
	d := math.Hypot(float64(x)+.5-float64(n)/2, float64(y)+.5-float64(n)/2)
	a := 1.0
	switch kind {
	case "tile": // opaque to every edge
	case "disc-touching": // a round shape whose widest points reach the edge
		a = max(0, min(1, float64(n)/2+.5-d))
	case "glow-margin1": // soft edge, outermost ring of texels fully clear
		a = max(0, min(1, (float64(n)/2-.5-d)/3))
	case "glow-faint": // soft edge that is still slightly visible at the box edge
		a = max(0, min(1, (float64(n)/2+1-d)/4))
	}
	for i := range c {
		c[i] = byte(float64(c[i])*a + .5)
	}
	return c
}

// sheet packs red, green, red side by side with gap texels between. With
// extrude, the gap repeats each image's edge instead of staying clear.
func sheet(kind string, n, gap int, extrude bool) (uint32, int) {
	w := 3*n + 2*gap
	px := make([]byte, w*n*4)
	for k := range 3 {
		x0 := k * (n + gap)
		for y := range n {
			for x := -gap; x < n+gap; x++ {
				inside := x >= 0 && x < n
				if !inside && (!extrude || (gap > 1 && (x < -gap/2 || x >= n+gap/2))) {
					continue
				}
				X := x0 + x
				if X < 0 || X >= w {
					continue
				}
				c := art(kind, n, max(0, min(n-1, x)), y, k == 1)
				copy(px[(y*w+X)*4:], c[:])
			}
		}
	}
	var t uint32
	gl.GenTextures(1, &t)
	gl.BindTexture(gl.TEXTURE_2D, t)
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, 1)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, int32(w), int32(n), 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(px))
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	return t, w
}

func filter(f int32) {
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, f)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, f)
}

func draw(x, y, s, u0, u1 float32) {
	v := []float32{
		x, y, u0, 0, x + s, y, u1, 0, x + s, y + s, u1, 1,
		x, y, u0, 0, x + s, y + s, u1, 1, x, y + s, u0, 1,
	}
	gl.BufferData(gl.ARRAY_BUFFER, len(v)*4, gl.Ptr(v), gl.STREAM_DRAW)
	gl.DrawArrays(gl.TRIANGLES, 0, 6)
}

func read() []byte {
	px := make([]byte, W*H*4)
	gl.ReadPixels(0, 0, W, H, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(px))
	return px
}

// save writes the lower-left w by h region, each pixel enlarged zoom times.
func save(name string, w, h, zoom int) {
	px := read()
	m := image.NewRGBA(image.Rect(0, 0, w*zoom, h*zoom))
	for y := range h * zoom {
		for x := range w * zoom {
			i := ((h-1-y/zoom)*W + x/zoom) * 4
			copy(m.Pix[m.PixOffset(x, y):], []byte{px[i], px[i+1], px[i+2], 255})
		}
	}
	f, err := os.Create(name)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, m); err != nil {
		log.Fatal(err)
	}
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: bleed outdir")
	}
	out := os.Args[1]
	if _, err := window.Open(64, 64, false); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	if err := window.Offscreen(W, H); err != nil {
		log.Fatal(err)
	}
	p := compile(`layout(location=0) in vec2 p; layout(location=1) in vec2 t; out vec2 uv;
void main(){ uv=t; gl_Position = vec4(p/vec2(960,540)-1.0, 0, 1); }`,
		`in vec2 uv; uniform sampler2D tex; out vec4 c; void main(){ c = texture(tex, uv); }`)
	gl.UseProgram(p)
	var vao, vbo uint32
	gl.GenVertexArrays(1, &vao)
	gl.BindVertexArray(vao)
	gl.GenBuffers(1, &vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 16, 0)
	gl.EnableVertexAttribArray(1)
	gl.VertexAttribPointerWithOffset(1, 2, gl.FLOAT, false, 16, 8)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA)

	const n = 32
	scales := []float32{0.5, 0.75, 1, 1.5, 2, 2.5, 3, 4}
	fracs := []float32{0, 0.125, 0.25, 0.375, 0.5, 0.625, 0.75, 0.875}
	layouts := []struct {
		name    string
		gap     int
		extrude bool
	}{{"tight", 0, false}, {"gap1-clear", 1, false}, {"gap2-edge-copied", 2, true}}
	fmt.Println("red = worst neighbour leak (0-255) over 64 sub-pixel positions; lost = worst difference in green from the same image drawn alone")
	for _, kind := range []string{"tile", "disc-touching", "glow-faint", "glow-margin1"} {
		alone, _ := sheetAlone(kind, n)
		for _, l := range layouts {
			t, w := sheet(kind, n, l.gap, l.extrude)
			for _, f := range []struct {
				name string
				v    int32
			}{{"linear", gl.LINEAR}, {"nearest", gl.NEAREST}} {
				fmt.Printf("%-14s %-17s %-8s", kind, l.name, f.name)
				for _, sc := range scales {
					red, lost, bad := 0, 0, 0
					for _, fx := range fracs {
						for _, fy := range fracs {
							s := n * sc
							x, y := 10+fx, 10+fy
							box := int(s) + 24
							gl.ClearColor(0, 0, 0, 1)
							gl.Clear(gl.COLOR_BUFFER_BIT)
							gl.BindTexture(gl.TEXTURE_2D, t)
							filter(f.v)
							u := float32(n+l.gap) / float32(w)
							draw(x, y, s, u, u+float32(n)/float32(w))
							a := readBox(box)
							gl.Clear(gl.COLOR_BUFFER_BIT)
							gl.BindTexture(gl.TEXTURE_2D, alone)
							filter(f.v)
							draw(x, y, s, 0, 1)
							b := readBox(box)
							m := 0
							for i := 0; i < len(a); i += 4 {
								m = max(m, int(a[i]))
								lost = max(lost, abs(int(a[i+1])-int(b[i+1])))
							}
							red = max(red, m)
							if m > 8 {
								bad++
							}
						}
					}
					fmt.Printf("  %gx red=%d(%d/64) lost=%d", sc, red, bad, lost)
				}
				fmt.Println()
			}
		}
	}

	// Pictures: the middle image drawn at a fractional position.
	for _, kind := range []string{"tile", "disc-touching", "glow-faint", "glow-margin1"} {
		t, w := sheet(kind, n, 0, false)
		filter(gl.LINEAR)
		u := float32(n) / float32(w)
		gl.ClearColor(0, 0, 0, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)
		_ = t
		draw(4.5, 4.5, n, u, 2*u)
		draw(44.25, 4.25, n*4, u, 2*u)
		save(out+"/"+kind+"-zoom.png", 176, 136, 4)
		save(out+"/"+kind+"-actual.png", 176, 136, 1)
	}
	if e := gl.GetError(); e != 0 {
		log.Fatalf("gl error %#x", e)
	}
}

func abs(a int) int { return max(a, -a) }

func readBox(n int) []byte {
	px := make([]byte, n*n*4)
	gl.ReadPixels(0, 0, int32(n), int32(n), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(px))
	return px
}

// sheetAlone uploads the green image as a texture of its own.
func sheetAlone(kind string, n int) (uint32, int) {
	px := make([]byte, n*n*4)
	for y := range n {
		for x := range n {
			c := art(kind, n, x, y, true)
			copy(px[(y*n+x)*4:], c[:])
		}
	}
	var t uint32
	gl.GenTextures(1, &t)
	gl.BindTexture(gl.TEXTURE_2D, t)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, int32(n), int32(n), 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(px))
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	return t, n
}
