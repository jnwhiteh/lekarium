# Spoilers: findings

**Student: stop here. This file gives away Chapters 3, 4 and 5.**

Solutions: `reference/ch03/` (`solution/`, `printed/`, `out/`), `reference/ch04/`, `reference/ch05/`. All were solved from the chapter text before reading anything under `course/design/` or `reference/probes/` (only the named font and art files).

Machine: Apple M5, macOS, content scale 2, go1.27.5. Headless with offscreen framebuffers unless stated. Timings vary with whatever else the computer is doing.

All three chapters are solvable. The art they link to under `course/assets/` is missing except `ghost.png`.

## Chapter 3

### 3.1 Natural route

Following the advice (`png.Decode`, `draw.Draw` into `image.RGBA`, upload `Pix`) with the printed `SRC_ALPHA` blend applies alpha twice.

- Orientation: mapping `0,0` to the bottom-left corner gives an upside-down ghost. Left and right are unaffected, so "which way is it waving" answers itself.
- Before blending, the ghost sits in a pure black box (the loader zeroed the colour of clear pixels). Over Chapter 1's clear colour it is a faint dark square. Over a black clear it is invisible, although the text says "You'll have noticed that something else isn't right."
- Over white: an obvious grey rim (`out/r1-white.png`, `r1-middle.png`). Any reader would notice. Worst error 64 levels, 1181 pixels off by more than 8.
- Over black: also wrong by up to 64 levels, but it just looks like a dimmer glow (`r1-black.png` against `r2-black.png`). Nobody would notice without a reference.
- The correct result over white has a clearly visible light blue halo (`r2-white.png`). "should be barely there at all" may make a reader think a correct solution is still wrong.

### 3.2 Red pixel

By hand: (128, 0, 0) over black, (255, 127 or 128, 127 or 128) over white.

| Data | Blend source factor | Over black R G B A | Over white R G B A | Ghost |
|---|---|---|---|---|
| RGBA | no blending | 128 0 0 128 | 128 0 0 128 | right over black only (within 1) |
| RGBA | SRC_ALPHA (natural) | 64 0 0 191 | 191 127 127 191 | wrong over both |
| RGBA | ONE | 128 0 0 255 | 255 127 127 255 | right, within 1 |
| NRGBA | SRC_ALPHA | 128 0 0 191 | 255 127 127 191 | right, exact |
| NRGBA | ONE | 255 0 0 255 | 255 127 127 255 | wrong over both (54 over white, 255 over black) |

- Both correct solutions are within 1. The check catches every wrong combination on at least one background.
- "some of them look perfect over one colour": true of the red pixel (NRGBA + ONE over white) and of no blending with RGBA data over black. NRGBA + ONE is not perfect over white with the ghost.
- The fourth number read back is 191, not 255, under the printed blend function, even when the colour is right. "Print its four numbers" may send a reader chasing it.
- "If yours was right from the start": the usual way to be right from the start is loading into `image.NRGBA` and using the printed blend. That reader did follow "the usual recipe to the letter", so "find out what would have gone wrong if you'd followed the usual recipe" points at nothing. What breaks the others is the chapter's own `image.RGBA` advice combined with that recipe. Suggest saying so, for example "if you'd loaded the picture as the chapter suggested".

### 3.3 Other claims

- Without the `FILTER` lines: black, `glGetError` 0. Confirmed at 32, 64 and 128 px. (A 1x1 texture still works, since its mipmap chain is complete. A reader trying it on the red pixel alone sees no fault.)
- Printed snippets compile as printed; the GLSL fragment compiles once the `...` is filled.
- Two ghosts: order matters, worst 27 levels, 98 pixels off by more than 8. Visible if looked for.
- Pointer: the text never says what to do when the middle of the ghost lands between framebuffer pixels (fractional cursor positions, or an odd framebuffer size). The sprite then softens. Whether macOS actually reports fractional positions was not checked.

### 3.4 Hidden colours extra

**It never shows anything with this ghost under any correct solution.** All 1516 clear pixels are (184, 237, 255, 0), and the highest alpha next to a clear pixel is 4.

| Solution | Magenta copy against original, up to 512 px, linear or nearest |
|---|---|
| RGBA + ONE | identical |
| RGBA + SRC_ALPHA (the wrong one) | identical |
| NRGBA + SRC_ALPHA | worst 1 level |
| NRGBA + ONE (already visibly broken) | worst 237 |

The reader learns "nobody can tell" for both conventions, and may conclude they behave alike. The planned probe (`findings/03.md`) saw a plain rim because its sprite had about 1 px of soft edge and a different shape. Options: supply a hard-edged picture for this extra, or have the reader erase the ghost's glow first.

A second trap: saving the magenta copy from an `image.RGBA` loses every magenta pixel (0 of 1516 survive `png.Encode`), so the experiment silently tests nothing. From `image.NRGBA`, all survive, including through `draw.Draw`.

### 3.5 Crunchy pixels

At 3x, eye widths are steady. At 2.5x, one-pixel eyes are 2 and 3 wide and swap as they drift (`out/crunchy-2.5.png`). **Two-pixel eyes are always exactly 5 px**, so their width never changes; only their spacing and position can. "Watch its eyes" depends on how they were drawn. Suggest "give it eyes one pixel wide".

## Chapter 4

- Layout as described: 320x192, 16x6 cells of 20x32, ASCII from space, cell 127 empty (cell 32, the space, is empty too).
- Ink is at most 16 wide, with at least 2 clear pixels left, right and top and 3 at the bottom. Letters 16 apart look right (`out/all95.png`).
- Neighbours: all 95 characters at 4x with linear filtering are identical to the same cell cut out alone.
- A half-pixel position changes a letter by up to 173 levels: soft text, for instance when centred on an odd width. The chapter does not mention it.
- Non-ASCII: iterating runes gives one `?` per character. Iterating bytes gives two marks for `é`.
- Counter, "what should it say": 60 frames at 8.33 ms and one of 50 ms average to 9.09 ms; only a worst figure shows the stutter.
- Counter cost (32 characters, one draw each, hidden window, `SwapInterval(0)`): 0.029 ms hidden, 0.054 ms shown when timing submission only. It nearly doubles an empty frame and is negligible in a real one. Chapter 5's "If your counter turned out to be expensive" copes with that. Visible-window counter cost was not measured.
- At 16x32 framebuffer pixels the text is small on a Retina screen.

## Chapter 5

Method: 1920x1080 offscreen, at most two frames in flight (fences), median frame interval, one timing run at a time. One brief visible unfocused run with `SwapInterval(0)` (960x540 framebuffer) agreed: 20,000 plain sprites 15.5 ms, 100,000 batched 3.35 ms, empty 0.25 ms. So the swap interval is not being capped.

### 5.1 Baseline

| Way of drawing one sprite | Sprites inside 16.7 ms |
|---|---|
| uniforms, cached locations | 22,000 |
| uniforms looked up by name each time | 16,800 |
| corners in Go, `BufferData` STATIC | 20,400 |
| corners in Go, `BufferData` STREAM | 20,000 |
| corners in Go, `BufferSubData` into one buffer | **312** |

At 500 sprites: DYNAMIC 0.95 ms, STREAM 1.5 ms, orphan then `SubData` 1.9 ms, `SubData` 26 ms. The "only a few hundred" aside is accurate, and its hint leads out.

### 5.2 Who's busy

- One pixel wide at 24,000: 20.2 ms to 19.3 ms. Plainly CPU. Clear.
- Profile: `runtime.cgocall` 88% flat, 82% of the total under `DrawArrays`.
- Call pricing: `GetError` 16 to 19 ns, `Uniform2f` 24 ns, so about 40 to 60 million calls a second. Six calls a sprite would allow several million sprites a second against about 1.3 million seen. The "obvious story" test works.

### 5.3 Target

| At 100,000, 32 px | Frame | Draw calls |
|---|---|---|
| batch, one picture | 3.2 ms | 10 |
| batch that flushes on texture change, four mixed | 77 to 92 ms | about 75,000 |
| four bound textures, unit per vertex | 3.4 ms | 10 |
| atlas | 3.3 ms | 10 |
| atlas plus `DrawElements` | 3.25 ms (submit 0.77 against 0.98) | 10 |

- **Goal reachable:** the atlas holds 473,600 inside 16.7 ms, over 21 times the baseline.
- One picture to four is unmissable for a flush-on-change batcher (over 20 times slower). A reader who solves mixing before measuring sees no change, which "What happened?" allows.
- Capacity (atlas, 100,000): 1 sprite 81.5 ms, 10: 9.9 ms, 100: 4.4 ms, 1000: 3.7 ms, 10,000: 3.5 ms, 100,000: 3.4 ms.
- `glDrawElements`: saves CPU time, barely moves the frame time here. "Is it worth it?" is a fair question.

### 5.4 Larger sizes (100,000 fast, 22,000 slow)

| Size | Fast | Fast at 1 px | Slow |
|---|---|---|---|
| 32 | 3.3 ms | 1.0 ms | 17.6 ms |
| 64 | 11.3 ms | 1.1 ms | 16.7 ms |
| 128 | 42.9 ms | 1.1 ms | 16.6 ms |

The contrast is very clear.

### 5.5 Overlap scene

- Correct batching matches one-at-a-time drawing exactly (`out/scene-right.png`).
- Grouping by picture is exposed, but **only at one of the seven overlaps** (the fourth and fifth sprites, `scene-grouped.png`), because with each picture's copies grouped, every other neighbour pair still comes out in order. A reader must check all of them. Three rounds, or a different order in the second round, would show it more than once.
- Grouping plus a depth test is also exposed at that one place (`scene-depth-cut1.png`).

### 5.6 Tiles

Four tiles, drifting by sub-pixel steps, against each drawn from its own texture:

| Size | Atlas, no padding: frames with a fault of 40 | Atlas with 2 px repeated edge | Four textures |
|---|---|---|---|
| 32 | 18 | 0 | 0 |
| 64 | 34 | 0 | 0 |
| 128 to 512 | 40 | 0 | 0 |

Worst 118 levels. The faulty strip is about half the scale factor wide: a hairline at 4x (`out/tiles-bare.png`), so "look hard" is right. The extra behaves as written.

### 5.7 Wording

"Your budget is whatever your screen gives you: 16.7 ms at 60 frames a second, 8.3 ms at 120." Every later step and the goal use 16.7 ms. A reader on a 120 Hz screen may wonder which to use.

## Not checked

- Anything needing focus or input: pointer following on screen, window resize, the keys for count, scene and counter, how motion looks to the eye.
- Extras: lag and flip, "make your own font", variable-width letters, the console, flee or swirl, live mouse position, waves.
- Chapter 5 on a 120 Hz screen. `glMapBufferRange` and instancing.

## Re-check

Against the revised chapters, same machine and day. New programs: `reference/ch03/solution/recheck.go`, `reference/ch04/solution/recheck.go` (and `go run ./ch04/solution screen`), `reference/ch05/solution/scene7.go`. Sections above that describe the old wording are superseded.

### Chapter 3

**Glow description.** Walking outwards from the body along each row:

| Solution | Over black turns back | Over white turns back |
|---|---|---|
| natural (RGBA + SRC_ALPHA) | 0 levels | 24 levels, 31 rays |
| RGBA + ONE | 0 | 0 |
| NRGBA + SRC_ALPHA | 0 | 0 |
| NRGBA + ONE | 24 levels, 42 rays | 0 |

Both correct solutions fit the description and the natural route visibly departs from it over white. Fixed.

**16x16 red** through the ghost's code: same values as the table in 3.2. Both correct solutions within 1, every wrong one caught on at least one side. NRGBA + ONE is exact over white and no blending is exact over black, so "at least one of them" is true. Fourth number: 191 or 255, rightly ignorable.

**Hidden colours**, hard-edged `image.NRGBA` copies at 256 px over white, worst level difference:

| Solution | LINEAR | NEAREST |
|---|---|---|
| RGBA + ONE, RGBA + SRC_ALPHA | 0 | 0 |
| NRGBA + SRC_ALPHA | 59 to 64, plain pink rim (`out/hard3-*.png`) | 0 |
| NRGBA + ONE | 31 to 60 | 0 |

Works: plain for the straight solution, nothing for the premultiplied one. Whether the first copy keeps or zeroes its hidden colour makes no difference to the verdict.

**Crunchy pixels** with one-pixel eyes at 2.5x: widths change while drifting, both with positions snapped to whole pixels and without (snapped, the texel edges land on pixel centres and the tie breaks either way, on this GPU). Works. The face is only 40 framebuffer pixels across, so a 2 against 3 pixel eye may be hard to see without a screenshot.

**Rounding** keeps the sprite on whole pixels. Corner positions put the centre on the corner. macOS rounds window corners, which will trim the tip of the visible quarter; not checked on screen.

**Still vague:** where and how large to draw the red square (the ghost code is 64x64 and follows the mouse); how to see what comes "out of the shader"; taking a screenshot while the ghost follows the pointer is untested.

### Chapter 4

- **2x is not crisp with the ghost's filter.** Against the font image doubled: LINEAR worst 110 levels, 5409 of 8300 inked pixels off by more than 16. NEAREST: exact. "Letters are as crisp as they are in the font image ... that means starting each one on a whole framebuffer pixel" is not sufficient at twice the size, and the chapter's next bullet asks for twice the size. The softness is visible but gentle (`out/twice-linear.png`).
- Counter cost, visible unfocused window, one-second averages: hidden 0.097 to 0.106 ms, shown 0.132 to 0.141 ms. Difference about 0.035 ms, repeatable to about 0.01. The method works and lands clearly under a tenth.
- Nothing is said about 0.1 to 0.5 ms.

### Chapter 5

- **Close in:** the only keys asked for double and halve, so "to within ten percent or so" and "Set the number of ghosts to your baseline" need a way the chapter never asks for.
- **Slow version:** the table and the scene need it, but no step says to keep it. It also has to learn four pictures and large sizes.
- One-pixel comparison at the baseline: as 5.2, unmistakably CPU.
- Profile: the flat top is `runtime.cgocall` (88%). "Top" by cumulative time would be `main.main` or `runtime.main`.
- **Price a call:** 16 to 19 ns. At 7 calls a sprite and 22,000 sprites, about 2.9 ms, or 18% of the budget; with 2 or 3 calls, about 1 ms. The arithmetic clearly says crossing into C is not most of it. The chapter does not then ask where the rest goes. "There's an obvious story ... calling C from Go is slow" follows directly on "What do you think it's spending its time on?" and answers it for a reader who reads on.
- **Seven-sprite scene:** grouped by picture, exactly **3 of 6** overlaps are wrong, in all 24 group orders. In ghost, flame, slime, bat order they are overlaps 4, 5 and 6 (4,965 to 9,294 pixels each), plain in `out/scene7-grouped.png` against `scene7-right.png`. Fixed.
- Size table: figures as 5.4. Each column reads clearly. The chapter does not say how many pictures the slow version uses; it makes little difference.
- Tiles at 256: unpadded atlas shows a fault in 40 of 40 frames, padded atlas and four textures none. As described.

### Not re-checked

Unchanged claims and extras; the baselines and batched timings (not re-run); anything needing focus or input.

## Final check

**Chapter 3.** Now clear: where and how large to draw the red squares; how to work out the shader's output; screenshotting with Shift-Command-3; comparing eye widths from screenshots; "about a quarter" at the corners. Nothing false found. "The ghost will be sitting in a dark box" is unchanged (minor).

**Chapter 4.** At twice the size on whole pixels: NEAREST matches the font image doubled exactly, LINEAR is off by up to 110. At own size on whole pixels both are exact, so choosing either has no side effect. "Try both ... keep whichever you'd rather read" is true and gives nothing away. The single half-millisecond threshold closes the gap.

**Chapter 5.** Baseline with the four keys, 300 frames a count (`reference/ch05/solution/keys.go`): 100 doubled to 25,600 (19.45 ms), then two tenths off: 23,040 (17.67), 20,736 (15.92). Eleven measurements, about half a minute. Works, within ten percent.

- Exactly 100,000 cannot be reached with these keys from 100 (doubling gives 102,400). "write down the frame time at 100,000" and the table's "Use 100,000 sprites" need a different starting number or a "about". Trivial.
- "Keep your slow version" line is clear.
- "Write down the function with the most time of its own" is unambiguous (`runtime.cgocall`).
- "price the trip" is clear and leads on. "One suspect is the trip itself" follows the guess it might prompt, and states no verdict.

Not checked: the keys themselves in a visible window; taking screenshots by hand.
