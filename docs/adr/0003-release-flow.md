# 0003. The release flow

**Status:** accepted, 2026-12-01. Recorded from code comments.

## Context

`.github/scripts/release.sh` is the only code that pushes to `main`.
The `release` job in `.github/workflows/ci.yml` runs it.
AGENTS.md ("Releases") describes the flow for contributors.
This ADR records why the flow works the way it does.

## Decisions

### 1. Conventional Commits pick the version

- The release job picks the version and writes the notes from commit messages.
- So every commit in a PR must be a Conventional Commit (`commits.yml`).
- The PR title must be one too, because a squash merge makes it the commit message.
- The check fetches the PR's commits and its base (`fetch-depth: 0`).

### 2. Two steps keep the token away from commitizen

- `release.sh bump` runs commitizen with no token in the checkout.
- `release.sh publish` pushes and creates the GitHub release, and never runs commitizen.
- The checkout step keeps no token in `.git/config`.
- The git config for the push goes through the environment.
  So the token is in no file and in no argument.
- Hooks are off during the push.
  So a hook left in `.git/hooks` never runs with the token.
- The split adds a layer of protection, but it does not isolate the steps.
  Later steps of a job get what earlier steps leave: `$GITHUB_PATH`, `$GITHUB_ENV` and the workspace.
- The main protection is the hash lock on commitizen (`.github/actions/commitizen`).
- `tests/release.sh` runs publish with a `cz` that always fails.
  So publish cannot come to depend on commitizen.

### 3. The job only releases checked commits

- The job runs after the checks on `main` pass.
- It runs from a checkout of the pushed commit (`$GITHUB_SHA`), with the full history and tags.
- commitizen works out the bump from the commits since the last tag, so it needs every tag.
- On `main`, every CI run goes to the end, because the release job runs there.
  On a PR, a newer push cancels the older run.

### 4. One release at a time

- Only one release job runs at a time.
  So two quick merges cannot both take the same version.
- A newer run replaces a run that still waits.
  The newer run then releases the commits of both merges.

### 5. Build first, then push atomically

- publish builds the binaries from the tag before it pushes anything.
  So a failed build pushes nothing.
- The tag's files may differ from HEAD, when a newer commit's release already includes HEAD.
  So the build uses the tag's files.
- The build needs no token, so it runs without one.
- The build uses no cache.
  So a release holds only modules that `go.sum` checked, never files of an earlier run.
- The push is atomic: `main` gets the bump commit and its tag together, or neither.

### 6. A second run is safe

- The job finds the oldest release that includes HEAD.
  That release can be this run's bump, an earlier run's bump for the same commit, or a newer commit's release.
- If the commit already has a release, publish only creates the missing GitHub release.
- publish uploads only the missing files.
  So a file that users already downloaded never changes.
- `SHA256SUMS` uploads last.
  So it appears only after both binaries.

### 7. An admin's token pushes

- Rulesets protect `main` and the `v*` tags, and only admins can bypass them.
- So `RELEASE_TOKEN` must be an admin's token with `contents: write`.
- `GITHUB_TOKEN` cannot push past the rulesets.

### 8. The test runs the real flow

- `tests/release.sh` does what the release job does, against a local test remote.
- It uses real git, real commitizen and a fake gh.
- The remote starts from this checkout's files, including edits that are not committed.
- The remote has no releases yet, so its `CHANGELOG.md` has only its header.
- The fake gh keeps the notes and files of each release, and logs files by their base names.
- `sort` follows the locale, and the checks expect the C locale, as in CI (#181).
- Under `-trimpath`, go leaves `-ldflags` out of the build settings.
  So the test builds the binary again to check its version.
