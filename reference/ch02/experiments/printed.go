// Copied from the chapter by script.
package main

import (
	"log"

	"github.com/go-gl/gl/v3.3-core/gl"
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
