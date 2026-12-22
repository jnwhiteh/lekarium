// The snippets printed in Chapter 3, with only declarations added around them.
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"lekarium/reference/window"
)

func main() {
	if _, err := window.Open(64, 64, false); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	if err := window.Offscreen(64, 64); err != nil {
		log.Fatal(err)
	}
	width, height := int32(1), int32(1)
	pixels := []uint8{255, 0, 0, 255}

	var texture uint32
	gl.GenTextures(1, &texture)
	gl.BindTexture(gl.TEXTURE_2D, texture)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, width, height, 0,
		gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pixels))

	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)

	x, y := int32(0), int32(0)
	var got [4]uint8
	gl.ReadPixels(x, y, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&got[0]))

	const printed = `uniform sampler2D picture;
in vec2 place;
...
color = texture(picture, place);`
	src := "#version 330 core\nout vec4 color;\n" + strings.Replace(printed, "...\n", "void main() {\n", 1) + "\n}\n\x00"
	s := gl.CreateShader(gl.FRAGMENT_SHADER)
	text, free := gl.Strs(src)
	gl.ShaderSource(s, 1, text, nil)
	free()
	gl.CompileShader(s)
	var ok int32
	gl.GetShaderiv(s, gl.COMPILE_STATUS, &ok)

	// The default filter without the FILTER lines: is the texture usable?
	var bare uint32
	gl.GenTextures(1, &bare)
	gl.BindTexture(gl.TEXTURE_2D, bare)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, width, height, 0,
		gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pixels))
	vs := compile(gl.VERTEX_SHADER, "#version 330 core\nvoid main() { gl_PointSize = 8.0; gl_Position = vec4(0,0,0,1); }")
	fs := compile(gl.FRAGMENT_SHADER, "#version 330 core\nuniform sampler2D picture;\nout vec4 color;\nvoid main() { color = texture(picture, vec2(0.5)); }")
	p := gl.CreateProgram()
	gl.AttachShader(p, vs)
	gl.AttachShader(p, fs)
	gl.LinkProgram(p)
	gl.UseProgram(p)
	var vao uint32
	gl.GenVertexArrays(1, &vao)
	gl.BindVertexArray(vao)
	gl.Disable(gl.BLEND)
	gl.ClearColor(0, 1, 0, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.Enable(gl.PROGRAM_POINT_SIZE)
	gl.DrawArrays(gl.POINTS, 0, 1)
	gl.ReadPixels(32, 32, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&got[0]))
	fmt.Println("shader snippet compiled:", ok == gl.TRUE, "| no FILTER lines gives", got, "| gl error", gl.GetError())
}

func compile(kind uint32, src string) uint32 {
	s := gl.CreateShader(kind)
	text, free := gl.Strs(src + "\x00")
	gl.ShaderSource(s, 1, text, nil)
	free()
	gl.CompileShader(s)
	return s
}
