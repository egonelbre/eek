# deadcode

Reports unreachable functions by building a call graph (Rapid Type
Analysis) from every `main` function in the named packages. Unlike
grep, it soundly tracks dynamic calls through func values, interface
methods, and reflection.

## Workflow

1. Run against the module's entry points:

   ```sh
   deadcode -test ./...
   ```

   Only `main` packages seed the analysis; `-test` adds test
   executables as roots. Without it, functions used only by tests
   are reported dead.
2. Triage the report: each line is an unreachable function with its
   position. A public API function still dead under `-test` signals
   a coverage gap or genuinely unused API.
3. A function called only by dead functions already counts as dead.
   Check for external users of exported APIs. When removing unused
   code, remove callers before callees or delete the group together,
   then rebuild and rerun the analysis.
4. To explain why a function is live, use its full import path and
   the same roots, tags and platform as the original run.
   `deadcode -test -whylive=example.org/demo/pkg.FromTest ./...`
   shows a call chain even when only tests reach the function.

## Flags

- `-filter <regexp>`: restrict reported packages. By default the tool
  includes the modules of all packages named on the command line.
  Use `-filter=` to include dependencies in other modules.
- `-generated`: include functions in generated files (excluded by
  default).
- `-json` / `-f <template>`: machine-readable or custom output.
- `-tags`: build tags for the analysis.

## Pitfalls

- Dead ≠ safe to delete: a dead method may still be needed to satisfy
  an interface, and `//go:linkname` targets are invisibly called, so
  they show up as false positives. Judge each finding.
- The analysis holds for one GOOS/GOARCH/tags configuration; run once
  per platform of interest and intersect the results.
- With no main or test executable, deadcode stops with
  `no main packages`. Analyze a program that uses the library or
  include its tests with `-test`.
