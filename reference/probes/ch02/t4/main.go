// T4: go-gl's sharp edges at this version.
package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"unsafe"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"

	"lekarium/reference/probes/ch02/glx"
	"lekarium/reference/window"
)

func try(name string, f func()) {
	glx.Errors()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-40s PANIC %.200v\n", name, r)
		}
	}()
	f()
	fmt.Printf("%-40s ran, errors=%s\n", name, glx.Errors())
}

// compileRaw passes src to the driver exactly as given, with no length.
func compileRaw(src string) (bool, string) {
	s := gl.CreateShader(gl.FRAGMENT_SHADER)
	defer gl.DeleteShader(s)
	c, free := gl.Strs(src)
	gl.ShaderSource(s, 1, c, nil)
	free()
	gl.CompileShader(s)
	var ok int32
	gl.GetShaderiv(s, gl.COMPILE_STATUS, &ok)
	b := strings.Repeat("\x00", 2048)
	gl.GetShaderInfoLog(s, 2047, nil, gl.Str(b))
	return ok == gl.TRUE, strings.ReplaceAll(strings.TrimRight(b, "\x00\n"), "\n", " | ")
}

func main() {
	if _, err := window.Open(64, 64, false); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	var vao, vbo uint32
	gl.GenVertexArrays(1, &vao)
	gl.BindVertexArray(vao)
	gl.GenBuffers(1, &vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)

	if len(os.Args) > 1 { // offset-as-pointer, for running under -race
		gl.VertexAttribPointer(0, 2, gl.FLOAT, false, 20, gl.PtrOffset(8))
		fmt.Println("VertexAttribPointer with PtrOffset(8) returned; errors:", glx.Errors())
		return
	}

	slice := []float32{1, 2, 3}
	array := [3]float32{1, 2, 3}
	type vert struct{ x, y, r, g, b float32 }
	up := func(p unsafe.Pointer) { gl.BufferData(gl.ARRAY_BUFFER, 12, p, gl.STATIC_DRAW) }
	try("gl.Str without \\x00", func() { gl.GetUniformLocation(0, gl.Str("scale")) })
	try("Ptr(slice)", func() { up(gl.Ptr(slice)) })
	try("Ptr(&slice[0])", func() { up(gl.Ptr(&slice[0])) })
	try("Ptr(&slice)", func() { up(gl.Ptr(&slice)) })
	try("Ptr(array)", func() { up(gl.Ptr(array)) })
	try("Ptr(&array)", func() { up(gl.Ptr(&array)) })
	try("Ptr([]struct)", func() { up(gl.Ptr([]vert{{}})) })
	try("Ptr(&struct)", func() { up(gl.Ptr(&vert{})) })
	try("Ptr(empty slice)", func() { up(gl.Ptr([]float32{})) })
	try("Ptr(8) as an offset", func() { gl.VertexAttribPointer(0, 2, gl.FLOAT, false, 20, gl.Ptr(8)) })
	try("PtrOffset(8) as an offset", func() { gl.VertexAttribPointer(0, 2, gl.FLOAT, false, 20, gl.PtrOffset(8)) })
	fmt.Println("unsafe.Sizeof(slice) =", unsafe.Sizeof(slice), "for", len(slice)*4, "bytes of data")

	const body = "#version 330 core\nout vec4 o;\nvoid main(){ o = vec4(1); }\n"
	for _, n := range []int{57, 60, 63, 64, 80, 96, 128, 256} {
		src := strings.Replace(body[:len(body)-1], "{ o", "{"+strings.Repeat(" ", n-len(body)+2)+"o", 1)
		bad, first := 0, ""
		for i := 0; i < 200; i++ {
			// leave freed blocks of the same size, full of junk
			var frees []func()
			for j := 0; j < 8; j++ {
				_, free := gl.Strs(strings.Repeat("@", len(src)))
				frees = append(frees, free)
			}
			for _, f := range frees {
				f()
			}
			if ok, lg := compileRaw(src); !ok {
				bad++
				first = lg
			}
		}
		fmt.Printf("no \\x00, len %4d: %3d/200 compiles failed %.120q\n", len(src), bad, first)
	}
	fails := 0
	for i := 0; i < 200; i++ {
		if ok, _ := compileRaw(body + "\x00"); !ok {
			fails++
		}
	}
	fmt.Printf("with \\x00: %d/200 compiles failed\n", fails)
}
