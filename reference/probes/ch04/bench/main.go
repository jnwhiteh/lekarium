// Command bench times several ways of drawing many sprites into an offscreen
// framebuffer. One invocation measures one mode, at one count or by searching
// for the count that fills a time budget.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"runtime/pprof"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"lekarium/reference/window"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

var (
	mode    = flag.String("mode", "uni", "uni self lookup perbuf perdata uni4 check4 batch batchsub batchgrow flush4 range4 atlas sorted4 units4")
	count   = flag.Int("n", 10000, "sprites")
	size    = flag.Float64("size", 32, "sprite side in framebuffer pixels")
	sync_   = flag.String("sync", "finish", "finish: glFinish every frame; pipe: fences, two frames in flight")
	find    = flag.Float64("find", 0, "search for the count whose median frame is this many ms")
	discard = flag.Bool("discard", false, "enable rasterizer discard")
	prof    = flag.String("prof", "", "write a CPU profile")
	check   = flag.String("check", "", "draw three frames and compare the pixels with this file (written if absent)")
	maxSec  = flag.Float64("sec", 1.5, "measuring time per count")
)

const W, H = 1920, 1080

type sprite struct {
	x, y, dx, dy float32
	img          int
}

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

// disc returns a soft-edged premultiplied disc.
func disc(r, g, b float64) []byte {
	px := make([]byte, 32*32*4)
	for y := range 32 {
		for x := range 32 {
			a := max(0, min(1, (15-math.Hypot(float64(x)-15.5, float64(y)-15.5))/3))
			copy(px[(y*32+x)*4:], []byte{byte(r * a), byte(g * a), byte(b * a), byte(255 * a)})
		}
	}
	return px
}

func texture(w, h int, px []byte) uint32 {
	var t uint32
	gl.GenTextures(1, &t)
	gl.BindTexture(gl.TEXTURE_2D, t)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, int32(w), int32(h), 0, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(px))
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
	return t
}

var (
	tex              [4]uint32
	atlas            uint32
	uniProg, batProg uint32
	unitProg         uint32
	uniVAO, batVAO   uint32
	batVBO           uint32
	perVAO, perVBO   uint32
	perProg          uint32
	uPos, uSize      int32
	verts            []float32
	sprites          []sprite
	draws            int
	vboBytes         int
)

func setup() {
	cols := [4][3]float64{{255, 80, 60}, {80, 220, 90}, {70, 120, 255}, {240, 220, 60}}
	all := make([]byte, 128*32*4)
	for i, c := range cols {
		d := disc(c[0], c[1], c[2])
		tex[i] = texture(32, 32, d)
		for y := range 32 {
			copy(all[(y*128+i*32)*4:], d[y*128:(y+1)*128])
		}
	}
	atlas = texture(128, 32, all)

	fs := `in vec2 uv; uniform sampler2D tex; out vec4 c; void main(){ c = texture(tex, uv); }`
	uniProg = compile(`layout(location=0) in vec2 a; uniform vec2 pos; uniform vec2 size; out vec2 uv;
void main(){ uv=a; vec2 p = pos + a*size; gl_Position = vec4(p/vec2(960,540)-1.0, 0, 1); }`, fs)
	bvs := `layout(location=0) in vec2 p; layout(location=1) in vec2 t; out vec2 uv;
void main(){ uv=t; gl_Position = vec4(p/vec2(960,540)-1.0, 0, 1); }`
	batProg = compile(bvs, fs)
	perProg = batProg
	unitProg = compile(`layout(location=0) in vec2 p; layout(location=1) in vec2 t; layout(location=2) in float k; out vec2 uv; flat out int id;
void main(){ uv=t; id=int(k); gl_Position = vec4(p/vec2(960,540)-1.0, 0, 1); }`,
		`in vec2 uv; flat in int id; uniform sampler2D t0,t1,t2,t3; out vec4 c;
void main(){ if(id==0) c=texture(t0,uv); else if(id==1) c=texture(t1,uv); else if(id==2) c=texture(t2,uv); else c=texture(t3,uv); }`)
	gl.UseProgram(unitProg)
	for i := range 4 {
		gl.Uniform1i(gl.GetUniformLocation(unitProg, gl.Str(fmt.Sprintf("t%d\x00", i))), int32(i))
	}
	uPos = gl.GetUniformLocation(uniProg, gl.Str("pos\x00"))
	uSize = gl.GetUniformLocation(uniProg, gl.Str("size\x00"))

	quad := []float32{0, 0, 1, 0, 1, 1, 0, 0, 1, 1, 0, 1}
	var vbo uint32
	gl.GenVertexArrays(1, &uniVAO)
	gl.BindVertexArray(uniVAO)
	gl.GenBuffers(1, &vbo)
	gl.BindBuffer(gl.ARRAY_BUFFER, vbo)
	gl.BufferData(gl.ARRAY_BUFFER, len(quad)*4, gl.Ptr(quad), gl.STATIC_DRAW)
	gl.EnableVertexAttribArray(0)
	gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, 8, 0)

	stride := int32(16)
	if *mode == "units4" {
		stride = 20
	}
	mk := func(vao, vbo *uint32) {
		gl.GenVertexArrays(1, vao)
		gl.BindVertexArray(*vao)
		gl.GenBuffers(1, vbo)
		gl.BindBuffer(gl.ARRAY_BUFFER, *vbo)
		gl.EnableVertexAttribArray(0)
		gl.VertexAttribPointerWithOffset(0, 2, gl.FLOAT, false, stride, 0)
		gl.EnableVertexAttribArray(1)
		gl.VertexAttribPointerWithOffset(1, 2, gl.FLOAT, false, stride, 8)
		if *mode == "units4" {
			gl.EnableVertexAttribArray(2)
			gl.VertexAttribPointerWithOffset(2, 1, gl.FLOAT, false, stride, 16)
		}
	}
	mk(&perVAO, &perVBO)
	gl.BufferData(gl.ARRAY_BUFFER, 96, nil, gl.DYNAMIC_DRAW)
	mk(&batVAO, &batVBO)

	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA)
	if *discard {
		gl.Enable(gl.RASTERIZER_DISCARD)
	}
}

func makeSprites(n int) {
	r := rand.New(rand.NewPCG(1, 2))
	sprites = make([]sprite, n)
	s := float32(*size)
	for i := range sprites {
		sprites[i] = sprite{r.Float32() * (W - s), r.Float32() * (H - s), r.Float32()*2 - 1, r.Float32()*2 - 1, r.IntN(4)}
	}
	verts = make([]float32, 0, n*30)
	vboBytes = 0
}

func quad(v []float32, x, y, s, u0, u1 float32) []float32 {
	return append(v,
		x, y, u0, 0, x+s, y, u1, 0, x+s, y+s, u1, 1,
		x, y, u0, 0, x+s, y+s, u1, 1, x, y+s, u0, 1)
}

func upload(v []float32) {
	gl.BufferData(gl.ARRAY_BUFFER, len(v)*4, unsafe.Pointer(&v[0]), gl.STREAM_DRAW)
}

func frame() {
	gl.ClearColor(0.1, 0.1, 0.12, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	s := float32(*size)
	for i := range sprites {
		p := &sprites[i]
		p.x += p.dx
		p.y += p.dy
		if p.x < 0 || p.x > W-s {
			p.dx = -p.dx
		}
		if p.y < 0 || p.y > H-s {
			p.dy = -p.dy
		}
	}
	draws = 0
	switch *mode {
	case "uni", "uni4", "check4":
		gl.UseProgram(uniProg)
		gl.BindVertexArray(uniVAO)
		gl.BindTexture(gl.TEXTURE_2D, tex[0])
		bound := tex[0]
		for i := range sprites {
			p := &sprites[i]
			if *mode == "uni4" {
				gl.BindTexture(gl.TEXTURE_2D, tex[p.img])
			} else if *mode == "check4" && bound != tex[p.img] {
				bound = tex[p.img]
				gl.BindTexture(gl.TEXTURE_2D, bound)
			}
			gl.Uniform2f(uPos, p.x, p.y)
			gl.Uniform2f(uSize, s, s)
			gl.DrawArrays(gl.TRIANGLES, 0, 6)
			draws++
		}
	case "self", "lookup":
		for i := range sprites {
			p := &sprites[i]
			gl.UseProgram(uniProg)
			gl.ActiveTexture(gl.TEXTURE0)
			gl.BindTexture(gl.TEXTURE_2D, tex[0])
			pl, sl := uPos, uSize
			if *mode == "lookup" {
				pl = gl.GetUniformLocation(uniProg, gl.Str("pos\x00"))
				sl = gl.GetUniformLocation(uniProg, gl.Str("size\x00"))
			}
			gl.Uniform2f(pl, p.x, p.y)
			gl.Uniform2f(sl, s, s)
			gl.BindVertexArray(uniVAO)
			gl.DrawArrays(gl.TRIANGLES, 0, 6)
			draws++
		}
	case "perbuf", "perdata":
		gl.UseProgram(perProg)
		gl.BindVertexArray(perVAO)
		gl.BindBuffer(gl.ARRAY_BUFFER, perVBO)
		gl.BindTexture(gl.TEXTURE_2D, tex[0])
		var v [24]float32
		for i := range sprites {
			p := &sprites[i]
			quad(v[:0], p.x, p.y, s, 0, 1)
			if *mode == "perbuf" {
				gl.BufferSubData(gl.ARRAY_BUFFER, 0, 96, unsafe.Pointer(&v[0]))
			} else {
				gl.BufferData(gl.ARRAY_BUFFER, 96, unsafe.Pointer(&v[0]), gl.DYNAMIC_DRAW)
			}
			gl.DrawArrays(gl.TRIANGLES, 0, 6)
			draws++
		}
	default:
		batched(s)
	}
}

func batched(s float32) {
	gl.BindVertexArray(batVAO)
	gl.BindBuffer(gl.ARRAY_BUFFER, batVBO)
	gl.UseProgram(batProg)
	gl.BindTexture(gl.TEXTURE_2D, tex[0])
	v := verts[:0]
	switch *mode {
	case "batch", "batchsub", "batchgrow":
		if *mode == "batchgrow" {
			v = nil
		}
		for i := range sprites {
			p := &sprites[i]
			v = quad(v, p.x, p.y, s, 0, 1)
		}
		if *mode == "batchsub" {
			if vboBytes < len(v)*4 {
				vboBytes = len(v) * 4
				gl.BufferData(gl.ARRAY_BUFFER, vboBytes, nil, gl.DYNAMIC_DRAW)
			}
			gl.BufferSubData(gl.ARRAY_BUFFER, 0, len(v)*4, unsafe.Pointer(&v[0]))
		} else {
			upload(v)
		}
		gl.DrawArrays(gl.TRIANGLES, 0, int32(len(v)/4))
		draws++
	case "flush4", "flushsub4":
		if *mode == "flushsub4" && vboBytes == 0 {
			vboBytes = len(sprites) * 96
			gl.BufferData(gl.ARRAY_BUFFER, vboBytes, nil, gl.DYNAMIC_DRAW)
		}
		cur := -1
		flush := func() {
			if len(v) > 0 {
				gl.BindTexture(gl.TEXTURE_2D, tex[cur])
				if *mode == "flushsub4" {
					gl.BufferSubData(gl.ARRAY_BUFFER, 0, len(v)*4, unsafe.Pointer(&v[0]))
				} else {
					upload(v)
				}
				gl.DrawArrays(gl.TRIANGLES, 0, int32(len(v)/4))
				draws++
				v = v[:0]
			}
		}
		for i := range sprites {
			p := &sprites[i]
			if p.img != cur {
				flush()
				cur = p.img
			}
			v = quad(v, p.x, p.y, s, 0, 1)
		}
		flush()
	case "range4":
		for i := range sprites {
			p := &sprites[i]
			v = quad(v, p.x, p.y, s, 0, 1)
		}
		upload(v)
		start := 0
		for i := 1; i <= len(sprites); i++ {
			if i == len(sprites) || sprites[i].img != sprites[start].img {
				gl.BindTexture(gl.TEXTURE_2D, tex[sprites[start].img])
				gl.DrawArrays(gl.TRIANGLES, int32(start*6), int32((i-start)*6))
				draws++
				start = i
			}
		}
	case "atlas":
		gl.BindTexture(gl.TEXTURE_2D, atlas)
		for i := range sprites {
			p := &sprites[i]
			u := float32(p.img) * 0.25
			v = quad(v, p.x, p.y, s, u, u+0.25)
		}
		upload(v)
		gl.DrawArrays(gl.TRIANGLES, 0, int32(len(v)/4))
		draws++
	case "sorted4":
		var b [4][]float32
		for k := range b {
			b[k] = verts[:cap(verts)][k*cap(verts)/4 : k*cap(verts)/4]
		}
		for i := range sprites {
			p := &sprites[i]
			b[p.img] = quad(b[p.img], p.x, p.y, s, 0, 1)
		}
		for k := range b {
			if len(b[k]) > 0 {
				gl.BindTexture(gl.TEXTURE_2D, tex[k])
				upload(b[k])
				gl.DrawArrays(gl.TRIANGLES, 0, int32(len(b[k])/4))
				draws++
			}
		}
	case "units4":
		gl.UseProgram(unitProg)
		for k := range 4 {
			gl.ActiveTexture(gl.TEXTURE0 + uint32(k))
			gl.BindTexture(gl.TEXTURE_2D, tex[k])
		}
		gl.ActiveTexture(gl.TEXTURE0)
		for i := range sprites {
			p := &sprites[i]
			x, y, k := p.x, p.y, float32(p.img)
			v = append(v,
				x, y, 0, 0, k, x+s, y, 1, 0, k, x+s, y+s, 1, 1, k,
				x, y, 0, 0, k, x+s, y+s, 1, 1, k, x, y+s, 0, 1, k)
		}
		upload(v)
		gl.DrawArrays(gl.TRIANGLES, 0, int32(len(v)/5))
		draws++
	default:
		log.Fatal("unknown mode")
	}
}

func cpuTime() time.Duration {
	var u syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

func ms(d time.Duration) float64 { return float64(d) / 1e6 }

func median(a []float64) float64 {
	if len(a) == 0 {
		return math.NaN()
	}
	b := slices.Clone(a)
	slices.Sort(b)
	return b[len(b)/2]
}

type result struct {
	frame, submit, finish, query, cpu, p10, p90 float64
	frames, draws                               int
}

func measure(n int, sec float64) result {
	makeSprites(n)
	// warm up
	t0 := time.Now()
	for i := 0; i < 10 || (i < 120 && time.Since(t0) < 500*time.Millisecond); i++ {
		frame()
		gl.Finish()
	}
	var total, submit, fin, query []float64
	var q uint32
	gl.GenQueries(1, &q)
	var fences []uintptr
	c0 := cpuTime()
	start := time.Now()
	last := start
	for i := 0; i < 12 || (i < 400 && time.Since(start).Seconds() < sec); i++ {
		a := time.Now()
		if *sync_ == "finish" {
			gl.BeginQuery(gl.TIME_ELAPSED, q)
			frame()
			gl.EndQuery(gl.TIME_ELAPSED)
			b := time.Now()
			gl.Finish()
			c := time.Now()
			var ns uint64
			gl.GetQueryObjectui64v(q, gl.QUERY_RESULT, &ns)
			total = append(total, ms(c.Sub(a)))
			submit = append(submit, ms(b.Sub(a)))
			fin = append(fin, ms(c.Sub(b)))
			query = append(query, float64(ns)/1e6)
		} else {
			frame()
			b := time.Now()
			fences = append(fences, gl.FenceSync(gl.SYNC_GPU_COMMANDS_COMPLETE, 0))
			gl.Flush()
			if len(fences) > 2 {
				gl.ClientWaitSync(fences[0], gl.SYNC_FLUSH_COMMANDS_BIT, 1e9)
				gl.DeleteSync(fences[0])
				fences = fences[1:]
			}
			c := time.Now()
			total = append(total, ms(c.Sub(last)))
			submit = append(submit, ms(b.Sub(a)))
			fin = append(fin, ms(c.Sub(b)))
			last = c
		}
	}
	gl.Finish()
	cpu := ms(cpuTime()-c0) / float64(len(total))
	for _, f := range fences {
		gl.DeleteSync(f)
	}
	gl.DeleteQueries(1, &q)
	if e := gl.GetError(); e != 0 {
		log.Fatalf("gl error %#x", e)
	}
	s := slices.Clone(total)
	slices.Sort(s)
	return result{median(total), median(submit), median(fin), median(query), cpu, s[len(s)/10], s[len(s)*9/10], len(total), draws}
}

func show(n int, r result) {
	fmt.Printf("%-9s %-6s size=%-3.0f n=%-7d frame=%7.2f (p10 %.2f p90 %.2f) submit=%7.2f wait=%6.2f query=%6.2f proccpu=%6.2f draws=%d frames=%d\n",
		*mode, *sync_, *size, n, r.frame, r.p10, r.p90, r.submit, r.finish, r.query, r.cpu, r.draws, r.frames)
}

func main() {
	flag.Parse()
	if _, err := window.Open(64, 64, false); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()
	if err := window.Offscreen(W, H); err != nil {
		log.Fatal(err)
	}
	setup()
	if os.Getenv("GLINFO") != "" {
		fmt.Println(gl.GoStr(gl.GetString(gl.RENDERER)), "|", gl.GoStr(gl.GetString(gl.VERSION)))
	}
	if *prof != "" {
		f, err := os.Create(*prof)
		if err != nil {
			log.Fatal(err)
		}
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}
	if *check != "" {
		makeSprites(*count)
		for range 3 {
			frame()
		}
		px := make([]byte, W*H*4)
		gl.ReadPixels(0, 0, W, H, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(px))
		lit := 0
		for i := 0; i < len(px); i += 4 {
			if px[i] > 40 || px[i+1] > 40 || px[i+2] > 45 {
				lit++
			}
		}
		old, err := os.ReadFile(*check)
		if err != nil {
			if err := os.WriteFile(*check, px, 0o644); err != nil {
				log.Fatal(err)
			}
			fmt.Printf("%s: saved reference, %d lit pixels, %d draws\n", *mode, lit, draws)
			return
		}
		diff, worst := 0, 0
		for i := range px {
			if d := max(int(px[i])-int(old[i]), int(old[i])-int(px[i])); d > 0 {
				diff++
				worst = max(worst, d)
			}
		}
		fmt.Printf("%s: %d lit pixels, %d channels differ from reference (worst %d), %d draws\n", *mode, lit, diff, worst, draws)
		return
	}
	if *find == 0 {
		show(*count, measure(*count, *maxSec))
		return
	}
	began := time.Now()
	lo, hi := 0, 0
	var tlo, thi float64
	n := 1000
	for range 14 {
		r := measure(n, 0.4)
		if r.frame < *find {
			lo, tlo = n, r.frame
		} else {
			hi, thi = n, r.frame
		}
		if time.Since(began) > 15*time.Second {
			break
		}
		switch {
		case hi == 0:
			n *= 2
			if n > 2_000_000 {
				goto done
			}
		case lo == 0:
			n /= 2
		default:
			if float64(hi) < float64(lo)*1.06 {
				goto done
			}
			n = (lo + hi) / 2
		}
	}
done:
	at := float64(lo)
	if hi > lo && thi > tlo {
		at += (*find - tlo) / (thi - tlo) * float64(hi-lo)
	}
	fmt.Printf("FIND %s %s size=%.0f budget=%.1f n=%.0f (bracket %d@%.2f %d@%.2f)\n", *mode, *sync_, *size, *find, at, lo, tlo, hi, thi)
}
