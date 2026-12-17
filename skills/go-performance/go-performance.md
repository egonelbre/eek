# go-performance

For optimization work, find the hot path with the `pprof` skill and
measure it with the `benchstat` skill first. For questions about the
compiler's decisions, read its diagnostics directly.

The Go compiler reports its optimization decisions (escape analysis,
inlining, bounds-check elimination) through `-gcflags`. All
diagnostics go to stderr.

## Escape analysis and inlining

```sh
go build -gcflags='-m=2' ./pkg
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
- `leaking param: p` means `p` can flow to the heap. Passing `&local`
  can move the local to the heap, while passing `&global` needs no
  allocation. Check the caller.
- `leaking param: p to result` describes a path to a return value.
  Level 0 passes `p` itself, level 1 passes `*p`. Read all diagnostics
  for the parameter. For example, `sink = *p; return p` with a global
  sink can report both `leaking param content: p` and a level 0
  result path.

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
Before hoisting `_ = s[n-1]`, check that the loop runs and an earlier
panic preserves observable behavior. Reslicing to `s[:n]` can extend
past the original length up to capacity. Test zero iterations, short
inputs and slices with spare capacity.

## Generated assembly

```sh
go build -gcflags='-S' ./pkg                            # at compile time
go tool objdump -s '^example\.com/mod/pkg\.F$' ./binary  # from a built binary
```

`objdump -s` takes a regexp over full symbol names, so an unanchored
`F` also matches runtime functions. The linker can drop a function
after inlining if no references remain. A callback table can keep its
symbol alive even when every direct call inlines. For a missing
symbol, read the `-S` output or the caller's listing.

To compare the generated code of two builds, use the `ixdiff` skill.

## Pitfalls

- **Test files need `go test`.** `go build` skips `_test.go` files.
  On Unix, `go test -c -o /dev/null -gcflags='-m' ./pkg` compiles
  them without running package initializers or `TestMain`.
- **Small edits move the inlining budget.** An edit can push a
  function over it and silently stop inlining at every caller. After
  editing a hot function, rerun `-m=2` and look for its
  `inlining call to` lines.
- **A diagnostic is not a cost.** An escape or a remaining bounds
  check matters only if the profile shows the code hot. Confirm a fix
  with the `benchstat` skill.
