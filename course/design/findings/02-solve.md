# Spoilers: findings

**Student: stop here. This file gives away Chapter 2.**

Line numbers refer to `course/chapters/02-triangle.md` as it stood on 2026-12-22.
Solution and probes: `reference/ch02/` (`printed/`, `experiments/`, `solution/`, images in `out/`).

## Verdict

Solvable. No compile error, no false formula, no dead link.

## To consider changing

1. **Line 214, "Pass it the time as a uniform, and change nothing else".** Only part of the list fits this.
   - Pulse in brightness: works with the fragment shader and time alone.
   - Pulse in size, stripes that turn with the box (line 217), round hole (line 218) and circle: the natural route needs a position within the box, so the vertex shader gets a new `out` (and, in some designs, the vertex data changes). The solution here does that.
   - Fragment-only alternatives exist but are not taught: `gl_FragCoord` (stripes stay fixed to the screen while the box turns; a hole also needs the centre passed in, a second uniform), or reading position back out of the interpolated corner colours, which depends on which colours were picked.
   - Suggestion: limit "change nothing else" to the pulse, or drop it and let the student work out what else the fragment shader needs to know.
2. **Line 218, "a perfect circle".** It works with two triangles and `discard`, but the edge is stair-stepped, most visibly on a non-Retina screen. Decide whether "perfect" means the shape or the edge.
3. **Lines 195 to 203, "The problem".** Nothing says the box turns about its own centre. A reader will probably assume so, and "Try a different order" (line 208) covers the other case. Chapter 1 also leaves the meaning of "position" (corner or centre) to the student.

## Experiments, lines 110 to 113 (Apple GL, 960x540 framebuffer)

| Experiment | Result | `gl.GetError` |
|---|---|---|
| Semicolon removed (any of the four) | `log.Fatal` with a syntax error, naming the line after the edit | none |
| Same, both checks commented out | background only, no message | `0x502` after `UseProgram` and `DrawArrays` |
| No `EnableVertexAttribArray` | background only | none |
| Stride 12 | a right triangle, a quarter of the white one's area | none |

- All four are noticeable.
- Stride 12 reads past the end of the 24-byte buffer (third corner starts at byte 24). Here the missing values came back as zero. OpenGL leaves this undefined, so another machine may show something else. The chapter promises nothing, so no change is needed.
- If only the compile checks are commented out and the link check stays, the program still stops with a link message. "Checks", plural, covers it.

## Checked and right

- Printed blocks compile and pass `go vet` when slotted into Chapter 1's listing with no new imports. Run hidden, they give 64800 white pixels (exactly the expected triangle) and no GL error.
- Table and both formulas; (3, 2) turned 90 degrees gives (-2, 3).
- Location -1: setting it raised no error.
- Order of reveal: nothing before "Get a ruler out" (line 189) states the stretch. Line 89 is a fair hint only. The requirement about window shapes comes after the stopping point.
- The requirements can all hold together. A 100-pixel square at 960x540, 400x900 and 1200x300, turned in 5 degree steps: area 9940 to 10012 pixels (rasterising), corner radius 69.5 to 70.3, horizontal and vertical spread ratio 1.0000.
- All six links returned 200, and `course/notebook.md` exists.

## Final check

Three rewritten passages, re-run with `reference/ch02/experiments/` and the new `reference/ch02/spin/`. Line numbers above refer to the earlier text.

**Break it four ways.** Clear: what to do and what to write down. Commenting out both `if` blocks still compiles (Chapter 1's listing keeps `log` in use). Results as in the table above.

**Build an error check.** Going back through the four, with a check that runs every frame:

| Breakage | Caught? |
|---|---|
| Semicolon, shader checks in place | not by it: `log.Fatal` exits first |
| Semicolon, checks commented out | yes, `0x502` after `UseProgram` and after `DrawArrays` |
| No `EnableVertexAttribArray` | no |
| Stride 12 | no |

A clear answer for each. One hole: "How often it asks ... is up to you". A check that asks only after setup catches none of the four, since the only error arises in the frame loop, and the reader would conclude the tool never catches anything.

**Spin, steps 2 to 4.** The edge is unambiguous (its end colours identify it after the turn). At 960x540 (1920x1080 framebuffer) it measures 959 pixels with no turn and 539 after a quarter turn (`out/spin0.png`, `spin1.png`): 16 to 9, unmissable. "after exactly a quarter turn" does not say how to get there: a screenshot cannot be timed that well while it spins, so the reader must think to set the angle by hand.

## Re-check 2026-12-23, against the student's program

Solution and probe: `reference/ch02/from-student/main.go` (images in `from-student/out/`). The student's `GameState` and `RunTick` are copied unchanged. Headless, offscreen, window resized by `SetSize` to 960x540, 320x800 and 1200x250 (framebuffers 1920x1080, 640x1600, 2400x500).

### Verdict

Solvable. The new passages fit `engine/main.go`: white triangle of exactly 259200 pixels, no GL error, no name collisions with the printed blocks, removing the tick 43 block still compiles (`tickCounter` stays "used"), the colour loop compiles and lists bytes 0 to 56 correctly. A correct box is 50x50 with no gaps in both corners at all three sizes.

### Bugs and traps in `engine/main.go` (not mentioned to the student)

1. **Shadowed `width, height` in the main loop.** `width, height := window.GetFramebufferSize()` inside `if ticks > 0` declares new variables. `drawGamestate` gets the startup size for ever; `RunTick` gets the current one. A student who converts pixels to clip space (or sets the viewport) from `drawGamestate`'s arguments gets, after resizing: at 640x1600 a 17x74 box, at 2400x500 a 62x23 box, top right not visible. Step 4 catches it, but the conversion sums will look right, so the TA should expect this. If viewport and conversion are both stale the picture maps pixel for pixel and looks right, apart from anything placed from those values. The new sentence "set it yourself each time you draw" walks straight into this.
2. **Right wall uses the left edge** (`xTarget >= width`, not `width - boxWidth`). The box leaves the window entirely at each right bounce (max x 1915 with a 50 pixel box in 1920). The student may blame the new conversion. "Bounces off the same walls as before" keeps the bug.
3. The red bar in `drawGamestate` is a scissor clear at `boxBottom` (row 810 at 1080), the height of the triangle's apex. The chapter says not to draw the box and says nothing about the bar. Cosmetic.

### The corner check against plausible mistakes

"Pass" means the step's wording would be satisfied.

| Mistake | Step 2 (BL) | Step 3 (TR) | Step 4 (resize) | Visible at angle 30, held still |
|---|---|---|---|---|
| Centred on `xOffset, yOffset` | passes (25x25, touches both) | caught | caught | - |
| Side doubled about the right centre | passes (75x75) | passes (75x75, touching) | passes | yes, size only |
| Side doubled, corner anchored | passes | caught | caught | size |
| Side halved | passes | caught | caught | size |
| Window size instead of framebuffer | passes (100x100) | caught (nothing) | caught | - |
| Startup size | passes | passes | caught | - |
| Pivot at bottom left corner | passes | passes | passes | box shifted 16 px only |
| Pivot at window origin | passes | passes | passes | yes, obviously |
| Turned in clip space | passes | passes | passes | 88x58, 54x106, 160x48 instead of 68x68 |

- Nothing in steps 2 to 4 is at a non-zero angle, so no turning mistake can be caught there. Only step 5 remains, by eye, on a 50 pixel box (about 25 points) moving at 800 pixels a second. A pivot at the bottom left corner is close to impossible to see that way, although "spins about its own centre" is a requirement. Clip-space turning is visible only if the student looks hard.
- Suggestion: add a step that holds the box still at 45 degrees in a tall window, and one that says how to see which point it turns about (for instance, turned while parked in a corner).
- Step 2 gives no expected size, so a box cut to a quarter reads as "nothing cut off". Step 3 catches it.
- "Side doubled about the right centre" is an unlikely mistake (two errors cancelling); ignore.

### Step 5, "does it still use the whole window?"

False for a correct solution. With no ceiling and the drop height fixed at startup, the highest point stays about 814 pixels: in the 1600 tall window the box uses the lower half; in the 500 tall one it is wholly above the window 60% of the time. A student will think the conversion is wrong. Ask about the floor and side walls instead, or tell them to restart at the new size.

Shrinking the width with the box far right is harmless: at most 2 ticks outside before it returns.

### Smaller points

- **In Go route:** besides the `6e-17` zeros, 30 degrees prints `0.49999999999999994` against the table's 0.5, and (3, 2) at 90 degrees prints `-1.9999999999999998 3`. The sentence about rounding names only zero.
- **Step 4 wording** speaks of "the bottom left box" and "the top right" as if both exist at once. With one box the student parks, resizes, edits and repeats.
- **SwapInterval:** not re-measured on screen. The Chapter 1 visible run without the call (`reference/ch01/bin/v_normal.json`) shows frames settling at the screen's 16.7 ms.

### The rewritten check, "check it standing still"

This supersedes the table and the step 5 remarks above, which were about the old check. The rounding sentence now covers both cases. Run with `go run . standing` in `reference/ch02/from-student/` (`standing.go`). Box 400 framebuffer pixels. Sizes: 1920x1080, 700x1600, 2400x620, and the limits 600x1600 and 2400x600. Step 3 pass criteria: quarter turn, zero lit pixels differ from angle 0; eighth, bounding box square within 2 pixels, half filled, same middle.

**Correct solution: passes every step at every size.** The eighth-turn diamond is 564x564, so 600 is enough and leaves about 18 pixels each side.

| Mistake | Fails |
|---|---|
| Centred on `xOffset, yOffset` | 1, 2 (and eighth, small windows) |
| Side doubled about the right centre | 1, 2, eighth |
| Side doubled, corner anchored | 1, eighth |
| Side halved | 1, 2 |
| Window size instead of framebuffer | 1, 2, eighth |
| Startup size | step 4 (all of 1 to 3 once resized) |
| Pivot at bottom left corner | quarter, eighth |
| Pivot at window origin | quarter, eighth |
| Turned in clip space | quarter, eighth, at all sizes |
| Second line reuses the new x | quarter, eighth |
| One sign wrong (shape collapses) | eighth only |
| **Pivot at the window's middle** | **nothing** |

**The one miss.** Turning about the middle of the window (in pixels, or in clip space with the aspect ratio corrected, which is a natural thing to write) is identical to the correct answer when the box is parked in the middle. It passes steps 1 to 4 at every size. With the box parked with its centre at 0.3 of 1920x1080 it fails both turns. In the final free run the box would circle the window's middle, which is noticeable, but the closing text only asks whether it stays the same square.

Suggested fix: in step 3, park away from the middle (for example centre at 400, 400, far enough from the edges for the diamond). In a window 600 wide the box must be central across but can be off-centre up and down.

"Keep it at least 600 framebuffer pixels each way" is needed: at 420x1600, 2400x420 and 2400x560 the correct solution fails the eighth turn because the diamond is cut.
