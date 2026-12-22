# Spoilers: syllabus review

Student: stop here. This review discusses planned chapters and gives away their problems.

One Fable run, 2026-12-22. Read: `CLAUDE.md`, syllabus, decisions, progress, feedback, Chapters 1 and 2, `engine/main.go`, `design/02.md` to `08.md`, the lesson skill, and parts of `findings/06.md` and `08.md`. Nothing was run. `reference/` was not opened.

Six findings, ranked. Three Sure, three Suspect.

---

## 1. There is no game until Part 5, and Chapter 8 needs one. **Sure**

**Claim.** Put a tiny defend-the-core at the end of Part 1, before the split, and let every later part improve that same game.

**Evidence.**
- Syllabus: the first thing with rules is Part 5. By the coordinator's arithmetic that is past Chapter 20. Chapter 1 took about two hours for two of its six tasks, so a chapter is two or three evenings and the first game is forty-odd evenings away.
- `design/08.md`, moment 1: the hostile bot "attacks from any distance or without waiting" and moves other characters. But nothing in `design/06.md` or `07.md` gives the world anything to lose. Chapter 7's attack is an animation with no target. A bot that cheats in a world with no health, no score and no core gets away with nothing anyone can see. The key moment of the chapter the student is best placed to enjoy is hollow as planned.
- `design/07.md` asks "does the server need to know when the punch lands?" With nothing to hit, that question has no stakes either.
- The pieces already exist by Chapter 7: followers that walk towards a point (Ch 6), distance between two points (Ch 6, which is a collision test for circles), an attack (Ch 7), text for a score (Ch 3).

**Smallest change.** One short chapter between 7 and 8, or the back half of 7: a thing in the middle, ghosts that walk straight at it, a punch that removes them, a count that ends the game. No tiles, walls or pathfinding. Then Chapter 8 splits a game, and the bot can cheat at something. Parts 2 to 4 each become "the game gets better" (a map, walls and projectiles, enemies that go round walls) instead of three techniques in a row. Part 5 becomes towers, waves and balance on a game that already exists, which also relieves it (see finding 6).

**Cost if ignored.** Parts 2, 3 and 4 are about twelve chapters of technique with nothing to play. The student said they like "something visible"; a walking character stops being that after a week.

**Strongest objection.** A game this early will be thrown-together, and the student may over-build it (they did in "Make it move", feedback 20:16). Answer: state what's out of scope as plainly as the revised "Make it move" now does.

**Decide by:** before Chapter 7 is written.

## 2. Nobody has said what the game is, and three parts depend on the answer. **Suspect**

**Claim.** Two facts about the game change what Parts 3, 4, 5, 7 and 8 teach, and the plan assumes different answers in different places.

- **How the hero is steered.** Chapter 6 teaches both keys and click-to-move. `design/08.md` assumes commands like "walk to here". Part 3 teaches sliding along walls, which is a held-key problem; a click-to-move hero with pathfinding rarely slides. Part 7's prediction and reconciliation bite hard with held keys and are mild with click-to-move, where the lesson is mostly interpolation. "DOTA flavour" says click. The syllabus's most exciting network part is built for keys.
- **Who is on the other side.** Part 5 is "towers, waves, a core to lose", which reads as one player against the computer. Part 8 is "you can't see what I'm building", which needs an opponent. If Part 5's rules are designed for one side, Parts 6 to 8 redesign the game while also teaching networking.

**Smallest change.** Not a chapter: a conversation with the student, and half a page they write. It's their game and they'll enjoy deciding. Then one line each in the syllabus. If the answer is two sides, Chapter 8's bot is the natural first opponent in Part 5.

**What would settle it:** asking them.

**Cost if ignored.** A part that teaches a technique the game doesn't need, or a rules rewrite in the middle of Part 6.

**Decide by:** before Part 3 for steering; before Part 5 for sides.

## 3. The split isn't felt between Chapter 8 and Part 6, and one promise isn't kept. **Sure** on the promise, **Suspect** on the erosion

**Evidence.**
- Syllabus, "How the client/server split arrives", step 4: updates are "already built per player". Neither `design/08.md` nor `findings/08.md` requires or asks this. A sound design sends one world update to everyone, and then fog of war in Part 8 is a rebuild of the update path, not a filter.
- Between Chapter 8 and Part 5 the connection has no delay and no second party. Picking, collision feedback, AI and towers are all written in that period. If the client quietly calls into the simulation ("what's under the cursor?"), nothing on screen goes wrong for about fifteen chapters.

**Requirements worth making early, because they're dear later:**
1. In Chapter 8, the update is built *for a recipient*, even while every recipient gets the same thing. Asking "is the bot told what you're told? Should it be?" is enough.
2. From Chapter 8 on, the bot stays alive: every new feature must be playable by a client with no graphics. This is the only standing check on the boundary, and it pays again as a balance tool in Part 5 and a load generator in Part 12.
3. A delay counted in whole ticks, default zero, turned up once at the end of each part as a "be horrible to it". This challenges the "no delay knob, resist" line in `design/08.md`. For this student it's a queue, minutes of work, and it's what makes a cheat across the boundary show while it's cheap. It's a close call: delay makes things feel bad two parts before there are tools to fix it. Keeping it a test, not a setting, is the defence. It could arrive at the start of Part 2 instead.

**Safe to leave late:** byte encoding, sequence numbers and acknowledgements, changes versus whole state, movement code the client can re-run (rebuilding that in Part 7 is the lesson), anything about floating point.

**Also:** step 2 puts encoded bytes in Part 5, one part before wire formats are taught, and in the part that already carries the first game. Move it to the opening of Part 6.

**Decide by:** before Chapter 8 is written.

## 4. Chapters carry more planned trouble than this student needs. **Suspect**

**Evidence.**
- Feedback 19:13: one short section of Chapter 1 produced flicker, resize stalls, callbacks and Retina units, none of them planned, and took most of an hour. They found it "very helpful". This student makes their own trouble by poking at things.
- `design/03.md` plans five moments plus a text section. `design/04.md` plans five. Chapter 2 has four breakages, an error reporter, colour, spin, the open problem and a shader playground.
- Feedback 20:16: they'd sooner have one clean illustration than three ("I don't think the 'three machines' thing is very useful here").
- Nothing before Chapter 5 responds to a key or the mouse, apart from an optional extra in Chapter 1. That's four chapters of watching.

**Smallest change.** One key moment and at most one supporting one per chapter; the rest become optional or go. Give text its own short chapter after 3: they've asked for an FPS counter twice, and it's a chapter with a different shape (finding 5). Let something follow the mouse or keys by Chapter 3.

**What would settle it:** how long the rest of Chapter 1 and all of Chapter 2 take, and their first notebook entry. One evening is thin evidence.

**Cost if ignored.** Part 0 runs to a dozen evenings and feels like a toll. I looked at challenging "raw OpenGL first" and didn't: the feedback shows them enjoying exactly this digging. Trim it, don't cut it.

**Decide by:** before Chapter 3 is written.

## 5. The one chapter shape: a real problem, but smaller than feared. **Suspect**

**Evidence.**
- The lesson skill requires it of every chapter: "let it go wrong in an interesting way".
- The surprise often won't fire. The design notes already say "don't promise" for moments in Chapters 6, 7 and 8. In `engine/main.go` the student paced the crossing by elapsed time over a duration, not by adding a step each frame: a habit that sidesteps a whole class of planned mistake. Chapter 1 had to grow a fallback paragraph for a box that behaves.
- By Chapter 5, "it's suspiciously easy" will be read as "here comes the trap".

**Why it's smaller than feared.** Seeing the trap coming doesn't spoil it when the task is to predict what happens. Chapters 2 and 4 already ask for predictions. A correct prediction is a win; a failed surprise is a flat chapter.

**Smallest change.** Reword the skill's line so the shape is one of several, and make "predict, then run" the standing form of any planned moment. Shapes that fit naturally:
- **Build a tool you've asked for**: the text chapter; pause and step; the delay test.
- **You are the attacker**: already planned for Chapter 8, the maphack in Part 8, dupes in Part 9. This is the right default for the home-ground parts.
- **Read someone else's**: Chapter 5's comparison of batchers; later, a real engine's netcode. `decisions.md` already allows it.
- **No new ideas**: the last chapter of each part. Make the game better with what you have and show someone.
- **No right answer**: rules and balance in Part 5, judged by playing.

**What would settle it:** whether they call a moment early in Chapters 2 to 4.

**Decide by:** before Chapter 5.

## 6. Three rows of the syllabus are in the wrong place. **Sure**

- **Part 4 teaches six techniques before any game uses them.** A*, flow fields, steering, state machines and behaviour trees all sit ahead of Part 5. Waves need one way of getting to the core and a small state machine. Behaviour trees belong with Part 10's characters. Steering is half done in Chapter 6.
- **Part 11 holds sound, particles and game feel until after the RPG.** These are the cheapest fun in the course and they're what makes a game worth showing. Spread sound and a few particles into the no-new-ideas chapters from Part 1 on; keep lighting and serious shaders in Part 11. Trade: Part 11 shrinks, which is fine.
- **Part 9 trades items before Part 10 invents them.** Keep the order, since the vault is what they're excited about, but Part 5's game should leave behind something worth owning. One sentence in the syllabus.

Part 5 as written holds the first game, balance, extracting the engine, encoding and the delay knob. Findings 1 and 3 take three of those away.

**Decide by:** before Part 4.

---

## Leave alone

- **Design ahead, write late, test the moment first.** The corrections in the design notes are the best thing in the repo.
- **Written-down choices that come back:** Chapter 1's "now break it" for Part 6, Chapter 5's old-or-guessed positions for Part 7, Chapter 7's animation question for Chapter 8. Don't answer them early.
- **Chapter 2's given ceremony, then extending it,** and the corner check for answers that only look right.
- **Maths arriving only when the screen needs it:** no matrices before a camera, no dot product before a wall.
- **Chapter 8 kept brief,** with harder questions, the same door for the bot, and its two tests.
- **"Say what must be true, not how."** The student's code shows they'll design their own way regardless.
- **The Rust client last,** as the test of the protocol.

## Looked into and dropped

- Part 0's code being discarded at Chapter 5: that's the point of the part.
- GLSL fading before Part 11: real, but Ebitengine's shader language differs anyway; reintroduce then.
- Floating point across machines: the decision already covers it, with dates to revisit.
- Line of sight in Part 8 leaning on Part 2's map: a long gap, but the code will still be there.
- Command and update tick numbers: Chapter 8's replay test already brings them in.
