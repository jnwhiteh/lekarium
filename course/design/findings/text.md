# Spoilers: findings

Student: stop here. Everything below gives away Chapters 3, 4 and 5 before you meet them.

---

Measured 2026-12-22 on the Apple M5 (macOS, Go 1.27.5), on mains power, headless, with the student using the machine (load average 2 to 3). Code is under `reference/probes/` (`ch03b/`, `text/`, `art/`); PNGs are in the `out/` folders. Colour errors are in 0-255 levels, worst channel.

## A. Sprite at the mouse (Chapter 3)

### A1. Cursor units and origin
- **GLFW:** `GetCursorPos` is in **screen coordinates** (not pixels), relative to the **top-left** of the content area, **y down**. It can be fractional ("the full sub-pixel cursor position is passed on"). Header `glfw3.h` at `glfwSetCursorPos`, and the input and intro guides. On Cocoa it is `height - mouseLocation.y`, unrounded.
- **This machine:** window 960x540, framebuffer 1920x1080, content scale 2.
- **Conversion to framebuffer pixels, y up:** `x = cx * fbW/winW`, `y = fbH - cy * fbH/winH`. Here `x = 2cx`, `y = 1080 - 2cy`. Corners: (0,0) gives (0,1080); (960,540) gives (1920,0); (480,270) gives (960,540). This is by arithmetic; the pointer was not moved.
- The pointer did not move during a 4 s sample, so there was one position. Its fractions were .781 and .313 screen units, so **positions are not limited to halves of a framebuffer pixel**.
- The display is in a scaled mode: 1710x1107 points (3420x2214 backing) on a 2880x1864 panel. So one "framebuffer pixel" is about 0.84 of a panel pixel, and the system resamples everything. Don't promise pixel-exact results by eye on screen.

### A2. The double alpha multiply with `ghost.png`
The ghost has 1540 partly transparent texels; all 1516 invisible ones are (184,237,255).

| 1x, whole-pixel position | worst | pixels off by > 8, over black | over white |
|---|---|---|---|
| `image.RGBA` bytes + tutorial blend (double multiply) | 64 | 1746 | 1811 |
| `NRGBA` bytes + tutorial blend | 2 | 0 | 0 |

(Counts are over one and a half ghosts on each half.)

**Moment 3 happens, clearly, at 1x.** Pictures: `ch03b/halo/out/nearest_00_00_1x.png` and `_4x.png`; panels are correct, double multiply, straight bytes.

**But "black hides it" needs care.** The numeric error is as large over black. Over black the glow is nearly gone, which is visible **side by side with the correct picture** and looks like nothing wrong on its own: a slightly tidier ghost. Over white it is a grey rim that anyone would call a bug. So the split background works, but the text should not say the black half is correct, and a student comparing carefully may notice the thinner glow.

### A3. Half-pixel and other fractional positions
- **Double multiply:** unchanged at (.5,0), (0,.5), (.5,.5), (.25,.25), (.781,.313), (.562,.626): worst 64, over-white count 1811 to 1905. Nearest and linear.
- **Nearest at exactly half a pixel:** the picture is identical (no pixel differs by > 8) to one of the neighbouring whole positions. No dropped or doubled rows, no diagonal seam. The tie went down in x and up in y.
- **Moment 4 does not happen with this ghost.** Straight bytes with linear filtering at any tested offset differ from the correct picture by at most 3, with no pixel off by > 8. The invisible pale blue is close to the glow's colour. The notes already say moment 4 needs a magenta-backed variant; **I did not make one**. A corollary: with this file, straight upload plus straight blending is a fully acceptable answer to the open problem at 1x.

## B. Text (Chapter 4)

### B1. Font image
- `reference/probes/text/atlas/out/font.png`, **320x192**, cells **20x32**, 16 columns by 6 rows.
- ASCII 32 to 126 in row-major order from the **top left**: cell `i = c - 32`, column `i % 16`, row `i / 16`. Space first; the last cell (127) is empty.
- Go Mono at 26 px (13 pt on a 2x screen). **Advance is 16 px**, so draw cells 16 apart for normal spacing (they overlap by 4 transparent pixels); 20 apart looks loose. Line height 32 is enough (ascent 25, descent 6).
- Origin in every cell: x = 2, baseline 23 rows from the top. At least 2 clear texels left, right and top, 3 below.
- White everywhere, including invisible pixels; coverage only in alpha. 8059 partly transparent texels.
- Enlarged grid for looking at: `out/preview_4x.png`. Regenerate with `go run .` in `text/atlas/`.

**Licence.** Go Mono is Copyright (c) 2016 Bigelow & Holmes Inc., under a BSD-style three-clause licence (`font/gofont/ttfs/README` in `golang.org/x/image`). It allows redistribution "in source and binary forms, with or without modification". The rendered image may be committed to a public repo **with the copyright line, the conditions and the disclaimer alongside it**, and without using Google's or the contributors' names to endorse anything. That text is in `out/font-LICENSE.txt`; keep it next to the PNG wherever it is copied. (Whether a bitmap rendering legally needs it is debatable; including it costs nothing. Not legal advice.)

### B2. One draw call per character
Offscreen 1920x1080. Frame time added by the text, in ms: median of 5 rounds of medians, against the same frame without text.

**Text alone, waited for with `glFinish`** (empty frame 0.257):

| Way (as in `04.md` T1) | 20 chars | 200 chars | 2,000 chars |
|---|---|---|---|
| Bind once, uniforms + draw | 0.00 | 0.07 | 1.20 (1.19-1.21) |
| Self-contained each time | 0.00 | 0.14 | 2.21 (2.14-2.23) |
| Self-contained + uniform lookup | 0.00 | 0.17 | 2.59 (2.53-2.62) |
| `glBufferData` per character | 0.00 | 0.04 | 1.01 (0.90-1.03) |
| **`glBufferSubData` per character** | **0.92** (0.90-0.93) | **11.0** (10.8-11.6) | **110** (109-117) |

(Brackets are the range of the whole frame time less the median baseline.)

**Text on top of a scene**, added ms for 20 / 200 / 2,000 characters:

| Scene (no-text frame) | the four ordinary ways | `glBufferSubData` |
|---|---|---|
| empty, fences (0.05) | 0.00-0.03 / 0.05-0.19 / 0.86-2.09 | 1.05 / 11.0 / 109 |
| 100,000 batched, `glFinish` (3.96) | 0.03-0.08 / 0.12-0.57 / 1.17-2.58 | 0.49 / 10.1 / 110 |
| 100,000 batched, fences (1.83) | 0.00 / 0.01 / 0.07-1.13 | **2.47** / 11.8 / 111 |
| 10,000 one-call, `glFinish` (5.52) | 0.00-0.65 / 0.11-0.87 / 1.06-2.62 | 1.33 / 10.4 / 109 |
| 10,000 one-call, fences (5.16) | 0.00-0.10 / 0.09-0.26 / 1.01-2.22 | 1.49 / 10.3 / 109 |

Spread: most cells repeat within 0.1 ms. The exceptions are the `glFinish` scene rows at 20 and 200 characters, where single cells jump by 0.6 ms between two levels (e.g. 10,000 one-call, `bufferdata`, 20 chars: frame 6.17, range 6.01-6.22, against 5.52; the same with fences is 0.10). Read those upper ends as noise. Full output: `text/draw/out/timings.txt`.

**For the chapters:**
- A counter of about 10 to 20 characters drawn any of the four ordinary ways costs under 0.1 ms. It will not distort Chapter 5.
- Drawn with `glBufferSubData` per character it costs about 55 µs a character: **0.5 to 2.5 ms for 20 characters**, which more than doubled the fenced 100,000-batched frame. That would distort Chapter 5 badly, and a line or two of debug text (200 characters) would eat most of a 16.7 ms frame. It matters if the student's rectangle function does this; look at their code when Chapter 4 is finished, and have it dealt with before Chapter 5 measures anything.
- The number to show should be an average over a few hundred ms (design choice already in `text.md`); not tested here.

### B3. Wrong texture region (symptoms)
At 1x, pictures in `text/draw/out/wrong_nearest_3x.png` and `wrong_linear_3x.png`. Rows top to bottom: correct; half a texel right; half a texel down; both; one cell row further down the image; one row further up; rows counted from the wrong end; v measured from the wrong edge.

- **Half a texel, nearest:** right letters, but ragged: stroke thickness varies from letter to letter, thin strokes break or double, dots and colons change shape. About 2000 to 2900 pixels of a one-line sample change. Looks like a bad font.
- **Half a texel, linear:** right letters, slightly soft and greyer. Easy not to notice without the correct line next to it.
- Neither shows bits of neighbouring letters, thanks to the clear texels.
- **One row off:** fluent nonsense: every character is the one 16 places along or back. Some letters vanish (they became the space) and spaces can turn into characters.
- **Rows counted from the wrong end:** upright nonsense; every space shows as `p`.
- **v measured from the bottom** (image and texture coordinates disagree about which end is up, inside the cell too): the same nonsense, upside down.

## C. Art for Chapter 5
In `reference/probes/art/out/` (not yet copied into `course/assets/`):
- `flame.png` (orange, tall, pointed), `slime.png` (green, low dome), `bat.png` (violet, wide wings). 64x64, 8-bit RGBA, straight alpha, soft glow that fades out inside the cell; invisible pixels carry the glow colour.
- `tile_red.png`, `tile_green.png`, `tile_blue.png`, `tile_yellow.png`: opaque to every edge, each with its own shape (circle, square, triangle, cross).
- Looked at with the ghost over black and white, at 64 px and at 32 px (`sheet_64px_4x.png`, `sheet_32px_1x.png`, `sheet_32px_4x.png`). All four sprites are told apart at a glance at 32. The ghost is the faintest over white; the others have darker rims.
- The 32 px sheets are a 2x2 average in Go, which is what linear filtering at half size gives on whole-pixel positions.

**Bleeding check** (`art/bleed`): the four tiles packed with no gap, cell drawn exactly, 16 sub-pixel offsets. Linear: the neighbour's colour leaks **95 to 118** levels at 1x, 2.5x and 4x. Nearest: none at 1x and 4x; at 2.5x a stray line on two of the four (184, 216). So **moment 5 happens** with these tiles under linear filtering.

## Also changed
- `reference/go.mod` now requires `golang.org/x/image v0.49.0`.
- `reference/probes/ch03/window` now opens its window through `reference/window`, and has a `DrawUV`. The old Chapter 3 probes were not re-run.

## Not checked
- Anything on a real screen, with vsync, or in motion. "Visible" means I looked at saved PNGs.
- The real pointer being moved, or a cursor callback; only polling of a hidden, unfocused window.
- A non-scaled display mode, an external monitor, another GPU or driver.
- Text timings drawing to a window's own framebuffer, and with a student's own loop.
- Moments 1 and 2 (re-tested nothing; see `03.md`), moment 5 of Chapter 3, and any magenta ghost.
- Text at non-integer positions or scales.
