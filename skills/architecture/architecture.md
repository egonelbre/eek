# Architecture

Start with the change someone needs to make. Which decisions must
they understand, and which can the code make for them? For Go projects,
follow the concrete package rules in `go-conventions` when installed.

## Start from value

- **Name who benefits and how.** Describe what a user or teammate
  can do after the change. Use that outcome to decide what to build
  first and what to leave out.
- **Identify constraints before cutting scope.** Decide who owns the
  data, who may act on it and which inputs are valid. A shared service
  may need tenant isolation in its first storage schema even if tenant
  administration can wait.
- **Look for a simpler way to meet the requirement.** A public catalog
  might allow anonymous reads while restricting edits. A trusted proxy
  can authenticate editors. Accept identity only through a trusted
  path and check each editor's permissions. An intranet alone
  establishes neither identity nor permission.
- **Decompose by crossing out.** Sketch the parts and their dependencies.
  Defer optional work or use a stand-in to test an idea in isolation.
  Keep the safeguards each shipped increment needs. Pick the most
  valuable usable increment you can finish now. If two tie, favor the
  one that resolves an uncertainty affecting the rest.

## Building one piece

- **Spend effort where reversal costs most.** Compare alternatives for
  consequential or uncertain decisions, especially public APIs,
  persistent formats, protocols and ownership boundaries. Try the same
  caller against each design. Ask who would need to migrate if you
  changed your mind.
- **Sketch a call site** when the interface is unclear. A test or a
  short example can expose awkward types and signatures before you
  commit to an implementation.
- **Keep a coherent change together.** Split it where you can test an
  assumption or deliver a useful result independently.
- **Treat friction as design feedback.** If `status == Created` looks
  wrong at the call site, check whether callers mean `Open`. Read the
  callers, tests and domain vocabulary before renaming. Leave a TODO
  only for a specific unresolved decision. Say what would settle it.

When two pieces of private code change together, start with one package.
Before splitting, check for dependency cycles, shared types and external
callers. Once clients import a package or store its types, moving it may
require a compatibility layer or data migration.

## Complexity

Trace one likely change through the code. How many places need edits
(change amplification)? How many facts must the reader keep in mind
(cognitive load)? Which dependencies could they miss?

- **Prefer deep modules.** Compare what callers get with everything
  they must know. Count ordering rules, ownership, invariants, failure
  modes and setup alongside types and signatures. Even a single method
  can require callers to understand the entire implementation.
- **Hide design decisions.** If changing a file format requires edits
  to every reader and writer, give one module responsibility for the
  format. Independent clients and servers can share a protocol by
  design. Document that contract and check that both sides honor it.
- **Group code by what it needs to know.** Reading, modifying and
  writing a record happen at different times. Keep the parts that
  depend on its encoding together.
- **Generalize for a concrete use.** Name the other caller or upcoming
  change that benefits from a broader interface. Keep one caller's
  special cases local and implement only the behavior needed today.
- **Check what a layer contributes.** A forwarding method can preserve
  compatibility or isolate a dependency. Intermediate functions may
  need to pass cancellation and deadlines along, as with Go's
  `context.Context`. Consider removing a layer if it adds navigation
  without hiding a decision or protecting a contract.
- **Separate mechanism from policy.** Handle common mechanics once.
  Leave retry budgets, transaction boundaries and acceptable data loss
  with the caller that knows the consequences.
- **Choose error semantics deliberately.** A missing key satisfies
  "make this absent" but fails "remove this and return its old value".
  Preserve the contract callers depend on. Check callers and tests
  before changing which failures they can observe.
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
validates and decodes one record or returns an error. The caller still
owns the stream and decides how to handle a corrupt record. Adding a
version now changes the reader and its tests. Keep header access for
callers that only need metadata so they can skip decoding the payload.

## Readability

Readers hold about four ideas at once and group familiar patterns into
single chunks. Every jump to another file, call level, or inheritance
level is a context they must keep in mind.

- **Balance locality against size.** Keep related code close so readers
  don't switch context; split code so each unit fits in working
  memory. Many tiny functions that must be read together are worse
  than one longer function with clearly labeled blocks.
- **Use the common idiom over a private one.** Idioms are cheap because
  readers already know them, not because they are simpler. Each
  project-specific pattern adds vocabulary every reader must learn.
- **Be consistent.** The same structure, the same name for the same
  concept across the codebase (not `c`, `cl`, `client`, `source`). Per
  bounded context, use the domain's own words.
- **Names:** as long as clarity needs and no longer. Avoid verbs with
  two meanings (`filter`: keep or remove? use `keep`, `discard`,
  `select`). Avoid near-identical names (`total1`, `total2`). Let
  types carry meaning (`CustomerID`, not `string`).
- **Cut noise.** Irrelevant code between the relevant parts costs
  attention even when skipped.
- **Prefer positive conditions;** negation is slower to read. Handle
  edge cases first and return, so the main path reads in one context.
- **Make shared dependencies visible.** A global set once at startup
  can still couple tests or prevent two instances from using different
  settings. Pass dependencies explicitly when callers need isolation.
- **Comments give what the code can't:** why this approach, what to
  watch when changing it, what an interface promises. A comment that
  translates the code into English is noise.

## Code organization

- **Match boundaries to the cost of change.** Keep the layout simple
  where related code changes together. Even a small library needs a
  clear public surface when other projects depend on it.
- **Every organization helps some questions and hurts others.** Pick
  by what people will look for. Organize the ideas, not the files.
- **Use the ecosystem's canonical layout** unless a custom one is
  clearly better. Familiarity is worth more than a small gain.
- Groupings and their costs:
  - By feature (`blog`, `user`, `comment`): shows what the software
    does and keeps changes local. Consistency across features is harder
    to enforce, and features are unknown while prototyping.
  - By classification (`models`, `views`, `controllers`): easy to learn
    and good for frameworks and small projects. At scale it needs
    exceptions and spreads one change across every folder.
  - By dependency or technology (`postgres`, `windows`): lets builds
    exclude a dependency and focuses on the shared abstraction. Costs
    extra code.
  - By team: makes ownership visible (Conway's law) but breaks locality,
    and model changes ripple through every group.
  - By use (toolbox packages such as `strings`): decide what belongs or
    it becomes a kitchen sink.
  - By connections (functions next to their type): types used
    everywhere accumulate features from every user.
  - By value: mix the above, each part organized by what matters in it.
    Best for large projects, and hardest to do well.
- **Cross-cutting concerns** go one of two ways: `admin/blog` (easier to
  build the admin) or `blog/admin` (easier to work on one feature in
  isolation). Choose by which change is more common.
- **Composition over classification.** Deep inheritance trees break
  when a new case fits no branch; combine properties instead.

## Reviewing a design

Use these questions to investigate the design. Check suspicious patterns
against the requirements, callers, tests or a concrete usage scenario.

- Who benefits, and could a smaller change deliver the same outcome?
- Which constraints must hold from the first release? What can wait?
- Which decision would be hardest to reverse? Who would have to migrate?
- What must callers know to use an interface correctly? What does each
  forwarding layer protect?
- Which implementation decisions must change in several places?
- Where must a reader jump to understand one change? Which names obscure
  the domain concepts?
- Which failures must callers distinguish? Who decides how to recover?
- Would a different interface simplify a specific caller? What would
  that alternative cost?

Report every supported problem. Point to the relevant code or design
decision, show the cost to an affected caller or maintainer and suggest
a concrete improvement. Where evidence is missing, state the open
question. A diff alone cannot tell you which alternatives the author
considered.
