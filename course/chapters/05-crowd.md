# 5. A hundred thousand sprites

By the end of this chapter your window will be seething with ghosts, far more than you could count, all moving at once. You'll have a number you're proud of, and you'll have hunted down where the time goes in a program that runs on two processors.

You know how to make slow programs fast. This is that job, with one twist: the clock you're used to can only see half of what's going on.

## A crowd

**Your turn: fill the window with ghosts.**

1. Draw each one with the code you already have for a single sprite. Don't make it clever.
2. Make each one 32 by 32 *framebuffer* pixels. That's half the ghost's own size, and the number matters later, so stick to it.
3. Give each its own position and velocity, and bounce them off the walls. Start with a hundred.
4. Make the number of ghosts easy to change while the program runs. You'll want one pair of keys that double and halve it, another pair that add and take away a tenth, and one that jumps straight to 100,000 for later.

Now measure it. Frames per second is a fine thing to show a player, but it's an awkward thing to do sums with: going from 1,000 to 500 costs you one millisecond, and going from 60 to 30 costs nearly seventeen. **Work in milliseconds per frame.** At 60 frames a second, you have 16.7 of them to spend on each. That's the budget for this whole chapter, even if your screen is faster.

Here's how to measure a frame, every time I ask you to:

- Use `glfw.SwapInterval(0)`. Otherwise you're timing the wait for the screen.
- Time from the start of one frame to the start of the next.
- Do that for 300 frames, sort the times, and take the middle one. Single frames are noisy.

If your counter turned out to be expensive in the last chapter, hide it and print the time instead, or you'll be measuring that too.

**Your turn: find your number.**

1. Write down a guess first: how many ghosts can you draw before a frame takes longer than 16.7 ms?
2. Start at a hundred and keep doubling until it does.
3. Close in on the number, to within ten percent or so, and write it down. That's your **baseline**.

> **If your number is only a few hundred,** something particular is going on, and it's worth finding before you read any further. Look at what your program sends to the GPU for each ghost, and how. [docs.gl](https://docs.gl/) lists more than one way to fill a buffer. Try another and measure again.

## Who's busy?

So you've run out of time. Whose time?

There are two processors here. The CPU runs your Go, and the graphics driver, which is the code behind every `gl.` call. The GPU works through whatever it's been sent, a little behind, while your program carries on. If either one takes too long, you miss the frame.

**Your turn: find out which of them is holding you up.**

1. Write down your guess, CPU or GPU, and why you think so.
2. Set the number of ghosts to your baseline, and write down the frame time.
3. Now draw every ghost one pixel by one pixel, and change nothing else. There are just as many ghosts, but the GPU has about a thousandth of the pixels to fill. Predict the new frame time, then measure it.
4. Which processor does that point to?
5. Take a CPU profile of the 32-pixel version. Write down the function with the most time of its own (`flat`, in `go tool pprof`), and what you think it's spending that time on.

One suspect is the trip itself: every `gl.` call goes from Go into C and back.

**Your turn: price the trip.**

1. Time a million calls to something that does almost nothing, such as `gl.GetError()`, and work out the cost of one.
2. Multiply that by the number of `gl.` calls you make for each ghost, and by the number of ghosts.
3. Write down how much of your 16.7 ms that explains. If there's a lot left over, which of your calls do you think it belongs to, and what might the driver be doing in there?

**This is a good place to stop for the night.**

## The problem

Ghosts on their own get dull. There are three more characters to go with yours:

![An orange flame](../assets/flame.png) ![A green slime](../assets/slime.png) ![A violet bat](../assets/bat.png)

They're in [`course/assets/`](../assets/), as `flame.png`, `slime.png` and `bat.png`, all the same size as the ghost.

**Your turn: draw a hundred thousand of them.** Here's what must be true:

- At least 100,000 sprites inside 16.7 ms, *and* at least ten times your baseline.
- Still 32 by 32 framebuffer pixels each.
- All four pictures are in use, and they're **mixed**: which picture a sprite gets is random, one sprite to the next. No drawing all the ghosts and then all of the others.
- Sprites overlap in the order your code asked for. Whatever is drawn later goes on top.
- Your calling code is still about sprites. It says what to draw and where, and doesn't have to know how you made it fast.

A good way to go about it:

1. Keep your slow version, and add a key that switches between slow and fast. You'll compare the two several times, so both need to draw any of the four pictures at any size.
2. Get it fast with only the ghost, and write down the frame time at 100,000.
3. Predict what bringing in the other three pictures will do to it.
4. Bring them in, measure again, and compare.
5. Keep going until everything on the list is true.

Some things to chew on:

- What's the most work you can hand over in one go? What stops you handing over more?
- The GPU can only look at so much at once. What does it need to know about a sprite, and which parts of that could travel with the corners?

### Check that it's right as well as fast

In a crowd this thick, nobody would notice if the wrong ghost was on top. So don't trust the crowd.

**Your turn: build a small scene you can check by eye.**

1. Draw seven sprites in a row, 256 framebuffer pixels wide, from left to right in this order: ghost, flame, slime, bat, slime, flame, ghost. Start each one halfway across the one before, so that it covers its right half.
2. Draw it with your slow version first, and take a screenshot. That's the right answer.
3. Draw it with your fast version, and compare all six overlaps, one at a time. In every one, the sprite on the right should be on top.
4. Keep this scene behind a key, and check it again after every change you make.

## Now make them bigger

**Your turn: once you've hit the target, go back to asking who's busy.**

1. Fill in this table. Use 100,000 sprites for the fast version and your baseline for the slow one, and predict each number before you measure it.

   | Sprite size | Fast version | Slow version |
   |---|---|---|
   | 32 | | |
   | 64 | | |
   | 128 | | |

2. Look down each column. What does it tell you about which processor is busy?
3. If you needed the 128-pixel crowd to be faster, what would you try next?

## If you're having fun

All optional:

- **Tiles.** Sprites with soft edges are forgiving. Tiles aren't. Put these four through your fast version, drawn 256 framebuffer pixels wide and drifting by a fraction of a pixel each frame, and look hard at their edges for a thin line of the wrong colour. They're `tile_red.png`, `tile_green.png`, `tile_blue.png` and `tile_yellow.png`:

  ![Red tile](../assets/tile_red.png) ![Green tile](../assets/tile_green.png) ![Blue tile](../assets/tile_blue.png) ![Yellow tile](../assets/tile_yellow.png)

  You may see nothing wrong, and that depends on how you solved the problem. If you do see something, where is it coming from?
- **Send less.** Each sprite is two triangles, so six corners, but it only has four. Look up `glDrawElements`. Is it worth it? Measure.
- **A better crowd.** Make them flee from the mouse, or swirl round it. When does your Go code become the slow part?
- **Beat your number.** Tell me what you got to.

## After you've had your go

<details>
<summary>Open this once you've hit the target, or you've honestly run out of ideas.</summary>

What you've built is usually called a **sprite batcher**, and nearly every 2D engine has one at its heart. If you packed your pictures together into one, that's a **texture atlas**.

- Christer Ericson, [Order your graphics draw calls around!](https://realtimecollisiondetection.net/blog/?p=86) How a big game decides what to draw next to what. Short, and very clever.
- Ebitengine's [performance tips](https://ebitengine.org/en/documents/performancetips.html). Read what it says about draw calls. You'll recognise all of it.
- Joey de Vries, Learn OpenGL: [Instancing](https://learnopengl.com/Advanced-OpenGL/Instancing). Another way of getting there: send one sprite's shape once, and a list of everywhere it should go.

</details>

## What you've built

That's the end of Part 0. Look at what you own now: a game loop that keeps time on any machine, shapes, sprites with honest edges, words on the screen, and a way to draw more of them than anyone needs. You wrote all of it on top of a library that knows only about triangles.

In Part 1 we hand most of that to Ebitengine. You'll be able to tell exactly what it's doing for you, and that's why we did it this way round.

## Before you move on

Write a few lines in [your notebook](../notebook.md). Put your two numbers in it. Which guess was furthest out? And since this is the end of a part: was starting from the bottom worth it?
