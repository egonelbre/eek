# nfix

Fix the findings from a review. Run independent fixes in parallel and
give one coordinator responsibility for the final commit sequence.

## Choose the fixes

- Use the review the user names, otherwise the latest review in the
  conversation. Use its original finding IDs throughout. If you cannot
  identify the review or resolve an ID, ask before guessing.
- With no instructions, fix every outstanding finding. Read the rest
  of the request as ordinary language. Apply exclusions, selections,
  project-wide constraints and per-finding overrides before assigning
  work. The user's instructions take precedence over proposed fixes.
- `/nfix but skip 3, in 2 keep the existing API` leaves 3 alone and
  fixes 2 without changing its API. `/nfix only 2 and 5 with 2 workers`
  selects two findings and sets a concurrency limit.
- Match the review's branch, PR, revision and local changes to the
  intended target before triage. If the checkout differs, locate the
  intended branch or ask which target to fix.
- Recheck each finding on that target. Record which ones already have
  a fix or no longer apply and why. Use the review's prevention
  suggestions when they solve selected findings. If a shared fix would
  also change behavior the user asked to leave alone, narrow it or ask
  about the conflict. Continue independent work.

## Divide the work

1. **Check the starting point.** Read the repository instructions.
   Record `git symbolic-ref -q HEAD`, `git rev-parse --verify HEAD`
   and `git status --short`. For a detached HEAD, establish the target
   branch or keep fixes in the integration worktree for handoff. For an
   unborn branch use "Local edits" directly and skip history operations.
   Compare staged, unstaged and untracked files with the review.
   Worktrees omit local edits.
2. **Find the introducing commit.** Use the review diff, `git log -p`
   and `git blame` to trace the failing behavior. Check the suspect
   commit against its parent if it has one. The last edit to a line
   can be unrelated.
   Prefer folding the fix and its test into the commit that introduced
   the issue when it and all its descendants on the target are private
   and unpushed.
3. **Check the rewrite boundary.** Check the upstream, current remote
   refs and other branches and tags containing the candidate. A branch
   being ahead alone proves little. Use a new commit for published or
   shared history, uncertain provenance, a range containing merges, or
   a fix that depends on later changes. Check the entire rewrite range
   for signed commits, including descendants. A signature rules out a
   rewrite unless the user authorizes signing replacements and you
   can verify them. Respect repository and user restrictions on
   rewriting commits.
4. **Plan by ownership.** Map each selected ID to the code, callers,
   tests and generated files it touches. Group fixes that share a
   cause, file or interface under one owner. Give shared files such
   as manifests or lockfiles a single writer. Decide the integration
   order before launching workers. Route fixes that depend on local
   edits or touch any of the same paths to "Local edits", even when
   the hunks differ.
5. **Schedule dependencies.** Implement shared prerequisites once,
   then start dependent workers from the commit that contains them.
   Launch independent groups together up to the available slots and
   the user's limit. Queue the rest. If only one group remains or the
   runtime lacks workers, do the work directly.

## Run workers

Give each worker a separate detached Git worktree in a fresh temporary
directory outside the checkout. Use a separate one for integration,
starting at the recorded target commit.

```sh
git worktree add --detach <directory> <base-sha>
```

Give each worker its worktree path, base SHA, findings and evidence,
user instructions including exclusions, owned paths, repository rules
and checks to run. Include these instructions in each brief.

- Work only in that worktree. If another group owns a needed change,
  tell the coordinator before editing. Avoid unrelated formatting.
- Add or extend a regression test whenever practical. Exercise the
  reported failure through the relevant interface. Run the test before
  the fix to see it fail for the expected reason, then after to see it
  pass. Cover the intended behavior, including any user override.
- Choose the most effective way to prevent recurrence. A type that
  rules out an invalid state, one owner for a shared operation or a
  lint rule may catch more cases. Check that the safeguard actually
  blocks the mistake. If no automated check fits, explain why and give
  a repeatable manual check.
- Commit each logical fix with its tests. Keep fixes for different
  introducing commits separable. Return the ordered SHAs, finding IDs,
  changed paths, before and after results and any blockers. Only the
  coordinator rewrites commits or touches the target checkout.

If a worker fails, inspect its worktree and finish or reassign the
outstanding work. Keep any useful partial changes.

## Integrate in order

1. **Inspect each result.** Compare the worker's base to its tip.
   Check the diff against the assigned paths, exclusions and overrides.
   Correct any stray changes before integration.
2. **Replay one commit at a time.** In the integration worktree run
   `git cherry-pick <sha>` in dependency order, oldest first within
   each group. Pick only the worker's own commits. Never merge worker
   branches.
3. **Resolve overlaps deliberately.** Inspect both changes and their
   callers. Preserve both fixes and rerun their tests. If the resolution
   is unclear, abort that pick, keep the worker's work and replan the
   affected group from the current integration tip. Check that an empty
   pick really means the finding already has a fix before skipping it.
4. **Save the combined tip.** Record the SHA after the last pick.
   Check the diff from the starting commit and run the project's
   checks. Recheck every selected finding and user instruction.
5. **Fold private fixes into their introducing commits.** In the
   detached integration worktree, use
   `git rebase -i --no-update-refs --no-autosquash <parent-of-earliest>`.
   For an unpublished root commit, replace the parent with `--root`.
   Move each eligible fix directly after its introducing commit and
   mark it `fixup`. Preserve the order and messages of all other
   commits. Test the amended commits at their new positions. If a fix
   cannot stand there, keep it as a separate commit at the end.
6. **Verify the history.** Compare `git rev-parse --verify HEAD^{tree}`
   with `git rev-parse --verify <combined-tip>^{tree}`. Stop if either
   lookup fails or the IDs differ. Verify any replacement signatures.
   Inspect the series. Check that `git rev-list --merges <base>..HEAD`
   prints nothing.
   Use the parent of the earliest rewritten commit as the base, or the
   starting commit when nothing changed history. For a root rewrite,
   check the whole history with `git rev-list --merges HEAD`.

## Update the target

Before each target update, recheck local changes and the rewrite
boundary for the entire series. If a descendant became public, its
ancestors must stay intact too. Replan and verify the eligible suffix
again or keep the combined tip without rewriting.

1. **Check the exact starting point.** In the target checkout require
   the original branch ref and starting SHA. If either changed, even
   by a rewind, stop and replan against the intended target.
2. **Fast-forward to the combined tip.** Run
   `git merge --ff-only --no-squash --no-autostash --no-overwrite-ignore <combined-tip>`.
   If local edits prevent the merge, use "Local edits". Otherwise
   require success, the original branch and HEAD at the combined tip.
3. **Install folded history only after verification.** The verified
   tip has the same tree. On the original branch at the combined tip,
   run `git update-ref -m "nfix" <original-ref> <verified-tip> <combined-tip>`.
   Verify the final branch and HEAD. On any mismatch stop and inspect
   the new work. Never force a merge, hard reset or push without a
   request.

## Local edits

Keep the user's index and working files intact. Never stash, discard
or commit their edits. Have workers analyze local changes in parallel
and return proposed patches. Apply patches serially to the actual
files, checking each against the current contents. Use this approach
too if worktrees are unavailable. If the user switches branches or
edits overlapping code, preserve the work and resolve the target first.

Run checks on the combined edits. On an unborn branch, leave the
patches uncommitted. Otherwise inspect the exact proposed diff against
HEAD and test its tree in isolation, without the user's edits or
untracked files. A normal `git commit -p` includes previously staged
changes. Commit only independently passing fixes that preserve the
user's staged and unstaged changes. Verify both afterward. If you
cannot isolate a fix, leave it uncommitted and explain why.

## Finish

Remove only clean temporary worktrees you created, with
`git worktree remove <directory>`, after accounting for their changes.
Keep worktrees containing unintegrated work and give their paths.
Report each original ID as fixed, already resolved, skipped or blocked.
Include the final commit IDs, old to new IDs for rewritten commits,
uncommitted changes, regression checks and any remaining risks.
