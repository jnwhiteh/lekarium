// Finds the baseline using only what the chapter's keys can do, timing 300
// frames at each count as the chapter describes.
package main

import (
	"fmt"
	"time"

	"github.com/go-gl/gl/v3.3-core/gl"
)

func frame300(n int) float64 {
	d := &slow{way: "uniforms"}
	sp := crowd(n, 1, 32)
	var fences [2]uintptr
	var frames []float64
	gl.Finish()
	last := time.Now()
	for i := range 300 {
		if fences[i%2] != 0 {
			gl.ClientWaitSync(fences[i%2], gl.SYNC_FLUSH_COMMANDS_BIT, 5e9)
			gl.DeleteSync(fences[i%2])
		}
		now := time.Now()
		if i > 0 {
			frames = append(frames, now.Sub(last).Seconds()*1000)
		}
		last = now
		gl.Clear(gl.COLOR_BUFFER_BIT)
		step(sp, 32)
		d.draw(sp, 32)
		fences[i%2] = gl.FenceSync(gl.SYNC_GPU_COMMANDS_COMPLETE, 0)
		gl.Flush()
	}
	for _, f := range fences {
		gl.DeleteSync(f)
	}
	gl.Finish()
	return median(frames)
}

func keys() {
	n, presses := 100, 0
	try := func(key string) float64 {
		t := frame300(n)
		fmt.Printf("  %-8s n=%6d  %6.2f ms\n", key, n, t)
		presses++
		return t
	}
	t := try("start")
	for t <= 16.7 {
		n *= 2
		t = try("double")
	}
	for t > 16.7 {
		n -= n / 10
		t = try("-tenth")
	}
	fmt.Printf("baseline %d after %d measurements\n", n, presses)
}
