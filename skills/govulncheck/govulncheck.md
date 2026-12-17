# govulncheck

govulncheck matches code against the Go vulnerability database. A
source scan sorts findings into three tiers. Symbol results are
vulnerable functions the code calls, package results are vulnerable
packages it imports without calling the vulnerable function, and module
results are vulnerable modules it only requires.

## Workflow

1. Run `govulncheck -show verbose ./...`. The default text output
   lists only symbol results and reduces the other two tiers to counts.
2. Report which findings affect the code and which only concern
   imports or module requirements. Use the call paths from
   `govulncheck -show traces ./...` to explain the impact.
3. For an assessment, report the available fixes and stop. Change
   dependencies only when the user asks for remediation.
4. When the user asks for remediation, pick a compatible release that
   includes the fix, usually the `Fixed in` version or a later patch
   release. Review the module diff, run the tests and rerun
   govulncheck. If no compatible fix exists or the finding remains,
   report the blocker and stop.

## Exit codes

- 0: no symbol results. This includes runs with `-scan module`,
  `-scan package` or a non-text `-format`, which exit 0 whatever they
  find.
- 1: the scan failed, for example on a bad package pattern or a
  network error.
- 2: invalid flags or flag combinations.
- 3: at least one symbol result in text output.

In CI, treat 1 and 2 as errors. With JSON, SARIF or OpenVEX output,
read the report to decide whether the build passes.

## Flags

- `-mode=binary <file>`: scan a built binary using its symbol table.
  It cannot show call paths.
- `-scan module|package|symbol`: coarser levels are faster but lose
  reachability. `symbol` is the default. `-scan module` takes no
  package pattern, so run it as `govulncheck -scan module`.
- `-show verbose`: list package and module results in full.
- `-show traces`: full call paths for symbol results.
- `-test`: include test code. Source mode only.
- `-tags <list>`: build tags for the analysis.
- `-format json|sarif|openvex`: machine-readable output. JSON is a
  stream of objects, not one document, so read it with
  `jq -s` or a streaming decoder.
- `-C <dir>`: run in another directory.
- `-mode=extract <file>`: write a compact summary of a binary that a
  later `-mode=binary` run can scan in its place.

## Pitfalls

- **Static analysis misses some calls.** A vulnerable function reached
  through reflection or `go:linkname` does not appear in symbol
  results. An empty call graph cannot rule out every use.
- **One scan covers one build configuration.** Platform-specific code
  needs a scan per GOOS/GOARCH or tag set, as in
  `GOOS=linux govulncheck -tags purego ./...`.
- **Stripped binaries over-report.** Without a symbol table
  (`-ldflags=-s`), binary mode lists every known vulnerability of the
  binary's modules and of the standard library under symbol results,
  including packages the binary does not contain.
- **Standard library findings belong to the Go version.** A source
  scan checks the toolchain that runs govulncheck (`go version`). A
  binary scan checks the Go version that built the binary. The fix is
  a Go upgrade, not a module update.
