# architecture

This guide covers the trade-offs behind code structure. For Go projects,
the `go-conventions` skill holds the concrete package and naming rules.

## Start from value

- **Name who benefits and how.** Describe what a user or teammate
  can do after the change. Use that outcome to decide what to build
  first and what to leave out.
- **Identify constraints before cutting scope.** Decide who owns the
  data, who may act on it and which inputs are valid. A shared service
  may need tenant isolation in its first storage schema even if tenant
  administration can wait.
- **Look for a simpler way to meet the requirement.** An internal issue
  tracker can run on the intranet and trust coworkers instead of
  building login first. If outside access becomes necessary, put an
  authenticating proxy in front. Write down the trust assumption and
  check that it holds for everyone who can reach the service.
- **Cross out what can wait.** Sketch the parts and their dependencies.
  Cross out what you can't build yet, can stub, can get another way or
  can live without, but keep the safeguards each shipped increment
  needs. Build the most valuable usable increment you can finish now.
  If two tie, pick the one that resolves an uncertainty affecting the
  rest, or ask a user which they would rather have. Don't stall on the
  choice.

## Build one piece at a time

- **Spend design effort where reversal costs most.** Ship small
  increments, but design public APIs, persistent formats, protocols and
  ownership boundaries carefully from the first one. Write the same
  caller against two or more designs and ask who would need to migrate
  if you changed your mind. Keep the rest cheap until a change demands
  more.
- **Spike, stiffen, clean up.** Draft the next two to four changes
  roughly, including a call site or test, to expose awkward types and
  signatures. Then build them properly one at a time. Finally reread
  the whole and fix small mistakes and names before moving on.
- **Keep changes that only make sense together in one step.** Split
  where a part can test an assumption or deliver a useful result on its
  own.
- **Treat friction as design feedback.** In an issue tracker,
  `status == Created` reads oddly in code that asks whether an issue
  still needs work, because the domain word is `Open`. Read the callers,
  tests and domain vocabulary before renaming. If a decision can't be
  settled now, leave a TODO that names it and what would settle it.
- **Program strategically.** Working code is not enough. Leave each
  design you touch a little better, and when a change reveals a poor
  abstraction, fix it instead of patching around it.

## Reduce complexity

Complexity comes from dependencies and obscurity. Trace one likely change
through the code. How many places need edits (change amplification)? How
many facts must the reader keep in mind (cognitive load)? Which
dependencies would they not know to look for (unknown unknowns)? The last
costs most, because nothing prompts the reader to check.

- **Prefer deep modules.** Compare what callers get with everything
  they must know. Count ordering rules, ownership, invariants, failure
  modes and setup alongside types and signatures. Even a single method
  can require callers to understand the entire implementation.
- **Hide design decisions.** If changing a file format requires edits
  to every reader and writer, give one module responsibility for the
  format. Independent clients and servers can share a protocol by
  design. Document that contract and check that both sides honor it.
- **Don't split by execution order.** Put the reader and writer for a
  record in the module that owns its encoding. Keep business rules
  that modify the decoded record with the domain.
- **Make interfaces somewhat general.** Offer the simplest interface
  that covers current needs. It is often the general one, even with a
  single caller. An editor buffer with `insert(pos, text)` and
  `delete(range)` serves every UI command, while `backspace()` ties it
  to one screen. Keep special cases in the caller and implement only
  the behavior needed today.
- **Pull complexity down.** If a module can handle something itself,
  handle it there instead of in every caller. Leave a decision with the
  caller only when the caller knows the consequences, as with retry
  budgets, transaction boundaries and acceptable data loss.
- **Give each layer a different abstraction.** A forwarding method
  earns its place when it preserves compatibility or isolates a
  dependency. Remove a layer that adds navigation without hiding a
  decision. Passing cancellation and deadlines through, as with Go's
  `context.Context`, doesn't make a layer shallow.
- **Define errors out of existence in new APIs.** Choose semantics where
  the common case isn't an error, so "make this key absent" succeeds
  when the key is missing. Mask failures the module can recover from,
  and aggregate failures that callers handle the same way into one
  error. In an existing API, keep the failures callers and tests
  observe. "Remove this key and return its old value" must still
  report a missing key.
- **Handle failure at the right boundary.** Libraries return operational
  errors so callers can decide how to recover. An application can
  refuse to start if it cannot load required configuration. Reserve
  panics for broken program invariants.
- **Describe the promise.** Try writing the interface comment before
  the code. If it has to explain the implementation, look for a
  decision the module could hide.

### Reading a versioned record

Suppose every caller reads a header, checks the payload and chooses a
decoder. Adding a format version means finding every copy of this code.

```text
header = readHeader(stream)
checkLength(header.length, maxRecordSize)
payload = readExactly(stream, header.length)
verifyChecksum(payload, header.checksum)
record = decoderFor(header.version).decode(payload)
```

Replace those calls with `record = readRecord(stream)`. The reader
validates and decodes one record. Adding a version now changes the
reader and its tests. If some callers only need metadata, add
`readRecordInfo(stream)` to the same module. It checks the length and
checksum but skips decoding the payload.

Both operations consume one whole record on success. The caller owns
the stream and must stop reading it on error. A bad length can leave
the payload unread, so the next byte might belong to the corrupt record.

## Write for the reader

Readers hold about four ideas at once and group familiar patterns into
single chunks. Every jump to another file, call level, or inheritance
level is a context they must keep in mind.

- **Balance locality against size.** Interface depth decides where
  module boundaries go. Inside a module, keep related code close and
  split it so each unit fits in working memory. Many tiny functions that
  must be read together are worse than one longer function with clearly
  labeled blocks.
- **Use the common idiom over a private one.** Idioms are cheap because
  readers already know them, not because they are simpler. Each
  project-specific pattern adds vocabulary every reader must learn.
- **Use one name per concept.** Keep the same structure and name for the
  same concept across the codebase, not `c`, `cl`, `client` and
  `source` for one thing. Within each bounded context, use the domain's
  own words.
- **Make names as long as clarity needs.** Avoid verbs with two
  meanings. `filter` could mean keep or remove, so use `keep`,
  `discard` or `select`. Avoid near-identical names such as `total1`
  and `total2`. Let types carry meaning, as in `CustomerID` instead of
  `string`.
- **Cut noise.** Irrelevant code between the relevant parts costs
  attention even when skipped.
- **Judge state by how it interacts.** A sum updated in a loop is easy
  to follow, and `sum1`, `sum2`, `sum3` to avoid reassignment only adds
  noise. Trouble starts when several variables change in ways that
  depend on each other, or when state changes far from where it is
  read.
- **Return early from edge cases.** Handle them first so the main path
  reads in one context. A guard clause such as `if !ok { return }` wins
  over a positive condition that nests the main path. Elsewhere prefer
  positive conditions, since negation is slower to read.
- **Make shared dependencies visible.** A global set once at startup
  and only read afterwards costs little in a program's `main`. It still
  couples tests and prevents two instances with different settings, so
  pass dependencies explicitly when callers or tests need isolation.
- **Explain what the code can't.** Comments give why this approach, what
  to watch when changing it and what an interface promises. A comment
  that translates the code into English is noise.

## Organize code

- **Leave small projects simple.** Below about 30K lines, layout is
  rarely what slows people down, though many interrelated ideas can
  lower that threshold. Don't reorganize a small tool for structure
  alone.
- **Choose by what people will look for.** Every organization helps
  some questions and hurts others. Organize the ideas, not the files.
- **Put firm boundaries where a change should stop.** Code that always
  changes together can share a loose layout. Even a small library needs
  a clear public surface when other projects depend on it.
- **Use the ecosystem's canonical layout.** Depart from it only for a
  concrete benefit, since familiarity outweighs a small gain.
- **Start a grouping one notch larger than needed.** Code grows around
  early boundaries, so splitting a group later is easier than merging
  two. Before splitting, check for dependency cycles, shared types and
  external callers. Once clients import a module or store its types,
  moving it can require a compatibility layer or data migration.
- **Group by feature by default.** Each grouping has costs.
  - By feature (`blog`, `user`, `comment`). Shows what the software
    does, keeps changes local and makes dependencies between features
    visible. Cross-cutting concerns need a placement decision,
    consistency across features is harder to enforce, and separating
    code that runs together can cost performance. Features are unknown
    while prototyping.
  - By classification (`models`, `views`, `controllers`). Suits
    frameworks, which find code by folder, and small projects. Makes
    layer violations such as a model importing a view easy to spot.
    Larger projects need exceptions, and one change spreads across
    every folder.
  - By dependency or technology (`postgres`, `windows`). Lets builds
    exclude a dependency and focuses on the shared abstraction. Costs
    extra code.
  - By team. Makes ownership visible (Conway's law) but breaks locality,
    and model changes ripple through every group.
  - By use (toolbox packages such as `strings`). Decide what belongs or
    it becomes a kitchen sink.
  - By connections (functions next to their type). Types used everywhere
    accumulate features from every user.
  - By value. Mixes the above, each part organized by what matters in
    it. Can pay off on large projects whose value is well understood,
    and is the hardest to explain and do well.
- **Place cross-cutting concerns by the common change.** `admin/blog`
  makes building the admin easier, while `blog/admin` keeps one feature
  workable in isolation.
- **Compose instead of inheriting.** Deep inheritance trees break when a
  new case fits no branch. Combine properties instead.

## Review a design

Use these questions to find candidate problems, then confirm each against
the requirements, callers, tests or a concrete usage scenario.

- Who benefits, and could a smaller change deliver the same outcome?
- Which constraints must hold from the first release? What can wait?
- Which decision would be hardest to reverse? Who would have to migrate?
- What must callers know to use an interface correctly? What does each
  forwarding layer protect?
- Which implementation decisions must change in several places?
- Where must a reader jump to understand one change? Which names obscure
  the domain concepts?
- Does the layout match what people look for, and does one change touch
  many folders?
- Which failures must callers distinguish? Who decides how to recover?
- Would a different interface simplify a specific caller? What would
  that alternative cost?

Watch for shallow modules, information leakage, code split by execution
order, pass-through methods, repeated code, special cases mixed into
general code, comments that repeat the code, vague names and interfaces
that are hard to describe.

Report every problem you can support with evidence. Point to the code or
design decision, show the cost to an affected caller or maintainer and
suggest a concrete improvement. Where evidence is missing, state the open
question, since a diff doesn't show which alternatives the author
considered.
