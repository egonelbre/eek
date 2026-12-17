---
name: nreview
description: Parallel code review. Splits the review into N slices by aspect or by part of the code, runs one read-only worker per slice, and reports every finding.
argument-hint: "[N] [scope or focus]"
disable-model-invocation: true
---

# nreview

Read [nreview.md](nreview.md) and run the review it describes.

Arguments: $ARGUMENTS

If that line is empty or holds an unreplaced placeholder, as in Codex, take
the arguments from the text the user wrote after the skill name.
