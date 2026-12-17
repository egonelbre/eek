# Compiler diagnostics

The Go compiler reports its optimization decisions (escape analysis,
inlining, bounds-check elimination) through `-gcflags`.

## Escape analysis and inlining

```sh
go build -gcflags='-m=2' ./pkg 2>&1 | grep -v '^#'
```

- `can inline F` means F qualifies. Look for `inlining call to F` at
  the call site to confirm the compiler inlined it.
- `cannot inline F` gives the reason at verbosity `-m=2`. Plain `-m`
  omits some decisions and the reasoning behind escapes.
- `escapes to heap` or `moved to heap` describes the compiler's
  decision in that context. Inlining can change the decision at the
  caller. A value that `does not escape` may live in registers, stay
  on the stack or disappear entirely. Measure allocations with
  `go test -bench=. -benchmem ./pkg`.

Scope the flags to one package or the output drowns:
`-gcflags='example.com/mod/pkg=-m'` applies only to that package;
a bare `-gcflags='-m'` applies to the packages named on the command
line, not their dependencies.

## Bounds-check elimination

```sh
go build -gcflags='-d=ssa/check_bce/debug=1' ./pkg
```

Prints every remaining `Found IsInBounds` / `IsSliceInBounds`, the
bounds checks the compiler could not prove away. Hot loops keep them
when the index relation isn't visible; hoisting a `_ = s[n-1]` check
or reslicing often removes them.

## Generated assembly

```sh
go build -gcflags='-S' ./pkg 2> asm.txt        # at compile time
go tool objdump -s 'FuncName' ./binary          # from a built binary
```

## Verifying the effect

A diagnostic says what the compiler decided; whether it matters is a
measurement. Confirm with a benchmark comparison (benchstat) and, for
codegen changes, a binary diff (ixdiff).

## Pitfalls

- Diagnostics go to stderr; redirect with `2>&1` before grepping.
- Test files aren't covered by `go build`. Use
  `go test -run='^$' -gcflags='-m' ./pkg` to check code in `_test.go`.
- Small edits can push a function over the inlining budget. Recheck
  the caller after edits. The `-m` flag only reports decisions.
