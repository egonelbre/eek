---
name: go-performance
description: Read Go compiler diagnostics and generated assembly via -gcflags (-m, -S, bounds-check debug) and objdump. Use when checking whether a value escapes to the heap, why a function isn't inlined, where bounds checks remain, or what assembly a function compiles to. For runtime cost, use pprof and benchstat. To compare two builds, use ixdiff.
---

# go-performance

Read [go-performance.md](go-performance.md) and get the answer from the compiler's own diagnostics instead of guessing at escape or inlining behavior.
