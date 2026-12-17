---
name: nreview
description: Parallel code review with N read-only workers. Reports every finding and suggests changes to code structure, tests or lint rules that prevent or catch recurring mistakes.
argument-hint: "[N] [scope or focus]"
disable-model-invocation: true
---

# nreview

Read [nreview.md](nreview.md) and run the review it describes.

Arguments: $ARGUMENTS

If that line is empty or holds an unreplaced placeholder, as in Codex, take
the arguments from the text the user wrote after the skill name.
