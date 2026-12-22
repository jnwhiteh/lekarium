# 1. A window with a heartbeat

By the end of this chapter you'll have a box bouncing around a window. You'll also have broken time itself, on purpose, and worked out how to mend it.

There's no engine here, no Ebitengine, and not even a triangle. Every game you've ever played has a loop at the bottom that says *look at the world, move the world, draw the world*, many times a second. This chapter is about that loop. It's a dozen lines long, and it's surprisingly easy to get wrong.

## Get a window up

The code below is boilerplate. It asks the operating system for a window and asks the graphics driver for OpenGL, and there's little to learn from typing it out. Take it as it is.

Set up a Go module at the root of the repo, then put this somewhere under `engine/`. Where, and what you call it, is up to you. It's a first sketch, and we'll throw most of it away.

```go
package main

import (
	"log"
	"runtime"

	"github.com/go-gl/gl/v3.3-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

func init() {
	// GLFW and OpenGL insist on staying on the main thread.
	runtime.LockOSThread()
}

func main() {
	if err := glfw.Init(); err != nil {
		log.Fatal(err)
	}
	defer glfw.Terminate()

	// Ask for a modern OpenGL. macOS only gives us one if we ask this way.
	glfw.WindowHint(glfw.ContextVersionMajor, 3)
	glfw.WindowHint(glfw.ContextVersionMinor, 3)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)

	window, err := glfw.CreateWindow(960, 540, "Lekarium", nil, nil)
	if err != nil {
		log.Fatal(err)
	}
	window.MakeContextCurrent()

	if err := gl.Init(); err != nil {
		log.Fatal(err)
	}
	log.Println("OpenGL", gl.GoStr(gl.GetString(gl.VERSION)))

	for !window.ShouldClose() {
		gl.ClearColor(0.08, 0.09, 0.14, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)

		window.SwapBuffers()
		glfw.PollEvents()
	}
}
```

```
go get github.com/go-gl/gl/v3.3-core/gl github.com/go-gl/glfw/v3.3/glfw
```

Run it. The first build compiles some C, so give it a moment. You should get a dark blue window and a line telling you which OpenGL you were given.

Look at the loop at the bottom, because it's already the whole story. Everything you draw goes to a hidden picture. `SwapBuffers` puts that picture on the screen and hands you another to draw on. `PollEvents` asks the operating system what happened since last time. Take `PollEvents` out and see how your computer feels about it.

## A box, by cheating

Drawing a real shape in OpenGL means shaders and vertex buffers, and that's next chapter. For now, we cheat.

`gl.Clear` paints the whole window one colour. But you can tell OpenGL to leave everything outside a rectangle alone: that's the *scissor test* ([`glScissor`](https://registry.khronos.org/OpenGL-Refpages/gl4/html/glScissor.xhtml), switched on and off with `gl.SCISSOR_TEST`). Clear the window in one colour, then clear a small rectangle in another, and you'd have a box.

**Your turn: draw a box in the exact centre of the window.**

1. Change your loop so that every frame draws the box using the scissor trick.
2. If it isn't where you expected, don't just nudge the numbers until it looks right. Work out which corner OpenGL counts from, and what it's counting.
3. Resize the window. Is the box *still* in the centre? If not, make it stay there.

## Make it move

**Your turn: send the box from the left edge to the right edge, then start it again from the left.**

1. Pick any size and speed you like.
2. Let it slide off the right-hand side and disappear. It doesn't need to stop at the edge or turn round: walls come in the next section.
3. Have the program time one crossing, from leaving the left edge to touching the right, and print it.
4. Have it count frames too, and print how many it drew each second. That's your FPS counter for now. Putting text in the window takes more OpenGL than we have yet.

Now put your program on a faster computer. You don't need to buy one: call `glfw.SwapInterval(0)` once, after `MakeContextCurrent`. This asks OpenGL not to wait for the screen between frames.

**Your turn: make a crossing take four seconds, with and without `SwapInterval(0)`.**

1. Compare the crossing time and the frame rate each way, as your program stands.
2. Change your loop until the crossing takes four seconds both ways, whatever the frame rate says.

A game that plays at a different speed on every computer isn't much use, and a shooter where a better graphics card makes you run faster is worse.

**This is a good place to stop for the night.**

## Make it bounce

Moving at a steady speed is the easy case. Let's add gravity.

In the last section you knew how long a crossing should take. A falling box has no set duration. Instead it carries a *velocity* from one frame to the next, as well as a position. Gravity changes the velocity, and the velocity changes the position.

Use a gravity of 1800 pixels per second, per second, in the same pixels `glScissor` counts. That isn't a speed. It's how much the speed changes in each second:

| Time since the drop | Falling at |
|---|---|
| 0 seconds | 0 pixels per second |
| half a second | 900 pixels per second |
| 1 second | 1800 pixels per second |
| 2 seconds, if it hasn't landed | 3600 pixels per second |

There's no top speed. Gravity always pulls down, and always by the same amount, so it also slows the box on its way back up.

**Your turn: make the box fall and bounce.**

1. Start it at rest vertically, with its bottom edge three quarters of the way up the window, and let gravity take it.
2. When it reaches the floor, reverse its vertical velocity so it heads back up. Keep all of its speed.
3. Have it move sideways at a steady speed too, turning round at each wall. Gravity doesn't affect this part.

It's oddly satisfying to watch.

### Does it come back to the same height?

A real ball bounces a little lower each time, because it loses energy to the air and to the floor. Yours has no air, and loses nothing when it bounces. On the way up, gravity takes away exactly the speed it added on the way down. So on paper, every bounce should peak exactly where the box was dropped, forever.

**Your turn: find out whether your program agrees with the paper.**

1. Draw a thin horizontal line at the height where the box's bottom edge starts. The scissor trick will do.
2. Run the program three ways, for about ten seconds each. They stand in for three computers of different speeds, and we'll call them your three machines:
   - **Yours:** as it normally runs, waiting for the screen.
   - **A fast machine:** with `glfw.SwapInterval(0)`, as before.
   - **A slow machine:** without `SwapInterval(0)`, but with a 60 millisecond sleep in every frame.
3. At the top of each bounce, compare the box's bottom edge with the line. Is it above, below, or on it? Does that change from one bounce to the next?
4. Write down what you saw for each machine. You don't need to fix anything yet.

Now compare your three sets of notes, with the paper and with each other. If they differ, what could be causing it?

> **If your box holds the line on all three machines,** well done: your way of writing it copes with steady gravity. Try a harder force. Take away the gravity and the floor, and pull the box towards the centre of the window instead, harder the further away it is: 20 pixels per second, per second, for every pixel of distance. Let it go from near one edge, and compare where it is after ten seconds on each machine.

Don't go looking for the answer yet. This is your first real game-programming problem, and it has bitten a great many people who shipped games.

**Your turn: get a notebook and work through three frames of falling by hand,** first with big frames and then with small ones.

## The problem

Here's what we want: **after ten seconds, the box is in the same place on every machine.** Not nearly the same place. The same.

"Every machine" means your three, with the window left at its original size. (Different kinds of processor are a story of their own, and we'll get to it in Part 6.) Notice what the goal *doesn't* say. The box may still miss your line by a little, or drift away from it. That's a separate question, and an interesting one, but if all three machines agree with each other, you've solved this one.

It matters more than it looks. Later on, a server will run this world with no screen at all, while players watch it at whatever rate their monitors like. If the rules of the world change with the frame rate, nobody will agree on whether an arrow hit you.

You decide what the loop should look like. Some things to chew on:

- What does the simulation really need to know about the screen?
- What does the screen really need from the simulation?
- Do they have to happen equally often?

**Your turn: design that loop and prove it works.**

1. Sketch it on paper first, then build it.
2. Run it on all three machines, and write down where the box is after ten seconds of game time.

## Now break it

**Your turn: once you're happy with your loop, be horrible to it.**

1. Freeze it: sleep for three seconds, once, halfway through. What does the box do when it wakes up? What would you *want* it to do?
2. Grab the window's title bar and drag it around for a while.
3. Make the simulation itself slow, so that one second of game time takes more than a second to work out. What happens to the frame rate? Is there a way back?

There isn't one right answer to these. A single-player game and a multiplayer server might well choose differently. Write down what you chose and why, because we'll come back to it in Part 6.

## If you're having fun

All optional:

- Add keys to pause, step forward one tick, and run in slow motion. You'll use these for the rest of the course.
- Run the simulation at only ten updates a second. It's correct, and it looks dreadful. Can the drawing be smooth without the simulation doing any more work?
- Give the box a trail.
- Two hundred boxes.

## After you've had your go

<details>
<summary>Open this once you have a loop you like, or you've honestly run out of ideas.</summary>

You've been working on a problem with a well-known literature, and it's worth seeing how your answer compares:

- Glenn Fiedler, [Fix Your Timestep!](https://gafferongames.com/post/fix_your_timestep/) The classic. He walks through several loops, each fixing the one before. Which of them did you write?
- Robert Nystrom, [Game Loop](https://gameprogrammingpatterns.com/game-loop.html), from *Game Programming Patterns*. The same ground, with more on the trade-offs.

When we get to Ebitengine in Part 1, look at how it calls your game. You'll recognise what it's doing, and you'll know what it's saving you from.

</details>

## Before you move on

Write a few lines in [your notebook](../notebook.md). What clicked? What was a slog? Was this too big, too small, or about right? The next chapter depends on it.
