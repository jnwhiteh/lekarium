// Does the viewport follow a window resize without being told? (hidden window)
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"

	"lekarium/reference/window"
)

func main() {
	win, err := window.Open(960, 540, false)
	if err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	show := func(label string) {
		var vp [4]int32
		gl.GetIntegerv(gl.VIEWPORT, &vp[0])
		ww, wh := win.GetSize()
		fw, fh := win.GetFramebufferSize()
		fmt.Printf("%-14s window %dx%d framebuffer %dx%d viewport %v\n", label, ww, wh, fw, fh, vp)
	}
	show("start")
	for i, s := range [][2]int{{600, 800}, {1200, 400}, {960, 540}, {700, 700}} {
		if i == 2 {
			fw, fh := win.GetFramebufferSize()
			_, _ = fw, fh
			gl.Viewport(10, 20, 100, 50)
			show("explicit call")
		}
		win.SetSize(s[0], s[1])
		for i := 0; i < 20; i++ {
			gl.Clear(gl.COLOR_BUFFER_BIT)
			win.SwapBuffers()
			glfw.PollEvents()
			time.Sleep(10 * time.Millisecond)
		}
		show("after resize")
	}
}
