---
name: benchstat
description: Compare Go benchmark results with the benchstat CLI. Use when running or comparing Go benchmarks, measuring a performance change, or deciding whether a benchmark difference is real or noise.
---

# benchstat

Read [benchstat.md](benchstat.md) and compare benchmark runs with benchstat instead of eyeballing single-run numbers.

If `benchstat` is not on `PATH`, look for it in `go env GOBIN`, or in the
`bin` directory of the first `go env GOPATH` entry when GOBIN is
empty, and run it by full path. Install it only when it is in neither
place, with `go install golang.org/x/perf/cmd/benchstat@latest`.
