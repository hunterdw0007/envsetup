# 0002. No code comments

**Status:** accepted, 2026-12-01.

## Context

envsetup's code had about 1,900 lines of comments in Go, shell and workflow files.
An audit sorted each comment into one of four kinds:

- **Tautology:** the comment repeats what the code already shows.
- **Excuse:** the comment explains away a hacky implementation.
  Other code then copies the hack.
- **Stale:** the comment describes code that no longer exists.
  Many comments named functions of the bash release, v1.0.1.
- **Decision record:** the comment records an important decision that the code cannot show.

| Kind | Blocks | Lines | Action |
| --- | --- | --- | --- |
| Decision record | 418 | 1,109 | Moved into ADRs 0003 to 0014 |
| Tautology | 497 | 643 | Deleted |
| Excuse | 78 | 157 | Deleted; issues #231 to #238, #167 and #218 track the fixes |
| Stale | 14 | 16 | Deleted |

[`0002-comment-audit.tsv`](0002-comment-audit.tsv) lists each block, its kind and where it went.
Its line numbers belong to commit `00415f9`, before the comments went.

Tautologies and stale comments cost reading time and mislead.
Excuses hide work that needs doing.
Decision records have value, but a comment is a poor home for them.
A reader finds a decision only by reading the exact line.
Nobody reviews the decisions as a set, and they drift apart.

## Decisions

### 1. The code has no comments

- New code gets no comments.
- Names, types and tests say what the code does.
- An ADR in `docs/adr/` says why.
- A commit message says why a change happened.
- An issue tracks a known problem or a shortcut.

### 2. What counts as a comment

`.github/scripts/comments` finds comments in `*.go`, `*.sh` and `*.yml` files.
It uses each language's own parser for Go and shell.
Go uses `go/parser`, and shell uses `shfmt --to-json`.
YAML has no parser in the standard library, so the tool reads lines.

These lines are not comments, because tools read them:

- A shebang (`#!/usr/bin/env bash`).
- A shellcheck directive, with the reason on the same line.
- A Go directive, such as `//go:embed`.
- A Dependabot version after a pinned action: `uses: x@<sha> # v1.2.3`.

`config.example.sh` is the template for each user's `config.sh`.
Its comments are documentation for users, so the tool skips the file.
Signed test data in `tests/fixtures/` stays as it is.

### 3. A ratchet removes the rest

`.github/comment-baseline` lists each file that still has comments, with its count of comment lines.
CI fails when a file has more comment lines than its baseline.
CI also fails when a file has fewer, until the PR lowers the baseline.
So the baseline only goes down.
`go run ./.github/scripts/comments update` lowers it.
It refuses to raise a count.

### 4. A skill repeats the audit

The `/delete-comment` skill (`.claude/skills/delete-comment/`) runs the audit on files that still have comments.
It sorts each comment into the four kinds, then acts on each kind:

| Kind | Action |
| --- | --- |
| Tautology | Delete it. |
| Stale | Delete it. |
| Excuse | Delete it, and open an issue to fix the hack. |
| Decision record | Move it into an ADR, then delete it. |

## Consequences

- A reader looks in `docs/adr/` for the reasons behind the code.
- Reviewers see each new decision as an ADR in the PR.
- Some code needs better names or smaller functions to stay clear without comments.
