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
