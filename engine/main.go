package main

import (
	"fmt"
	"log"
	"math"
	"runtime"
	"time"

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

	// Fast refreshes
	glfw.SwapInterval(0)

	if err := gl.Init(); err != nil {
		log.Fatal(err)
	}
	log.Println("OpenGL", gl.GoStr(gl.GetString(gl.VERSION)))

	window.SetFramebufferSizeCallback(draw)

	for !window.ShouldClose() {
		width, height := window.GetFramebufferSize()
		drawMoving(window, width, height)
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

var direction int32 = 1
var offsetX int32 = 0
var width int32 = 50

// how to pace the movement, keep track of when we started moving so we can use it
var duration = 4 * time.Second
var start time.Time

// move the box from left to right, cheat by only changing the x coordinate over time
func drawMoving(window *glfw.Window, fbWidth, fbHeight int) {
	if start.IsZero() {
		start = time.Now()
	}

	gl.ClearColor(0.08, 0.09, 0.14, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)

	gl.Enable(gl.SCISSOR_TEST)

	// basic screen collision
	if direction > 0 && offsetX+width >= int32(fbWidth) {
		fmt.Printf("Bounce took %v\n", time.Since(start))
		direction = direction * -1
		start = time.Now()
	} else if direction < 0 && offsetX <= 1 {
		fmt.Printf("Bounce took %v\n", time.Since(start))
		direction = direction * -1
		start = time.Now()
	}

	boxX := offsetX
	boxY := (int32(fbHeight) / 2) - (width / 2)

	gl.Scissor(boxX, boxY, width, width)

	gl.ClearColor(0.08, 0.54, 0.09, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)

	gl.Disable(gl.SCISSOR_TEST)

	// when we are moving to the right, we want (fbWidth - width) * progress (i.e. 25% of 1980 - 50)
	// when we are moving to the left, we want (fbWidth - width) with progress being the inverse so it starts from 1.0 and works down?
	// how to do that?
	// direction = 1 and progress is 25%
	// direction = 1 and progress starts at 100% but its actually at 0..
	// and 4 seconds later it will be at 100

	// we want to set the offset based on how far along we are in time
	progress := float64(time.Since(start)) / float64(duration)
	progress = min(progress, 1.0)

	maxOffset := int32(fbWidth) - width

	if direction == 1 {
		offsetX = int32(math.Round(float64(maxOffset) * progress))
	} else {
		offsetX = int32(math.Round(float64(maxOffset) * (1.0 - progress)))
	}

	window.SwapBuffers()
}
