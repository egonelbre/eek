# govulncheck

The default source report distinguishes reachable calls from imported
packages and required modules. Binary reports cannot establish call paths.

## Workflow

1. For `govulncheck ./...`, report which findings affect the code and
   which only concern imports or module requirements. Use the call
   paths from `govulncheck -show traces ./...` to explain the impact.
2. For an assessment, report available fixes and stop. Change dependencies
   only when the user asks for remediation.
3. For an authorized update, choose a compatible release that includes
   the fix. The first fixed release can suffice. Review the module diff,
   test and recheck after the change. If no compatible fix exists or
   the finding remains, report the blocker and stop.

## CI results

The default text output uses a nonzero exit status for findings. Check
for command errors separately. With JSON, SARIF or OpenVEX output, a
successful command can still report findings. Have CI read the report
before deciding whether to pass the build.

## Modes and flags

- `govulncheck -mode=binary ./bin/app`: scan a built binary
  using symbol information. If the tool cannot extract symbols, it
  falls back to module-level results.
- `-scan module|package|symbol`: coarser levels are faster but lose
  reachability; symbol is the default.
- `-test`: include test code in the analysis.
- `-format json|sarif|openvex`: machine-readable output for CI.
- `-C dir`: run in another directory.

## Pitfalls

- Reachability is static: reflection or `go:linkname` calls into a
  vulnerable function can escape analysis. An empty call graph
  cannot rule out every use.
- The analysis covers one build configuration; platform-specific code
  may need a scan per GOOS/GOARCH (`GOOS=linux govulncheck ./...`).
- Standard library vulnerabilities are reported against the toolchain
  version. The fix is upgrading Go, not a module.
