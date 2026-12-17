# nreview

Run a code review as N workers in parallel, each covering a different
slice. Report every finding and look across slices for ways to prevent
the same mistakes.

## Arguments

Invocation depends on the install. Standalone it is
`/nreview N [scope or focus]`, as a Claude Code plugin
`/eek:nreview N [scope or focus]`, and in Codex
`$eek:nreview N [scope or focus]`.

1. **Resolve PR numbers first.** A PR URL or `#123` identifies a PR.
   For a lone plain number, check whether that PR exists. If it does,
   review the PR unless the number also fits the worker range, in which
   case ask which the user meant. If no such PR exists, treat the number
   as a count. Ask if the lookup cannot settle the ambiguity.
2. **Choose the worker count.** A leading plain number left over is N.
   Accept 1 to 20, asking for a valid count outside that range. Default
   to 4. With N=1 one worker reviews the whole scope. A second plain
   number after N identifies a PR.
3. **Split the rest into scope and focus.** In `security in ./api`,
   the scope is `./api` and the focus is security. Exclude generated
   files, vendored code and lockfiles before choosing the default.
   - With no scope, use staged, unstaged and untracked changes if any
     remain. Otherwise use `current branch`.
   - One or more paths include all code under them.
   - For `current branch`, compare the merge base of HEAD and the
     default branch to the working tree, including untracked files.
     Get the default name and tip with `git ls-remote --symref origin HEAD`
     and fetch missing commits. Offline, disclose the fallback to
     `refs/remotes/origin/HEAD`, then local `main` or `master`.
   - For a named branch, compare its merge base with the default branch
     to its tip. For a PR, get both tips together with
     `gh pr view <pr> --json baseRefOid,headRefOid`. Compare their
     merge base to that exact head, even if the PR moves.
   - For a single commit (including `HEAD` or a tag), compare its first
     parent to the commit. For a root commit use `git show --root`.
     For `A..B` compare A to B. For `A...B` compare their merge base to B.
4. **Stop when there is nothing to review.** Say which scope came up
   empty and suggest one that has code, such as a path or a ref.

## Plan the slices

1. **Pin the scope.** Resolve each revision to a commit ID, including
   both ends of a range. Fetch missing commits. Record the IDs, diff
   base, files, exclusions and diff. For working tree reviews record
   the branch, HEAD if any and local changes. For revision reviews use
   the pinned head for files, guidelines and checks. Create a temporary
   worktree with `git worktree add --detach <dir> <sha>` and remove it
   when done. If limited to `git show <sha>:<path>`, skip execution.
   Read deleted lines at the base.
2. **Gather the rules.** Read the project's guidelines (`AGENTS.md`,
   `CLAUDE.md`, `CONTRIBUTING.md`, linter config), including copies in
   subdirectories of the scope. Note installed skills that apply, such
   as `go-conventions` for Go code, so workers can load them.
3. **Run cheap checks once.** Build, vet, lint and run relevant tests.
   Run untrusted code only in isolation without access to host secrets
   or writable host files. A linked worktree shares the Git directory.
   If isolation is unavailable, skip execution. Tell all workers and
   the user what ran, the results and why you skipped any checks.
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
5. **Write down the slice list before launching.** Check that every
   part covers all applicable aspects or all requested focus questions.
   If fewer than N distinct slices exist, report the count and why.
   Use that count as N below.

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
   - per finding, give `file:line` in the reviewed version, marking
     deleted lines with their base revision and original location,
     severity (`bug`, `risk`, `minor`), the code quoted, what is wrong,
     a concrete scenario where it breaks or misleads, and the fix in a
     sentence;
   - list issues seen outside the slice under "outside my slice".

   Ask workers to flag what allowed a mistake when they can point to
   a change in the code, tests or lint rules that would prevent it or
   catch it next time.
5. **Track every slice.** When a worker fails or returns nothing
   usable, rerun it once. If it fails again, report that slice as not
   reviewed, never as clean.

## Report

Identify the scope, branch or PR, pinned revisions and any local edits
so a follow-up fix can target the same code.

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
