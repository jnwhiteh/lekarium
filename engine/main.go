package main

import (
	"log"
	"runtime"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

func init() {
	// GLFW and OpenGL insist on staying on the main thread.
	runtime.LockOSThread()
}

func main() {
	if err := glfw.Init(); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()

	// Ask for a modern OpenGL. macOS only gives us one if we ask this way.
	glfw.WindowHint(glfw.ContextVersionMajor, 3)
	glfw.WindowHint(glfw.ContextVersionMinor, 3)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)

	window, err := glfw.CreateWindow(960, 540, "Lekarium", nil, nil)
	if err != nil {
		log.Fatal(err)
	}
	window.MakeContextCurrent()

	if err := gl.Init(); err != nil {
		log.Fatal(err)
	}
	log.Println("OpenGL", gl.GoStr(gl.GetString(gl.VERSION)))

	window.SetFramebufferSizeCallback(draw)

	for !window.ShouldClose() {

		width, height := window.GetFramebufferSize()
		draw(window, width, height)
		glfw.PollEvents()
	}
}

func draw(window *glfw.Window, fbWidth, fbHeight int) {
	gl.ClearColor(0.08, 0.09, 0.14, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)

	gl.Enable(gl.SCISSOR_TEST)

	// box that's 50x50 centered in the window
	var boxWidth int32 = 50
	boxX := (int32(fbWidth) / 2) - (boxWidth / 2)
	boxY := (int32(fbHeight) / 2) - (boxWidth / 2)

	gl.Scissor(boxX, boxY, boxWidth, boxWidth)

	gl.ClearColor(0.08, 0.54, 0.09, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)

	gl.Disable(gl.SCISSOR_TEST)

	window.SwapBuffers()
}
