# Decisions

Newest last. Each says what we chose and why, so a later agent, or a later us, can tell whether the reason still holds.

- **2026-12-22: Server-authoritative, not lockstep.** Lockstep gives every client the full game state, which makes maphacks possible. We send only what a player may know.
- **2026-12-22: Ebitengine from Part 1, raw OpenGL first.** The OpenGL part shows what Ebitengine provides. Ebitengine calls stay in one package; we extract a backend interface only when there's a second real backend.
- **2026-12-22: Golem and other engines are for reading, not depending on.** We study them after the student has had their own go, credit them, and never copy verbatim.
- **2026-12-22: Chapters pose problems, not specs.** They're written for a person to enjoy. The student picks the abstractions. Tests appear only where they help the student.
- **2026-12-22: No solutions without permission.** When the student is stuck, point to one place to look and don't offer more.
- **2026-12-22: The reference solver is an isolated agent.** In a skill, solutions could leak into the conversation.
- **2026-12-22: We don't promise identical simulation across processor types.** Go's floating-point results can differ between architectures. The server is authoritative, so clients get corrected rather than having to match it exactly. Revisit in Part 6, and before relying on replays in Part 12.
- **2026-12-22: Design ahead, write late.** Claude can prepare design notes several chapters ahead while the student works, but only the next chapter is written in full. Finished chapters written too early would ignore the student's code and feedback.
- **2026-12-22: Agents never take window focus.** The student works on the same computer, and a stray window can swallow their typing.
- **2026-12-22: Claude changes repo files with Edit or Write, not the shell.** The guard checks those tools by exact path, but can only pattern-match shell commands: it raised a false alarm over a sentence naming a student file, and it can't see inside a saved script. We kept the guard as it is, since stricter patterns would add false alarms without closing the gap.
- **2026-12-22: Every task gets a bold "Your turn" line.** Explanation first, then what to do, with steps numbered beneath. The student missed a task buried in a paragraph. The rule is in the lesson skill.
- **2026-12-22: Test a chapter's key moment before writing the chapter.** Small experiments for Chapters 2 to 8 found planned moments in most of them that wouldn't have happened as described. Results are in `course/design/findings/`, with spoilers.
- **2026-12-22: A small game comes before the split.** An invaders-style game against the computer (the student's idea) arrives in Part 1, and Parts 2 to 5 grow it towards defend-the-core. Otherwise the first game was probably more than twenty chapters away.
- **2026-12-22: Updates are made per player from the start, and a client with no graphics keeps working.** Fog of war relies on the first; the second shows us early if the client starts reaching into the simulation. Byte encoding and the delay knob wait for Part 6, next to the tools that deal with lag.
- **2026-12-22: Chapters come in several shapes.** "It works, then it breaks" would get repetitive, and falls flat for someone who avoids the mistake. One main problem per chapter, and at most one supporting one. The rule is in the lesson skill.
- **2026-12-22: The big game supports a human opponent, but the computer is the default.** The student's choice. Part 5's rules must allow for an opposing side from the start, so that Parts 6 to 8 can put a person there without redesigning the game. Part 1's invaders game is only against the computer.
- **2026-12-22: Study the student's book as a whole, later, for composition and voice.** A first read of three chapters showed it's useful, but the student would rather have a proper analysis once the extracts are done than notes from a sample. Its text stays out of this repo; only distilled observations come in.
- **2026-12-22: Draft a part ahead, then adapt.** Replaces "Design ahead, write late". Chapters 3 to 5 are drafted in full now, tested and solved by the builder on top of its own earlier solutions. Each gets a revision from the student's code and feedback before it's handed over. The student's reasoning: adapting something that exists is probably easier than waiting to create it. We stop at the end of Part 0, so that Part 1 can learn from how it went.

## Fable log

Each run was approved first. If this stops earning its cost, we stop.

| Date | Purpose | Rough usage | Did it change anything? |
|---|---|---|---|
| 2026-12-22 | Big-picture review of the whole course plan: order, network foundations, pace, gaps, first showable game, chapter shape. Report, with spoilers: `design/review-syllabus.md` | About 78,000 tokens, 3 minutes, one agent | Yes. An early game in Part 1, a lighter Part 0, per-player updates from the split onwards, varied chapter shapes, and sound and behaviour trees moved. We added interface work, which it missed, and turned down its delay test at the end of every part. |
