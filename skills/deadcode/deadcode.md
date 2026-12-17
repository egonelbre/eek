# deadcode

deadcode starts Rapid Type Analysis at `init` and `main` in each
main package and reports functions it cannot reach. It follows calls
through function values and interfaces and accounts for possible
reflective calls.

To find packages where reflection keeps methods in a binary, use the
`goda` skill.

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
4. Before deleting each declaration, check for remaining references,
   including generated code. A caller you keep still needs its helpers
   to compile, even if the caller is dead. Rebuild and rerun.
5. To explain why a function is live, rerun with the same roots, tags
   and platform plus `-whylive=<full name>`. The name is the import
   path, then the receiver type without `*` or parentheses, then the
   method, as in `example.org/demo/pkg.FromTest` or
   `example.org/demo/pkg.Server.Close`.

## Reading the output

- `-whylive` shows one path from a root. It tries `static` calls
  before allowing `dynamic` calls and searches roots in priority order,
  so a shorter path may exist.
- `is dead code` means the analysis found no way to reach the function.
- `reachable only through reflection` means the analysis considers
  the function live but found no call path. An exported method can
  qualify even without a reflective call.
- For `not found in program`, check spelling, receiver syntax and
  whether the packages, build tags and platform include the declaration.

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
- **Examples need an output comment.** `go test` runs examples with
  `// Output:` or `// Unordered output:`. It only compiles the rest,
  so functions they alone call can show as dead even under `-test`.
- **One run covers one configuration.** The result holds for one
  GOOS/GOARCH/tags combination. Run once per platform of interest and
  intersect the results.
- **Libraries need a program.** `-test` only supplies a root if the
  package has tests. For `no main packages`, analyze a program that
  imports the library. If it lives in another module, include the
  library with a filter such as `-filter='^example\.org/lib(/|$)'`.
