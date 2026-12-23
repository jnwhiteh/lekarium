# Teacher notes

Claude's own reading of discussions with the student. **These are not authoritative and don't justify a change to the course by themselves.** They're something to bring to a conversation with the student about how the course should change. The student's own words are in [feedback.md](feedback.md) and [notebook.md](notebook.md), and those win wherever they disagree with this file.

Newest last. Keep what was observed apart from what Claude guesses.

## 2026-12-22 · Chapter 1: from "work through three frames by hand" to "The problem"

**What happened**
- The student had gravity and bouncing working, and saw the box behave differently on different machines, as the chapter expects. They called it "slippage" but weren't sure what was happening.
- They said early on that they don't do well with pen and paper when they don't know what they're putting down. Claude responded with a table to fill in anyway.
- The first table (0.1 second frames) came out right first time. The second (0.05) took several rounds, all spent on arithmetic: a factor of ten, then the frame length left out, then time so far used in place of frame length. The student asked for the filled-in table.
- With the finished numbers side by side and one question about the first 0.1 seconds, they explained the cause themselves straight away.
- They then said the problem's formulation was confusing because of their distance from physics, and that there wasn't enough scaffolding. In the same message they proposed a clock independent of rendering.
- Claude suggested another drawing exercise. They said tables and lines don't work for their learning style, that the discussion helped more, and brought up server ticks themselves. They later added that tables might suit others.

**What seemed to help**
- Finished numbers with one pointed question, rather than producing the numbers.
- Restating the problem without physics, as a state transition given a length of time. The server tick idea came in their next message, though we can't say one caused the other.
- Their own backend vocabulary.

**What didn't**
- Hand arithmetic. It tested bookkeeping and hid the idea.
- Claude's first table had "Frame length" but no "Time so far" column. The student wrote the running time there, and the two were confused later.
- Claude's question about the slow machine "coming round" after a long frame wasn't clear at first.

**How it ended**
- Once the talk moved to ticks, a few exchanges took them to a full design: fixed-size ticks, as many per frame as the elapsed time allows, and the remainder carried forward. They supplied each piece themselves, prompted by one question at a time.
- The remainder came from World of Warcraft: they already carry leftover time forward in `OnUpdate` handlers. That was the strongest link to something they knew, and Claude hadn't thought to look there.
- They haven't built it yet. They plan to start on 2026-12-23.

**The student on the pace and the story, at the end**

> It feels like we're moving very slowly but I'm quite rusty and the way of teaching/talking/discussing is new to me. There isn't a ton of meat on the bones in the storiy, and that's what I've tkaen painful care to provide in the WoW book

- Claude's reading, to check with them: the chapter poses problems but gives too little narrative and explanation between them to carry a reader along. This may be the same gap as the missing scaffolding.
- Some of the slowness was Claude's doing: several exchanges went on hand arithmetic.

**The student on the hand arithmetic, afterwards**

> I think you're being too hard on yourself with the hand arithmetic. It has its place.. but it did kind of miss the whole point here. I know about server ticks and simulations and while you should not just jump directly to those, the table really did not help me (personally) get there without more.

- So the table wasn't wrong in itself. What was missing was the step from its numbers to an idea they already had. Claude never asked what they knew about simulations, which might have found it sooner.

**Questions to discuss, not decisions**
- What does "meat on the bones" mean to them here: more explanation, more worked examples, more of a running story, or something else? Which part of Chapter 1 felt thinnest?
- The composition study of their book is waiting for the extracts. Should it come sooner, given this?
- Could `OnUpdate` and other addon ideas be a regular way into new topics?
- Should the chapter offer the hand-worked frames as one route among several, with a small program or a finished table as another?
- Does "The problem" need a bridge that says what the experiment showed, and that the goal is agreement between machines rather than correct physics?
- Would a restatement for people without a physics background help there, or give too much away?
- Do later chapters lean on paper exercises in the same way? Chapters 2 and 4 each have at least one.

## 2026-12-23 · Chapter 1: building the tick loop

**What happened**
- The student built the whole loop on their own, then asked about one bug, which they took for a units or precision problem with `time.Duration`. The cause was a division that should have been a multiplication.
- Claude confirmed the units were fine and pointed at the printed `xDelta`. The student had already compared it with what they expected, so that told them nothing new.
- Asked to compare their own sum for 13.3 with the line of code, they found it at once. They fixed the next bug, gravity pointing up, after one more pointer.
- At the end: "That was fun!"
- After the freeze experiment they came up with a tick budget themselves. Claude then asked what happens to "the other 170" ticks, and they didn't know what that meant. The number came from Claude's own example, and their code has no leftover ticks.

**Claude's guesses**
- When they report a wrong number, they've probably worked out the right one already. Asking for it, or starting from it, would save a round.
- Comparing how they got the right number with what the code does worked well. This was a small sum with a clear purpose, unlike the earlier tables.
