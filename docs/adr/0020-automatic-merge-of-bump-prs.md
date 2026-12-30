# 0020. Automatic merge of bump PRs

**Status:** proposed, 2026-12-30.

## Context

`bump-versions` opens a PR each week with new versions of the pinned tools (see [ADR 0004](0004-automated-update-prs.md)).
A person merged each PR by hand.
CI installs no real tool, so CI alone does not test the new pins.
Only the distros run downloads and installs them.
Two awscli preview versions reached `main` after CI passed and the distros run failed.
AWS has no download for those versions, so the installer failed.

## Decisions

### 1. A bump PR merges itself

- `bump-pr.sh` starts the distros workflow on the PR's branch with the input `merge=true`.
- After the distros run passes, the `merge` job waits for `ci.yml` and `commits.yml` on the same commit.
- Then the job merges the PR with a squash merge.
- A failure in any of these runs leaves the PR open.
- New major versions also merge.
- No check installs the extras, so a broken extra can reach `main`.

### 2. A person merges replaced files

- The same version with new checksums means that a project replaced a release's files.
- `bump-pr.sh` then passes `merge=false`, and the PR says that a person must merge it.
- Only `bump-versions.yml` sets `BUMP_MERGE=true`.
  So the `drop-eol-distros` PR never merges itself.

### 3. The workflow merges, not GitHub's auto-merge

- GitHub's auto-merge waits only for required checks.
- A required distros check would apply to every PR, not only to bump PRs.
- Auto-merge also stays on after a new push to the branch.
  So next week's bump could merge before its own distros run ends.
- The job needs no change to the repo's settings or rulesets.

### 4. The merge matches the tested commit

- `--match-head-commit` stops the merge when the branch has a newer commit.
- The job waits for whole workflow runs, not for single checks.
  GitHub creates the `coverage` check only after `smoke` and `go` end.
- The job reads the runs with `GITHUB_TOKEN` and merges with `RELEASE_TOKEN`.
  A merge with `GITHUB_TOKEN` starts no workflows, so it would make no release.
- The job checks out no code, so no repo script runs next to `RELEASE_TOKEN`.

### 5. awscli pins only final releases

- AWS also tags previews, such as `2.45.0-credsd-preview`.
- `pin_awscli` accepts only tags of the form `2.x.y`.
