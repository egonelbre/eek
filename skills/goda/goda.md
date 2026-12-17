# goda

To compare the assembly of two binaries instead of symbol sizes, use
the `ixdiff` skill. To find unused functions rather than packages, use
the `deadcode` skill.

## Commands

- `goda list <expr>`: list matching packages under an `ID` header row.
  `-header -` drops the header, `-std` includes standard library
  packages.
- `goda tree <expr>`: dependency tree.
- `goda graph <expr>`: dependency graph. `-type` picks the format
  (`dot`, `mermaid`, `digraph`, `edges`, `graphml`, `tgf`). The default
  `dot` renders with `dot -Tsvg -o graph.svg`. With `dot`, `-cluster`
  groups packages by module and `-short` shortens IDs inside a
  cluster. `-std` includes standard library packages.
- `goda cut <expr>`: packages whose removal would remove the most
  indirect dependencies. The columns are ID, in-degree, packages
  removed, source bytes and Go lines removed.
- `goda weight <binary>`: binary size by symbol, summed per package.
  `-h` prints human-readable sizes, `-limit N` caps the output.
- `goda weight-diff <bin1> <bin2> [...]`: compare symbol sizes across
  two or more binaries. It is marked experimental.

## Expression language

Sets of packages combined with arithmetic:

- `X + Y`: union.
- `X - Y`: difference.
- `shared(X, Y)`: intersection.
- `xor(X, Y)`: packages in exactly one of X and Y.
- `reach(X, Y)`: packages in X that reach a package in Y.
- `incoming(X, Y)`: direct importers of Y in X, including Y itself.
- `transitive(X)`: transitive reduction of the dependency edges.
- `deadcode(X)`: packages in X that reach something disabling dead
  code elimination (for example `reflect.Value.MethodByName`). X must
  contain a main package, which goda builds.

A bare import path matches that one package. Add `/...` to match a
module or subtree, as in `golang.org/x/tools/...`.

Selectors, applied left to right (`X:+S` = `X + X:S`, `X:-S` = `X - X:S`):

- `X:all`: X plus all direct and indirect dependencies.
- `X:import`: direct imports. `X:import:all`: all dependencies,
  X excluded.
- `X:mod`: X and its dependencies within X's modules.
- `X:test`: test packages of X. `X:main`: main packages in X.
- `X:source`: packages in X not imported by anything else in X.

Wrappers such as `test=1(X)`, `goos=linux(X)` and `sometag=1(X)` set
the build configuration for X.

## Recipes

```sh
# which packages lead from this command to the dependency?
goda list -std 'reach(./cmd/app:all, github.com/some/dep/...)'

# which of my packages import it directly?
goda list -std 'incoming(./..., github.com/some/dep/...) - github.com/some/dep/...'

# dependencies imported only by tests
goda list -std './...:+test:all - ./...:all - ./...:test'

# packages imported on windows but not linux
goda list -std 'goos=windows(./...:all) - goos=linux(./...:all)'

# graph of the module, rendered
goda graph './...:mod' | dot -Tsvg -o graph.svg

# what would cutting a package save?
goda cut './...:all'

# what makes the binary big?
go build -o app.bin ./cmd/app && goda weight -h app.bin

# what blocks dead code elimination?
goda list -std 'deadcode(./cmd/app:all)'
```

`goda help expr` and `goda help format` print the full references.

## Pitfalls

- **Quote every expression.** Parentheses and spaces in an expression
  break unquoted shell arguments.
- **Standard library packages are hidden by default.** Without `-std`,
  `list` and `graph` drop them, including `reflect` and
  `text/template` in `deadcode()` results.
- **`./...:test` adds test variants.** Test builds list a package
  again as `pkg [pkg.test]`. Subtract `./...:test` to keep only real
  dependencies.
