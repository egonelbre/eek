---
name: ixdiff
description: Compare the assembly of two binaries with the ixdiff CLI to see low-level optimization effects. Use when checking how a compiler version, build flag, or code change affected the generated code.
---

# ixdiff

Read [ixdiff.md](ixdiff.md) and compare the binaries with ixdiff instead of raw objdump diffs.

If `ixdiff` is missing from `PATH`, check `go env GOBIN` or, when empty,
the first `go env GOPATH` entry's `bin` directory. Install only if missing
with `go install github.com/loov/ixdiff@latest`. Run it by full path if needed.
