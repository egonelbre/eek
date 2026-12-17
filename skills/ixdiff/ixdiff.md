# ixdiff

Build the same program twice (different compiler, build flags, or
source) and diff the binaries to see the effect on generated code.

For the effect on runtime rather than generated code, use the
`benchstat` skill.

## Workflow

1. Build both binaries from the two variants you want to compare.
   Keep GOOS/GOARCH, flags and everything else identical except the
   change under test.
2. Run `ixdiff old new`. It prints the total text size, spill and
   stack-slot deltas, an opcode histogram, per-package deltas, and the
   top functions by delta. `ixdiff old` alone reports on one binary.
3. Narrow the summary with the flags below.
4. Inspect a function with `ixdiff --fn <name> old new`.
5. Report the text size delta and the top changed functions. Back any claim
   about the optimization with a function diff.

## Reading the output

- Text size sums function sizes. Data and debug sections can change
  the file size independently.
- `spills` counts registers moved to or from the stack. `slots` counts
  traffic in 8-byte slots, so wider accesses can raise it alone. Both
  include stack arguments and register saves. Check the instructions
  before inferring register pressure.
- ixdiff matches functions by name. Its rename heuristic pairs unique
  canonical names even if the bodies differ, then looks for similar
  bodies in the same package. It skips that search above 40,000
  candidate pairs. Verify suspected renames on both sides. A rename
  can appear as an addition and a removal.
- Unified diffs use old addresses for context and deletions and new
  addresses for additions. Match each to the corresponding binary.
- Added and removed functions print their full listing.
- Normalization symbolizes call targets, derives branch labels from
  alignment and masks address materialization. Numeric constants in
  address ranges can turn into `<addr>`. Check raw disassembly if
  those constants matter.
- ixdiff counts differing bytes with equal normalized instructions as
  relocations. They contribute to total text size deltas but drop out
  of the package summary.

## Flags

With one binary, use `--top` for the summary or `--fn` for disassembly.
Filters, custom sorts and diff output (including JSON) need two binaries.

- `--filter <text>`: limit the summary to functions whose name
  contains the text. `~` makes it a regexp, as in `--filter
  '~^runtime\.'`. Repeatable.
- `--state changed|added|removed`: restrict function rankings, including
  `--all` and JSON entries. Totals and package rows still include all
  states. Repeatable.
- `--top N`, `--sort size|insts|spills|slots|name`: ranking table
  length and order.
- `--fn <name>`: diff one function. Repeatable. A substring that
  matches several functions lists them, so pass the full name such as
  `main.sum`.
- `--side-by-side`: two-column diff.
- `--all`: follow the summary with a diff of every ranked function.
- `--mask-sp`: ignore stack offsets after a frame-size change. Rerun
  without it to check for real slot changes hidden as relocations.
- `--blocks`: match basic blocks before diffing, so reordered blocks
  do not drown the diff.
- `--json`: machine-readable output.
- `--color auto|always|never`: diff coloring. `auto` respects
  `NO_COLOR`.

## Pitfalls

- **Each numeric sort skips zero deltas in its metric.** A function
  with one more instruction and the same byte count appears under
  `--sort insts` but misses the default size ranking. `--sort name`
  includes changes in any of the four metrics. If all four stay
  equal, even `--all` and the JSON ranking omit it. Use `--fn`.
- **Package summaries stop at 20 rows.** Text and JSON rank packages
  by absolute text size delta regardless of `--top`. Isolate a missing
  package with `--filter`.
- **Some architectures are unsupported.** ixdiff handles amd64, arm64,
  arm, 386, riscv64, loong64, s390x, ppc64/ppc64le and wasm. The mips
  family is unsupported. On s390x, pc-relative data references stay
  masked, so data-address changes are invisible.
- **Duplicate names keep the lowest-addressed definition.** Check
  the symbol table for duplicate cgo symbols or Go ABI wrappers.
