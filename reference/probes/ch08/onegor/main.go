// Probe T2: simulation and client on one goroutine, virtual time (no sleeping).
package main

import "fmt"

type Entity struct {
	ID int
	X  float64
}
type Msg struct {
	Tick int
	List []Entity
}

type sim struct {
	tick int
	x    []float64
	bufs [2][]Entity
	mode string
}

func (s *sim) step(out chan Msg) {
	s.tick++
	for i := range s.x {
		s.x[i] += 3
	}
	var l []Entity
	switch s.mode {
	case "reuse":
		l = s.bufs[0][:0]
	case "two-buffers":
		l = s.bufs[s.tick%2][:0]
	}
	for i, x := range s.x {
		l = append(l, Entity{i, x})
	}
	switch s.mode {
	case "reuse":
		s.bufs[0] = l
	case "two-buffers":
		s.bufs[s.tick%2] = l
	}
	out <- Msg{s.tick, l}
}

func main() {
	for _, mode := range []string{"fresh", "reuse", "two-buffers"} {
		for _, hz := range []float64{30, 60, 120} {
			s := &sim{mode: mode, x: make([]float64, 5)}
			out := make(chan Msg, 64)
			var prev, curr Msg
			acc := 0.0
			var frames, same, wrong, changed, msgs int
			for f := 0; f < int(hz)*10; f++ {
				acc += 60 / hz
				for acc >= 1 {
					s.step(out)
					acc--
				}
				for len(out) > 0 {
					prev, curr = curr, <-out
					msgs++
					if curr.List[0].X != float64(curr.Tick)*3 {
						changed++
					}
				}
				if prev.List == nil {
					continue
				}
				frames++
				gap := curr.List[0].X - prev.List[0].X
				if gap == 0 {
					same++
				} else if gap != 3 {
					wrong++
				}
			}
			fmt.Printf("%-11s %3.0ffps: msgs altered before read %d/%d; frames prev==curr %d/%d; prev wrong otherwise %d\n", mode, hz, changed, msgs, same, frames, wrong)
		}
	}
}
