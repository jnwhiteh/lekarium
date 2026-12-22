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

`gl.Clear` paints the whole window one colour. But you can tell OpenGL to leave everything outside a rectangle alone: that's the *scissor test* ([`glScissor`](https://registry.khronos.org/OpenGL-Refpages/gl4/html/glScissor.xhtml), switched on and off with `gl.SCISSOR_TEST`). Clear the window in one colour, then clear a small rectangle in another, and you have a box.

Put one in the exact centre of the window.

Two things to discover along the way: which corner OpenGL counts from, and what it's counting. If the box isn't where you expected, don't just nudge the numbers until it looks right. Resize the window and see whether it's *still* right.

## Make it move

Send the box from the left edge to the right edge, then start it again from the left. Pick any size and speed you like. How long does one crossing take, from leaving the left edge to touching the right? A stopwatch will do, or have the program tell you.

Now put your program on a different computer. You don't need to buy one:

- **A fast machine:** call `glfw.SwapInterval(0)` once, after `MakeContextCurrent`. This asks OpenGL not to wait for the screen between frames.
- **A slow machine:** sleep for 60 milliseconds in every frame.

Time the crossing on each. One of them will be too quick for your thumb, so let the program do the timing. A game that plays at a different speed on every computer isn't much use, and a shooter where a better graphics card makes you run faster is worse.

Change your loop so that a crossing takes four seconds on all three machines.

**This is a good place to stop for the night.**

## Make it bounce

Moving at a steady speed is the easy case. Let's add gravity.

Until now the box has had a position, and each frame you changed it. Now it needs a velocity too. Gravity changes the velocity, and the velocity changes the position:

- Say gravity is 1800 pixels per second, per second, in the same pixels `glScissor` counts. After one second of falling, the box is moving at 1800 pixels per second. After half a second, 900.
- When the box reaches the floor, flip its vertical velocity so it heads back up. Don't lose any speed: this is a perfect rubber box.

Drop it with its bottom edge three quarters of the way up the window, moving sideways too, with the walls bouncing it back. It's oddly satisfying to watch.

Now the experiment. A perfect rubber box should come back to the height it was dropped from, forever. Mark where its bottom edge started, perhaps with a one-pixel line made with the same scissor trick. Leave the box bouncing for ten seconds or so on each of your three machines, and watch the line.

The machines won't all misbehave equally, and that's a clue. You fixed the speed in the last section, so what's going on?

> **If your box holds the line on all three machines,** well done: your way of writing it copes with steady gravity. Try a harder force. Take away the gravity and the floor, and pull the box towards the centre of the window instead, harder the further away it is: 20 pixels per second, per second, for every pixel of distance. Let it go from near one edge, and compare where it is after ten seconds on each machine.

Don't go looking for the answer yet. Get a notebook and work through three frames of falling by hand, first with big frames and then with small ones. This is your first real game-programming problem, and it has bitten a great many people who shipped games.

## The problem

Here's what we want: **after ten seconds, the box is in the same place on every machine.** Not nearly the same place. The same.

"Every machine" means your three, with the window left at its original size. (Different kinds of processor are a story of their own, and we'll get to it in Part 6.) Notice what the goal *doesn't* say. The box may still miss your line by a little, or drift away from it. That's a separate question, and an interesting one, but if all three machines agree with each other, you've solved this one.

It matters more than it looks. Later on, a server will run this world with no screen at all, while players watch it at whatever rate their monitors like. If the rules of the world change with the frame rate, nobody will agree on whether an arrow hit you.

You decide what the loop should look like. Some things to chew on:

- What does the simulation really need to know about the screen?
- What does the screen really need from the simulation?
- Do they have to happen equally often?

Sketch it on paper first. When you have something, run it on all three machines and write down where the box is after ten seconds of game time.

## Now break it

Once you're happy with your loop, be horrible to it:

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
