// Command draw times text drawn one rectangle per character, several ways, and
// (with -wrong) saves pictures of text whose texture region is slightly wrong.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"log"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"time"
	"unsafe"

	"lekarium/reference/window"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

const (
	W, H           = 1920, 1080
	cellW, cellH   = 20, 32
	atlasW, atlasH = 16 * cellW, 6 * cellH
	advance        = 16
)

var ways = []string{"bindonce", "selfcontained", "lookup", "bufferdata", "buffersubdata"}

var (
	uniProg, batProg, fontTex, spriteTex uint32
	uniVAO, rectVAO, rectVBO             uint32
	batVAO, batVBO                       uint32
	uPos, uSize, uUV, uUVSize            int32
	verts                                []float32
)

func compile(vs, fs string) uint32 {
	p := gl.CreateProgram()
	for i, src := range []string{vs, fs} {
		kind := uint32(gl.VERTEX_SHADER)
		if i == 1 {
			kind = gl.FRAGMENT_SHADER
		}
		s := gl.CreateShader(kind)
		c, free := gl.Strs("#version 330 core\n" + src + "\x00")
		gl.ShaderSource(s, 1, c, nil)
		free()
		gl.CompileShader(s)
		var ok int32
		gl.GetShaderiv(s, gl.COMPILE_STATUS, &ok)
		if ok == 0 {
			b := strings.Repeat("\x00", 4096)
			gl.GetShaderInfoLog(s, 4096, nil, gl.Str(b))
			log.Fatal(b)
		}
		gl.AttachShader(p, s)
	}
	gl.LinkProgram(p)
	var ok int32
	gl.GetProgramiv(p, gl.LINK_STATUS, &ok)
	if ok == 0 {
		log.Fatal("link failed")
	}
	return p
}

func texture(w, h int, px []byte) uint32 {
	var t uint32
	gl.GenTextures(1, &t)
	gl.BindTexture(gl.TEXTURE_2D, t)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, int32(w), int32(h), 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(px))
	filter(gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	return t
}

func filter(f int32) {
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, f)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, f)
}

func attribs(vao, vbo *uint32) {
	gl.GenVertexArrays(1, vao)
	gl.BindVertexArray(*vao)
	gl.GenBuffers(1, vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, *vbo)
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 16, 0)
	gl.EnableVertexAttribArray(1)
	gl.VertexAttribPointerWithOffset(1, 2, gl.FLOAT, false, 16, 8)
}

func setup() {
	f, err := os.Open("../atlas/out/font.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	pre := image.NewRGBA(im.Bounds())
	draw.Draw(pre, pre.Bounds(), im, image.Point{}, draw.Src)
	fontTex = texture(atlasW, atlasH, pre.Pix)

	disc := make([]byte, 32*32*4)
	for y := range 32 {
		for x := range 32 {
			dx, dy := float64(x)-15.5, float64(y)-15.5
			a := max(0, min(1, (225-dx*dx-dy*dy)/60))
			copy(disc[(y*32+x)*4:], []byte{byte(200 * a), byte(90 * a), byte(60 * a), byte(255 * a)})
		}
	}
	spriteTex = texture(32, 32, disc)

	fs := `in vec2 uv; uniform sampler2D tex; out vec4 c; void main(){ c = texture(tex, uv); }`
	// a = unit corner, (0,0) bottom left; image row 0 is at t=0
	uniProg = compile(`layout(location=0) in vec2 a; uniform vec2 pos, size, uvPos, uvSize; out vec2 uv;
void main(){ uv = uvPos + vec2(a.x, 1.0-a.y)*uvSize; gl_Position = vec4((pos + a*size)/vec2(960,540)-1.0, 0, 1); }`, fs)
	batProg = compile(`layout(location=0) in vec2 p; layout(location=1) in vec2 t; out vec2 uv;
void main(){ uv=t; gl_Position = vec4(p/vec2(960,540)-1.0, 0, 1); }`, fs)
	loc := func(n string) int32 { return gl.GetUniformLocation(uniProg, gl.Str(n+"\x00")) }
	uPos, uSize, uUV, uUVSize = loc("pos"), loc("size"), loc("uvPos"), loc("uvSize")

	quadv := []float32{0, 0, 1, 0, 1, 1, 0, 0, 1, 1, 0, 1}
	var vbo uint32
	gl.GenVertexArrays(1, &uniVAO)
	gl.BindVertexArray(uniVAO)
	gl.GenBuffers(1, &vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(quadv)*4, gl.Ptr(quadv), gl.STATIC_DRAW)
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 8, 0)

	attribs(&rectVAO, &rectVBO)
	gl.BufferData(gl.ARRAY_BUFFER, 96, nil, gl.DYNAMIC_DRAW)
	attribs(&batVAO, &batVBO)

	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA)
}

func quad(v []float32, x, y, w, h, u0, vTop, u1, vBot float32) []float32 {
	return append(v,
		x, y, u0, vBot, x+w, y, u1, vBot, x+w, y+h, u1, vTop,
		x, y, u0, vBot, x+w, y+h, u1, vTop, x, y+h, u0, vTop)
}

// region is the texture rectangle of c.
func region(c byte) (u, v float32) {
	i := int(c) - 32
	return float32(i%16*cellW) / atlasW, float32(i/16*cellH) / atlasH
}

const du, dv = float32(cellW) / atlasW, float32(cellH) / atlasH

func text(way string, n int) {
	if n == 0 {
		return
	}
	switch way {
	case "bindonce":
		gl.UseProgram(uniProg)
		gl.BindVertexArray(uniVAO)
		gl.BindTexture(gl.TEXTURE_2D, fontTex)
	case "bufferdata", "buffersubdata":
		gl.UseProgram(batProg)
		gl.BindVertexArray(rectVAO)
		gl.BindBuffer(gl.ARRAY_BUFFER, rectVBO)
		gl.BindTexture(gl.TEXTURE_2D, fontTex)
	}
	var buf [24]float32
	for i := range n {
		x, y := float32(8+i%100*advance), float32(H-40-i/100*cellH)
		u, v := region(byte(33 + (i*7)%94)) // never the space
		switch way {
		case "selfcontained", "lookup":
			gl.UseProgram(uniProg)
			gl.ActiveTexture(gl.TEXTURE0)
			gl.BindTexture(gl.TEXTURE_2D, fontTex)
			p, s, a, b := uPos, uSize, uUV, uUVSize
			if way == "lookup" {
				p = gl.GetUniformLocation(uniProg, gl.Str("pos\x00"))
				s = gl.GetUniformLocation(uniProg, gl.Str("size\x00"))
				a = gl.GetUniformLocation(uniProg, gl.Str("uvPos\x00"))
				b = gl.GetUniformLocation(uniProg, gl.Str("uvSize\x00"))
			}
			gl.Uniform2f(p, x, y)
			gl.Uniform2f(s, cellW, cellH)
			gl.Uniform2f(a, u, v)
			gl.Uniform2f(b, du, dv)
			gl.BindVertexArray(uniVAO)
		case "bindonce":
			gl.Uniform2f(uPos, x, y)
			gl.Uniform2f(uSize, cellW, cellH)
			gl.Uniform2f(uUV, u, v)
			gl.Uniform2f(uUVSize, du, dv)
		case "bufferdata":
			quad(buf[:0], x, y, cellW, cellH, u, v, u+du, v+dv)
			gl.BufferData(gl.ARRAY_BUFFER, 96, unsafe.Pointer(&buf[0]), gl.DYNAMIC_DRAW)
		case "buffersubdata":
			quad(buf[:0], x, y, cellW, cellH, u, v, u+du, v+dv)
			gl.BufferSubData(gl.ARRAY_BUFFER, 0, 96, unsafe.Pointer(&buf[0]))
		}
		gl.DrawArrays(gl.TRIANGLES, 0, 6)
	}
}

type pt struct{ x, y float32 }

var crowd []pt

// scene draws what else is in the frame.
func scene(name string) {
	gl.ClearColor(0.1, 0.1, 0.12, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	switch name {
	case "empty":
	case "batched100k":
		verts = verts[:0]
		for _, p := range crowd[:100000] {
			verts = quad(verts, p.x, p.y, 32, 32, 0, 0, 1, 1)
		}
		gl.UseProgram(batProg)
		gl.BindVertexArray(batVAO)
		gl.BindBuffer(gl.ARRAY_BUFFER, batVBO)
		gl.BindTexture(gl.TEXTURE_2D, spriteTex)
		gl.BufferData(gl.ARRAY_BUFFER, len(verts)*4, unsafe.Pointer(&verts[0]), gl.STREAM_DRAW)
		gl.DrawArrays(gl.TRIANGLES, 0, int32(len(verts)/4))
	case "single10k":
		gl.UseProgram(uniProg)
		gl.BindVertexArray(uniVAO)
		gl.BindTexture(gl.TEXTURE_2D, spriteTex)
		gl.Uniform2f(uUV, 0, 0)
		gl.Uniform2f(uUVSize, 1, 1)
		for _, p := range crowd[:10000] {
			gl.Uniform2f(uPos, p.x, p.y)
			gl.Uniform2f(uSize, 32, 32)
			gl.DrawArrays(gl.TRIANGLES, 0, 6)
		}
	}
}

func measure(sceneName, way string, n int, paced bool) float64 {
	one := func() { scene(sceneName); text(way, n) }
	for range 8 {
		one()
		gl.Finish()
	}
	var t []float64
	var fences []uintptr
	start := time.Now()
	last := start
	for i := 0; i < 12 || (i < 300 && time.Since(start) < 400*time.Millisecond); i++ {
		a := time.Now()
		one()
		if !paced {
			gl.Finish()
			t = append(t, float64(time.Since(a))/1e6)
			continue
		}
		fences = append(fences, gl.FenceSync(gl.SYNC_GPU_COMMANDS_COMPLETE, 0))
		gl.Flush()
		if len(fences) > 2 {
			gl.ClientWaitSync(fences[0], gl.SYNC_FLUSH_COMMANDS_BIT, 1e9)
			gl.DeleteSync(fences[0])
			fences = fences[1:]
		}
		now := time.Now()
		if i > 2 {
			t = append(t, float64(now.Sub(last))/1e6)
		}
		last = now
	}
	gl.Finish()
	for _, f := range fences {
		gl.DeleteSync(f)
	}
	if e := gl.GetError(); e != 0 {
		log.Fatalf("gl error %#x", e)
	}
	slices.Sort(t)
	return t[len(t)/2]
}

func timings(rounds int) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 100000 {
		crowd = append(crowd, pt{r.Float32() * (W - 32), r.Float32() * (H - 32)})
	}
	type key struct {
		scene, way string
		n          int
		paced      bool
	}
	res := map[key][]float64{}
	var keys []key
	for _, sc := range []string{"empty", "batched100k", "single10k"} {
		for _, paced := range []bool{false, true} {
			keys = append(keys, key{sc, "none", 0, paced})
			for _, w := range ways {
				for _, n := range []int{20, 200, 2000} {
					keys = append(keys, key{sc, w, n, paced})
				}
			}
		}
	}
	for round := range rounds {
		for _, k := range keys {
			res[k] = append(res[k], measure(k.scene, k.way, k.n, k.paced))
		}
		fmt.Fprintln(os.Stderr, "round", round+1)
	}
	fmt.Println("frame ms: median of rounds (lowest-highest); 'added' = minus the median frame with no text")
	for _, k := range keys {
		v := res[k]
		slices.Sort(v)
		base := slices.Clone(res[key{k.scene, "none", 0, k.paced}])
		slices.Sort(base)
		sync := "finish"
		if k.paced {
			sync = "paced"
		}
		fmt.Printf("%-12s %-6s %-14s n=%-5d %8.3f (%.3f-%.3f) added %8.3f\n",
			k.scene, sync, k.way, k.n, v[len(v)/2], v[0], v[len(v)-1], v[len(v)/2]-base[len(base)/2])
	}
}

// read returns a w by h corner of the framebuffer, top row first.
func read(w, h int) *image.NRGBA {
	raw := make([]byte, w*h*4)
	gl.ReadPixels(0, 0, int32(w), int32(h), gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(&raw[0]))
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		copy(im.Pix[y*im.Stride:(y+1)*im.Stride], raw[(h-1-y)*w*4:])
	}
	for i := 3; i < len(im.Pix); i += 4 {
		im.Pix[i] = 255
	}
	return im
}

func wrong() {
	const s = "FPS: 60  Hello, World! jgy_|MWQ"
	const pw, ph = 16*len(s) + 16, 48
	type variant struct {
		name string
		uv   func(c byte) (u0, vTop, u1, vBot float32)
	}
	shift := func(tx, ty float32) func(byte) (float32, float32, float32, float32) {
		return func(c byte) (float32, float32, float32, float32) {
			u, v := region(c)
			u, v = u+tx/atlasW, v+ty/atlasH
			return u, v, u + du, v + dv
		}
	}
	vs := []variant{
		{"correct", shift(0, 0)},
		{"half_texel_x", shift(.5, 0)},
		{"half_texel_y", shift(0, .5)},
		{"half_texel_both", shift(.5, .5)},
		{"row_plus_one", shift(0, cellH)},
		{"row_minus_one", shift(0, -cellH)},
		{"rows_from_wrong_end", func(c byte) (float32, float32, float32, float32) {
			u, v := region(c)
			v = 1 - dv - v
			return u, v, u + du, v + dv
		}},
		{"v_measured_from_bottom", func(c byte) (float32, float32, float32, float32) {
			u, v := region(c)
			return u, 1 - v, u + du, 1 - v - dv
		}},
	}
	for _, f := range []struct {
		name string
		f    int32
	}{{"nearest", gl.NEAREST}, {"linear", gl.LINEAR}} {
		gl.BindTexture(gl.TEXTURE_2D, fontTex)
		filter(f.f)
		sheet := image.NewNRGBA(image.Rect(0, 0, pw*3, ph*3*len(vs)))
		var ref *image.NRGBA
		for n, v := range vs {
			gl.ClearColor(0.1, 0.1, 0.12, 1)
			gl.Clear(gl.COLOR_BUFFER_BIT)
			var q []float32
			for i := range len(s) {
				u0, vt, u1, vb := v.uv(s[i])
				q = quad(q, float32(8+i*advance), 8, cellW, cellH, u0, vt, u1, vb)
			}
			gl.UseProgram(batProg)
			gl.BindVertexArray(batVAO)
			gl.BindBuffer(gl.ARRAY_BUFFER, batVBO)
			gl.BindTexture(gl.TEXTURE_2D, fontTex)
			gl.BufferData(gl.ARRAY_BUFFER, len(q)*4, unsafe.Pointer(&q[0]), gl.STREAM_DRAW)
			gl.DrawArrays(gl.TRIANGLES, 0, int32(len(q)/4))
			im := read(pw, ph)
			if ref == nil {
				ref = im
			}
			diff, worst := 0, 0
			for i := 0; i < len(im.Pix); i += 4 {
				d := int(im.Pix[i]) - int(ref.Pix[i])
				d = max(d, -d)
				worst = max(worst, d)
				if d > 8 {
					diff++
				}
			}
			fmt.Printf("%-7s %-24s pixels differing %5d, worst %3d\n", f.name, v.name, diff, worst)
			for y := range ph * 3 {
				for x := range pw * 3 {
					sheet.SetNRGBA(x, n*ph*3+y, im.NRGBAAt(x/3, y/3))
				}
			}
		}
		out, err := os.Create("out/wrong_" + f.name + "_3x.png")
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(out, sheet); err != nil {
			log.Fatal(err)
		}
		out.Close()
	}
}

func main() {
	w := flag.Bool("wrong", false, "save wrong-region pictures instead of timing")
	rounds := flag.Int("rounds", 5, "timing rounds")
	flag.Parse()
	if _, err := window.Open(64, 64, false); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	if err := window.Offscreen(W, H); err != nil {
		log.Fatal(err)
	}
	setup()
	if err := os.MkdirAll("out", 0o755); err != nil {
		log.Fatal(err)
	}
	if *w {
		wrong()
		return
	}
	timings(*rounds)
}
