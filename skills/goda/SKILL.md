---
name: goda
description: Analyze Go dependencies with the goda CLI. Use when investigating why a package or module is depended on, mapping or pruning a dependency graph, breaking down binary size by symbol or package, or finding which packages block linker dead code elimination. For unused functions, use deadcode.
---

# goda

Read [goda.md](goda.md) and answer dependency questions with goda expressions instead of chasing imports by hand.

If `goda` is not on `PATH`, look for it in `go env GOBIN`, or in the
`bin` directory of the first `go env GOPATH` entry when GOBIN is
empty, and run it by full path. Install it only when it is in neither
place, with `go install github.com/loov/goda@latest`.
