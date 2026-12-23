package main

import (
	"flag"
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
	slow := flag.Bool("slow", false, "run simulating a slow machine")
	flag.Parse()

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

	if !*slow {
		// Fast refreshes
		glfw.SwapInterval(0)
	}

	if err := gl.Init(); err != nil {
		log.Fatal(err)
	}
	log.Println("OpenGL", gl.GoStr(gl.GetString(gl.VERSION)))

	// window.SetFramebufferSizeCallback(draw)

	// 60 frames per second means we need 1 / 60 as our tick rate
	tickRate := time.Second / 60
	lastTick := time.Now()
	tickCounter := 0

	width, height := window.GetFramebufferSize()

	// Initialize game state
	state := &GameState{
		gravity:   -1800,
		tickRate:  tickRate,
		boxWidth:  50,
		xOffset:   float64(width) * 0.1,
		yOffset:   float64(height) * 0.75,
		xVelocity: 800,
		yVelocity: 0,
	}

	for !window.ShouldClose() {
		if *slow {
			time.Sleep(time.Millisecond * 60)
		}

		elapsed := time.Since(lastTick)
		ticks := elapsed / tickRate
		if ticks > 0 {
			remainder := elapsed % tickRate
			lastTick = time.Now().Add(-remainder)

			width, height := window.GetFramebufferSize()

			for range ticks {
				//fmt.Printf("Tick: %d\n", tickCounter)
				if tickCounter == 43 {
					//time.Sleep(time.Second * 3)
					//fmt.Printf("Tick %d: %v\n", tickCounter, state)
				}

				tickCounter = tickCounter + 1
				state.RunTick(float64(width), float64(height))
			}
		}

		drawGamestate(window, width, height, state)
		glfw.PollEvents()
	}
}

// Fast results: Tick 600: &{16666666 -1800 50 511.99968000002684 596.9998874400014 800 -899.9999639999996}
// Slow results: Tick 600: &{16666666 -1800 50 511.99968000002684 596.9998874400014 800 -899.9999639999996}

type GameState struct {
	// gravity in framebuffer pixels per second
	tickRate time.Duration
	gravity  float64
	boxWidth float64

	xOffset   float64
	yOffset   float64
	xVelocity float64
	yVelocity float64
}

func (s *GameState) RunTick(width float64, height float64) {
	// capture the deltas
	xDelta := s.xVelocity * s.tickRate.Seconds()
	yDelta := s.yVelocity * s.tickRate.Seconds()

	// compute new offsets
	xTarget := s.xOffset + xDelta
	yTarget := s.yOffset + yDelta

	//fmt.Printf("s: %v\t xDelta = %v, yDelta = %v, xTarget = %v, yTarget = %v\n", s, xDelta, yDelta, xTarget, yTarget)

	// run collision on the right and left
	if xTarget >= width {
		remainder := xTarget - width
		xTarget = width - remainder
		s.xVelocity = s.xVelocity * -1
	} else if xTarget <= 0 {
		remainder := 0 - xTarget
		xTarget = remainder
		s.xVelocity = s.xVelocity * -1
	}

	// run collision on the top and bottom (only bottom needed)
	if yTarget <= 0 {
		remainder := 0 - yTarget
		yTarget = remainder
		s.yVelocity = s.yVelocity * -1
	}

	// update the positions
	s.xOffset = xTarget
	s.yOffset = yTarget

	// increase velocity (but needs to be in the right direction)
	s.yVelocity += s.gravity * s.tickRate.Seconds()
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

var boxWidth float64 = 50
var gravity float64 = 1800  // in pixels per second
var xVelocity float64 = 800 // pixels per second (constant)
var xDirection float64 = 1  // moving to the right initially

var yVelocity float64 = 0   // pixels per second
var yDirection float64 = -1 // moving down

var initialized = false
var checkpoint time.Time

var xPosition float64
var yPosition float64

var barX int32
var barY int32

// Drawing function for a gravity-based solution
func drawGravity(window *glfw.Window, fbWidth, fbHeight int) {
	if !initialized {
		initialized = true

		// Set initial positions
		yPosition = float64(fbHeight) * 0.75
		xPosition = float64(fbWidth) * 0.10

		barX = 0
		barY = int32(yPosition)

		checkpoint = time.Now()
	} else {
		elapsed := time.Since(checkpoint)
		checkpoint = time.Now()

		// x-coordinates first
		// the x-axis is constant, so we just move based on how long it's been
		xDelta := elapsed.Seconds() * xVelocity * xDirection

		switch xDirection {
		case 1:
			rightEdge := xPosition + xDelta + boxWidth
			if rightEdge >= float64(fbWidth) {
				remainder := rightEdge - float64(fbWidth)
				xPosition = float64(fbWidth) - remainder - boxWidth
				xDirection = -1
			} else {
				xPosition = xPosition + xDelta
			}
		case -1:
			leftEdge := xPosition + xDelta
			if leftEdge <= 0 {
				xPosition = leftEdge * -1
				xDirection = 1
			} else {
				xPosition = xPosition + xDelta
			}
		}

		// y coordinates now

		// velocity should increase by gravity when going down, and lessen when going up
		yVelocity = yVelocity + ((elapsed.Seconds() * gravity) * yDirection * -1)
		if yVelocity <= 0 {
			yVelocity = -1 * yVelocity
			yDirection = yDirection * -1
		}

		//yDelta := elapsed.Seconds() * float64(yVelocity) * yDirection
		yDelta := elapsed.Seconds() * float64(yVelocity) * yDirection

		switch yDirection {
		case 1:
			// moving up, in case we bump the top
			topEdge := yPosition + yDelta + boxWidth
			if topEdge >= float64(fbHeight) {
				remainder := topEdge - float64(fbHeight)
				yPosition = float64(fbHeight) - remainder - boxWidth
				yDirection = yDirection * -1
			} else {
				yPosition = yPosition + yDelta
			}
		case -1:
			// falling down
			bottomEdge := yPosition + yDelta
			if bottomEdge <= 0 {
				yPosition = bottomEdge * -1
				yDirection = yDirection * -1
			} else {
				yPosition = yPosition + yDelta
			}
		}
		//fmt.Printf("yVelocity=%v, yDelta=%v, yDirection=%v, yPosition=%v\n", yVelocity, yDelta, yDirection, yPosition)
	}

	// update the checkpoint
	//checkpoint = time.Now()

	xOffset := int32(math.Round(xPosition))
	yOffset := int32(math.Round(yPosition))

	// Draw the background
	gl.ClearColor(0.08, 0.09, 0.14, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)

	// Draw the box
	gl.Enable(gl.SCISSOR_TEST)
	gl.Scissor(xOffset, yOffset, width, width)
	gl.ClearColor(0.08, 0.54, 0.09, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.Disable(gl.SCISSOR_TEST)

	// Draw the bar
	gl.Enable(gl.SCISSOR_TEST)
	gl.Scissor(barX, barY, int32(fbWidth), 1)
	gl.ClearColor(0.54, 0.09, 0.09, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.Disable(gl.SCISSOR_TEST)

	window.SwapBuffers()
}

var boxBottom int32 = 0

func drawGamestate(window *glfw.Window, width, height int, state *GameState) {
	xOffset := int32(math.Round(state.xOffset))
	yOffset := int32(math.Round(state.yOffset))
	boxWidth := int32(state.boxWidth)

	if boxBottom == 0 {
		boxBottom = yOffset
	}

	// Draw the background
	gl.ClearColor(0.08, 0.09, 0.14, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)

	// Draw the box
	gl.Enable(gl.SCISSOR_TEST)
	gl.Scissor(xOffset, yOffset, boxWidth, boxWidth)
	gl.ClearColor(0.08, 0.54, 0.09, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.Disable(gl.SCISSOR_TEST)

	// Draw the bar
	gl.Enable(gl.SCISSOR_TEST)
	gl.Scissor(0, boxBottom, int32(width), 1)
	gl.ClearColor(0.54, 0.09, 0.09, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.Disable(gl.SCISSOR_TEST)

	window.SwapBuffers()
}
