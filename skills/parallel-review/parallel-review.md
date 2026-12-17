# Parallel review

Run a code review as N workers in parallel, each covering a different
slice, then report every finding they make.

## Arguments

`/review N [scope or focus]`

- `N` is the number of workers. Start exactly N. When the first token
  is not a number, use 4.
- The rest is free text that narrows the review. Resolve it like this:
  - `current branch`: the diff from the merge base with the default
    branch to `HEAD`, plus uncommitted changes.
  - A path such as `./feature/folder`: all code under that path, not
    only its recent changes.
  - A PR number or URL: that pull request's diff (`gh pr diff`).
  - A commit, range, or ref: that diff.
  - Anything else is a focus, such as `error handling` or `the new
    cache`. Apply it to the default scope.
  - Nothing: uncommitted changes if there are any, otherwise the
    current branch against the default branch.

When the scope resolves to nothing to review, say so and stop.

## Plan the slices

1. Collect the scope: the list of changed or included files, and the
   diff when there is one. Read the project's own guidelines
   (`AGENTS.md`, `CLAUDE.md`, `CONTRIBUTING.md`, linter config); they
   define what counts as a convention violation here.
2. Split the review into N slices that do not overlap. A slice is an
   aspect, a part of the code, or both:
   - Aspects: correctness and logic, error handling and edge cases,
     concurrency and resource lifetimes, security and input
     validation, API and interface design, tests (missing, wrong, or
     testing the wrong thing), performance, simplification and dead
     code, naming and readability, the project's own conventions,
     docs and comments that disagree with the code.
   - Parts: packages, directories, layers, or groups of related
     files.
   - Few files and large N: split by aspect. Many files and small N:
     split by part, each worker covering every aspect. In between:
     cross the two, e.g. "correctness in `store/`".
   - A focus from the arguments shapes the slices: all N workers look
     at that focus, each from a different part or angle.
3. Write down the slice list before launching. Every file in scope
   belongs to at least one slice.

## Launch the workers

Start all N workers in one message so they run in parallel. Use
read-only workers; they review, they do not edit. Each brief is the
only context the worker gets, so include:

- The scope: how to get the diff or file list, and which files are
  theirs.
- Their slice, stated narrowly, and what the other slices cover so
  they do not spend time there.
- The project guidelines that apply.
- Report every issue found in the slice. No cap on the count, no
  "top issues only". A minor issue is still reported, marked minor.
- Check each finding against the code before reporting it: read the
  callers, the types, the tests. Report only what the code shows, not
  what a pattern suggests.
- For each finding: `file:line`, severity (`bug`, `risk`, `minor`),
  what is wrong, a concrete scenario where it breaks or misleads, and
  the fix in a sentence.
- Issues outside the slice that they happen to see go in a short
  "outside my slice" list instead of being dropped.

## Report

- Keep every finding. Do not rank down to a top N, do not drop minor
  ones, do not summarize several findings into one.
- Merge only true duplicates: the same defect at the same place
  reported by two workers. Keep the clearer wording and note both
  slices.
- When a finding is plainly wrong (the code shows it cannot happen),
  remove it, and list what was removed and why at the end. Do not
  remove findings for being unlikely or small.
- Group by severity, then by file. Give the total count and the count
  per slice, so a slice that found nothing is visible.
- Do not fix anything unless asked.
