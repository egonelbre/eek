# Agent notes

## Repository

eek is Egon Elbre's personal collection of agent skills. It ships as a Claude
Code plugin, a Codex plugin, and a Go installer (`main.go`).

- Each skill lives in `skills/<name>/` with `SKILL.md` (frontmatter and a
  short pointer) and `<name>.md` (the guide). The folder name, the
  frontmatter `name` and the guide file name match.
- Adding or removing a skill touches `main.go` (`selections` and the
  usage text) and the README. Both plugins pick up everything under
  `skills/`, so the manifests don't list skills.
- Bump `version` in `.claude-plugin/plugin.json` and
  `.codex-plugin/plugin.json` together whenever a skill is added,
  removed, renamed or changes behavior. Installed plugins stay on the old
  version until it changes.
- `skills/gorelo/gorelo.md` follows the output of `gorelo skill`. Compare
  the two when updating the guide, and keep the quoted globs and the
  two-step refactoring example.
- Run `go vet ./...` and `go test ./...`. The installer test uses a
  temporary directory so it leaves local skills alone.

## Commit messages

Follow the Go project style.

```
go-conventions: prefer errors.AsType over errors.As

Models still write the two-step errors.As with a pre-declared target.
Go 1.26 adds errors.AsType, which is shorter and type-safe.

Fixes #12
```

- First line is `area: what changed`. The area is the skill or part of
  the repo the change touches (`go-conventions`, `pprof`, `installer`,
  `plugin`). Use `all:` for repo-wide changes.
- The summary after the colon is lowercase and has no trailing period. It
  completes the sentence "This change modifies eek to ...". Keep the whole
  line under about 70 characters.
- Leave a blank line, then the body. Wrap it at 72 columns.
- The body explains why: what was wrong, what the change does about it,
  anything a reviewer would otherwise have to dig for. The diff already
  shows how.
- Use full sentences. Plain text, no markdown headings, no bullet soup.
- Skip the body only when the summary says everything.
- Put references like `Fixes #12` or `Updates #12` at the end.
- No `Co-Authored-By` or other attribution trailers.

## Unslop text

This applies to everything written in this repo: commit messages, code
comments, skill guides, the README. Before finishing, reread the text and
fix these:

- Puffery and AI words. "enhance", "robust", "seamless", "leverage",
  "crucial", "comprehensive", "streamline", "ensure", "delve". Say what
  happens: "add", "fix", "remove", "use".
- Selling. "greatly improves", "significantly faster", "powerful". Give
  the number or drop the adverb.
- Restating what is already visible. A commit that lists every touched
  file, a comment that repeats the code below it ("// increment i"). Say
  why instead, or write nothing.
- Filler. "This commit", "This section", "In order to", "It is worth
  noting that". Start with the point.
- Padding the list. Don't force three bullets when there is one reason.
  Don't add "Also improved readability" for changes nobody asked about.
- Preserve upstream punctuation in passages copied from `gorelo skill`
  into `skills/gorelo/gorelo.md`. Apply the rules below to local edits.
- Punctuation tells. No em dashes, no emoji, straight quotes only. Avoid
  colons mid-sentence, the one after a commit's area prefix is the
  exception. Commit messages and code comments are plain text, no bold or
  headings. In Markdown, use bold only for a rule's lead phrase, as the
  skill guides do.
- Passive voice. "the cache is invalidated" becomes "reload clears the
  cache".
- Hedging. "should probably help with" becomes what it does, or say plainly
  that it is untested.

Last check: if the sentence would fit unchanged in another project, it
says nothing about this one. Rewrite or cut it.

## Workflow

Commit each change as soon as it is implemented and builds, one commit
per logical change.
