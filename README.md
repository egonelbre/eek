# eek

The agent skills I use, packaged for Claude Code and Codex.

## Go

### [go-conventions.md](skills/go-conventions/go-conventions.md)

Rules for Go 1.25 and later cover naming, packages, construction, errors, resources, context, concurrency, logging, testing and security.

### [gorelo.md](skills/gorelo/gorelo.md)

Skill for [gorelo](https://github.com/loov/gorelo), a CLI that moves and renames Go declarations and rewrites references. Install the tool separately with `go install github.com/loov/gorelo@latest`.

### [ixdiff.md](skills/ixdiff/ixdiff.md)

Skill for [ixdiff](https://github.com/loov/ixdiff), a CLI that compares the assembly of two binaries, for seeing low-level optimization effects of compiler, build-flag, or source changes. Install the tool separately with `go install github.com/loov/ixdiff@latest`.

### [benchstat.md](skills/benchstat/benchstat.md)

Skill for [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat), the standard tool for comparing Go benchmark results with medians, confidence intervals, and noise detection. Install the tool separately with `go install golang.org/x/perf/cmd/benchstat@latest`.

### [pprof.md](skills/pprof/pprof.md)

Collect CPU, memory and goroutine profiles from benchmarks and services and analyze them with `go tool pprof` (`-top`, `-list`, `-diff_base`).

### [goda.md](skills/goda/goda.md)

Skill for [goda](https://github.com/loov/goda), a dependency analysis toolkit. Use `reach` to trace dependencies, `cut` to estimate how much source a dependency brings in and `weight` to measure binary symbol sizes. The tool itself is `go install github.com/loov/goda@latest`.

### [go-performance.md](skills/go-performance/go-performance.md)

Use `-gcflags` to inspect escape analysis and inlining (`-m`), bounds-check elimination (`-d=ssa/check_bce`), and generated assembly (`-S`).

### [govulncheck.md](skills/govulncheck/govulncheck.md)

Skill for [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck), the Go vulnerability scanner. Its default source report includes call paths. Binary reports use symbols or module information. The tool itself is `go install golang.org/x/vuln/cmd/govulncheck@latest`.

### [deadcode.md](skills/deadcode/deadcode.md)

Skill for [deadcode](https://pkg.go.dev/golang.org/x/tools/cmd/deadcode), which finds unreachable functions via call-graph analysis. The tool itself is `go install golang.org/x/tools/cmd/deadcode@latest`.

## General

### [architecture.md](skills/architecture/architecture.md)

Design and review software around the changes callers need. Decide what to build first, compare module boundaries and weigh the cost of changing an interface later.

### [nreview.md](skills/nreview/nreview.md)

`/nreview N [scope or focus]` splits a review by aspect or part of the code across N workers. It reports every finding, then suggests changes to code structure, tests or lint rules that could prevent the same mistakes. Try `/nreview 10 current branch` or `/nreview 6 ./feature/folder`.

The invocation depends on the install path. Standalone skills use `/nreview N [scope]`, the Claude Code plugin uses `/eek:nreview N [scope]`, and the Codex plugin uses `$eek:nreview N [scope]`.

### [nfix.md](skills/nfix/nfix.md)

`/nfix` fixes outstanding findings from the latest review. Workers use separate Git worktrees for independent fixes and add regression tests or other checks. One coordinator keeps history linear and folds fixes into the commits that introduced the bugs when those commits are still private and unpushed.

Use the original finding numbers to change the plan. Try `/nfix but skip 3, in 2 keep the existing API` or `/nfix only 2 and 5 with 2 workers`.

Use `/nfix` for a standalone install, `/eek:nfix` for the Claude Code plugin or `$eek:nfix` for the Codex plugin.

## Upgrading from go-skills

Use one install method so the agent loads each skill once.

For Codex, run `codex plugin remove go-skills@go-skills` followed by
`codex plugin marketplace remove go-skills`. Then follow the Codex
installation steps below.

For Claude Code, use the original scope on all four commands. This
example upgrades a project install. Substitute `user` or `local` for
`project` if needed. Without `--scope`, marketplace removal affects
every scope.

```bash
claude plugin uninstall go-skills@go-skills --scope project --keep-data
claude plugin marketplace remove go-skills --scope project
claude plugin marketplace add egonelbre/eek --scope project
claude plugin install eek@eek --scope project
```

For standalone scripts, change `github.com/egonelbre/go-skills@latest`
to `github.com/egonelbre/eek@latest` and keep the original scope.

- To keep the old default set, name both skills explicitly. For example,
  run `go run github.com/egonelbre/eek@latest install --local go gorelo`.
  The new default also replaces `architecture`.
- Replace `diagnostics` with `performance` and either `review` or
  `parallel-review` with `nreview`.
- Remove `encore` from selector lists. If it was the only selector,
  remove the command or choose `go` for the base conventions. Leaving
  the list empty installs the defaults.

Check `.claude/skills` or `~/.claude/skills` for `compiler-diagnostics`,
`encore-conventions`, `review` and `parallel-review`. Move only the old
installer's folders outside the skills directory to keep local edits.
The installer leaves unselected folders alone.

## Install in Codex

To install from a checkout, use its absolute path in place of
`egonelbre/eek` in either marketplace command.

```bash
codex plugin marketplace add egonelbre/eek
codex plugin add eek@eek
```

Start a new Codex session to load the skills.

## Install as a Claude Code plugin

Run each command separately in Claude Code.

```
/plugin marketplace add egonelbre/eek
```

```
/plugin install eek@eek
```

You can also install from a terminal.

```
claude plugin marketplace add egonelbre/eek
claude plugin install eek@eek
```

Run `/reload-plugins` in an open Claude Code session or start a new one.

## Install as a Claude Code skill

```bash
go run github.com/egonelbre/eek@latest install --global           # default set, all projects
go run github.com/egonelbre/eek@latest install --local            # default set, current project
go run github.com/egonelbre/eek@latest install --local go pprof   # pick explicitly
```

From a checkout, run `go run . install --global`. Run `go run . --help`
to see the selectors. Both scopes default to `go gorelo architecture`.
Repeat the install command with the same selectors to update those
skills. The installer replaces each selected skill folder, which drops
any local edits in it. Local installs stay inside the project. Global
installs can follow a link to a dotfiles directory.

An interrupted install can leave `.<skill>.install` in the skills
directory. Once no installer is running, move that directory aside.
If the skill folder is missing and the temporary directory contains
`old`, restore that folder under the skill's name before retrying.

## Manual usage

You can reference the guide directly from the project's `CLAUDE.md`.

```markdown
Follow the Go conventions in @path/to/go-conventions.md.
```

## License

[Unlicense](LICENSE), public domain.
