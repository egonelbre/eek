---
name: benchstat
description: Compare Go benchmark results with the benchstat CLI. Use when running or comparing Go benchmarks, measuring a performance change, or deciding whether a benchmark difference is real or noise.
---

# benchstat

Read [benchstat.md](benchstat.md) and compare benchmark runs with benchstat instead of eyeballing single-run numbers.

If `benchstat` is missing from `PATH`, check `go env GOBIN` or, when empty,
the first `go env GOPATH` entry's `bin` directory. Install only if missing
with `go install golang.org/x/perf/cmd/benchstat@latest`. Run it by full path if needed.
