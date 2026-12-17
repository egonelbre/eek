---
name: gorelo
description: Refactor Go code with the gorelo CLI, which rewrites references in loaded Go packages across build constraints. Use when moving, renaming or removing Go declarations, renaming struct fields, parameters or locals, converting functions to or from methods, or splitting a package.
---

# gorelo

Read [gorelo.md](gorelo.md) for rule syntax. Check `gorelo skill` or
`gorelo help` for support in the installed version. If a rule is
missing, use a compatible version separately or report the mismatch.
Keep pinned tools intact.

Check `go env GOWORK`. An active workspace can extend edits to other
modules. Review every path in `gorelo check <rules>` and apply only
if all edits fit the requested scope. Afterward, search for remaining
references, including fixtures in `testdata` and directories starting
with `.` or `_` that package loading can skip.

If `gorelo` is not on `PATH`, look for it in `go env GOBIN`, or in the
`bin` directory of the first `go env GOPATH` entry when GOBIN is
empty, and run it by full path. Install it only when it is in neither
place, with `go install github.com/loov/gorelo@latest`.
