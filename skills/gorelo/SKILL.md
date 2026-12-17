---
name: gorelo
description: Refactor Go code with the gorelo CLI, which updates all references in the module across build constraints. Use when moving, renaming or removing Go declarations, renaming struct fields, parameters or locals, converting functions to or from methods, or splitting a package.
---

# gorelo

Read [gorelo.md](gorelo.md) and drive the refactor with gorelo rules instead of hand-editing references.

If `gorelo` is not on `PATH`, look for it in `go env GOBIN`, or in the
`bin` directory of the first `go env GOPATH` entry when GOBIN is
empty, and run it by full path. Install it only when it is in neither
place, with `go install github.com/loov/gorelo@latest`.
