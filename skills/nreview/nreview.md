# nreview

Run a code review as N workers in parallel, each covering a different
slice. Report every finding and look across slices for ways to prevent
the same mistakes.

## Arguments

Invocation depends on the install. Standalone it is
`/nreview N [scope or focus]`, as a Claude Code plugin
`/eek:nreview N [scope or focus]`, and in Codex
`$nreview N [scope or focus]`.

1. **N is the worker count.** It is the first token when that is a
   plain number from 1 to 20. Without a number, use 4. Outside 1 to 20,
   say so and ask for a number in range. N=1 is one worker doing a full
   review of the whole scope.
2. **Confirm what looks like a PR.** When the first token is `#123`, or
   a number is the only argument and a PR with that number exists, ask
   whether the user meant that PR or N workers.
3. **Split the rest into scope and focus.** The scope is any of these
   that appear, and the remaining words are the focus. `security in
   ./api` is scope `./api` with focus `security`.
   - `current branch` is the diff from the merge base with the default
     branch to the working tree, including staged, unstaged, and
     untracked files. Find the default branch with
     `git symbolic-ref refs/remotes/origin/HEAD`, then
     `gh repo view --json defaultBranchRef`, then whichever of `main`
     or `master` exists.
   - One or more paths, such as `./feature/folder`, are all code under
     those paths, not only recent changes.
   - A PR number or URL is that PR's diff (`gh pr diff`) at its head
     commit.
   - A commit, range, or ref is that diff.
   - No scope is the default. Use uncommitted changes (staged,
     unstaged, untracked) when there are any, otherwise `current
     branch`.
4. **Stop when there is nothing to review.** Say which scope came up
   empty and suggest one that has code, such as a path or a ref.

## Plan the slices

1. **Collect the scope.** List the files and the diff. Leave out
   generated files, vendored code, and lockfiles, and name what was
   left out. For a PR, commit, or ref, review that commit and not the
   checkout. Fetch it, record the SHA, and either add a detached
   worktree in a temp dir (`git worktree add --detach <dir> <sha>`,
   removed at the end) or have workers read files with
   `git show <sha>:<path>`.
2. **Gather the rules.** Read the project's guidelines (`AGENTS.md`,
   `CLAUDE.md`, `CONTRIBUTING.md`, linter config), including copies in
   subdirectories of the scope. Note installed skills that apply, such
   as `go-conventions` for Go code, so workers can load them.
3. **Run cheap checks once.** Build, vet, lint, and run the tests that
   cover the scope, if the project has them. Pass the output to every
   worker instead of having each one rerun it.
4. **Split into N slices.** A slice is an aspect, a part of the code,
   or both, and no two slices share the same aspect of the same file.
   - Aspects are correctness and logic, error handling and edge cases,
     concurrency and resource lifetimes, security and input validation,
     API and interface design, tests (missing, wrong, or testing the
     wrong thing), performance, simplification and dead code, naming
     and readability, the project's conventions, and docs or comments
     that disagree with the code.
   - Parts are packages, directories, layers, or groups of related
     files.
   - Few files and large N, split by aspect. Many files and small N,
     split by part with each worker covering every aspect. In between,
     cross the two, such as "correctness in `store/`".
   - With a focus, every slice serves it. Break the focus into distinct
     sub-questions (for `error handling`, errors dropped, wrapped
     wrong, returned to the wrong caller, missing cleanup on failure)
     and spread them across parts, so workers do not repeat each other.
5. **Write down the slice list before launching.** Every file in scope
   is covered by at least one slice.

## Launch the workers

1. **Start all N in one message.** If the tool caps how many run at
   once, launch in waves until all N have run.
2. **Keep workers read-only.** In Claude Code, use the `Plan` agent
   type, which has no Edit or Write tool. In Codex, use the `explorer`
   role. Neither blocks shell commands, so every brief also says no
   edits, no checkout, no stash, and no commands that change files or
   git state.
3. **Fall back to sequential.** Without subagents, review the slices
   one after another with the same briefs, and tell the user the review
   ran sequentially.
4. **Write each brief as the worker's only context.** Include
   - how to read the scope (diff command, SHA, worktree path) and which
     files are theirs;
   - their slice, stated narrowly, and what the other slices cover;
   - the guidelines and skills that apply, and the check output;
   - for part slices, read the callers and callees across the part's
     boundary and report contract mismatches there;
   - report every issue in the slice, with no cap and no "top issues
     only", and mark small ones `minor` instead of dropping them;
   - for a diff scope, report issues the change introduces or exposes,
     and issues in touched code marked `pre-existing`;
   - verify each finding against the code (callers, types, tests) and
     report only what the code shows;
   - per finding, give `file:line` (line numbers in the reviewed
     version, not diff offsets), severity (`bug`, `risk`, `minor`), the
     code quoted, what is wrong, a concrete scenario where it breaks or
     misleads, and the fix in a sentence;
   - list issues seen outside the slice under "outside my slice".

   Ask workers to flag what allowed a mistake when they can point to
   a change in the code, tests or lint rules that would prevent it or
   catch it next time.
5. **Track every slice.** When a worker fails or returns nothing
   usable, rerun it once. If it fails again, report that slice as not
   reviewed, never as clean.

## Report

1. **Keep every finding.** Do not rank down to a top N, drop minor
   ones, or fold several defects into one.
2. **Merge only duplicate reports of the same defect.** Two workers
   may spot it at opposite ends of a call. Keep all distinct evidence,
   locations and contributing slices. Separate defects can share a fix.
3. **Fold in the outside lists.** Merge "outside my slice" items with
   the slice findings, and keep the rest, tagged with the slice that
   saw them.
4. **Remove only with proof.** Remove a finding only when you can quote
   the code that shows it cannot happen, and list removals with that
   quote at the end. When workers contradict each other, read the code
   and keep the side it supports, or report both and say it is
   unresolved. Never remove a finding for being unlikely or small.
5. **Group by severity, then by file.** Number the findings and show
   every one inline, even in long reports. Give the total and the count
   per slice. Distinguish a clean slice from one that did not run.
6. **Look for ways to prevent recurrence.** Compare findings across
   slices for shared causes. Check the relevant code, tests and lint
   configuration. Could a type, API or shared operation make the mistake
   impossible? What regression test or lint rule would catch it?

   For example, if two callers forget to normalize keys in a
   case-insensitive cache, keep both findings. Suggest moving
   normalization into the cache and hiding its backing map. Test
   that a write to `ABC` followed by a read of `abc` returns the value.

   After the findings, list each useful suggestion once, outside the
   finding count. Cite the finding numbers, say where to make the
   change and explain what it prevents or how the check would fail on
   the current code. Skip generic advice and changes that cost more
   than they save.
7. **Do not fix anything unless asked.**
