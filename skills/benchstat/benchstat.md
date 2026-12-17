# benchstat

For the effect on generated code rather than runtime, use the `ixdiff`
skill.

## Workflow

1. Pick the sample count before running anything. Use at least 10
   runs per version, preferably 20. Fewer than 6 gives no confidence
   interval.
2. Record the baseline commit and the candidate (HEAD plus local
   changes). Check that both run the same workload with equivalent
   `testdata`. From the repository root, set `base` to the baseline SHA
   and `pkg` to the package directory relative to the root. Build in
   separate checkouts and run each binary from its package directory.

   ```sh
   (
       set -eu
       out=$(mktemp -d)
       echo "Benchmark files in $out"
       git worktree add --detach "$out/base" "$base"
       trap 'git worktree remove "$out/base"' EXIT
       (cd "$out/base/$pkg" && go test -c -o "$out/old.test")
       (cd "./$pkg" && go test -c -o "$out/new.test")
       run_benchmark() (
           cd "$1/$pkg"
           "$out/$2.test" -test.run='^$' -test.bench=. -test.benchmem >> "$out/$2.txt"
       )
       for i in $(seq 10); do
           run_benchmark "$out/base" old
           run_benchmark . new
       done
       benchstat old="$out/old.txt" new="$out/new.txt"
   )
   ```

   Alternating the runs spreads machine drift over both versions.
   Running all of old and then all of new lines the drift up with the
   change.
3. Check that each comparison has the planned sample count on both
   sides. Discard partial runs. If a benchmark left files in the
   baseline worktree, inspect them before removing it.
4. Read the verdict from the `vs base` column.
5. Report the significant deltas. A conclusion drawn from a `~` row,
   the geomean alone, or a single run is not a result.

## Reading the output

```
         │   old.txt   │             new.txt               │
         │   sec/op    │   sec/op     vs base              │
Encode-8   1.718µ ± 1%   1.423µ ± 1%  -17.20% (p=0.000 n=10)
Decode-8   3.066µ ± 0%   3.070µ ± 2%        ~ (p=0.446 n=10)
geomean    2.295µ        2.090µ        -8.94%
```

- `1.718µ ± 1%` is the median and its 95% confidence interval. With
  fewer than 6 samples the interval prints as `± ∞`.
- `vs base` is the change relative to the first column, which is the
  first file unless `-col` says otherwise.
- `~` means the data give insufficient evidence of a change (p > 0.05
  by default). Read the verdict because the printed p-value rounds.
- The `geomean` delta uses the geometric mean of paired ratios,
  including `~` rows. Unmatched rows affect individual column means
  only. The delta has no p-value.
- Each unit (`sec/op`, `B/op`, `allocs/op`) gets its own table.
  `ns/op` displays normalized as `sec/op`. The footnote
  `all samples are equal` on a `~` row means no variation at all,
  common for `allocs/op`.
- A benchmark renamed between versions shows as two rows with one
  empty column each, and benchstat does not compare them.
- A separate single-column table per file, with no `vs base`, means
  the files differ in a header line such as `pkg:` or `cpu:`. Rerun on
  matching hardware and OS. Use `-ignore pkg` only after verifying
  that a package rename left the workloads equivalent.

## Flags

- `-filter <query>`: restrict benchmarks. Terms are `key:value`,
  `key:/regexp/` or `key:(a OR b)`, `-` negates a term, and spaces mean
  AND. Keys include `.name`, `.fullname`, `.unit`, `.file`, `/subname`
  for sub-benchmark keys, and header keys like `goos`. Quote the whole
  query, for example `-filter '.unit:sec/op /format:json'`.
- `-row`, `-col`, `-table <projection>`: reshape the report. The
  defaults are rows `.fullname`, columns `.file`, tables `.config`. To
  compare sub-benchmark variants within one file, use
  `benchstat -col /format new.txt`. Keep the default rows so other
  dimensions such as CPU count stay separate.
- `-ignore <keys>`: ignore variations in the listed keys when grouping.
- `-alpha <p>`: significance threshold (default 0.05).
- `-confidence <level>`: confidence interval level (default 0.95).
- `-format csv`: machine-readable output.

## Pitfalls

- **Noise dominates careless runs.** Benchmark on an idle machine on
  mains power. Thermal throttling and background load produce phantom
  regressions.
- **Never rerun until significant.** At alpha 0.05 about 5% of
  unchanged benchmarks still come out significant. Rerunning until one
  does manufactures a false result. Pick the count up front and keep
  it.
- **Many rows mean some false positives.** A table of 40 benchmarks
  holds about 2 significant rows by chance alone. Treat a lone
  significant row as a lead and confirm it with a fresh run at the same
  count.
- **Significant is not large.** Low-noise data flag tiny changes as
  significant. Judge the percentage, not only the p-value.
- **Comparisons need identical setups.** Use the same machine, flags
  and count, so only the change under test differs.
