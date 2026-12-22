// Measurement harness: window facts and frame pacing. Self-exiting.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"sort"
	"time"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

func init() { runtime.LockOSThread() }

func pixel(x, y int) [4]uint8 {
	var p [4]uint8
	gl.ReadPixels(int32(x), int32(y), 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&p[0]))
	return p
}

func main() {
	visible := flag.Bool("visible", false, "")
	interval := flag.Int("interval", -1, "-1 = do not call")
	sleep := flag.Int("sleep", 0, "ms per frame")
	secs := flag.Float64("seconds", 5, "")
	info := flag.Bool("info", false, "")
	out := flag.String("out", "", "")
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
	w, err := glfw.CreateWindow(960, 540, "lab", nil, nil)
	if err != nil {
		log.Fatal(err)
	}
	w.MakeContextCurrent()
	if err := gl.Init(); err != nil {
		log.Fatal(err)
	}
	if *interval >= 0 {
		glfw.SwapInterval(*interval)
	}
	if *info {
		m := glfw.GetPrimaryMonitor()
		fmt.Println("refresh", m.GetVideoMode().RefreshRate, "mode", m.GetVideoMode().Width, m.GetVideoMode().Height)
		for _, sz := range [][2]int{{960, 540}, {600, 400}} {
			w.SetSize(sz[0], sz[1])
			for i := 0; i < 5; i++ {
				glfw.PollEvents()
				w.SwapBuffers()
				time.Sleep(20 * time.Millisecond)
			}
			ww, wh := w.GetSize()
			fw, fh := w.GetFramebufferSize()
			var vp [4]int32
			gl.GetIntegerv(gl.VIEWPORT, &vp[0])
			gl.Disable(gl.SCISSOR_TEST)
			gl.ClearColor(0, 0, 0, 1)
			gl.Clear(gl.COLOR_BUFFER_BIT)
			gl.Enable(gl.SCISSOR_TEST)
			gl.Scissor(0, 0, 10, 10)
			gl.ClearColor(1, 0, 0, 1)
			gl.Clear(gl.COLOR_BUFFER_BIT)
			fmt.Println("window", ww, wh, "framebuffer", fw, fh, "viewport", vp,
				"bottomleft", pixel(2, 2), "topleft", pixel(2, fh-3), "err", gl.GetError())
			// box centred using each size
			for _, d := range [][2]int{{fw, fh}, {ww, wh}} {
				gl.Disable(gl.SCISSOR_TEST)
				gl.ClearColor(0, 0, 0, 1)
				gl.Clear(gl.COLOR_BUFFER_BIT)
				gl.Enable(gl.SCISSOR_TEST)
				gl.Scissor(int32(d[0]/2-25), int32(d[1]/2-25), 50, 50)
				gl.ClearColor(1, 1, 1, 1)
				gl.Clear(gl.COLOR_BUFFER_BIT)
				fmt.Println("  centred using", d, "-> centre pixel", pixel(fw/2, fh/2))
			}
		}
		return
	}
	var dts []float64
	start := time.Now()
	last := start
	for !w.ShouldClose() && time.Since(start).Seconds() < *secs {
		gl.ClearColor(0.08, 0.09, 0.14, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)
		time.Sleep(time.Duration(*sleep) * time.Millisecond)
		w.SwapBuffers()
		glfw.PollEvents()
		now := time.Now()
		dts = append(dts, now.Sub(last).Seconds())
		last = now
	}
	s := append([]float64(nil), dts...)
	sort.Float64s(s)
	n := len(s)
	mean := last.Sub(start).Seconds() / float64(n)
	fmt.Printf("visible=%v interval=%d sleep=%d frames=%d mean=%.3fms med=%.3f p1=%.3f p99=%.3f max=%.3f first=%.3f\n",
		*visible, *interval, *sleep, n, mean*1000, s[n/2]*1000, s[n/100]*1000, s[n*99/100]*1000, s[n-1]*1000, dts[0]*1000)
	if *out != "" {
		b, _ := json.Marshal(dts)
		os.WriteFile(*out, b, 0o644)
	}
}
