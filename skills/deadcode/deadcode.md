# deadcode

deadcode builds a call graph (Rapid Type Analysis) from every `main`
function in the named packages and reports the functions it cannot
reach. Unlike grep, it follows calls through func values, interface
methods and reflection.

For packages rather than functions, such as which dependency blocks
linker dead code elimination, use the `goda` skill.

## Workflow

1. Run against the module's entry points:

   ```sh
   deadcode -test ./...
   ```

   Only `main` packages and, with `-test`, test executables seed the
   analysis. Without `-test`, functions used only by tests show as
   dead.
2. Read the report. Each line is an unreachable function with its
   position. The command exits 0 whether or not it finds dead code.
3. Triage each finding. A dead exported function under `-test` is
   either unused API or a coverage gap, and it may still have users
   outside the module.
4. To delete, remove a dead function together with the dead functions
   it calls, which are already in the report. Rebuild and rerun.
5. To explain why a function is live, rerun with the same roots, tags
   and platform plus `-whylive=<full name>`. The name is the import
   path, then the receiver type without `*` or parentheses, then the
   method, as in `example.org/demo/pkg.FromTest` or
   `example.org/demo/pkg.Server.Close`.

## Reading the output

- `-whylive` prints a shortest call chain from a root, marking each
  edge `static` or `dynamic`.
- `-whylive` errors are answers too. `is dead code` means nothing
  reaches the function. `reachable only through reflection` means no
  call chain exists but reflection keeps it live. `not found in
  program` means the name is misspelled or uses `(*T).M` syntax.

## Flags

- `-test`: add test executables as roots.
- `-filter <regexp>`: restrict reported packages. By default the tool
  reports the modules of the packages named on the command line.
  `-filter=` reports everything, including the standard library.
- `-generated`: include functions in generated files (excluded by
  default).
- `-json`, `-f <template>`: machine-readable or custom output.
- `-tags <list>`: build tags for the analysis.

## Pitfalls

- **Dead is not the same as safe to delete.** A dead method may still
  satisfy an interface, and deadcode does not follow `//go:linkname`,
  so linkname targets show up as false positives. Judge each finding.
- **Examples without `// Output:` are dead.** `go test` compiles but
  never runs them, so the functions they alone call show as dead even
  under `-test`.
- **One run covers one configuration.** The result holds for one
  GOOS/GOARCH/tags combination. Run once per platform of interest and
  intersect the results.
- **Libraries need a program.** With no main or test executable,
  deadcode stops with `no main packages`. Analyze a program that uses
  the library, or add `-test`.
