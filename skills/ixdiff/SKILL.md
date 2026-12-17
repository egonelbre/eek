---
name: ixdiff
description: Compare the assembly of two binaries with the ixdiff CLI to see low-level optimization effects. Use when checking how a compiler version, build flag, or code change affected the generated code.
---

# ixdiff

Read [ixdiff.md](ixdiff.md) and compare the binaries with ixdiff instead of raw objdump diffs.

If `ixdiff` is not on `PATH`, look for it in `go env GOBIN`, or in the
`bin` directory of the first `go env GOPATH` entry when GOBIN is
empty, and run it by full path. Install it only when it is in neither
place, with `go install github.com/loov/ixdiff@latest`.
