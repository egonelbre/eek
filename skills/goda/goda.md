# goda

To compare the assembly of two binaries instead of symbol sizes, use
the `ixdiff` skill. To find unused functions rather than packages, use
the `deadcode` skill.

## Commands

- `goda list <expr>`: list matching packages under an `ID` header row.
  Use `-std` to include standard library packages. To drop the header,
  check `goda help list` for `-header -` or `-h -` on older versions.
- `goda tree <expr>`: dependency tree.
- `goda graph <expr>`: dependency graph. `-type` picks the format
  (`dot`, `mermaid`, `digraph`, `edges`, `graphml`, `tgf`). The default
  `dot` format renders with `dot -Tsvg`. With `dot`, `-cluster`
  groups packages by module and `-short` shortens IDs inside a
  cluster. `-std` includes standard library packages.
- `goda cut <expr>`: packages whose removal would remove the most
  indirect dependencies. The columns are ID, in-degree, packages
  removed, source bytes and Go lines removed.
- `goda weight <binary>`: binary size by symbol, summed per package.
  `-h` prints human-readable sizes. `-limit N` limits tree nodes, each
  of which can list many symbols. The default minimum size is 1024 bytes.
- `goda weight-diff <bin1> <bin2> [...]` compares symbol sizes across
  binaries. It is experimental. By default it hides rows where the first
  and last sizes differ by less than 1024 bytes, even if an intermediate
  size changed.
  Use `-minimum 0` with either weight command to remove the threshold.

## Expression language

Sets of packages combined with arithmetic:

- `X + Y`: union.
- `X - Y`: difference.
- `shared(X, Y)`: intersection.
- `xor(X, Y)`: packages in exactly one of X and Y.
- `reach(X, Y)`: packages in X that reach a package in Y.
- `incoming(X, Y)`: direct importers of Y in X, including Y itself.
- `transitive(X)`: transitive reduction of the dependency edges.
- `deadcode(X)` builds each non-test main in X (at least one required)
  and traces packages that reach a `<ReflectMethod>` linker marker.
  For example, `MethodByName` with a dynamic name keeps every exported
  method of reachable types. A constant name keeps matching methods.
  The linker can still remove unrelated functions.

A bare import path matches that one package. Add `/...` to match a
module or subtree, as in `golang.org/x/tools/...`.

Selectors apply left to right. In general `X:+S` means `X + X:S`
and `X:-S` means `X - X:S`.

- `X:all`: X plus all direct and indirect dependencies.
- `X:import` selects direct imports outside X. Following them with
  `:all` can bring members of X back. For example, `(fmt + io):import`
  omits `io` but `(fmt + io):import:all` includes it. Use `X:all - X`
  to exclude all roots.
- `X:mod` includes X and its dependencies within X's modules. The
  shorthand `X:-mod` keeps X, while `X - X:mod` gives the empty set.
- `X:test` selects test variants alone. `X:+test` includes the ordinary
  packages too. `X:main` selects main packages in X.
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
out=$(mktemp -d) && goda graph './...:mod' > "$out/graph.dot" &&
    dot -Tsvg -o "$out/graph.svg" "$out/graph.dot" && echo "$out/graph.svg"

# what would cutting a package save?
goda cut './...:all'

# what makes the binary big?
out=$(mktemp -d) && go build -o "$out/app" ./cmd/app && goda weight -h "$out/app"

# where does reflection keep methods in the binary?
goda list -std 'deadcode(./cmd/app:all)'
```

`goda help expr` and `goda help format` print the full references.

## Pitfalls

- **Quote every expression.** Parentheses and spaces in an expression
  break unquoted shell arguments.
- **Standard library packages are hidden by default.** Without `-std`,
  `list` and `graph` drop them, including `reflect` and
  `text/template` in `deadcode()` results.
- **Check both sides of a difference.** A load error can leave one
  operand empty without failing the expression. Run each operand
  separately with `goda list -std` before trusting the difference.
