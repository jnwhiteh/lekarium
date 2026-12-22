---
name: course-feedback
description: Record the student's feedback on the Lekarium course in their own words, with context, then act on it.
argument-hint: "[your feedback, in your own words]"
disable-model-invocation: true
model: opus
---

The student's feedback, exactly as typed:

<feedback>
$ARGUMENTS
</feedback>

If that's empty, ask what's on their mind and use their reply.

## 1. Record it first
Append an entry to the end of `course/feedback.md` before acting, so nothing is lost. Never edit or tidy earlier entries, except to update their **Outcome**.

```
## YYYY-MM-DD HH:MM · short topic

> Their words, verbatim. Keep typos, swearing, emphasis and line breaks.

**Context:** where they were and what this refers to
**Our reading:** what we took it to mean, in a sentence
**Outcome:** Open
```

- Quote everything they wrote. Don't correct, trim or paraphrase inside the quote. Leave out only secrets such as passwords or keys, marked `[removed]`.
- Take the time from `date`. For context, use `course/progress.md`, the conversation, and recent changes in their code where relevant. Include the chapter and section, what they were attempting, and the commit if there is one. A few lines, only what a later reader needs.
- Keep our interpretation out of their quote, and mark guesses as guesses.
- Never put solutions, or the cause of a bug they haven't found, in the entry.

## 2. Then act
- **Small and clear, within `course/`:** do it. Examples: a confusing sentence, a dead link, a syllabus topic.
- **About how Claude behaves:** if they've plainly asked for a change, edit `CLAUDE.md` or the relevant skill or agent, and show them the wording. If you're inferring it, ask first.
- **Large, or could be read two ways:** say what you'd change and ask.
- **About size, pace or difficulty:** usually leave the current chapter alone. Leave the entry Open for `/lesson` to use in the next one.
- **Just a feeling, or praise:** recording it is enough. Don't invent work. Note what to keep doing.
- **Contains a bug report or "I'm stuck":** the rule in `CLAUDE.md` still applies. One place to look, then stop.

Feedback is never permission to edit their code, open `reference/`, run Fable or commit. If it leads to a real decision, add it to `course/decisions.md`.

## 3. Close the loop
Update **Outcome** to what happened: `Done: ...`, `Open: ...` or `Noted`. Then tell them in a sentence or two what you understood and what changed. If you disagree with the feedback, say so and why.
