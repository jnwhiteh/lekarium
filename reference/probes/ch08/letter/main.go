// Probe T1/T2: simulation goroutine at 60 Hz, reader on another goroutine.
package main

import (
	"flag"
	"fmt"
	"time"
)

type Entity struct {
	ID    int
	Stamp int // tick that last wrote this entity
	X, Y  float64
}

type Msg struct {
	Tick int
	List []Entity
	Ptrs []*Entity
	ByID map[int]Entity
}

type Cmd struct{}

var (
	mode = flag.String("mode", "reuse", "reuse|fresh|ptr|map|mapfresh")
	capn = flag.Int("cap", 0, "channel capacity")
	n    = flag.Int("n", 20, "entities")
	draw = flag.Duration("draw", time.Millisecond, "time reader spends walking one message")
	fps  = flag.Float64("fps", 60, "reader frame rate, 0 = as fast as messages arrive")
	pace = flag.String("pace", "ticker", "ticker|send (sim paced only by the blocking send)")
	dur  = flag.Duration("dur", 3*time.Second, "run time")
	cmdN = flag.Int("cmd", 0, "reader sends a command every N frames after reading (0 = never)")
	drop = flag.Bool("drop", false, "non-blocking send")
)

var hold = flag.Bool("hold", false, "game-loop reader: poll each frame, keep and redraw the newest message")

func spin(d time.Duration) {
	for t := time.Now(); time.Since(t) < d; {
	}
}

func main() {
	flag.Parse()
	out := make(chan Msg, *capn)
	cmds := make(chan Cmd, 64)
	stop := time.After(*dur)
	done := make(chan struct{})

	go func() {
		var buf []Entity
		var ptrs []*Entity
		for i := 0; i < *n; i++ {
			ptrs = append(ptrs, &Entity{ID: i})
		}
		byID := map[int]Entity{}
		var tk <-chan time.Time
		if *pace == "ticker" {
			tk = time.NewTicker(time.Second / 60).C
		}
		for tick := 1; ; tick++ {
			if tk != nil {
				select {
				case <-tk:
				case <-done:
					return
				}
			}
			for more := true; more; {
				select {
				case <-cmds:
				default:
					more = false
				}
			}
			m := Msg{Tick: tick}
			switch *mode {
			case "reuse", "fresh":
				if *mode == "fresh" {
					buf = nil
				}
				buf = buf[:0]
				for i := 0; i < *n; i++ {
					buf = append(buf, Entity{ID: i, Stamp: tick, X: float64(tick)})
				}
				m.List = buf
			case "ptr":
				for _, p := range ptrs {
					p.Stamp, p.X = tick, float64(tick)
				}
				m.Ptrs = append([]*Entity(nil), ptrs...)
			case "map", "mapfresh":
				if *mode == "mapfresh" {
					byID = map[int]Entity{}
				}
				for i := 0; i < *n; i++ {
					byID[i] = Entity{ID: i, Stamp: tick, X: float64(tick)}
				}
				m.ByID = byID
			}
			if *drop {
				select {
				case out <- m:
				default:
				}
			} else {
				select {
				case out <- m:
				case <-done:
					return
				}
			}
		}
	}()

	var frames, mixed, later int
	var ft <-chan time.Time
	if *fps > 0 {
		ft = time.NewTicker(time.Duration(float64(time.Second) / *fps)).C
	}
	per := *draw / time.Duration(*n)
	start := time.Now()
	var held Msg
	var have bool
	for {
		if ft != nil {
			<-ft
		}
		var m Msg
		report := func() {
			close(done)
			fmt.Printf("frames=%d mixed=%d (%.2f%%) wholly-later=%d (%.2f%%) secs=%.1f\n", frames, mixed, pct(mixed, frames), later, pct(later, frames), time.Since(start).Seconds())
		}
		if *hold {
			select {
			case <-stop:
				report()
				return
			default:
			}
			for more := true; more; {
				select {
				case held = <-out:
					have = true
				default:
					more = false
				}
			}
			if !have {
				continue
			}
			m = held
		} else {
			select {
			case <-stop:
				report()
				return
			case m = <-out:
			}
		}
		lo, hi := 1<<62, 0
		see := func(e Entity) {
			lo, hi = min(lo, e.Stamp), max(hi, e.Stamp)
			spin(per)
		}
		for _, e := range m.List {
			see(e)
		}
		for _, p := range m.Ptrs {
			see(*p)
		}
		for _, e := range m.ByID {
			see(e)
		}
		frames++
		if lo != hi {
			mixed++
		} else if lo != m.Tick {
			later++
		}
		if *cmdN > 0 && frames%*cmdN == 0 {
			select {
			case cmds <- Cmd{}:
			default:
			}
		}
	}
}

func pct(a, b int) float64 { return 100 * float64(a) / float64(max(b, 1)) }
