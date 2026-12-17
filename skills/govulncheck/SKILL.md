---
name: govulncheck
description: Scan Go code for known vulnerabilities with govulncheck. Use when auditing dependencies for CVEs, checking whether a reported vulnerability actually affects the code, or scanning a built binary.
---

# govulncheck

Read [govulncheck.md](govulncheck.md) and judge vulnerabilities by reachability, not by module version alone.

If `govulncheck` is missing from `PATH`, check `go env GOBIN` or, when empty,
the first `go env GOPATH` entry's `bin` directory. Install only if missing
with `go install golang.org/x/vuln/cmd/govulncheck@latest`. Run it by full path if needed.
