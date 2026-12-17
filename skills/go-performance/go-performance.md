# go-performance

Find the hot path with the `pprof` skill and measure it with the
`benchstat` skill before reading compiler diagnostics. A diagnostic in
code that barely runs is not worth acting on.

The Go compiler reports its optimization decisions (escape analysis,
inlining, bounds-check elimination) through `-gcflags`. All
diagnostics go to stderr.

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
- `leaking param: p` means the value of `p` outlives the call, so
  callers must heap-allocate what they pass. `leaking param: p to
  result` means it only flows to a result, and the caller decides
  whether it escapes. `leaking param content` means what `p` points to
  escapes, not `p` itself.

`-gcflags='-m'` applies only to the packages named on the command
line. To see one dependency, name it as in
`-gcflags='example.com/mod/pkg=-m'`. `-gcflags='all=-m'` covers every
package including the standard library and prints thousands of lines.

## Bounds-check elimination

```sh
go build -gcflags='-d=ssa/check_bce/debug=1' ./pkg
```

The output lists each remaining `Found IsInBounds` or
`Found IsSliceInBounds`, the bounds checks the compiler could not
prove away. Hot loops keep them when the index relation isn't visible.
Hoisting a `_ = s[n-1]` check or reslicing often removes them.

## Generated assembly

```sh
go build -gcflags='-S' ./pkg 2> asm.txt                 # at compile time
go tool objdump -s '^example\.com/mod/pkg\.F$' ./binary  # from a built binary
```

`objdump -s` takes a regexp over full symbol names, so an unanchored
`F` also matches runtime functions. A function inlined at every call
site or never referenced has no symbol in the binary. Read it in the
`-S` output or in the caller's listing.

To compare the generated code of two builds, use the `ixdiff` skill.

## Pitfalls

- **Test files need `go test`.** `go build` skips `_test.go` files.
  Use `go test -run='^$' -gcflags='-m' ./pkg` for code in them.
- **Small edits move the inlining budget.** An edit can push a
  function over it and silently stop inlining at every caller. After
  editing a hot function, rerun `-m=2` and look for its
  `inlining call to` lines.
- **A diagnostic is not a cost.** An escape or a remaining bounds
  check matters only if the profile shows the code hot. Confirm a fix
  with the `benchstat` skill.
