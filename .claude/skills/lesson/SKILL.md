---
name: lesson
description: Write or revise the next Lekarium course chapter. Use when the student asks for the next lesson or chapter, says they have finished one, or wants a chapter changed.
argument-hint: "[chapter number or topic]"
model: opus
---

Write one chapter for a person to enjoy. It is not a spec for an agent to follow.

## Before writing
1. Read `course/syllabus.md`, `course/progress.md`, `course/decisions.md`, `course/notebook.md`, `course/feedback.md` and the previous chapter.
2. Read the student's real code. Build on the names and shapes they chose, not the ones you would have chosen.
3. Read `course/teacher-notes.md`. It holds Claude's observations and isn't authoritative: raise anything relevant with the student, and agree a change with them before making it.
4. If neither the notebook nor the feedback covers the last chapter, ask how it went. One short question is enough.

## The chapter
Save it as `course/chapters/NN-slug.md`. Match the voice and size of `01-heartbeat.md` until the student approves a different exemplar. Don't restyle chapters after their book yet; that waits for the analysis planned in `course/progress.md`.

- Open with what they'll have on screen, or have broken, by the end.
- Get something visible early.
- Choose a shape that suits the material, and don't use the same one as the previous chapter without a reason. Some shapes: it works, then goes wrong in an interesting way; build a tool the student asked for; attack your own code; read how somebody else did it; make the game better with no new ideas; a design question with no right answer.
- Where something goes wrong, let the problem be felt before it is explained. Ask for a prediction first, so the chapter still works for someone who avoids the mistake or sees it coming. Plan one main problem and at most one supporting one; the rest are optional extras.
- Pose problems and leave the design open. Don't dictate types, packages or interfaces. Say what must be true, not how.
- Make every task stand out. Explain first, then a bold line starting "**Your turn:**" that says what to do, with any steps numbered beneath it. Never leave an instruction inside a paragraph of explanation. Optional extras don't need the label.
- Be exact about what to build and how to experiment: what to run, what to watch, what to compare it with and what to write down. Define a unit or quantity before using it. Being exact about the task doesn't mean giving away the result.
- Where a wrong answer can look right, include a check that exposes it.
- Give code only for boilerplate that teaches nothing, and compile it first. Anything that is the lesson, they write.
- Introduce maths when something on screen needs it, with a picture or concrete numbers before notation.
- End with something to play with, look at or break. Use tests only where they help the student: fiddly maths, the wire protocol, item dupes.
- Put known techniques, real engines and further reading after the student's own attempt, folded in a `<details>` block. Link and credit. Never copy verbatim. Check that links load.
- Mark a natural stopping point, and keep extras clearly optional.
- Don't put solutions or strong spoilers in the chapter.

## Before handing it over
1. Have the `reference-builder` agent solve it from the chapter text alone. Fix whatever it found unclear or wrong. Its difficulty is not the student's difficulty.
2. Update `course/progress.md`, the syllabus if the plan moved, and the Outcome of any Open feedback this chapter acts on.
3. Tell the student it's ready in a line or two, with no spoilers.
