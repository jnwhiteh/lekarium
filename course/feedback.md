# Feedback

What you said about the course, in your own words, with what was going on and what came of it. Added by `/course-feedback`, newest last. Your words are never edited.

The [notebook](notebook.md) is different: that's yours to write in, for looking back on a chapter.

## 2026-12-22 18:33 · Chapter 1: the box task doesn't read as a task

> In the text:
>
> > gl.Clear paints the whole window one colour. But you can tell OpenGL to leave everything outside a rectangle alone: that's the scissor test (glScissor, switched on and off with gl.SCISSOR_TEST). Clear the window in one colour, then clear a small rectangle in another, and you have a box.
>
> Put one in the exact centre of the window.
>
> Two things to discover along the way: which corner OpenGL counts from, and what it's counting. If the box isn't where you expected, don't just nudge the numbers until it looks right. Resize the window and see whether it's still right.
>
> It's not clear that I'm being asked to do something. I figured out but it didn't read clearly.

**Context:** Chapter 1, "A box, by cheating". They had the starter window running and were moving on to the box. The latest commit was e20ed50; their `engine/main.go` was uncommitted and was still the starter code when this was recorded.
**Our reading:** The explanation runs straight into the exercise, so the instruction to draw a box is easy to miss. This is about wording, not difficulty.
**Outcome:** Done: every task in Chapters 1 and 2 now has a bold "Your turn" line with its steps beneath, and the lesson skill requires it from now on.

## 2026-12-22 19:13 · Chapter 1: working through the box, up to "Make it move"

*Drafted by Claude at the student's request, from the conversation. The student hasn't reviewed it yet.*

### From the student, directly

The overall verdict:

> Okay I think my quetsions and our discussion are useful feedback for this chapter. It was very helpful for me to work through some of these details. I'll move onto the next section.

What they asked or reported along the way, in order. These are excerpts:

> I'm wondering does it actually consume a ton of CPU and GPU to write the colour and swap to the new frame over and over again?

> I'd like to add a simple FPS counter to the screen as text, can you talk me through how to do that?

> it flickers like crazy and sometimes gets stuck on the non-box frame.

> I also now see that when the window is smaller the box gets smaller. WHy?

> How can I make it so that the loop still runs during that resize?

> What's the go type I need to pass to window.SetFramebufferSizeCallback. Where Can i find that in the docs/reference?

> So the values of the framebuffer are double when in the callback. It's as if the framebuffer size is different from the window size?

> It doesn't seem right to just multiply by 2.

### Claude's assessment, not the student's words

**About the chapter**
- "Resize the window" opens a bigger topic than the text admits. On macOS the loop stops during a resize and the last picture is stretched. The student took this for a fault in their box, and it led to callbacks, which the chapter never mentions. Consider a short note, or an optional extra.
- A wrong formula can look right on a Retina display. Theirs mixed screen coordinates with pixels and also left out a halving, and the two cancelled out. The chapter's check, resizing and seeing if the box is still centred, didn't expose it. Only the callback did. Consider a check that would, such as printing the numbers or putting a box in a corner.
- The flicker taught them that OpenGL settings persist between frames and that there is more than one picture. The chapter could build on that, but shouldn't explain it away first.
- They wanted to know what a frame costs before being asked to change anything. A sentence on why the loop isn't a busy loop might suit this section.
- They needed help finding a Go type in the reference. A line on using `go doc` and the GLFW guide would help early on.

**About the teaching**
- Tracing frames on paper and printing values were the suggestions that came just before the student's own breakthroughs. "Print these four numbers" led straight to the doubled framebuffer size.
- The trace suggestion after the callback first failed led to the missing swap, but the student was then unsure whether they were still missing something. A narrower suggestion helped.
- Claude recommended the callback without pointing out that the loop and the callback would report sizes in different units. That added a second problem to the first.
- Claude gave away which corner OpenGL counts from while explaining the fix. The chapter meant the student to discover it.

**About size and difficulty**
- This short section held several real problems. The student stayed curious and said working through it was helpful, so this isn't a reason to make it easier. It may be a reason to expect it to take longer. This is a guess; they haven't commented on size.

**Context:** Chapter 1, "A box, by cheating", now finished: the box is centred using framebuffer pixels, and is redrawn from a resize callback. Their code was committed just afterwards, in 6d14db8.
**Outcome:** Open. The Chapter 2 draft now has a check that exposes formulas that only look right, and a note on finding Go signatures. The points about Chapter 1's box section (resizing, a better check, what a frame costs) are still to do.

## 2026-12-22 19:33 · Chapter 1: collision trouble at the walls

> as I was building Make it move in chapter 1, I ran into issues with the collision detection, in particular I first left out collision on the left and then when I added that I did it wrong, because i wasn't checking the "direction" of delta.

Their correction, straight afterwards:

> I just told you the wrong section, sorry.

**Context:** Chapter 1. They didn't name the right section; we assume "Make it bounce", which is where the walls come in. They found and fixed both problems themselves; the version in their uncommitted `engine/main.go` (after 6d14db8) checks direction at both edges. It has no gravity yet.
**Our reading:** An account of what tripped them up, not a request for a change.
**Outcome:** Open. Chapter 1 is unchanged. For `/lesson`: expect collision responses to need some room in later chapters. Correction: the section was "Make it move" after all; see the 20:16 entry.

## 2026-12-22 20:16 · Chapter 1: "Make it move" invited too much

> so I previously gave feedback about bouncing. I actually was wrong, I did that during Make it move and misread it as needing time to the pass to the right and then back to the left. It obviously didn't actually ask for that so I've jumped ahead for a bit. We can strengthen this by saying that its okay for the box to go off the right-hand side of the screen, we're okay with that and we'll look at doing something else later on. Just to prevent someone from going ahead like I did and massively over complicating things. I don't think the "three machines" thing is very useful here, having just the glfw.SwapInterval(0) illustrates the problem very well I think. This would be better with an FPS counter and we don't have one, and the need for things to be paced and clocked consistently is definitely good. I think I'm done with that section now.

**Context:** Chapter 1, "Make it move", which they now consider finished. Their uncommitted `engine/main.go` (after 6d14db8) paces the crossing by elapsed time and also turns the box round at both edges. Before this they had asked `/ta` for a hint about pacing with a variable frame rate.
**Our reading:** Say plainly that the box needn't stop or turn round, use only `SwapInterval(0)` in this section, and give the student a way to see the frame rate. Keep the lesson about consistent pacing.
**Outcome:** Done: "Make it move" now says to let the box slide off the right, compares only with and without `SwapInterval(0)`, and has the program print its frames per second. The slow machine moved to "Make it bounce", whose experiment uses all three. The on-screen FPS counter is still planned for the end of Chapter 3.
