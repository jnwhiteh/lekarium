# Progress

*Last checked against the repo: 2026-12-23, when Chapter 1's code moved to `engine/ch01`.*

**Student:** Finished Part 0, Chapter 1 on 2026-12-23, and says they're done with it. Their answer to "The problem" is fixed-size ticks, with leftover time carried into the next frame. The state at tick 600 is identical on their fast and slow machines (results are in a comment in `main.go`), and Claude got the same digits running their `RunTick` with no window, assuming a 1920×1080 framebuffer. The "yours" machine isn't recorded. From "Now break it" they've reported only the freeze: the box jumps to the right place, and they suggested a budget of ticks per frame. Whether to keep or drop the ticks over budget is left for Part 6. They know the box's right wall is wrong and are leaving it, since this code will be thrown away. The notebook has no entries, and they don't plan to add any unless needed. Notes are in `course/feedback.md`; read them before revising Chapter 1 or finishing Chapter 2. `course/teacher-notes.md` has Claude's own observations: not authoritative, only input to discussing changes with the student.
**Their code** has a directory per chapter, so old attempts stay runnable without being carried along (their choice, 2026-12-23). So far that's one file, `engine/ch01/main.go`, moved unchanged from `engine/main.go`; older notes use the old path. Chapter 2 goes in `engine/ch02/`. A `GameState` struct holds position and signed velocity as floats in framebuffer pixels. `RunTick` advances it by one sixtieth of a second, and `drawGamestate` draws it separately, once per frame. The loop runs as many ticks as the elapsed time allows and carries the remainder. The freeze experiment, a three-second sleep at tick 43, is still in; the print at tick 600 is gone. The older `drawGravity` and `drawMoving` are still there, unused. A `-slow` flag gives the slow machine; without it, `SwapInterval(0)` is on, so there's no way yet to run the "yours" machine.
**Claude:** Chapters 2 to 5, the rest of Part 0, are drafted. Design notes run up to Chapter 10. The Fable review's changes are applied; the report is `design/review-syllabus.md` (spoilers).

| Chapter | Status | Notes |
|---|---|---|
| [1. A window with a heartbeat](chapters/01-heartbeat.md) | In use | Solved by the builder, then revised from its report. Tasks since relabelled "Your turn". "Make it move" simplified from the 20:16 feedback: no walls, `SwapInterval(0)` only, printed frame count; the slow machine now arrives in "Make it bounce". "Make it bounce" rewritten from the 21:34 feedback to say exactly what to build and observe. The revised text hasn't been re-solved. |
| [2. A triangle, and what the GPU wants from you](chapters/02-triangle.md) | Ready for the student | Fitted to their Chapter 1 program on 2026-12-23. Paper exercises now have a code route too, and the check at the end was rewritten. The builder solved it from their program and tested the new check; two wording fixes to that check came afterwards (where to park the box in step 3, and what to watch in the final run). Optional exercises unchanged, as they asked. TA notes, with spoilers, are in `design/02.md`. |
| [3. A sprite](chapters/03-sprite.md), [4. Words on the screen](chapters/04-words.md), [5. A hundred thousand sprites](chapters/05-crowd.md) | Draft | Solved by the builder from their text, then revised from its report and the 21:34 feedback on precision. The revised passages were re-checked twice; only the last wording fix in Chapter 5 (a key that jumps to 100,000) came after that. Results, with spoilers, are in `design/findings/03-05-solve.md` and `findings/text.md`. Don't hand over until the chapter before is finished. |
| 6 to 10 | Planned | Notes in `design/`, test results in `design/findings/`. Both have spoilers. |

**Chapters were renumbered after the syllabus review; the design files were not.** Inside the notes and findings, chapter numbers are the old ones.

| Chapter now | Notes |
|---|---|
| 3. A sprite | `design/03.md` |
| 4. Words on the screen | `design/text.md` |
| 5. A hundred thousand sprites | `design/04.md` |
| 6. Somebody else's loop | `design/05.md` |
| 7. Which way, and how far | `design/06.md` |
| 8. Hold the line | `design/first-game.md` (new, untested) |
| 9. Walk like you mean it | `design/07.md` |
| 10. Cut it in half | `design/08.md` |

## Next for Claude

The student has Chapter 2. Before handing over any draft, revise it from the student's code, notebook and feedback.

1. When they finish Chapter 2, do the same for Chapter 3: read their code and feedback, fit it, and check the changed passages with `reference-builder`.
2. Ask again about the story being thin. On 2026-12-23 they weren't sure there's one answer, and wanted to read Chapter 2 first. Its last section asks which part felt thin. The other questions in `course/teacher-notes.md` are still open; don't revise chapters from those notes until they've agreed what to change.
3. For paper exercises, they chose to offer both routes, on paper and in code, with the TA ready to lead more. Done in Chapter 2 and the TA skill. Chapters 3 to 5 still need it.
4. Revise Chapter 1's box section from the 19:13 entry in `course/feedback.md`. The later entry on wall collisions is about sizing future chapters.

Don't write Part 1's chapters until we've seen how Part 0 went.

### Planned revisions
Agreed with the student as something to carry into future revisions and new chapters. Not started: on 2026-12-23 they asked for no changes to the optional exercises yet, and said "Not yet" again when asked about Chapter 2's. Check with them before starting.

- **Optional exercises, in every chapter.** From the 2026-12-23 15:15 entry in `course/feedback.md`. Claude's proposal: offer fewer, and give each one the function or idea it needs, a first step, and what you should see when it works.
- **Keyboard input.** Teach it before anything relies on it. Nothing in Chapters 1 to 5 explains it, yet Chapter 1 suggests keys as an optional extra, and Chapters 4 and 5 need them in their main tasks.

## Waiting on the student
- **Animation chapter art (Chapter 9):** candidates are listed in `design/07.md`. Not urgent.
- **How the big game's hero is steered,** by keys or by clicking. The invaders game uses keys. Settle it before Part 3.
- **Composition and voice, from their book.** Planned, not started: wait for the student to say the extracts are done, then analyse them as a whole rather than sampling. Don't draft voice notes or restyle chapters before then.
  - The student will say where the extracts are when they're ready. A first read of three chapters on 2026-12-22 showed the approach works.
  - Never copy the book's text into this repo, or quote it in lessons or docs. Only distilled observations belong here.
  - Study composition (how a chapter is built and paced) as well as voice. The book explains results straight away; the course lets the student predict and struggle first, so don't import that part unthinkingly.
  - The book is co-authored and edited. Ask which parts sound most like the student, and cross-check against their own words in `course/feedback.md`.
  - Proposed after the analysis, not yet agreed: a one-page voice guide for the lesson skill, tested on a few rewritten passages before any chapter changes.

## Not verified
- Nothing from Chapter 2 on has been judged on a real screen. By design file: 02 to 04 were drawn offscreen; 05 was checked by reading Ebitengine's source, plus one short run; 06 to 08 by windowless programs.
- The invaders chapter is untested. Things to check are in its notes.
- In Chapters 3 to 5, nothing that needs a real pointer, key presses or resizing has been tried.

## Loose ends
- The student asked for an on-screen FPS counter during Chapter 1. It's now Chapter 4, ready to measure Chapter 5. As of ee30c62 their code has no counter of any kind; check again before handing over Chapter 4.
- The TA cases in `.claude/skills/ta/cases.md` have never been run.
- The guard has refused real writes by the builder. Its "ask" prompt has only been tested with sample calls.
- The builder's older Chapter 1 programs still open windows that take focus. They must be updated before they're run again. There's now a shared headless window package for this in `reference/`.

## Keeping this file useful
Whoever finishes a piece of work updates this file before stopping: what's done, what's next, what's unverified. Replace old status rather than adding to it.
