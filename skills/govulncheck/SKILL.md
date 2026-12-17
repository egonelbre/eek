---
name: govulncheck
description: Scan Go code for known vulnerabilities with govulncheck. Use when auditing dependencies for CVEs, checking whether a reported vulnerability actually affects the code, or scanning a built binary.
---

# govulncheck

Read [govulncheck.md](govulncheck.md) and state what the report establishes for its scan mode.

If `govulncheck` is not on `PATH`, look for it in `go env GOBIN`, or in the
`bin` directory of the first `go env GOPATH` entry when GOBIN is
empty, and run it by full path. Install it only when it is in neither
place, with `go install golang.org/x/vuln/cmd/govulncheck@latest`.
