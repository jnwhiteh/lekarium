// Package window opens every reference program's window so that it never takes focus.
package window

import (
	"fmt"
	"runtime"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

func init() { runtime.LockOSThread() }

// Open returns a window with a current GL 3.3 core context. With visible false
// (the normal case) it is never shown. Call glfw.Terminate when done.
func Open(w, h int, visible bool) (*glfw.Window, error) {
	glfw.InitHint(glfw.CocoaMenubar, glfw.False)
	if err := glfw.Init(); err != nil {
		return nil, err
	}
	glfw.WindowHint(glfw.ContextVersionMajor, 3)
	glfw.WindowHint(glfw.ContextVersionMinor, 3)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)
	glfw.WindowHint(glfw.Focused, glfw.False)
	glfw.WindowHint(glfw.FocusOnShow, glfw.False)
	v := glfw.False
	if visible {
		v = glfw.True
	}
	glfw.WindowHint(glfw.Visible, v)
	win, err := glfw.CreateWindow(w, h, "reference", nil, nil)
	if err != nil {
		glfw.Terminate()
		return nil, err
	}
	win.MakeContextCurrent()
	if err := gl.Init(); err != nil {
		glfw.Terminate()
		return nil, err
	}
	return win, nil
}

// Offscreen makes and binds a w by h framebuffer and sets the viewport to it.
func Offscreen(w, h int) error {
	var fbo, rb uint32
	gl.GenFramebuffers(1, &fbo)
	gl.BindFramebuffer(gl.FRAMEBUFFER, fbo)
	gl.GenRenderbuffers(1, &rb)
	gl.BindRenderbuffer(gl.RENDERBUFFER, rb)
	gl.RenderbufferStorage(gl.RENDERBUFFER, gl.RGBA8, int32(w), int32(h))
	gl.FramebufferRenderbuffer(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.RENDERBUFFER, rb)
	if s := gl.CheckFramebufferStatus(gl.FRAMEBUFFER); s != gl.FRAMEBUFFER_COMPLETE {
		return fmt.Errorf("framebuffer status %#x", s)
	}
	gl.Viewport(0, 0, int32(w), int32(h))
	return nil
}
