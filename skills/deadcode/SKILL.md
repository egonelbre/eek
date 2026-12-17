---
name: deadcode
description: Find unreachable functions in Go programs with the deadcode CLI. Use when hunting unused functions before a refactor or deletion sweep, or checking whether a function is still called and by what path. For packages where reflection keeps methods in a binary, use goda.
---

# deadcode

Read [deadcode.md](deadcode.md) and let the call-graph analysis decide what is dead instead of grepping for callers.

If `deadcode` is not on `PATH`, look for it in `go env GOBIN`, or in the
`bin` directory of the first `go env GOPATH` entry when GOBIN is
empty, and run it by full path. Install it only when it is in neither
place, with `go install golang.org/x/tools/cmd/deadcode@latest`.
