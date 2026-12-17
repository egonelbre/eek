# ixdiff

Build the same program twice (different compiler, build flags, or
source) and diff the binaries to see the effect on generated code.

For the effect on runtime rather than generated code, use the
`benchstat` skill.

## Workflow

1. Build both binaries from the two variants you want to compare.
   Keep GOOS/GOARCH, flags and everything else identical except the
   change under test.
2. Run `ixdiff old new`. It prints the total size, spill and
   stack-slot deltas, an opcode histogram, per-package deltas, and the
   top functions by delta. `ixdiff old` alone reports on one binary.
3. Narrow the summary with the flags below.
4. Inspect a function with `ixdiff --fn <name> old new`.
5. Report the size delta and the top changed functions. Back any claim
   about the optimization with a function diff.

## Reading the output

- `spills` counts registers moved to the stack and `slots` counts
  stack traffic in 8-byte slots. A rise in either points at register
  pressure.
- Relocations are functions whose bytes differ only because code or
  data moved. ixdiff counts them in the header and leaves them out of
  every other statistic.
- ixdiff pairs functions by name, then pairs renamed leftovers with
  near-identical bodies (closure renumbering, generic
  respecialization). A renamed function shows as changed or as a
  relocation, not as added and removed.
- Diff lines carry the address of each instruction, so they
  cross-reference with objdump or profiler output.
- Added and removed functions print their full listing.
- Normalization symbolizes call targets, derives branch labels from
  alignment and masks address materialization. Real immediates,
  register allocation, instruction selection and stack offsets stay
  visible, and those are what an optimization comparison looks for.

## Flags

- `--filter <text>`: limit the summary to functions whose name
  contains the text. `~` makes it a regexp, as in `--filter
  '~^runtime\.'`. Repeatable.
- `--state changed|added|removed`: limit tables to functions in that
  state. Repeatable.
- `--top N`, `--sort size|insts|spills|slots|name`: ranking table
  length and order.
- `--fn <name>`: diff one function. Repeatable. A substring that
  matches several functions lists them, so pass the full name such as
  `main.sum`.
- `--side-by-side`: two-column diff.
- `--all`: follow the summary with a diff of every ranked function.
- `--mask-sp`: ignore stack-offset shifts. A frame-size change
  otherwise cascades into many offset diffs.
- `--blocks`: match basic blocks before diffing, so reordered blocks
  do not drown the diff.
- `--json`: machine-readable output.
- `--color auto|always|never`: diff coloring. `auto` respects
  `NO_COLOR`.

## Pitfalls

- **Same-size changes appear in no table.** A function whose bytes,
  instructions, spills and slots all stay equal still counts in the
  package `changed` column, but no ranking table, `--all` run or JSON
  `functions` list includes it. Diff suspects by name with `--fn`.
- **Some architectures are unsupported.** ixdiff handles amd64, arm64,
  arm, 386, riscv64, loong64, s390x, ppc64/ppc64le and wasm. The mips
  family is unsupported. On s390x, pc-relative data references stay
  masked, so data-address changes are invisible.
- **Non-Go binaries depend on their symbol tables.** Duplicate static
  symbols (cgo) keep the last definition.
