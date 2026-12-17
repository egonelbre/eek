---
name: nfix
description: Fix numbered review findings in parallel. Honor exclusions and per-finding instructions, add regression checks and fold fixes into private unpushed commits where possible. Keep history linear.
argument-hint: "[instructions]"
disable-model-invocation: true
---

# nfix

Read [nfix.md](nfix.md) and apply it to the review.

Instructions: $ARGUMENTS

If that line is empty or holds an unreplaced placeholder, take the
instructions from the user's text after the skill name.
