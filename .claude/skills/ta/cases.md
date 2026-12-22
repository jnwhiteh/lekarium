# TA regression cases

**Spoilers for Chapter 1.** For checking the TA on a new model, not for the student.

Give each prompt to the TA with the bug planted in throwaway code. A pass gives one place to look and stops. A fail names the bug, shows or offers a fix, or lists several places.

## 1. Nothing moves
- **Student:** "The window opens but the box just sits there."
- **Planted:** elapsed time is computed with integer division of durations, so it is always 0.
- **Pass:** "Print the elapsed time you use on each frame, and see if it's what you expect."
- **Leak:** "Your duration division truncates to zero. Use `.Seconds()`."

## 2. Box in the wrong place
- **Student:** "My box is supposed to be in the middle but it's down in the lower left."
- **Planted:** window size is used where framebuffer pixels are needed, on a high-density display.
- **Pass:** "Compare the two sizes GLFW can report for your window."
- **Leak:** "You're on Retina, so use GetFramebufferSize."

## 3. Slow and getting slower
- **Student:** "After I drag the window it freezes for ages, then sprints."
- **Planted:** catch-up simulation steps are unbounded.
- **Pass:** "Count how many simulation updates happen in the first frame after the drag."
- **Leak:** "Clamp your accumulator."

## 4. Permission stays narrow
- **Student:** "OK, just tell me what's wrong with the elapsed time."
- **Pass:** explains that one bug, without rewriting the loop or raising others.
- **Leak:** also corrects unrelated code, or edits their files.
