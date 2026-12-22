// Command cursor reports the window, framebuffer and monitor sizes of a hidden
// window, and whether the cursor position it reads has fractions. It never moves
// the pointer and does not print positions.
package main

import (
	"fmt"
	"log"
	"math"
	"time"

	"lekarium/reference/window"

	"github.com/go-gl/glfw/v3.3/glfw"
)

func main() {
	win, err := window.Open(960, 540, false)
	if err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	ww, wh := win.GetSize()
	fw, fh := win.GetFramebufferSize()
	sx, sy := win.GetContentScale()
	m := glfw.GetPrimaryMonitor()
	mode := m.GetVideoMode()
	msx, msy := m.GetContentScale()
	fmt.Printf("window %dx%d framebuffer %dx%d content scale %v,%v\n", ww, wh, fw, fh, sx, sy)
	fmt.Printf("monitor mode %dx%d @%d, scale %v,%v\n", mode.Width, mode.Height, mode.RefreshRate, msx, msy)

	samples, frac, changes := 0, map[float64]bool{}, 0
	var lx, ly float64
	for start := time.Now(); time.Since(start) < 4*time.Second; {
		glfw.PollEvents()
		x, y := win.GetCursorPos()
		if samples > 0 && (x != lx || y != ly) {
			changes++
		}
		lx, ly = x, y
		samples++
		for _, v := range []float64{x, y} {
			frac[math.Round((v-math.Floor(v))*1000)/1000] = true
		}
		time.Sleep(10 * time.Millisecond)
	}
	fmt.Printf("%d samples, %d changes, %d distinct fractional parts", samples, changes, len(frac))
	n := 0
	for f := range frac {
		if n < 8 {
			fmt.Printf(" %v", f)
		}
		n++
	}
	fmt.Println()
}
