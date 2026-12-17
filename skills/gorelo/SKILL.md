---
name: gorelo
description: Refactor Go code with the gorelo CLI, which rewrites references across build constraints. Use when moving or renaming Go declarations or struct fields, converting functions to or from methods, or splitting a package.
---

# gorelo

Read [gorelo.md](gorelo.md) and drive the refactor with gorelo rules instead of hand-editing references.

If `gorelo` is missing from `PATH`, check `go env GOBIN` or, when empty,
the first `go env GOPATH` entry's `bin` directory. Install only if missing
with `go install github.com/loov/gorelo@latest`. Run it by full path if needed.
