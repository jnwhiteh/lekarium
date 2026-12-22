// Chapter 1 solution: fixed tick, self-exiting, reads the box back from the framebuffer.
package main

import (
	"flag"
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"

	"lekarium/reference/ch01/physics"
)

func init() { runtime.LockOSThread() }

func rect(x, y, w, h float64, r, g, b float32) {
	gl.Scissor(int32(x), int32(y), int32(w), int32(h))
	gl.Enable(gl.SCISSOR_TEST)
	gl.ClearColor(r, g, b, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.Disable(gl.SCISSOR_TEST)
}

func main() {
	visible := flag.Bool("visible", false, "")
	uncapped := flag.Bool("uncapped", false, "swap interval 0")
	sleep := flag.Duration("sleep", 0, "per frame")
	ticks := flag.Int64("ticks", 1200, "stop after this many")
	freeze := flag.Duration("freeze", 0, "sleep once halfway")
	cost := flag.Duration("cost", 0, "extra time per tick")
	max := flag.Duration("maxframe", 250*time.Millisecond, "0 = no limit on catch-up")
	wall := flag.Duration("wall", 30*time.Second, "give up after")
	flag.Parse()
	if err := glfw.Init(); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	glfw.WindowHint(glfw.ContextVersionMajor, 3)
	glfw.WindowHint(glfw.ContextVersionMinor, 3)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)
	if !*visible {
		glfw.WindowHint(glfw.Visible, glfw.False)
	}
	win, err := glfw.CreateWindow(960, 540, "Lekarium", nil, nil)
	if err != nil {
		log.Fatal(err)
	}
	win.MakeContextCurrent()
	if err := gl.Init(); err != nil {
		log.Fatal(err)
	}
	if *uncapped {
		glfw.SwapInterval(0)
	}

	fw, fh := win.GetFramebufferSize()
	box := physics.New(float64(fh))
	prev := box
	var done, frames int64
	var acc time.Duration
	tick := time.Duration(physics.TickNS)
	froze := false
	seen := [2]int{}
	start := time.Now()
	last := start
	var longest time.Duration
	for !win.ShouldClose() && done < *ticks && time.Since(start) < *wall {
		if *freeze > 0 && !froze && done >= *ticks/2 {
			time.Sleep(*freeze)
			froze = true
		}
		now := time.Now()
		d := now.Sub(last)
		last = now
		longest = maxd(longest, d)
		if *max > 0 && d > *max {
			d = *max
		}
		acc += d
		for acc >= tick && done < *ticks && time.Since(start) < *wall {
			prev = box
			box.Step(float64(fw))
			time.Sleep(*cost)
			acc -= tick
			done++
		}
		a := float64(acc) / float64(tick)
		if done == *ticks || a > 1 {
			a = 1
		}
		x, y := prev.X+(box.X-prev.X)*a, prev.Y+(box.Y-prev.Y)*a

		gl.ClearColor(0.08, 0.09, 0.14, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)
		rect(0, 0.75*float64(fh), float64(fw), 1, 1, 0, 0)
		rect(x, y, physics.Size, physics.Size, 1, 1, 1)
		if done == *ticks {
			var p [4]uint8
			gl.ReadPixels(int32(x)+30, int32(y)+30, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&p[0]))
			seen = [2]int{int(x), int(y)}
			fmt.Println("pixel at box centre", p)
		}
		time.Sleep(*sleep)
		win.SwapBuffers()
		glfw.PollEvents()
		frames++
	}
	el := time.Since(start).Seconds()
	fmt.Printf("ticks=%d game=%.2fs wall=%.2fs frames=%d fps=%.1f longest=%v final x=%.9f y=%.9f drawn=%v\n",
		done, float64(done)*float64(physics.TickNS)/1e9, el, frames, float64(frames)/el, longest.Round(time.Millisecond), box.X, box.Y, seen)
}

func maxd(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}
