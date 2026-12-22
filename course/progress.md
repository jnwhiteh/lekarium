# Progress

**Student:** Part 0, Chapter 1. Finished "Make it move"; "Make it bounce" is next. Their box already turns round at the side walls. Notes are in `course/feedback.md`; read them before revising Chapter 1 or finishing Chapter 2.
**Claude:** waiting for the student to finish Chapter 1. Design notes for Chapters 2 to 8 and a draft of Chapter 2 are done.

| Chapter | Status | Notes |
|---|---|---|
| [1. A window with a heartbeat](chapters/01-heartbeat.md) | In use | Solved by the builder, then revised from its report. Tasks since relabelled "Your turn". "Make it move" simplified from the 20:16 feedback: no walls, `SwapInterval(0)` only, printed frame count; the slow machine now arrives in "Make it bounce". The revised text hasn't been re-solved. |
| [2. A triangle, and what the GPU wants from you](chapters/02-triangle.md) | Draft | Solved by the builder from its text. Wording changed since: task labels, the corner check, the `go doc` tip, and the builder's own points. Don't hand over until Chapter 1 is finished. |
| 3 to 8 | Planned | Notes in `design/`, test results in `design/findings/`. Both have spoilers. |

## Next for Claude

When the student finishes Chapter 1:
1. Read their code, notebook and feedback.
2. Finish Chapter 2: fit it to their names and loop, adjust its size, and check the changed passages again with `reference-builder`. Then hand it over.
3. Revise Chapter 1's box section from the 19:13 entry in `course/feedback.md`. The later entry on wall collisions is about sizing future chapters.

Don't write Chapter 3 until Chapter 2 is under way.

## Waiting on the student
- **Chapter 7 art:** candidates are listed in `design/07.md`. Not urgent.
- **A Fable review of the syllabus:** proposed, waiting for a yes.

## Not verified
- Nothing for Chapters 2 to 8 has been judged on a real screen. Chapters 2 to 4 were drawn offscreen; 5 was checked by reading Ebitengine's source, plus one short run; 6 to 8 by windowless programs.
- Chapter 3's closing section on text hasn't been tested, and may make that chapter too long.

## Loose ends
- The student asked for an on-screen FPS counter during Chapter 1. Bitmap text closes Chapter 3, ready to measure Chapter 4. They may have a title-bar version already; check their code first.
- The TA cases in `.claude/skills/ta/cases.md` have never been run.
- The guard has refused real writes by the builder. Its "ask" prompt has only been tested with sample calls.
- The builder's older Chapter 1 programs still open windows that take focus. They must be updated before they're run again. There's now a shared headless window package for this in `reference/`.

## Keeping this file useful
Whoever finishes a piece of work updates this file before stopping: what's done, what's next, what's unverified. Replace old status rather than adding to it.
