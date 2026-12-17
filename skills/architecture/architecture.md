# Architecture

How to decide what to build, how to split it, and how to keep it
understandable. Language-independent. In Go, the go-conventions skill
holds the concrete package rules; this guide gives the reasoning behind
them and covers the cases they don't.

## Start from value

- **Name who benefits and how** before designing anything. Value is
  always judged by someone: the end user, a teammate who consumes your
  output, or you (a tool that speeds up your own work counts when it
  serves a link in that chain). Work with no beneficiary is waste.
- **Protective features are worth what they protect.** Login,
  permissions, and validation have no value of their own; weigh them
  by what they guard and for whom.
- **Look for a way to get the value without the mechanism.** Public
  data needs no login; an intranet or an auth proxy can stand in for
  one. Not building something is often the best design.
- **Build the most valuable thing you can finish now,** not the
  easiest. Starting with gatekeepers (login, user management,
  multi-tenancy) delays everything behind them and invites side
  features.
- **Decompose by crossing out.** Sketch the parts and their
  dependencies, then remove what can be deferred, mocked, done by other
  means, or lived without. Order what remains. When two items tie,
  pick the least understood or the easiest; an order beats no order.
- **Ship small increments.** Large changes hide mistakes of
  adaptation: code that works but does not meet the users' needs.

## Building one piece

1. **Spike.** Split the piece into 2 to 4 changes. Sketch the types,
   signatures, and one usage site (a `main` or a test) before
   implementing. The sketch need not run and is not a commitment.
2. **Design it twice.** For any interface others will depend on,
   sketch at least two different shapes and compare them before
   choosing.
3. **Stiffen.** Implement and test. Treat friction as design feedback:
   a name that reads wrong at the call site (`status == Created` vs
   `status == Open`), a fuzzy noun (`Manager` for what is a
   `Tracker`), code that is hard to write correctly, a test that
   exposes two names for one thing.
4. **Clean up.** Fix the small mistakes visible from the whole. When a
   name is unclear and you lack the information to fix it, leave a
   TODO and move on rather than blocking.

Start a grouping one notch larger than needed: one package where two
seem likely. Splitting it once the boundary is clear is easy. Merging
small groupings is harder, because by then the code has grown around
the boundary: exported names, interfaces at the seam, types duplicated
on both sides.

## Complexity

Complexity is anything that makes a system hard to understand or
change. It shows up as change amplification (one change touches many
places), cognitive load (much to know before changing anything), and
unknown unknowns (no way to tell what must change). Its causes are
dependencies and obscurity.

- **Invest a little in design with every change.** Patching each change
  in the quickest way adds complexity that no single patch shows. The
  smallest diff in the wrong place is a second problem.
- **Prefer deep modules:** a small interface over a lot of
  functionality. A module whose interface is about as complex as its
  implementation (a thin wrapper, a pass-through method, a one-method
  class per step) costs more than it hides.
- **Hide design decisions.** When two modules both know the same
  decision (a file format, a protocol detail, an ordering rule),
  that is information leakage: merge them or move the knowledge
  behind one interface.
- **Split by knowledge, not by time.** Read, modify, and write steps
  that share a format belong together; splitting them by execution
  order leaks the format into all three.
- **Make interfaces somewhat general.** Cover the current needs with
  the simplest interface that would also fit the near-term ones;
  implement only what is needed now. Special-purpose code (UI quirks,
  one caller's edge case) stays out of general modules.
- **Each layer needs its own abstraction.** Pass-through methods and
  variables threaded through layers that ignore them mean the split is
  wrong.
- **Pull complexity down.** A module should handle a hard case itself
  rather than export a config knob or an error for every caller to
  handle.
- **Define errors out of existence.** Choose semantics where the error
  case cannot happen: deleting a missing key is a no-op, a range past
  the end is clamped. Handle the remaining errors in one place, and
  crash on rare unrecoverable ones instead of threading them
  everywhere.
- **Hard to name or hard to describe means a design problem.** If an
  interface comment can't say what the module does without describing
  how, the abstraction is wrong. Write that comment before the code.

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
- **Judge state by its interactions,** not by the count of mutations.
  A global is a problem when it changes at a distance; one set once at
  startup is not.
- **Comments give what the code can't:** why this approach, what to
  watch when changing it, what an interface promises. A comment that
  translates the code into English is noise.

## Code organization

- **Below about 30K lines, organization barely matters.** Don't build
  elaborate structure for a small project.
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

Ask, and report every answer that shows a problem:

- Who benefits from this, and could the value come without building it?
- What was deferred, and is anything built before the thing it serves?
- Which modules are shallow? Where do pass-through methods appear?
- Which design decisions are known in more than one place?
- What would a reader have to jump between to understand one change?
- Which names are vague, ambiguous, or different for the same concept?
- Which errors could be defined away?
- Was a second design considered for the main interfaces?
