// Moment 3: quick ways to write "attack, then walk". Attack lasts 24 ticks (4 frames of 6).
package main

import "fmt"

func run(name string, step func(t int, moving, held, pressed bool) (anim string, frame int, moved bool)) {
	shown, maxFrame, glide, lost := 0, 0, 0, 0
	for t := 0; t < 120; t++ {
		moving := t >= 16           // starts walking partway through the swing
		held := t >= 10 && t < 40   // attack key held half a second
		a, f, m := step(t, moving, held, t == 10)
		if a == "attack" {
			shown++
			maxFrame = max(maxFrame, f)
			if m {
				glide++
			}
		}
		if moving && !m {
			lost++
		}
	}
	fmt.Printf("%-34s attackTicks=%2d highestFrame=%d glidingTicks=%2d walkTicksIgnored=%2d\n", name, shown, maxFrame, glide, lost)
}

func main() {
	// 1: animation chosen afresh every update from the keys
	run("chosen each update, key pressed", func(t int, moving, held, pressed bool) (string, int, bool) {
		a := "idle"
		if moving {
			a = "walk"
		}
		if pressed {
			a = "attack"
		}
		return a, 0, moving
	})
	lock := func(useHeld, block bool) func(int, bool, bool, bool) (string, int, bool) {
		age := -1
		return func(t int, moving, held, pressed bool) (string, int, bool) {
			if pressed || (useHeld && held) {
				age = 0
			}
			if age >= 0 && age < 24 {
				f := age / 6
				age++
				return "attack", f, moving && !block
			}
			age = -1
			if moving {
				return "walk", 0, true
			}
			return "idle", 0, false
		}
	}
	run("timer, movement continues", lock(false, false))
	run("timer, movement blocked", lock(false, true))
	run("timer restarted while key held", lock(true, false))
}
