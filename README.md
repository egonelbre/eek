# eek

The agent skills I use, packaged for Claude Code and Codex.

## Go

### [go-conventions.md](skills/go-conventions/go-conventions.md)

The base rules for all Go code, assuming Go 1.25+: naming, package structure, construction, error handling, resources, context, concurrency, logging, common traps, testing, security.

### [gorelo.md](skills/gorelo/gorelo.md)

Skill for [gorelo](https://github.com/loov/gorelo), a CLI that moves and renames Go declarations and rewrites references. The skill installs the guide; the tool itself is `go install github.com/loov/gorelo@latest`.

### [ixdiff.md](skills/ixdiff/ixdiff.md)

Skill for [ixdiff](https://github.com/loov/ixdiff), a CLI that compares the assembly of two binaries, for seeing low-level optimization effects of compiler, build-flag, or source changes. The skill installs the guide; the tool itself is `go install github.com/loov/ixdiff@latest`.

### [benchstat.md](skills/benchstat/benchstat.md)

Skill for [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat), the standard tool for comparing Go benchmark results with medians, confidence intervals, and noise detection. The skill installs the guide; the tool itself is `go install golang.org/x/perf/cmd/benchstat@latest`.

### [pprof.md](skills/pprof/pprof.md)

Skill for `go tool pprof`: collecting CPU/memory/goroutine profiles from benchmarks and services, and analyzing them non-interactively (`-top`, `-list`, `-diff_base`).

### [goda.md](skills/goda/goda.md)

Skill for [goda](https://github.com/loov/goda), a dependency analysis toolkit. Use `reach` to trace dependencies, `cut` to estimate how much source a dependency brings in and `weight` to measure binary symbol sizes. The tool itself is `go install github.com/loov/goda@latest`.

### [go-performance.md](skills/go-performance/go-performance.md)

Skill for reading the Go compiler's own diagnostics via `-gcflags`: escape analysis and inlining (`-m`), bounds-check elimination (`-d=ssa/check_bce`), and generated assembly (`-S`).

### [govulncheck.md](skills/govulncheck/govulncheck.md)

Skill for [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck), the Go vulnerability scanner. Its default source report includes call paths. Binary reports use symbols or module information. The tool itself is `go install golang.org/x/vuln/cmd/govulncheck@latest`.

### [deadcode.md](skills/deadcode/deadcode.md)

Skill for [deadcode](https://pkg.go.dev/golang.org/x/tools/cmd/deadcode), which finds unreachable functions via call-graph analysis. The tool itself is `go install golang.org/x/tools/cmd/deadcode@latest`.

## General

### [architecture.md](skills/architecture/architecture.md)

Design and review software around the changes callers need. Decide what to build first, compare module boundaries and weigh the cost of changing an interface later.

### [nreview.md](skills/nreview/nreview.md)

`/nreview N [scope or focus]` splits a review by aspect or part of the code across N workers. It reports every finding, then suggests changes to code structure, tests or lint rules that could prevent the same mistakes. Try `/nreview 10 current branch` or `/nreview 6 ./feature/folder`.

The invocation depends on the install path. Standalone skills use `/nreview N [scope]`, the Claude Code plugin uses `/eek:nreview N [scope]`, and Codex uses `$nreview N [scope]`.

### [nfix.md](skills/nfix/nfix.md)

`/nfix` fixes outstanding findings from the latest review. Workers use separate Git worktrees for independent fixes and add regression tests or other checks. One coordinator keeps history linear and folds fixes into the commits that introduced the bugs when those commits are still private and unpushed.

Use the original finding numbers to change the plan. Try `/nfix but skip 3, in 2 keep the existing API` or `/nfix only 2 and 5 with 2 workers`.

Use `/nfix` for a standalone install, `/eek:nfix` for the Claude Code plugin or `$eek:nfix` for the Codex plugin.

## Upgrading from go-skills

The repository is still `egonelbre/go-skills`. The plugin and marketplace
now use the name `eek`. Remove the old registration before installing eek
so the agent loads each skill once.

For Codex, run `codex plugin remove go-skills@go-skills` followed by
`codex plugin marketplace remove go-skills`. For Claude Code, run
`claude plugin uninstall go-skills@go-skills --keep-data` followed by
`claude plugin marketplace remove go-skills` in the original scope.

For standalone installs, replace `diagnostics` with `performance` in
scripts and drop `encore`. Install `performance` to get `go-performance`.
The installer updates only the selected skills. Move old
`compiler-diagnostics` and `encore-conventions` folders out of
`.claude/skills` or `~/.claude/skills`, keeping any local edits.

The `review` skill is now `nreview`, because `/review` collides
with built-in commands in Claude Code and Codex. For standalone installs,
install `nreview` and delete the old `review` folder.

Use either the plugin or the installer, not both, so the agent loads
each skill once.

## Install in Codex

To install from a checkout, use its absolute path in place of
`egonelbre/go-skills` in either marketplace command.

```bash
codex plugin marketplace add egonelbre/go-skills
codex plugin add eek@eek
```

## Install as a Claude Code plugin

Run these as two separate commands (pasting both lines at once won't work):

```
/plugin marketplace add egonelbre/go-skills
```

```
/plugin install eek@eek
```

Or non-interactively from a terminal:

```
claude plugin marketplace add egonelbre/go-skills
claude plugin install eek@eek
```

## Install as a Claude Code skill

```bash
go run github.com/egonelbre/go-skills@latest install --global           # default set, all projects
go run github.com/egonelbre/go-skills@latest install --local            # default set, current project
go run github.com/egonelbre/go-skills@latest install --local go pprof   # pick explicitly
```

From a checkout, run `go run . install --global`. Run `go run . --help`
to see the selectors. Both scopes default to `go gorelo architecture`.
Repeat the install command with the same selectors to update those
skills. The installer replaces each selected skill folder, which drops
any local edits in it.

## Manual usage

Instead of the skill, you can reference the file from the project's `CLAUDE.md`:

```markdown
Follow the Go conventions in @path/to/go-conventions.md.
```

## License

[Unlicense](LICENSE), public domain.
