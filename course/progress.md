# Progress

**Student:** Part 0, Chapter 1. Finished "Make it move"; "Make it bounce" is next. Their box already turns round at the side walls. Notes are in `course/feedback.md`; read them before revising Chapter 1 or finishing Chapter 2.
**Claude:** waiting for the student to finish Chapter 1. A draft of Chapter 2 and design notes up to Chapter 10 are done. The Fable review's changes were approved and applied on 2026-12-22 to the syllabus, design notes and lesson skill; the report is `design/review-syllabus.md` (spoilers).

| Chapter | Status | Notes |
|---|---|---|
| [1. A window with a heartbeat](chapters/01-heartbeat.md) | In use | Solved by the builder, then revised from its report. Tasks since relabelled "Your turn". "Make it move" simplified from the 20:16 feedback: no walls, `SwapInterval(0)` only, printed frame count; the slow machine now arrives in "Make it bounce". The revised text hasn't been re-solved. |
| [2. A triangle, and what the GPU wants from you](chapters/02-triangle.md) | Draft | Solved by the builder from its text. Wording changed since: task labels, the corner check, the `go doc` tip, and the builder's own points. Don't hand over until Chapter 1 is finished. |
| 3 to 10 | Planned | Notes in `design/`, test results in `design/findings/`. Both have spoilers. |

**Chapters were renumbered after the syllabus review; the design files were not.** Inside the notes and findings, chapter numbers are the old ones.

| Chapter now | Notes |
|---|---|
| 3. A sprite | `design/03.md` |
| 4. Words on the screen | `design/text.md` (new, untested) |
| 5. A hundred thousand sprites | `design/04.md` |
| 6. Somebody else's loop | `design/05.md` |
| 7. Which way, and how far | `design/06.md` |
| 8. Hold the line | `design/first-game.md` (new, untested) |
| 9. Walk like you mean it | `design/07.md` |
| 10. Cut it in half | `design/08.md` |

## Next for Claude

When the student finishes Chapter 1:
1. Read their code, notebook and feedback.
2. Finish Chapter 2: fit it to their names and loop, adjust its size, and check the changed passages again with `reference-builder`. Then hand it over.
3. Revise Chapter 1's box section from the 19:13 entry in `course/feedback.md`. The later entry on wall collisions is about sizing future chapters.

Don't write Chapter 3 until Chapter 2 is under way.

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
- The text and invaders chapters are untested, and so is the sprite following the mouse in Chapter 3. Things to check are in their notes.

## Loose ends
- The student asked for an on-screen FPS counter during Chapter 1. It's now Chapter 4, ready to measure Chapter 5. They may have a title-bar version already; check their code first.
- The TA cases in `.claude/skills/ta/cases.md` have never been run.
- The guard has refused real writes by the builder. Its "ask" prompt has only been tested with sample calls.
- The builder's older Chapter 1 programs still open windows that take focus. They must be updated before they're run again. There's now a shared headless window package for this in `reference/`.

## Keeping this file useful
Whoever finishes a piece of work updates this file before stopping: what's done, what's next, what's unverified. Replace old status rather than adding to it.
