// Package glx is shared scaffolding for the chapter 2 probes.
package glx

import (
	"fmt"
	"strings"

	"github.com/go-gl/gl/v3.3-core/gl"
)

func Compile(kind uint32, src string) (uint32, bool, string) {
	s := gl.CreateShader(kind)
	c, free := gl.Strs(src + "\x00")
	gl.ShaderSource(s, 1, c, nil)
	free()
	gl.CompileShader(s)
	var ok, n int32
	gl.GetShaderiv(s, gl.COMPILE_STATUS, &ok)
	gl.GetShaderiv(s, gl.INFO_LOG_LENGTH, &n)
	log := strings.Repeat("\x00", int(n)+1)
	gl.GetShaderInfoLog(s, n, nil, gl.Str(log))
	return s, ok == gl.TRUE, strings.TrimRight(log, "\x00\n")
}

func Link(v, f uint32) (uint32, bool, string) {
	p := gl.CreateProgram()
	gl.AttachShader(p, v)
	gl.AttachShader(p, f)
	gl.LinkProgram(p)
	var ok, n int32
	gl.GetProgramiv(p, gl.LINK_STATUS, &ok)
	gl.GetProgramiv(p, gl.INFO_LOG_LENGTH, &n)
	log := strings.Repeat("\x00", int(n)+1)
	gl.GetProgramInfoLog(p, n, nil, gl.Str(log))
	return p, ok == gl.TRUE, strings.TrimRight(log, "\x00\n")
}

// Errors drains the error flags.
func Errors() string {
	var out []string
	for i := 0; i < 16; i++ {
		e := gl.GetError()
		if e == gl.NO_ERROR {
			break
		}
		name := map[uint32]string{gl.INVALID_ENUM: "INVALID_ENUM", gl.INVALID_VALUE: "INVALID_VALUE",
			gl.INVALID_OPERATION: "INVALID_OPERATION", gl.INVALID_FRAMEBUFFER_OPERATION: "INVALID_FRAMEBUFFER_OPERATION",
			gl.OUT_OF_MEMORY: "OUT_OF_MEMORY"}[e]
		out = append(out, fmt.Sprintf("%s(%#x)", name, e))
	}
	if out == nil {
		return "none"
	}
	return strings.Join(out, " ")
}

func Pixels(w, h int) []byte {
	b := make([]byte, w*h*4)
	gl.ReadPixels(0, 0, int32(w), int32(h), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(b))
	return b
}
