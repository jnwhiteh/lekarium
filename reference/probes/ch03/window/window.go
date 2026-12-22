// Package window opens a hidden, never-focused GL context for the chapter 3 probes,
// draws textured quads into an offscreen framebuffer and reads them back.
package window

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"runtime"
	"strings"
	"unsafe"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

func init() { runtime.LockOSThread() }

var (
	prog, vao, vbo uint32
	uView          int32
	Win            *glfw.Window
)

// Open makes the hidden context. Call the returned func before exit.
func Open() func() {
	glfw.InitHint(glfw.CocoaMenubar, glfw.False)
	if err := glfw.Init(); err != nil {
		log.Fatal(err)
	}
	glfw.WindowHint(glfw.Focused, glfw.False)
	glfw.WindowHint(glfw.FocusOnShow, glfw.False)
	glfw.WindowHint(glfw.Visible, glfw.False)
	glfw.WindowHint(glfw.ContextVersionMajor, 3)
	glfw.WindowHint(glfw.ContextVersionMinor, 3)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)
	w, err := glfw.CreateWindow(960, 540, "probe", nil, nil)
	if err != nil {
		log.Fatal(err)
	}
	Win = w
	w.MakeContextCurrent()
	if err := gl.Init(); err != nil {
		log.Fatal(err)
	}
	build()
	return glfw.Terminate
}

const vs = `#version 330 core
layout(location=0) in vec2 pos;
layout(location=1) in vec2 uv;
uniform vec2 view;
out vec2 t;
void main() { t = uv; gl_Position = vec4(pos / view * 2.0 - 1.0, 0, 1); }` + "\x00"

const fs = `#version 330 core
in vec2 t;
uniform sampler2D tex;
out vec4 c;
void main() { c = texture(tex, t); }` + "\x00"

func compile(kind uint32, src string) uint32 {
	s := gl.CreateShader(kind)
	p, free := gl.Strs(src)
	defer free()
	gl.ShaderSource(s, 1, p, nil)
	gl.CompileShader(s)
	var ok int32
	gl.GetShaderiv(s, gl.COMPILE_STATUS, &ok)
	if ok == 0 {
		buf := strings.Repeat("\x00", 2000)
		gl.GetShaderInfoLog(s, 2000, nil, gl.Str(buf))
		log.Fatal(buf)
	}
	return s
}

func build() {
	prog = gl.CreateProgram()
	gl.AttachShader(prog, compile(gl.VERTEX_SHADER, vs))
	gl.AttachShader(prog, compile(gl.FRAGMENT_SHADER, fs))
	gl.LinkProgram(prog)
	uView = gl.GetUniformLocation(prog, gl.Str("view\x00"))
	gl.GenVertexArrays(1, &vao)
	gl.BindVertexArray(vao)
	gl.GenBuffers(1, &vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 16, 0)
	gl.EnableVertexAttribArray(1)
	gl.VertexAttribPointerWithOffset(1, 2, gl.FLOAT, false, 16, 8)
}

// Target is an offscreen RGBA8 framebuffer.
type Target struct {
	W, H int
	fbo  uint32
}

func NewTarget(w, h int) *Target {
	t := &Target{W: w, H: h}
	var rb uint32
	gl.GenFramebuffers(1, &t.fbo)
	gl.BindFramebuffer(gl.FRAMEBUFFER, t.fbo)
	gl.GenRenderbuffers(1, &rb)
	gl.BindRenderbuffer(gl.RENDERBUFFER, rb)
	gl.RenderbufferStorage(gl.RENDERBUFFER, gl.RGBA8, int32(w), int32(h))
	gl.FramebufferRenderbuffer(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.RENDERBUFFER, rb)
	if s := gl.CheckFramebufferStatus(gl.FRAMEBUFFER); s != gl.FRAMEBUFFER_COMPLETE {
		log.Fatalf("framebuffer %x", s)
	}
	return t
}

func (t *Target) Clear(r, g, b uint8) {
	gl.BindFramebuffer(gl.FRAMEBUFFER, t.fbo)
	gl.Viewport(0, 0, int32(t.W), int32(t.H))
	gl.ClearColor(float32(r)/255, float32(g)/255, float32(b)/255, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
}

// Texture uploads w*h*4 bytes exactly as given: first row goes to t=0.
func Texture(pix []byte, w, h int, filter int32) uint32 {
	var id uint32
	gl.GenTextures(1, &id)
	gl.BindTexture(gl.TEXTURE_2D, id)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, filter)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, filter)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, int32(w), int32(h), 0, gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(&pix[0]))
	return id
}

type Blend int

const (
	Off      Blend = iota
	Tutorial       // SRC_ALPHA, ONE_MINUS_SRC_ALPHA
	Premul         // ONE, ONE_MINUS_SRC_ALPHA
)

// Draw puts tex in a rectangle given in pixels, y up. vBottom is the t coordinate
// of the bottom edge and vTop of the top edge.
func (t *Target) Draw(tex uint32, x, y, w, h, vBottom, vTop float32, b Blend) {
	gl.BindFramebuffer(gl.FRAMEBUFFER, t.fbo)
	gl.Viewport(0, 0, int32(t.W), int32(t.H))
	switch b {
	case Off:
		gl.Disable(gl.BLEND)
	case Tutorial:
		gl.Enable(gl.BLEND)
		gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	case Premul:
		gl.Enable(gl.BLEND)
		gl.BlendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA)
	}
	v := []float32{
		x, y, 0, vBottom, x + w, y, 1, vBottom, x + w, y + h, 1, vTop,
		x, y, 0, vBottom, x + w, y + h, 1, vTop, x, y + h, 0, vTop,
	}
	gl.UseProgram(prog)
	gl.Uniform2f(uView, float32(t.W), float32(t.H))
	gl.BindVertexArray(vao)
	gl.BindTexture(gl.TEXTURE_2D, tex)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(v)*4, gl.Ptr(v), gl.STREAM_DRAW)
	gl.DrawArrays(gl.TRIANGLES, 0, 6)
}

// Read returns the framebuffer with row 0 at the top, forced opaque.
func (t *Target) Read() *image.NRGBA {
	gl.BindFramebuffer(gl.FRAMEBUFFER, t.fbo)
	raw := make([]byte, t.W*t.H*4)
	gl.ReadPixels(0, 0, int32(t.W), int32(t.H), gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(&raw[0]))
	if e := gl.GetError(); e != 0 {
		log.Fatal(fmt.Sprintf("gl error %x", e))
	}
	img := image.NewNRGBA(image.Rect(0, 0, t.W, t.H))
	for y := 0; y < t.H; y++ {
		copy(img.Pix[y*img.Stride:(y+1)*img.Stride], raw[(t.H-1-y)*t.W*4:])
	}
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	return img
}

func Save(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
