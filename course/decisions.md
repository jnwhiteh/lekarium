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

## Fable log

Each run was approved first. If this stops earning its cost, we stop.

| Date | Purpose | Rough usage | Did it change anything? |
|---|---|---|---|
