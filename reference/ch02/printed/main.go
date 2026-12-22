// The chapter's printed blocks, copied by script, run for one hidden frame.
package main

import (
	"fmt"
	"log"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"lekarium/reference/window"
)

const vertexShader = `#version 330 core
layout (location = 0) in vec2 position;

void main() {
	gl_Position = vec4(position, 0.0, 1.0);
}
`

const fragmentShader = `#version 330 core
out vec4 color;

void main() {
	color = vec4(1.0, 1.0, 1.0, 1.0);
}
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

func main() {
	if _, err := window.Open(960, 540, false); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	if err := window.Offscreen(960, 540); err != nil {
		log.Fatal(err)
	}
	program := link(
		compile(gl.VERTEX_SHADER, vertexShader),
		compile(gl.FRAGMENT_SHADER, fragmentShader),
	)

	corners := []float32{
		-0.5, -0.5,
		0.5, -0.5,
		0.0, 0.5,
	}

	// "layout" remembers how to read the buffer. "buffer" is memory on the GPU.
	var layout, buffer uint32
	gl.GenVertexArrays(1, &layout)
	gl.BindVertexArray(layout)

	gl.GenBuffers(1, &buffer)
	gl.BindBuffer(gl.ARRAY_BUFFER, buffer)
	gl.BufferData(gl.ARRAY_BUFFER, len(corners)*4, gl.Ptr(corners), gl.STATIC_DRAW)

	// Input 0 of the vertex shader is 2 floats. Each corner starts 8 bytes
	// after the last one, and the first starts at byte 0.
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 2*4, 0)
	gl.EnableVertexAttribArray(0)

	gl.ClearColor(0.08, 0.09, 0.14, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.UseProgram(program)
	gl.BindVertexArray(layout)
	gl.DrawArrays(gl.TRIANGLES, 0, 3)

	pix := make([]byte, 960*540*4)
	gl.ReadPixels(0, 0, 960, 540, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pix))
	white := 0
	for i := 0; i < len(pix); i += 4 {
		if pix[i] == 255 && pix[i+1] == 255 && pix[i+2] == 255 {
			white++
		}
	}
	fmt.Printf("white pixels %d, gl error %#x\n", white, gl.GetError())
}
