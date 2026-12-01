---
name: delete-comment
description: Audit the comments left in envsetup's code. Sort each one as Tautology, Excuse, Stale or Decision Record. Then delete it, file an issue, or move it into an ADR. Use it to remove comments, lower .github/comment-baseline or repeat the comment audit.
argument-hint: "[file...]"
---

# Delete comments

envsetup's code has no comments ([ADR 0002](../../../docs/adr/0002-no-code-comments.md)).
`.github/comment-baseline` lists the files that still have some.
This skill removes them, one file or one batch at a time.
Follow the writing rules in AGENTS.md for every ADR, issue and commit that you write.

## 1. Pick the files

- With arguments, audit those files.
- Without arguments, audit every file in `.github/comment-baseline`.
- An empty baseline means that nothing is left.
  Run `go run ./.github/scripts/comments check` to confirm, then stop.

## 2. List the comments

```sh
go run ./.github/scripts/comments list <file>...
```

Each line is `<file>:<line>:<text>`.
Treat a run of comment lines in a row as one block.
Read the code around each block before you sort it.

## 3. Sort each block

Pick the one kind that fits the block's main purpose.

| Kind | Test | Example |
| --- | --- | --- |
| Tautology | The code already says it: a name, a signature, a label or the next assertion. | `// Say shows a plain message.` |
| Excuse | It explains away a hack, a shortcut, a skipped test or a magic value. | `// shortcut: this checks only known names` |
| Stale | It names code, files or behavior that no longer exist. | `// as the bash version did` |
| Decision Record | It records a reason that the code cannot show: an outside fact, a trade-off or a rule. | `# sudo drops DEBIAN_FRONTEND, so pass it through env.` |

Checks that help:

- Grep for each function or file that the comment names.
  A name that no longer exists makes the comment Stale.
- A block that is mostly a decision but names a gone function is still a Decision Record.
  Leave the gone name out of the ADR.
- Words such as "shortcut", "for now", "workaround", "no issue yet" or "like the old version" point to an Excuse.
- A comment that explains a positional list or a bare number points to an Excuse.
  The fix is a name in the code.

## 4. Act on each kind

| Kind | Action |
| --- | --- |
| Tautology | Delete it. |
| Stale | Delete it. |
| Excuse | Delete it, and file an issue to fix the hack. |
| Decision Record | Move it into an ADR, then delete it. |

### Excuse: file an issue

1. Search the open issues first, so you do not file a duplicate:
   `gh api 'repos/hunterdw0007/envsetup/issues?state=open&per_page=100' --jq '.[] | "\(.number) \(.title)"'`.
2. Reuse an open issue that covers the hack.
   Otherwise, group the excuses that share one fix into one new issue.
3. Title the issue like a Conventional Commit: `fix(xdg): ...` or `refactor(setup): ...`.
4. Give the body these sections: an `Area:` line, `## Problem`, `## Fix` and `## Test plan`.
5. End the body with the footer that GitHub posts need (see the session's GitHub rules).
6. Ask the user before you file issues, unless they already asked for them.

### Decision Record: move it into an ADR

1. Find the ADR for the area in [`docs/adr/README.md`](../../../docs/adr/README.md).
2. Add the decision under the matching heading.
   Write it as short sentences: the decision, then the reason.
3. Do not edit the meaning of an accepted decision.
   A changed decision needs a new ADR that replaces the old one.
4. A decision that fits no ADR gets a new ADR with the next free number.
   Add it to the table in `docs/adr/README.md`.
5. A decision that AGENTS.md, CONTRIBUTING.md or `docs/` already states needs no copy.
   Delete the comment.

## 5. Delete the comments

```sh
go run ./.github/scripts/comments strip <file>...
shfmt -w -i 0 .
```

`strip` removes whole comment lines and trailing comments, and runs gofmt on Go files.
It keeps directives: shebangs, shellcheck directives, Go directives and Dependabot versions.
Read the diff.
Fix any line that reads badly without its comment by renaming or splitting the code.

## 6. Lower the baseline and check

```sh
go run ./.github/scripts/comments update
go run ./.github/scripts/comments check
```

Then run the checks from AGENTS.md for each kind of file that changed:

- Shell: `bash -n`, `shellcheck` and `shfmt -d -i 0 .`.
- Go: `gofmt -l .`, `go vet ./...` and `go test -race -shuffle=on -count=1 ./...`.
- YAML: parse each changed workflow.
- The scripts under `tests/` that cover the changed files.

## 7. Report

Give the user a table of blocks and lines for each kind.
List each issue that you filed or reused, and each ADR that you changed.
Say how many lines the files lost: `git diff --shortstat`.
The commit type is `refactor` for code and `docs` for ADRs only, for example `refactor(setup): delete comments (ADR 0002)`.
