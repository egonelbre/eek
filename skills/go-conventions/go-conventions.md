# go-conventions

This guide assumes Go 1.25 and marks APIs that need a later release.
Check the module's `go` directive. For older modules, check even the
unmarked APIs and use equivalents available in that release.

## Guiding principle

- **Existing project conventions win.** Keep the JSON casing, test
  libraries, router, logger, options style and layout the project or
  an external schema already uses. Apply these rules to new code and
  to code you are already changing.
- **Optimize for the next reader.** When no rule fits, pick the option
  that takes the least effort to understand and change. The
  architecture skill covers the design trade-offs.

## Naming

- **Keep acronyms in uniform case.** `userID`, `parseURL`, `ServeHTTP`.
  Lowercase the whole acronym only when it starts an unexported name
  (`httpClient`). Never `userId`, `Url` or `Http`.
- **Use one- or two-letter receiver names** derived from the type (`s`
  for `Service`, `ch` for `Channel`). Never `self` or `this`.
- **Scale name length with scope.** `i` in a 3-line loop, `userCount`
  at package scope.
- **Name exported sentinel errors `ErrXxx`**, as in
  `var ErrNotFound = errors.New("not found")`.
- **Name single-method interfaces after the method plus `-er`.**
  `Reader`, `Stringer`, `Validator`.
- **Prefix enum values with the type name.** The type is singular
  (`Role`), the values are `RoleAdmin`, `RoleViewer`.
- **Use `omitzero` for optional JSON fields** (Go 1.24). Unlike
  `omitempty` it omits `time.Time{}` and zero structs, but it still
  emits empty non-nil slices and maps. Combine both tags to omit
  those too. Match the casing of the existing API or schema.
- **Drop the `Get` prefix on getters.** `Counts()`, not `GetCounts()`.
  Use `Compute`, `Fetch` or `List` to signal expensive work.
- **Don't repeat the package name in exported symbols.** `widget.New()`,
  not `widget.NewWidget()`.
- **Write constants in MixedCaps**, never `ALL_CAPS`. Name them by role,
  not value.

## Packages

- **Group by feature.** A package that owns a feature beats `models/`,
  `controllers/` and `views/`. Ask which files change together when
  feature X changes, and keep them together. Keep a classification
  layout where a framework expects it or the project is small.
- **Put variants of one concept in sub-packages.** When an application
  has several implementations of one interface, the parent package
  holds the shared types and the interface, and children name the
  variant (`store/inprocess`, `store/remote`). Variants import the
  parent, never each other. A decorator (caching, logging) lives next
  to the interface until it needs its own dependencies. Libraries can
  keep API and implementation in one package, as `errgroup` and `cmp`
  do.
- **Break cycles by merging or by an interface in a third package.**
  Two packages that need each other are one package or share an
  interface. Don't hide the cycle with tricks.
- **Use a registry only for real pluggability.** The registry package
  defines `Register` and `Lookup` and nothing else. Implementations
  register in `init()`, and `main` picks them with blank imports.
- **Keep imports layered.** No cycles, and low-level packages (errors,
  logging, config, utilities) never import domain packages.
- **Name packages as singular nouns** for their contents, such as `user`,
  `blog` and `access`. Plurals are fine when they are the domain term
  (`strings`, `errors`). Never `utils`, `helpers`, `common`, `base` or
  `manager`.
- **Keep helpers with the concept they serve.** A date formatter for
  invoices belongs in `invoice`.
- **Default new application packages to `internal/`.** The compiler
  stops imports from outside the parent tree. Keep only the deliberate
  public surface outside it.
- **Treat existing top-level packages as public API.** External
  importers don't show up in the module's own import graph. Moving or
  renaming such a package breaks users you can't see, so raise it as a
  question instead of applying it as a fix.
- **Prefer fewer, larger packages.** Below about 30K lines, fewer
  packages are easier to work with. Don't create a package for a single
  type.

Before creating a package, check these.

1. Can you describe it in one sentence without "and"?
2. Does it have a clear noun for a name?
3. Does it import only lower-level packages?
4. Would the code be harder to understand if it stayed where it is?
5. Will two packages import it, does it hold several implementations,
   or does it own a complete feature?

## Interfaces

- **Start concrete.** Accept the narrowest type a function needs. Add an
  interface when a second implementation, including a test fake,
  exists, and define it in the package that consumes it.
- **Return concrete types by default.** Return an interface when the
  function picks the implementation at run time or hides it on purpose
  (`sha256.New`, `store.Open(cfg)`).
- **Keep interfaces as small as their consumers need.** Compose larger
  ones from smaller pieces, but don't split a cohesive interface to hit
  a method count.
- **Check interface compliance at compile time** with
  `var _ Interface = (*Type)(nil)`.

## Code shape

- **Return early.** Handle errors and edge cases first, so the main path
  stays at the left margin. Drop the `else` after a `return`.
- **Make the zero value useful** where the type allows it
  (`sync.Mutex`, `bytes.Buffer`). Types with required dependencies need
  a constructor.
- **Extract at the third copy.** Two similar snippets cost less than the
  wrong abstraction. This applies to helpers, packages and generics.

## Modern syntax and library

- **`for i := range 10`** over `for i := 0; i < 10; i++`.
- **Check how a loop declares its variables.** Since Go 1.22,
  `for _, x := range xs` gives each iteration its own `x`. With
  `for _, x = range xs`, closures share the existing variable. Capture
  its value before starting a goroutine.
- **`//go:build linux || darwin`**, never the old `// +build` form.
- **`min` and `max` builtins** over hand-written helpers.
- **Track tools with `go get -tool` and run them with `go tool x`**
  (Go 1.24), not a `tools.go` with blank imports.
- **Reach for `slices` and `maps` before writing a helper.** Use
  `slices.Sort` or `slices.SortFunc` over `sort.Slice`. Sorted keys are
  `slices.Sorted(maps.Keys(m))`.
- **`cmp.Or(a, b, ...)`** returns the first non-zero value. Go evaluates
  every argument, so keep the `if` when computing a default costs time
  or has side effects.
- **`math/rand/v2`** over `math/rand`. It seeds itself and has
  `rand.IntN` and generic `rand.N`.
- **Expose sequences as `iter.Seq[T]` or `iter.Seq2[K, V]`**, never a
  custom `Next`/`HasNext` type. For sequences that can fail, yield
  `iter.Seq2[T, error]` or use a `Scan`/`Err` pair like `bufio.Scanner`.

## Generics

- **Use generics for one algorithm over several types**, not for type
  hierarchies. Polymorphism belongs to interfaces.
- **No generic repositories or services.** `Repository[T any]` is Java.
  Write a concrete interface for what you need.
- **Pick the narrowest constraint.** `comparable` for map keys and
  `==`, `cmp.Ordered` for `<` and `>`. Use `any` only when the code
  doesn't operate on the value.

## Construction

- **Use a config struct for optional settings.** Switch to functional
  options when a public constructor has many independent optional
  settings. Return `error` from options that validate.
- **Avoid `init()`.** Use explicit constructors. `init()` is fine for
  driver and codec registration.
- **Give the enum zero value a meaning.** Reserve 0 for `Unknown` when
  an unset value must be caught. Let 0 be the default when there is a
  natural one, as `slog.LevelInfo` is. Number values explicitly when
  they are stored, because reordering an `iota` list renumbers them.
  Implement `String()`, and `MarshalText`/`UnmarshalText` for enums in
  JSON or logs. Otherwise they serialize as integers.
- **Pass dependencies explicitly.** Loggers, database handles and
  clocks go in parameters or fields. Package-level variables are fine
  for values set once at startup, such as regexps compiled with
  `regexp.MustCompile`.
- **Validate at the boundary.** Anyone can write `Email("bad")` if
  `Email` is a string type. To control construction, give `Email` a
  private field and route constructors and decoders through
  `ParseEmail`. Let the zero value mean unset and reject it wherever
  an address is required.
- **Prefer nil slices.** `var s []T` over `s := []T{}`, and `len(s) == 0`
  over `s == nil`. In `encoding/json`, a nil slice encodes as `null`.
  An empty non-nil slice encodes as `[]`, except that `[]byte{}`
  encodes as `""`.
- **Avoid `bool` parameters.** `Start(true, false)` is unreadable at the
  call site. Use named types or constants.
- **Use `time.Duration` for durations**, never `int` seconds. Compare
  instants with `Before`, `After` and `Equal`, because `==` also
  compares the location and monotonic reading. Store instants in UTC
  and serialize them as RFC 3339. Store future civil times, such as a
  meeting at 9:00 in Tallinn, with their location.
- **Use pointer receivers** when a method mutates, the struct is large,
  or it holds sync types. Copying a `Mutex`, `WaitGroup` or `Once`
  breaks it. Use the same receiver kind for all methods of a type.
- **Prefer the standard library and existing dependencies.** Don't add a
  module for what a few lines over `strings`, `slices` or `net/http`
  do. Keep vetted libraries for security and parsing code.

## Errors

- **Never discard errors with `_`.** Check them, or comment why ignoring
  is safe, as with `Close` on a file opened for reading.
- **Log or return, never both.** The top of the call chain (`main`, a
  request handler, a worker loop) logs or prints the error once.
- **Pick the error kind for the caller.** Use a sentinel
  (`var ErrX = errors.New(...)`) when callers match a condition. Use a
  custom type implementing `Error() string` when callers need
  structured data, and add `Unwrap() error` when it wraps a cause. Use
  `fmt.Errorf` otherwise.
- **Wrap when the layer adds context.**
  `fmt.Errorf("load user %q: %w", id, err)`. If the error already
  says `open settings.txt: no such file`, return it as is. Never wrap
  with only "failed to X".
- **Default to `%w`.** At a public API boundary, use `%v` unless callers
  must match the wrapped error, because `%w` makes it part of your API.
- **Match wrapped errors with `errors.Is` and `errors.AsType`** (Go 1.26).
  Use `errors.As` on older versions and for target interfaces that
  don't implement `error`, such as `interface{ Timeout() bool }`.
- **`errors.Join`** combines independent errors, such as validation
  failures. `errors.Is` and `errors.AsType` see each of them.
- **Use `%q` for strings** in errors and logs, so empty strings and
  control characters stay visible.
- **Keep the identifying value in the error.** Libraries and CLIs put
  the file name or key in the message, because the caller may only
  print it. Services that group errors by message for metrics keep the
  message fixed and attach IDs as `slog` attributes at the log site.
- **Panic only for bugs**, such as violated invariants or `Must*` at
  startup. Never for expected failures.
- **Recover only at the top of a request or worker goroutine** that
  turns a panic into an error. `recover` sees only panics in its own
  goroutine. Adding it to every goroutine hides bugs.

## HTTP

- **Use the stdlib router.** `http.ServeMux` handles methods
  (`"GET /users"`), path parameters (`"GET /users/{id}"` with
  `r.PathValue("id")`) and wildcards (`"GET /files/{path...}"`). Reach
  for chi or gorilla only for named routes or regex constraints.
- **Write middleware as `func(http.Handler) http.Handler`** and compose
  by wrapping. The outermost runs first.
- **Set `http.Server` timeouts.** The zero value never times out, so
  slow clients hold connections forever. Set `ReadHeaderTimeout`,
  `ReadTimeout` and `IdleTimeout`. Set `WriteTimeout` too unless the
  server streams (SSE, large downloads). Then leave it zero and set
  per-request deadlines with `SetWriteDeadline` on
  `http.NewResponseController(w)`.
- **Shut every server down gracefully.** `Shutdown` closes the
  listeners and idle connections, then waits for active requests until
  its context expires. `ListenAndServe` returns `http.ErrServerClosed`
  as soon as shutdown starts. Wait for `Shutdown` and check its error
  before exiting.

```go
func serve(ctx context.Context, srv *http.Server) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	g, ctx := errgroup.WithContext(ctx)
	closed := make(chan struct{})
	g.Go(func() error {
		err := srv.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			close(closed)
			return nil
		}
		return err
	})
	g.Go(func() error {
		select {
		case <-closed:
			return nil
		case <-ctx.Done():
		}
		stop() // unregister this handler so the default action can resume
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		return srv.Shutdown(ctx)
	})
	return g.Wait()
}
```

- **Close long-lived connections yourself.** `Shutdown` doesn't wait for
  hijacked connections such as WebSockets, and an SSE stream keeps its
  request active until the timeout. Use `srv.RegisterOnShutdown` to tell
  those handlers to finish. Don't derive request contexts from the
  signal through `BaseContext`, because that cancels every in-flight
  request on the first signal.

## Resources

- **`defer Close()` right after a successful open.** For files you
  write, check the `Close` error, because it can carry the final write
  failure. Call `Close` explicitly or join its error into a named
  result in the deferred function.
- **Time out every external call** with `context.WithTimeout`.
  `http.DefaultClient` has no timeout, so construct clients with one.
- **Bound queues, pools and buffers**, and limit reads from untrusted
  sources with `http.MaxBytesReader` or `io.LimitReader`.
- **Stream large datasets.** Return `iter.Seq2[T, error]` or write to
  the response directly. When iterating `sql.Rows`, defer `rows.Close()`
  and return as soon as `yield` returns false. After `Next` returns
  false, yield any non-nil `rows.Err()`.
- **In hot paths, stay in one string type.** Converting between
  `string` and `[]byte` can allocate. Use `strings.Builder` for
  repeated concatenation and `utf8.RuneCountInString` to count code
  points.
- **`runtime.AddCleanup` over `runtime.SetFinalizer`.** It allows
  several cleanups per object and works with cycles. The cleanup never
  runs if `ptr` is reachable from the cleanup function or its argument.
- **Retry through a helper** that yields attempts, not inline loops.

```go
// Retry yields attempt numbers and waits backoff(attempt) between them.
// It treats maxAttempts below one as one and stops when ctx is done.
func Retry(ctx context.Context, maxAttempts int, backoff func(attempt int) time.Duration) iter.Seq[int] {
	return func(yield func(int) bool) {
		for attempt := range max(maxAttempts, 1) {
			if attempt > 0 {
				select {
				case <-time.After(backoff(attempt - 1)):
				case <-ctx.Done():
					return
				}
			}
			if ctx.Err() != nil || !yield(attempt) {
				return
			}
		}
	}
}
```

Retry only transient failures of operations safe to repeat. If a
receiver can accept a message and lose the acknowledgement, have it
deduplicate by a stable message ID. Return the last error or, if no
attempt ran, the context error.

```go
var err error
for range Retry(ctx, 3, backoff) {
	err = send(ctx, msg)
	if err == nil || !retryable(err) {
		return err
	}
}
return cmp.Or(err, ctx.Err())
```

## Context

- **Propagate the same context** through the call chain. Never create
  `context.Background()` mid-request.
- **Call `cancel` on every path.** Defer it right after
  `context.WithTimeout`, `WithCancel` or `WithDeadline`, unless you hand
  it to an owner by returning it or storing it with the worker it
  stops.
- **Pass the context as the first parameter, named `ctx`.** Never store
  it in a struct, and never pass nil. Use `context.TODO()` where the
  plumbing isn't done.
- **Use the `*Context` variants.** `QueryContext`, `ExecContext`,
  `http.NewRequestWithContext`.
- **Use `context.WithoutCancel` for work that outlives the request**,
  such as audit logs. Give it its own timeout and start it in a group
  that the server waits for on shutdown.
- **Keep context values for request-scoped metadata** (trace ID, user
  ID). Never for parameters, config or dependencies. Use unexported key
  types.

## Concurrency

- **Default to no concurrency.** A synchronous call chain is easier to
  debug and test. Add concurrency for a measured need.
- **Tie every goroutine start to a wait.** Start goroutines with
  `errgroup.Group.Go` or `sync.WaitGroup.Go` (Go 1.25) and wait for them
  in the same function, or in the `Close` of the type that started
  them. A bare `go` with no matching wait leaves close timing unclear,
  panics on closed resources and hides hangs. Use `errgroup` when tasks
  return errors, need cancellation or need a limit. With an older
  `WaitGroup`, call `Add` before `go`, never inside the goroutine.
- **The caller owns the lifecycle.** Constructors and functions don't
  start goroutines that outlive the call. A type with background work
  exposes a blocking `Run(ctx)` or a `Close` that stops and waits.
- **Reach for the simplest tool first.** In order, use
  1. no concurrency,
  2. `errgroup`, `sync.WaitGroup.Go` and `sync.Once`,
  3. `sync.Mutex`,
  4. small purpose-built helpers, such as a limiter, a fence or a
     context-aware sleep.

  Keep raw `go`, `chan` and `select` inside those helpers instead of
  spreading them through domain code.
- **Acquire a slot before starting the goroutine.** Cap concurrency
  with `errgroup.Group.SetLimit`, whose `Go` blocks until a slot frees,
  instead of a worker pool reading a channel. Acquiring inside the
  goroutine still creates one goroutine per item.
- **Signal with `chan struct{}`** and broadcast with `close(done)`.
  Never `chan bool`.
- **Replace polling with notifications.** A `sync.Once` closing a
  channel signals readiness without sleep-check loops. Poll only
  external systems you don't control.
- **Start with `sync.Mutex`.** Switch to `sync.RWMutex` when a benchmark
  shows it helps, typically with long read sections and rare writes.
  With short sections its reader bookkeeping often makes it slower.
- **Place a mutex directly above the fields it guards**, with a comment
  saying so.
- **Label work when profiles mix many kinds of it.**
  `pprof.Do(ctx, pprof.Labels("task", name), fn)` labels CPU and
  goroutine samples while `fn` runs, including goroutines it starts.
- **Use typed atomics.** `var n atomic.Int64; n.Add(1)`, never
  `atomic.AddInt64(&n, 1)`. Also `atomic.Bool`, `atomic.Pointer[T]`.

## Logging

- **Use `log/slog`** with key-value attributes, not `log.Printf` or
  `fmt.Println`.
- **Keep log messages static.** Write
  `logger.Info("order processed", "order_id", id)`, not `fmt.Sprintf`
  in the message.
- **Pass a `*slog.Logger` as a dependency.** Add request-scoped fields
  with `logger.With("request_id", id)` and related fields with
  `slog.Group`.

## Common traps

- **Typed nil in an interface.** `var e *MyError; return e` yields a
  non-nil `error`. Return literal `nil`.
- **Nil maps panic on write.** Reads and ranges over nil maps and slices
  are safe, and `append` works on a nil slice. Indexing a nil slice
  panics.
- **Slice aliasing.** `slices.Clone(s)` makes a shallow copy.
  `s[:len(s):len(s)]` shares the elements and forces a new backing
  array only when an append grows it.
- **Shadowing with `:=`.** `result, err := f()` inside a block creates a
  new `err` and leaves the outer one unchanged.
- **`defer` in a loop** runs at function exit and piles up resources.
  Move the loop body into a function. Deferred arguments are evaluated
  at the `defer` statement.
- **Integer conversions truncate silently.** Bounds-check before
  narrowing. Compare floats from arithmetic with a tolerance. Guard
  against division by zero.
- **A bare type assertion panics on the wrong type.** Use
  `v, ok := x.(T)` when the type can vary. Keep the bare form where a
  wrong type is a bug.
- **Synchronize map writes.** Concurrent reads are safe when nobody
  writes. Any unsynchronized access involving a write is a race, even
  when the runtime doesn't crash.
- **`encoding/json` decodes loosely.** Numbers decode into `any` as
  `float64` (use `Decoder.UseNumber`), unknown fields are ignored
  (`DisallowUnknownFields`) and keys match case-insensitively.
  Decoding skips unexported fields but can set exported fields of an
  unexported embedded struct. Tag the embedding `json:"-"` to skip it.
- **`os.Exit` and `log.Fatal` skip defers.** Return an error from a
  `run()` helper and exit only in `main`.
- **`break` inside `select` doesn't exit the loop.** Use a labeled
  `break loop`.
- **`http.Error` doesn't stop the handler.** `return` after it.
- **`strings.Trim` strips character sets, not substrings.** Use
  `TrimPrefix` and `TrimSuffix`.

## Debugging

- **When an edit seems to have no effect, check which code ran.** The
  `go` command rebuilds changed Go files, so look for the wrong file,
  package or call site first. The build cache can miss changes to C
  libraries used through cgo. Rebuild with `-a` or run
  `go clean -cache`.

## Testing

- **Name tests after the behavior.**
  `TestOrderService_Cancel_RefundsPartialShipment` or a subtest named
  `refunds partial shipment`, not `TestCancel` or `TestSuccess`. The
  name should say what broke.
- **Write table-driven tests with `t.Run` subtests.** Keep the loop
  body short. A `wantErr` check is fine. When cases need different
  assertions, write separate tests.
- **Compare structs with `cmp.Diff`** from `github.com/google/go-cmp/cmp`.
  It panics on unexported fields unless a method or option handles
  them. Compare public results or supply a `cmp.Comparer` for the type.
- **No assertion libraries** such as testify. Use `cmp` and plain `if`
  checks.
- **Use `t.Cleanup` for teardown in helpers** and for resources that
  parallel subtests use. It runs after the test and all its subtests
  finish, while `defer` runs when the function returns.
- **Prefer real implementations or in-memory fakes.** Write fakes by
  hand, without mockgen or mockery. Expectation-based mocks restate the
  implementation. Don't add an interface only to mock it.
- **Call `t.Helper()` in test helpers** so failures report the caller's
  line.
- **Call `t.Parallel()` in tests that touch no process state.** `t.Setenv`
  and `t.Chdir` panic in parallel tests and their subtests.
- **Gate integration tests with a flag or environment variable** and
  `t.Skip`, not build tags. gopls and `go vet` skip tagged files by
  default.
- **Keep unit tests off the network, real sleeps and external
  services.**
- **Use `t.Context()`** instead of `context.Background()`. It is canceled
  just before cleanup functions run, so cleanups that need a context
  use `context.WithoutCancel(t.Context())`.
- **Use `b.Loop()`** instead of `for i := 0; i < b.N; i++`. It keeps
  setup out of the timing and stops the compiler from optimizing the
  call away.
- **Use `synctest.Test` for code that sleeps or uses timers** (Go 1.25).
  Call `t.Run` and `t.Parallel` outside the bubble. Inside it, time is
  fake and `synctest.Wait` waits for every other goroutine in the
  bubble to block durably. A receive on a channel created inside the
  bubble qualifies. Waiting for a mutex does not.
- **Put golden files in `testdata/`**, which `go test` ignores as a
  package.
- **Run `go vet ./...` and `go test -race ./...` in CI.**

## Commit messages

Follow [Go's conventions](https://go.dev/wiki/CommitMessage) unless
`git log` shows the project uses its own.

- **Subject `package/path: what the change does`.** The part after the
  colon completes "this change modifies the project to ...", starts
  lowercase and has no trailing period. Keep it under about 72
  characters, for example `net/http: handle foo when bar`.
- **Explain the problem and why in the body.** Wrap it at about 72
  columns. No Markdown.
- **Put issue references after the body**, separated by a blank line.
  `Fixes #12345` closes the issue, `For #12345` or `Updates #12345`
  links it without closing. Don't use `Closes` or `Resolves`.
- **No `Signed-off-by`, `Co-authored-by` or other attribution lines.**

## Security

- **Bind values with SQL placeholders.** Placeholders can't bind
  identifiers, so allowlist column names for `ORDER BY`.
- **Pass `exec.Command` arguments separately**, never through `sh -c`.
  Put `--` before user-supplied arguments when the program supports it,
  so a value like `-rf` isn't read as a flag.
- **Generate tokens with `crypto/rand.Text()`** (Go 1.24) or other
  `crypto/rand` functions, never `math/rand`.
- **Encrypt with AES-GCM**, never ECB or CBC alone. Never reuse a nonce
  with the same key. With random 96-bit nonces, encrypt at most
  2^32 messages per key across all writers.
- **Hash passwords with argon2id or bcrypt**, never MD5, SHA-1 or plain
  SHA-256. With `golang.org/x/crypto/bcrypt`, enforce the 72-byte
  limit on both creation and verification. `GenerateFromPassword`
  rejects longer inputs but `CompareHashAndPassword` skips that check.
- **Compare fixed-length secrets with `crypto/subtle.ConstantTimeCompare`.**
  It returns immediately for unequal lengths. For variable-length
  tokens, compare fixed-length digests.
- **Confine file access with `os.Root`.** Open the base directory with
  `os.OpenRoot`, defer its close and use root-relative operations. A
  string prefix check accepts sibling directories and misses symlinks.
- **Never hardcode secrets.** Load them from the environment or a
  secret manager, and keep `.env` and real keys out of version control.
- **Show users messages they can act on.** A service returns a generic
  message and logs the details. A CLI prints the full error, because
  its user is the operator.
- **Run `govulncheck ./...` in CI.**
