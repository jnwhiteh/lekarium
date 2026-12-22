// T2/T3: make one mistake at a time and see what the machine says.
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"

	"lekarium/reference/probes/ch02/glx"
	"lekarium/reference/window"
)

const W, H = 960, 540

const vsrc = `#version 330 core
layout(location=0) in vec2 p;
layout(location=1) in vec3 c;
uniform vec2 scale;
out vec3 col;
void main(){ col = c; gl_Position = vec4(p*scale, 0, 1); }`

const fsrc = `#version 330 core
in vec3 col;
out vec4 o;
void main(){ o = vec4(col, 1); }`

type opts struct {
	vs, fs                 string
	noVAO, noEn0, noEn1    bool
	stride                 int32
	off                    uintptr
	sizeIsLen, noUse, f64  bool
	uni                    string // uniform name looked up
	noSet, setEarly, set1f bool
	count                  int32
	noBuf                  bool
}

func run(name string, mod func(*opts)) {
	o := opts{vs: vsrc, fs: fsrc, stride: 20, off: 8, uni: "scale", count: 3}
	mod(&o)
	glx.Errors()
	gl.UseProgram(0)
	gl.BindVertexArray(0)
	gl.BindBuffer(gl.ARRAY_BUFFER, 0)
	// generic (disabled) attribute values are context state: restore defaults
	v, vok, vlog := glx.Compile(gl.VERTEX_SHADER, o.vs)
	f, fok, flog := glx.Compile(gl.FRAGMENT_SHADER, o.fs)
	p, pok, plog := glx.Link(v, f)
	e := []string{"build=" + glx.Errors()}
	var vao, vbo uint32
	if !o.noVAO {
		gl.GenVertexArrays(1, &vao)
		gl.BindVertexArray(vao)
	}
	gl.GenBuffers(1, &vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	data := []float32{-.8, -.8, 1, 0, 0, .8, -.8, 0, 1, 0, 0, .8, 0, 0, 1}
	size := len(data) * 4
	if o.sizeIsLen {
		size = len(data)
	}
	if o.f64 {
		d := make([]float64, len(data))
		for i, x := range data {
			d[i] = float64(x)
		}
		gl.BufferData(gl.ARRAY_BUFFER, len(d)*4, gl.Ptr(d), gl.STATIC_DRAW)
	} else {
		gl.BufferData(gl.ARRAY_BUFFER, size, gl.Ptr(data), gl.STATIC_DRAW)
	}
	if o.noBuf {
		gl.BindBuffer(gl.ARRAY_BUFFER, 0)
	}
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, o.stride, 0)
	gl.VertexAttribPointerWithOffset(1, 3, gl.FLOAT, false, o.stride, o.off)
	if !o.noEn0 {
		gl.EnableVertexAttribArray(0)
	}
	if !o.noEn1 {
		gl.EnableVertexAttribArray(1)
	}
	e = append(e, "vertexsetup="+glx.Errors())
	loc := gl.GetUniformLocation(p, gl.Str(o.uni+"\x00"))
	e = append(e, fmt.Sprintf("loc(%s)=%d:%s", o.uni, loc, glx.Errors()))
	set := func() {
		if o.set1f {
			gl.Uniform1f(loc, 1)
		} else if !o.noSet {
			gl.Uniform2f(loc, 1, 1)
		}
	}
	if o.setEarly {
		set()
		e = append(e, "earlyset="+glx.Errors())
	}
	if !o.noUse {
		gl.UseProgram(p)
		e = append(e, "use="+glx.Errors())
	}
	if !o.setEarly {
		set()
		e = append(e, "set="+glx.Errors())
	}
	gl.ClearColor(.2, .2, .2, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	gl.DrawArrays(gl.TRIANGLES, 0, o.count)
	e = append(e, "draw="+glx.Errors())
	px := glx.Pixels(W, H)
	lit, minx, miny, maxx, maxy := 0, W, H, -1, -1
	var sum [3]float64
	for i := 0; i < len(px); i += 4 {
		if px[i] == 51 && px[i+1] == 51 && px[i+2] == 51 {
			continue
		}
		x, y := i/4%W, i/4/W
		lit++
		minx, miny, maxx, maxy = min(minx, x), min(miny, y), max(maxx, x), max(maxy, y)
		for k := range sum {
			sum[k] += float64(px[i+k])
		}
	}
	mean := ""
	if lit > 0 {
		mean = fmt.Sprintf("bbox x%d..%d y%d..%d meanRGB %.0f,%.0f,%.0f", minx, maxx, miny, maxy, sum[0]/float64(lit), sum[1]/float64(lit), sum[2]/float64(lit))
	}
	fmt.Printf("## %s\n  compile v=%v f=%v link=%v\n", name, vok, fok, pok)
	for _, l := range []string{vlog, flog, plog} {
		if l != "" {
			fmt.Println("  log:", strings.ReplaceAll(l, "\n", " | "))
		}
	}
	fmt.Println("  ", strings.Join(e, "  "))
	fmt.Println("   lit", lit, mean)
}

func main() {
	if _, err := window.Open(W, H, false); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	if err := window.Offscreen(W, H); err != nil {
		log.Fatal(err)
	}
	var n int32
	gl.GetIntegerv(gl.NUM_EXTENSIONS, &n)
	dbg := false
	for i := int32(0); i < n; i++ {
		s := gl.GoStr(gl.GetStringi(gl.EXTENSIONS, uint32(i)))
		if strings.Contains(s, "debug") {
			fmt.Println("extension", s)
			dbg = true
		}
	}
	fmt.Println("debug extension present:", dbg, "| errors at start:", glx.Errors())

	run("baseline", func(o *opts) {})
	run("vertex syntax error", func(o *opts) { o.vs = strings.Replace(vsrc, "col = c;", "col = c", 1) })
	run("fragment syntax error", func(o *opts) { o.fs = strings.Replace(fsrc, "1); }", "1) }", 1) })
	run("no #version", func(o *opts) { o.vs = strings.Replace(vsrc, "#version 330 core\n", "", 1) })
	run("gl_FragColor in core", func(o *opts) { o.fs = "#version 330 core\nin vec3 col;\nvoid main(){ gl_FragColor = vec4(col,1); }" })
	run("varying name mismatch", func(o *opts) { o.fs = strings.ReplaceAll(fsrc, "col", "colour") })
	run("varying type mismatch", func(o *opts) {
		o.fs = strings.Replace(strings.Replace(fsrc, "in vec3 col", "in vec2 col", 1), "vec4(col, 1)", "vec4(col, 0, 1)", 1)
	})
	run("gl_Position never written", func(o *opts) {
		o.vs = strings.Replace(vsrc, "gl_Position = vec4(p*scale, 0, 1);", "vec2 unused = p*scale;", 1)
	})
	run("no VAO", func(o *opts) { o.noVAO = true })
	run("position attribute not enabled", func(o *opts) { o.noEn0 = true })
	run("colour attribute not enabled", func(o *opts) { o.noEn1 = true })
	for _, s := range []int32{0, 5, 8, 16, 24, 40} {
		run(fmt.Sprintf("stride %d (right: 20)", s), func(o *opts) { o.stride = s })
	}
	run("offset 2 (right: 8)", func(o *opts) { o.off = 2 })
	run("BufferData size = len not len*4", func(o *opts) { o.sizeIsLen = true })
	run("[]float64 data", func(o *opts) { o.f64 = true })
	run("no ARRAY_BUFFER bound at VertexAttribPointer", func(o *opts) { o.noBuf = true })
	run("count = number of floats", func(o *opts) { o.count = 15 })
	run("uniform never set", func(o *opts) { o.noSet = true })
	run("wrong uniform name", func(o *opts) { o.uni = "scael" })
	run("uniform set before UseProgram", func(o *opts) { o.setEarly = true })
	run("Uniform1f on a vec2", func(o *opts) { o.set1f = true })
	run("never UseProgram", func(o *opts) { o.noUse, o.setEarly = true, true })

	fmt.Println("## T3: unused uniform and attribute")
	v, _, vl := glx.Compile(gl.VERTEX_SHADER, "#version 330 core\nlayout(location=0) in vec2 p; in vec2 spare; uniform float angle; uniform vec2 used; out vec3 col; void main(){col=vec3(1); gl_Position=vec4(p*used,0,1);}")
	f, _, fl := glx.Compile(gl.FRAGMENT_SHADER, fsrc)
	p, ok, pl := glx.Link(v, f)
	var nu, na int32
	gl.GetProgramiv(p, gl.ACTIVE_UNIFORMS, &nu)
	gl.GetProgramiv(p, gl.ACTIVE_ATTRIBUTES, &na)
	gl.UseProgram(p)
	fmt.Printf("  link=%v logs=%q %q %q activeUniforms=%d activeAttribs=%d errors=%s\n", ok, vl, fl, pl, nu, na, glx.Errors())
	for _, n := range []string{"used", "angle", "angel"} {
		loc := gl.GetUniformLocation(p, gl.Str(n+"\x00"))
		a := glx.Errors()
		gl.Uniform1f(loc, 1.5)
		fmt.Printf("  %-6s location=%d lookup errors=%s set errors=%s\n", n, loc, a, glx.Errors())
	}
	loc := gl.GetAttribLocation(p, gl.Str("spare\x00"))
	a := glx.Errors()
	gl.EnableVertexAttribArray(uint32(loc))
	fmt.Printf("  unused attrib location=%d lookup errors=%s; enable errors=%s\n", loc, a, glx.Errors())
}
