// Headless solution and experiments for Chapter 5. First argument picks the run.
package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"log"
	"math/rand"
	"os"
	"runtime/pprof"
	"slices"
	"time"
	"unsafe"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"lekarium/reference/window"
)

const (
	assets = "/Users/jnwhiteh/src/lekarium/course/assets/"
	art    = "/Users/jnwhiteh/src/lekarium/reference/probes/art/out/"
	out    = "/Users/jnwhiteh/src/lekarium/reference/ch05/out/"
)

var W, H = 1920, 1080

// The single sprite program from Chapter 3.
const vsOne = `#version 330 core
layout (location = 0) in vec2 corner;
uniform vec2 at, size, screen;
out vec2 place;
void main() {
	gl_Position = vec4((at + corner * size) / screen * 2.0 - 1.0, 0.0, 1.0);
	place = vec2(corner.x, 1.0 - corner.y);
}
`

const fsOne = `#version 330 core
uniform sampler2D picture;
uniform vec4 tint;
in vec2 place;
out vec4 color;
void main() { color = texture(picture, place) * tint; }
`

// For sprites whose corners are worked out in Go.
const vsBatch = `#version 330 core
layout (location = 0) in vec2 position;
layout (location = 1) in vec2 uv;
layout (location = 2) in float unit;
layout (location = 3) in float depth;
uniform vec2 screen;
out vec2 place;
flat out int which;
void main() {
	gl_Position = vec4(position / screen * 2.0 - 1.0, depth, 1.0);
	place = uv;
	which = int(unit);
}
`

const fsBatch = `#version 330 core
uniform sampler2D pictures[4];
uniform bool cut;
in vec2 place;
flat in int which;
out vec4 color;
void main() {
	if (which == 0) color = texture(pictures[0], place);
	else if (which == 1) color = texture(pictures[1], place);
	else if (which == 2) color = texture(pictures[2], place);
	else color = texture(pictures[3], place);
	if (cut && color.a == 0.0) discard;
}
`

func compile(kind uint32, src string) uint32 {
	s := gl.CreateShader(kind)
	text, free := gl.Strs(src + "\x00")
	gl.ShaderSource(s, 1, text, nil)
	free()
	gl.CompileShader(s)
	var ok int32
	gl.GetShaderiv(s, gl.COMPILE_STATUS, &ok)
	if ok == gl.FALSE {
		var buf [1024]byte
		gl.GetShaderInfoLog(s, int32(len(buf)), nil, &buf[0])
		log.Fatal(gl.GoStr(&buf[0]))
	}
	return s
}

func link(v, f string) uint32 {
	p := gl.CreateProgram()
	gl.AttachShader(p, compile(gl.VERTEX_SHADER, v))
	gl.AttachShader(p, compile(gl.FRAGMENT_SHADER, f))
	gl.LinkProgram(p)
	var ok int32
	gl.GetProgramiv(p, gl.LINK_STATUS, &ok)
	if ok == gl.FALSE {
		log.Fatal("link")
	}
	return p
}

func load(path string) *image.RGBA {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	d := image.NewRGBA(img.Bounds())
	draw.Draw(d, d.Rect, img, img.Bounds().Min, draw.Src)
	return d
}

func upload(img *image.RGBA) uint32 {
	var t uint32
	gl.GenTextures(1, &t)
	gl.BindTexture(gl.TEXTURE_2D, t)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, int32(img.Rect.Dx()), int32(img.Rect.Dy()), 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(img.Pix))
	return t
}

// combine puts pictures side by side, each with its edge pixels repeated pad times round it.
func combine(imgs []*image.RGBA, pad int) (*image.RGBA, [][4]float32) {
	cell := 64 + 2*pad
	d := image.NewRGBA(image.Rect(0, 0, cell*len(imgs), cell))
	var uvs [][4]float32
	for i, m := range imgs {
		for y := 0; y < cell; y++ {
			for x := 0; x < cell; x++ {
				d.SetRGBA(i*cell+x, y, m.RGBAAt(min(max(x-pad, 0), 63), min(max(y-pad, 0), 63)))
			}
		}
		w, h := float32(cell*len(imgs)), float32(cell)
		uvs = append(uvs, [4]float32{float32(i*cell+pad) / w, float32(pad) / h, float32(i*cell+pad+64) / w, float32(pad+64) / h})
	}
	return d, uvs
}

type Sprite struct {
	X, Y, VX, VY float32
	Pic          int
}

var full = [4]float32{0, 0, 1, 1}

var (
	one, batch             uint32
	quadVAO, batchVAO, vbo uint32
	ebo                    uint32
	single                 [4]uint32
	atlas, atlasBare       uint32
	uvPad, uvBare          [][4]float32
	locs                   = map[string]int32{}
)

func u(n string) int32 {
	l, ok := locs[n]
	if !ok {
		l = gl.GetUniformLocation(one, gl.Str(n+"\x00"))
		locs[n] = l
	}
	return l
}

func setup(pics []string) {
	one, batch = link(vsOne, fsOne), link(vsBatch, fsBatch)
	var imgs []*image.RGBA
	for i, p := range pics {
		m := load(p)
		imgs = append(imgs, m)
		single[i] = upload(m)
	}
	a, uv := combine(imgs, 2)
	atlas, uvPad = upload(a), uv
	a, uv = combine(imgs, 0)
	atlasBare, uvBare = upload(a), uv

	corners := []float32{0, 0, 1, 0, 1, 1, 0, 1}
	var b uint32
	gl.GenVertexArrays(1, &quadVAO)
	gl.BindVertexArray(quadVAO)
	gl.GenBuffers(1, &b)
	gl.BindBuffer(gl.ARRAY_BUFFER, b)
	gl.BufferData(gl.ARRAY_BUFFER, len(corners)*4, gl.Ptr(corners), gl.STATIC_DRAW)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 8, 0)
	gl.EnableVertexAttribArray(0)

	gl.GenVertexArrays(1, &batchVAO)
	gl.BindVertexArray(batchVAO)
	gl.GenBuffers(1, &vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	for i, n := range []int32{2, 2, 1, 1} {
		offsets := []uintptr{0, 8, 16, 20}
		gl.VertexAttribPointerWithOffset(uint32(i), n, gl.FLOAT, false, 24, offsets[i])
		gl.EnableVertexAttribArray(uint32(i))
	}
	gl.GenBuffers(1, &ebo)

	gl.UseProgram(batch)
	for i := 0; i < 4; i++ {
		gl.Uniform1i(gl.GetUniformLocation(batch, gl.Str(fmt.Sprintf("pictures[%d]\x00", i))), int32(i))
	}
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA)
}

// slow draws one sprite per call, in one of several ways.
type slow struct {
	way    string
	vao    uint32
	buf    uint32
	verts  [24]float32
	inited bool
}

func (s *slow) draw(sp []Sprite, size float32) {
	switch s.way {
	case "uniforms", "uniforms-byname":
		gl.UseProgram(one)
		gl.BindVertexArray(quadVAO)
		for i := range sp {
			p := &sp[i]
			loc := u
			if s.way == "uniforms-byname" {
				loc = func(n string) int32 { return gl.GetUniformLocation(one, gl.Str(n+"\x00")) }
			}
			gl.ActiveTexture(gl.TEXTURE0)
			gl.BindTexture(gl.TEXTURE_2D, single[p.Pic])
			gl.Uniform2f(loc("at"), p.X, p.Y)
			gl.Uniform2f(loc("size"), size, size)
			gl.Uniform2f(loc("screen"), float32(W), float32(H))
			gl.Uniform4f(loc("tint"), 1, 1, 1, 1)
			gl.DrawArrays(gl.TRIANGLE_FAN, 0, 4)
		}
	default:
		// Corners in Go, sent afresh for every sprite.
		gl.UseProgram(batch)
		gl.BindVertexArray(batchVAO)
		gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
		gl.Uniform2f(gl.GetUniformLocation(batch, gl.Str("screen\x00")), float32(W), float32(H))
		if s.way == "subdata" || s.way == "orphan" {
			gl.BufferData(gl.ARRAY_BUFFER, 24*6, nil, gl.DYNAMIC_DRAW)
		}
		for i := range sp {
			p := &sp[i]
			v := appendQuad(s.verts6()[:0], p.X, p.Y, size, full, 0, 0)
			gl.ActiveTexture(gl.TEXTURE0)
			gl.BindTexture(gl.TEXTURE_2D, single[p.Pic])
			switch s.way {
			case "data-static":
				gl.BufferData(gl.ARRAY_BUFFER, len(v)*4, gl.Ptr(v), gl.STATIC_DRAW)
			case "data-dynamic":
				gl.BufferData(gl.ARRAY_BUFFER, len(v)*4, gl.Ptr(v), gl.DYNAMIC_DRAW)
			case "data-stream":
				gl.BufferData(gl.ARRAY_BUFFER, len(v)*4, gl.Ptr(v), gl.STREAM_DRAW)
			case "subdata":
				gl.BufferSubData(gl.ARRAY_BUFFER, 0, len(v)*4, gl.Ptr(v))
			case "orphan":
				gl.BufferData(gl.ARRAY_BUFFER, len(v)*4, nil, gl.STREAM_DRAW)
				gl.BufferSubData(gl.ARRAY_BUFFER, 0, len(v)*4, gl.Ptr(v))
			}
			gl.DrawArrays(gl.TRIANGLES, 0, 6)
		}
	}
}

var scratch [36]float32

func (s *slow) verts6() []float32 { return scratch[:] }

func appendQuad(v []float32, x, y, size float32, uv [4]float32, unit, depth float32) []float32 {
	x1, y1 := x+size, y+size
	return append(v,
		x, y, uv[0], uv[3], unit, depth,
		x1, y, uv[2], uv[3], unit, depth,
		x1, y1, uv[2], uv[1], unit, depth,
		x, y, uv[0], uv[3], unit, depth,
		x1, y1, uv[2], uv[1], unit, depth,
		x, y1, uv[0], uv[1], unit, depth,
	)
}

// Batch collects quads and draws them together.
type Batch struct {
	mode    string // one, break, multi, atlas, atlasbare, indexed
	max     int
	v       []float32
	tex     uint32
	draws   int
	cpuSend time.Duration
}

func (b *Batch) flush() {
	if len(b.v) == 0 {
		return
	}
	if b.mode != "multi" {
		gl.ActiveTexture(gl.TEXTURE0)
		gl.BindTexture(gl.TEXTURE_2D, b.tex)
	}
	gl.BufferData(gl.ARRAY_BUFFER, len(b.v)*4, unsafe.Pointer(&b.v[0]), gl.STREAM_DRAW)
	quads := len(b.v) / 36
	if b.mode == "indexed" {
		quads = len(b.v) / 24
		gl.DrawElements(gl.TRIANGLES, int32(quads*6), gl.UNSIGNED_INT, nil)
	} else {
		gl.DrawArrays(gl.TRIANGLES, 0, int32(quads*6))
	}
	b.draws++
	b.v = b.v[:0]
}

func (b *Batch) begin() {
	gl.UseProgram(batch)
	gl.BindVertexArray(batchVAO)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	gl.Uniform2f(gl.GetUniformLocation(batch, gl.Str("screen\x00")), float32(W), float32(H))
	b.draws = 0
	b.v = b.v[:0]
	if b.mode == "multi" {
		for i := range single {
			gl.ActiveTexture(gl.TEXTURE0 + uint32(i))
			gl.BindTexture(gl.TEXTURE_2D, single[i])
		}
	}
	if b.mode == "indexed" {
		gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, ebo)
		var size int32
		gl.GetBufferParameteriv(gl.ELEMENT_ARRAY_BUFFER, gl.BUFFER_SIZE, &size)
		if int(size) < b.max*24 {
			idx := make([]uint32, 0, b.max*6)
			for q := range uint32(b.max) {
				idx = append(idx, q*4, q*4+1, q*4+2, q*4, q*4+2, q*4+3)
			}
			gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(idx)*4, gl.Ptr(idx), gl.STATIC_DRAW)
		}
	}
}

func (b *Batch) add(x, y, size float32, pic int, depth float32) {
	var tex uint32
	uv, unit := full, float32(0)
	switch b.mode {
	case "one":
		tex = single[0]
	case "break":
		tex = single[pic]
	case "multi":
		unit = float32(pic)
	case "atlas", "indexed":
		tex, uv = atlas, uvPad[pic]
	case "atlasbare":
		tex, uv = atlasBare, uvBare[pic]
	}
	if tex != b.tex {
		b.flush()
		b.tex = tex
	}
	stride := 36
	if b.mode == "indexed" {
		stride = 24
		x1, y1 := x+size, y+size
		b.v = append(b.v,
			x, y, uv[0], uv[3], unit, depth,
			x1, y, uv[2], uv[3], unit, depth,
			x1, y1, uv[2], uv[1], unit, depth,
			x, y1, uv[0], uv[1], unit, depth)
	} else {
		b.v = appendQuad(b.v, x, y, size, uv, unit, depth)
	}
	if len(b.v) >= b.max*stride {
		b.flush()
	}
}

func (b *Batch) draw(sp []Sprite, size float32) {
	b.begin()
	for i := range sp {
		b.add(sp[i].X, sp[i].Y, size, sp[i].Pic, 0)
	}
	b.flush()
}

type drawer interface{ draw([]Sprite, float32) }

var rng = rand.New(rand.NewSource(1))

func crowd(n, pics int, size float32) []Sprite {
	s := make([]Sprite, n)
	for i := range s {
		s[i] = Sprite{rng.Float32() * (float32(W) - size), rng.Float32() * (float32(H) - size),
			rng.Float32()*200 - 100, rng.Float32()*200 - 100, rng.Intn(pics)}
	}
	return s
}

func step(s []Sprite, size float32) {
	const dt = 1.0 / 60
	for i := range s {
		p := &s[i]
		p.X += p.VX * dt
		p.Y += p.VY * dt
		if p.X < 0 || p.X > float32(W)-size {
			p.VX = -p.VX
		}
		if p.Y < 0 || p.Y > float32(H)-size {
			p.VY = -p.VY
		}
	}
}

type timing struct{ frame, cpu float64 }

var win *glfw.Window
var onScreen bool

func median(x []float64) float64 {
	slices.Sort(x)
	return x[len(x)/2]
}

// measure runs frames with at most two in flight and returns median ms per frame
// and median ms spent submitting (not waiting).
func measure(d drawer, n, pics int, size, drawn float32) timing {
	sp := crowd(n, pics, size)
	var fences [2]uintptr
	var frames, cpu []float64
	gl.Finish()
	start := time.Now()
	last := start
	for i := 0; i < 320; i++ {
		if !onScreen && fences[i%2] != 0 {
			gl.ClientWaitSync(fences[i%2], gl.SYNC_FLUSH_COMMANDS_BIT, 5e9)
			gl.DeleteSync(fences[i%2])
		}
		t := time.Now()
		gl.ClearColor(0.08, 0.09, 0.14, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)
		step(sp, size)
		d.draw(sp, drawn)
		cpu = append(cpu, time.Since(t).Seconds()*1000)
		if onScreen {
			win.SwapBuffers()
			glfw.PollEvents()
		} else {
			fences[i%2] = gl.FenceSync(gl.SYNC_GPU_COMMANDS_COMPLETE, 0)
			gl.Flush()
		}
		now := time.Now()
		frames = append(frames, now.Sub(last).Seconds()*1000)
		last = now
		if i >= 30 && time.Since(start) > 1200*time.Millisecond {
			break
		}
	}
	for _, f := range fences {
		if f != 0 {
			gl.DeleteSync(f)
		}
	}
	gl.Finish()
	skip := len(frames) / 5
	return timing{median(frames[skip:]), median(cpu[skip:])}
}

// limit doubles from 100 until a frame misses 16.7 ms, then closes in.
func limit(d drawer, pics int, size float32) int {
	lo, n := 0, 100
	for n <= 3_200_000 && measure(d, n, pics, size, size).frame <= 16.7 {
		lo, n = n, n*2
	}
	hi := n
	for i := 0; i < 5; i++ {
		m := (lo + hi) / 2
		if measure(d, m, pics, size, size).frame <= 16.7 {
			lo = m
		} else {
			hi = m
		}
	}
	return lo
}

func report(name string, d drawer, n, pics int, size, drawn float32) {
	t := measure(d, n, pics, size, drawn)
	extra := ""
	if b, ok := d.(*Batch); ok {
		extra = fmt.Sprintf(", %d draw calls", b.draws)
	}
	fmt.Printf("%-26s n=%7d pics=%d size=%3.0f drawn=%3.0f: frame %7.2f ms, submit %7.2f ms%s\n", name, n, pics, size, drawn, t.frame, t.cpu, extra)
}

func main() {
	run := os.Args[1]
	onScreen = run == "screen"
	var err error
	if onScreen {
		win, err = window.Open(480, 270, true)
	} else {
		win, err = window.Open(320, 180, false)
	}
	if err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	if onScreen {
		glfw.SwapInterval(0)
		W, H = win.GetFramebufferSize()
		gl.Viewport(0, 0, int32(W), int32(H))
	} else if err := window.Offscreen(W, H); err != nil {
		log.Fatal(err)
	}
	setup([]string{assets + "ghost.png", art + "flame.png", art + "slime.png", art + "bat.png"})
	defer func() { fmt.Printf("gl error %#x\n", gl.GetError()) }()

	arg := func(i int) int {
		var n int
		fmt.Sscan(os.Args[i], &n)
		return n
	}
	switch run {
	case "ways": // every slow way at a fixed small count
		for _, w := range []string{"uniforms", "uniforms-byname", "data-static", "data-dynamic", "data-stream", "orphan", "subdata"} {
			report(w, &slow{way: w}, arg(2), 1, 32, 32)
		}
	case "limit": // limit <mode> <pics>
		var d drawer = &slow{way: os.Args[2]}
		switch os.Args[2] {
		case "one", "break", "multi", "atlas", "indexed":
			d = &Batch{mode: os.Args[2], max: 10000}
		}
		n := limit(d, arg(3), 32)
		report(os.Args[2]+" limit", d, n, arg(3), 32, 32)
	case "pixel": // pixel <way> <n>
		d := &slow{way: os.Args[2]}
		report(os.Args[2], d, arg(3), 1, 32, 32)
		report(os.Args[2]+" 1px", d, arg(3), 1, 32, 1)
	case "batch": // the batch ways, one and four pictures, at 100000
		for _, m := range []string{"one", "break", "multi", "atlas", "indexed"} {
			pics := 4
			if m == "one" {
				pics = 1
			}
			report(m, &Batch{mode: m, max: 10000}, 100000, pics, 32, 32)
			report(m+" 1px", &Batch{mode: m, max: 10000}, 100000, pics, 32, 1)
		}
		report("break, 1 picture", &Batch{mode: "break", max: 10000}, 100000, 1, 32, 32)
		report("break, 4 pictures", &Batch{mode: "break", max: 10000}, 100000, 4, 32, 32)
	case "caps": // how much in one go
		for _, c := range []int{1, 10, 100, 1000, 10000, 100000} {
			report(fmt.Sprintf("atlas cap %d", c), &Batch{mode: "atlas", max: c}, 100000, 4, 32, 32)
		}
	case "sizes": // sizes <n> <mode>
		var d drawer = &slow{way: os.Args[3]}
		if os.Args[3] == "atlas" || os.Args[3] == "multi" {
			d = &Batch{mode: os.Args[3], max: 10000}
		}
		for _, s := range []float32{32, 64, 128} {
			report(os.Args[3], d, arg(2), 4, s, s)
			report(os.Args[3]+" 1px", d, arg(2), 4, s, 1)
		}
	case "screen": // screen <slow n> <fast n>
		fmt.Printf("framebuffer %dx%d, focused %d, visible %d\n", W, H, win.GetAttrib(glfw.Focused), win.GetAttrib(glfw.Visible))
		report("screen empty", &Batch{mode: "atlas", max: 10000}, 1, 4, 32, 32)
		report("screen uniforms", &slow{way: "uniforms"}, arg(2), 1, 32, 32)
		report("screen atlas", &Batch{mode: "atlas", max: 10000}, arg(3), 4, 32, 32)
	case "profile": // profile <way> <n> <file>
		f, err := os.Create(os.Args[4])
		if err != nil {
			log.Fatal(err)
		}
		pprof.StartCPUProfile(f)
		d := &slow{way: os.Args[2]}
		for range 4 {
			report(os.Args[2], d, arg(3), 1, 32, 32)
		}
		pprof.StopCPUProfile()
		// Cheap calls, to price the crossing from Go into C.
		for range 2 {
			const k = 5_000_000
			t := time.Now()
			for range k {
				gl.GetError()
			}
			fmt.Printf("gl.GetError: %.1f ns each\n", float64(time.Since(t).Nanoseconds())/k)
			gl.UseProgram(one)
			l := u("size")
			t = time.Now()
			for i := range k {
				gl.Uniform2f(l, float32(i&31), 32)
			}
			fmt.Printf("gl.Uniform2f: %.1f ns each\n", float64(time.Since(t).Nanoseconds())/k)
		}
	case "scene":
		scene()
	case "keys":
		keys()
	case "scene7":
		scene7()
	case "tiles":
		tiles()
	}
}

func grab(r image.Rectangle) *image.NRGBA {
	pix := make([]byte, W*H*4)
	gl.ReadPixels(0, 0, int32(W), int32(H), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(pix))
	img := image.NewNRGBA(image.Rect(0, 0, W, H))
	for y := 0; y < H; y++ {
		copy(img.Pix[(H-1-y)*img.Stride:], pix[y*W*4:(y+1)*W*4])
	}
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	return img.SubImage(image.Rect(r.Min.X, H-r.Max.Y, r.Max.X, H-r.Min.Y)).(*image.NRGBA)
}

func save(name string, img image.Image) {
	f, err := os.Create(out + name + ".png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}

func diff(a, b *image.NRGBA) (worst, count int) {
	for y := a.Rect.Min.Y; y < a.Rect.Max.Y; y++ {
		for x := a.Rect.Min.X; x < a.Rect.Max.X; x++ {
			p, q := a.NRGBAAt(x, y), b.NRGBAAt(x, y)
			d := max(int(p.R)-int(q.R), int(q.R)-int(p.R), int(p.G)-int(q.G), int(q.G)-int(p.G), int(p.B)-int(q.B), int(q.B)-int(p.B))
			worst = max(worst, d)
			if d > 16 {
				count++
			}
		}
	}
	return
}

// scene draws eight half-overlapping sprites, rightly and in two wrong ways.
func scene() {
	const size = 256
	area := image.Rect(64, 300, 64+128*7+size, 300+size)
	xs := func(i int) float32 { return float32(64 + 128*i) }
	render := func(way string) *image.NRGBA {
		gl.ClearColor(0.08, 0.09, 0.14, 1)
		gl.ClearDepth(1)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
		if way == "slow" {
			sp := make([]Sprite, 8)
			for i := range sp {
				sp[i] = Sprite{X: xs(i), Y: 300, Pic: i % 4}
			}
			(&slow{way: "uniforms"}).draw(sp, size)
			return grab(area)
		}
		mode := "atlas"
		b := &Batch{mode: mode, max: 100}
		b.begin()
		if way == "atlas" {
			for i := range 8 {
				b.add(xs(i), 300, size, i%4, 0)
			}
		} else {
			for p := range 4 {
				for i := p; i < 8; i += 4 {
					b.add(xs(i), 300, size, p, -float32(i)/10)
				}
			}
		}
		b.flush()
		return grab(area)
	}
	want := render("slow")
	save("scene-right", want)
	w, n := diff(want, render("atlas"))
	fmt.Printf("atlas batch vs one at a time: worst %d, pixels >16: %d\n", w, n)
	g := render("grouped")
	save("scene-grouped", g)
	w, n = diff(want, g)
	fmt.Printf("grouped by picture: worst %d, pixels >16: %d\n", w, n)
	var rb uint32
	gl.GenRenderbuffers(1, &rb)
	gl.BindRenderbuffer(gl.RENDERBUFFER, rb)
	gl.RenderbufferStorage(gl.RENDERBUFFER, gl.DEPTH_COMPONENT24, int32(W), int32(H))
	gl.FramebufferRenderbuffer(gl.FRAMEBUFFER, gl.DEPTH_ATTACHMENT, gl.RENDERBUFFER, rb)
	gl.Enable(gl.DEPTH_TEST)
	gl.UseProgram(batch)
	for _, cut := range []int32{0, 1} {
		gl.Uniform1i(gl.GetUniformLocation(batch, gl.Str("cut\x00")), cut)
		g = render("grouped")
		save(fmt.Sprintf("scene-depth-cut%d", cut), g)
		w, n = diff(want, g)
		fmt.Printf("grouped with depth test (discard clear pixels %d): worst %d, pixels >16: %d\n", cut, w, n)
	}
}

// tiles looks for colour from a neighbour at the edges of enlarged tiles.
func tiles() {
	names := []string{art + "tile_red.png", art + "tile_green.png", art + "tile_blue.png", art + "tile_yellow.png"}
	var imgs []*image.RGBA
	for i, p := range names {
		m := load(p)
		imgs = append(imgs, m)
		single[i] = upload(m)
		fmt.Printf("tile %d corner %v\n", i, m.RGBAAt(0, 0))
	}
	a, uv := combine(imgs, 2)
	atlas, uvPad = upload(a), uv
	a, uv = combine(imgs, 0)
	atlasBare, uvBare = upload(a), uv
	// Each tile drawn alone from its own texture is the truth.
	for _, size := range []float32{32, 64, 128, 256, 512} {
		for _, mode := range []string{"atlasbare", "atlas", "multi"} {
			worst, frames, most := 0, 0, 0
			for f := 0; f < 40; f++ {
				x := 100 + float32(f)*0.05
				area := image.Rect(96, 96, 96+4*int(size+16), 96+int(size)+16)
				shot := func(m string) *image.NRGBA {
					gl.ClearColor(0, 0, 0, 1)
					gl.Clear(gl.COLOR_BUFFER_BIT)
					b := &Batch{mode: m, max: 100}
					b.begin()
					for i := range 4 {
						b.add(x+float32(i)*(size+8), 100+float32(f)*0.05, size, i, 0)
					}
					b.flush()
					return grab(area)
				}
				got := shot(mode)
				w, n := diff(shot("break"), got)
				worst, most = max(worst, w), max(most, n)
				if w > 16 {
					frames++
				}
				if f == 0 && size == 256 && mode == "atlasbare" {
					save("tiles-bare", got)
				}
			}
			fmt.Printf("size %3.0f %-9s: worst %3d, frames with a fault %2d/40, most pixels wrong %d\n", size, mode, worst, frames, most)
		}
	}
}
