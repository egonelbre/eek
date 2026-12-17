# pprof

The `benchstat` skill says whether the code got slower. pprof says
where the time and memory go.

## Collecting a profile

Profile one benchmark in one package. The profile covers the whole
test binary, so unrelated benchmarks pollute it, and `go test` refuses
`-cpuprofile` with more than one package.

```sh
go test -run='^$' -bench='^BenchmarkX$' -benchmem \
    -cpuprofile=new.cpu -memprofile=new.mem -o new.test ./pkg
```

`-o` names the test binary that pprof needs for symbols and
disassembly. Give each version its own file names, since a second run
overwrites the first. Add `-blockprofile=block.out` or
`-mutexprofile=mutex.out` for contention.

For a running service, `import _ "net/http/pprof"` registers handlers on
`http.DefaultServeMux`. It starts no listener. These examples assume
the service serves that mux on `localhost:6060`. Keep profiling endpoints
off public listeners, including any that use the default mux.

```sh
go tool pprof -top 'http://localhost:6060/debug/pprof/profile?seconds=30'  # CPU
go tool pprof -top http://localhost:6060/debug/pprof/heap                  # memory
```

Other endpoints are `/allocs`, `/goroutine`, `/mutex` and `/block`.
`/mutex` and `/block` stay empty unless the program calls
`runtime.SetMutexProfileFraction` or `runtime.SetBlockProfileRate`.
`?seconds=N` sets the CPU sampling window, and
`/goroutine?debug=2` prints every goroutine stack as text. From code,
use `runtime/pprof` (`StartCPUProfile`, `WriteHeapProfile`).

## Flags

Run these as `go tool pprof <flags> [binary] <profile>`.

- `-top`: hottest functions by self time. Add `-cum` to rank by
  cumulative time and see which call trees dominate.
- `-list <regexp>`: annotated source of matching functions, where
  line-level cost lives.
- `-peek <regexp>`: callers and callees.
- `-tree -nodecount=20`: call graph as text.
- `-disasm <regexp>`: annotated assembly. Pass the test binary before
  the profile, as in `go tool pprof -disasm '^example\.com/mod/pkg\.F$'
  new.test new.cpu`.
- `-focus <regexp>`, `-ignore <regexp>`: keep only samples whose stack
  passes through (or avoids) matching functions.
- `-svg -output=cpu.svg`: graph as a file. Needs Graphviz (`dot`).

## Memory profiles

Heap profiles carry four sample types. Pick one with `-sample_index`.

```sh
go tool pprof -sample_index=alloc_space -top new.mem    # total bytes allocated
go tool pprof -sample_index=alloc_objects -top new.mem  # allocation count
go tool pprof -sample_index=inuse_space -top new.mem    # live bytes (leak hunting)
```

`alloc_*` answers "what churns the GC" and pairs with `-benchmem`
regressions. `inuse_*` answers "what holds memory". Without
`-sample_index`, a `go test -memprofile` file shows `alloc_space` and
`/debug/pprof/heap` shows `inuse_space`. The profiler samples about one
allocation per 512 KiB. For exact counts in a test, add
`-memprofilerate=1`.

## Comparing two profiles

```sh
go tool pprof -diff_base=old.cpu -top new.cpu
```

Negative entries shrank, positive grew. Collect both profiles from the
same benchmark with a fixed iteration count such as `-benchtime=2000x`.
With the default time-based run, faster code runs more iterations and
unchanged functions show up as grown.

To find goroutine leaks, save `/debug/pprof/goroutine` while the
service is idle, run the load, let it go idle again, and diff the two.
Stacks that grew and stay after the load ends are the leak candidates.

## Pitfalls

- **Short runs give few samples.** CPU profiles sample at 100 Hz, so
  the default one-second benchmark gives a few hundred samples at most.
  Raise `-benchtime` (for example `-benchtime=10s`) until the functions
  of interest have hundreds of samples.
- **Regexps match more than intended.** `-list`, `-peek` and
  `-disasm` take a regexp. Dots in qualified names match anything, and
  an unanchored `Sum` also matches `BenchmarkSum`. Anchor and escape
  the full name.
- **Inlined functions have no assembly of their own.** `-disasm`
  reports no matches for a function that was inlined everywhere.
  Disassemble its caller instead. `-list` still shows the inlined
  lines.
- **Source listings use the current files.** `-list` reads source from
  disk, so a profile of older code lands on shifted lines. List it from
  a checkout of the code that produced it.
