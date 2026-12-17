# govulncheck

govulncheck matches code against the Go vulnerability database. The
source text report groups each ID by the strongest evidence it found.
A symbol result indicates a potentially reachable function, a package
result an import and a module result an affected version in the loaded
dependency graph. None proves the function ran.

## Workflow

1. Run `govulncheck -show verbose ./...`. The default text output
   lists only symbol results and reduces the other two tiers to counts.
2. Report the evidence for each finding. Use the call paths from
   `govulncheck -show traces ./...` to explain potential impact.
3. For an assessment, report the available fixes and stop. Change
   dependencies only when the user asks for remediation.
4. When the user asks for remediation, pick a compatible release that
   includes the fix, usually the `Fixed in` version or a later patch
   release. Review the module diff, run the tests and rerun
   govulncheck. If no compatible fix exists or the finding remains,
   report the blocker and stop.

## Exit codes

Text output exits 3 for a match at the selected `-scan` level and 0
otherwise. For example, a package match alone gives 3 at `package` and
0 at `symbol`. Successful JSON, SARIF and OpenVEX runs exit 0 even
with findings. In CI, read those reports before passing the build.

Treat 1 and 2 as errors. A network or package load failure gives 1.
Invalid flags, missing required patterns and patterns matching no
packages give 2.

## Flags

- `-mode=binary <file>`: scan a built binary using its symbol table.
  A symbol can be unreachable. Binary reports omit call paths and
  cover only the standard library for binaries built before Go 1.18.
- `-scan module|package|symbol`: coarser levels are faster but lose
  reachability. `symbol` is the default. `-scan module` takes no
  package pattern. It derives modules from packages loaded starting
  at the current directory. It can miss dependencies used only by
  subcommands or fail if the root has no Go files.
- `-show verbose`: list package and module results in full.
- `-show traces`: full call paths for symbol results.
- `-test`: include test code. Source mode only.
- `-tags <list>` selects build tags in source mode only.
- `-format json|sarif|openvex`: machine-readable output. JSON is a
  stream of objects, not one document, so read it with
  `jq -s` or a streaming decoder. Group `finding` objects by OSV ID
  and level. One ID can appear at several levels. An `osv` object
  alone describes an advisory that may concern a different version.
- `-C <dir>` sets the source package directory. Relative binary and
  extract paths and `go env GOVERSION` still use the original working
  directory. Change directories first when the toolchain differs.
- `-mode=extract <file>`: write a compact summary of a binary that a
  later `-mode=binary` run can scan in its place.

## Pitfalls

- **Check the call path.** Exported library functions can serve as
  roots without an application caller. Interface calls can produce
  false positives. Reflection and `go:linkname` can hide calls.
- **One scan covers one build configuration.** Platform-specific code
  needs a scan per GOOS/GOARCH or tag set, as in
  `GOOS=linux govulncheck -tags purego ./...`.
- **Stripped binaries over-report.** Without a symbol table
  (`-ldflags=-s`), binary mode lists every known vulnerability of the
  binary's modules and of the standard library under symbol results,
  including packages the binary does not contain.
- **Standard library findings belong to the Go version.** A source
  scan uses `GOVERSION` from the environment or `go env GOVERSION`.
  A binary scan checks the Go version that built the binary. Upgrade
  Go to pick up standard library fixes.
