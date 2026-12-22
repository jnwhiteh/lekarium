// Runs the chapter's experiments headlessly: go run . -mode NAME
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"strings"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"lekarium/reference/window"
)

const W, H = 960, 540

func glerr(at string) {
	for e := gl.GetError(); e != gl.NO_ERROR; e = gl.GetError() {
		fmt.Printf("  GL error %#x after %s\n", e, at)
	}
}

func raw(kind uint32, src string) uint32 {
	s := gl.CreateShader(kind)
	text, free := gl.Strs(src + "\x00")
	gl.ShaderSource(s, 1, text, nil)
	free()
	gl.CompileShader(s)
	return s
}

func main() {
	mode := flag.String("mode", "plain", "")
	flag.Parse()
	win, err := window.Open(W, H, false)
	if err != nil {
		panic(err)
	}
	defer glfw.Terminate()
	_ = win
	if err := window.Offscreen(W, H); err != nil {
		panic(err)
	}
	vs, fs := vertexShader, fragmentShader
	semis := map[string][2]*string{}
	_ = semis
	drop := func(s string, n int) string {
		i := -1
		for ; n >= 0; n-- {
			i += 1 + strings.Index(s[i+1:], ";")
		}
		fmt.Printf("  removing ; at end of %q\n", s[strings.LastIndex(s[:i], "\n")+1:i+1])
		return s[:i] + s[i+1:]
	}
	unchecked := strings.HasSuffix(*mode, "-unchecked")
	switch strings.TrimSuffix(*mode, "-unchecked") {
	case "v0":
		vs = drop(vs, 0)
	case "v1":
		vs = drop(vs, 1)
	case "f0":
		fs = drop(fs, 0)
	case "f1":
		fs = drop(fs, 1)
	}
	var program uint32
	if unchecked {
		program = gl.CreateProgram()
		gl.AttachShader(program, raw(gl.VERTEX_SHADER, vs))
		gl.AttachShader(program, raw(gl.FRAGMENT_SHADER, fs))
		gl.LinkProgram(program)
	} else {
		program = link(compile(gl.VERTEX_SHADER, vs), compile(gl.FRAGMENT_SHADER, fs))
	}
	glerr("build")
	corners := []float32{-0.5, -0.5, 0.5, -0.5, 0.0, 0.5}
	var layout, buffer uint32
	gl.GenVertexArrays(1, &layout)
	gl.BindVertexArray(layout)
	gl.GenBuffers(1, &buffer)
	gl.BindBuffer(gl.ARRAY_BUFFER, buffer)
	gl.BufferData(gl.ARRAY_BUFFER, len(corners)*4, gl.Ptr(corners), gl.STATIC_DRAW)
	stride := int32(8)
	if *mode == "stride12" {
		stride = 12
	}
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, stride, 0)
	if *mode != "noenable" {
		gl.EnableVertexAttribArray(0)
	}
	glerr("setup")
	gl.ClearColor(0.08, 0.09, 0.14, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.UseProgram(program)
	glerr("UseProgram")
	gl.BindVertexArray(layout)
	gl.DrawArrays(gl.TRIANGLES, 0, 3)
	glerr("DrawArrays")
	loc := gl.GetUniformLocation(program, gl.Str("angle\x00"))
	gl.Uniform1f(loc, float32(math.Pi))
	fmt.Println("  missing uniform location", loc)
	glerr("Uniform1f")

	pix := make([]byte, W*H*4)
	gl.ReadPixels(0, 0, W, H, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pix))
	n, x0, y0, x1, y1 := 0, W, H, -1, -1
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			p := pix[(y*W+x)*4:]
			copy(img.Pix[((H-1-y)*W+x)*4:], p[:4])
			if p[0] > 128 {
				n++
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			}
		}
	}
	fmt.Printf("  white pixels %d, bbox x %d..%d y(from bottom) %d..%d\n", n, x0, x1, y0, y1)
	f, _ := os.Create("../out/" + *mode + ".png")
	png.Encode(f, img)
	f.Close()
}
