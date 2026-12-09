# AGENTS.md

This file sets the standards for this repo. They apply to people and to agents.
If a PR or commit breaks a rule here, fix the PR, not this file.

## Requirements and goals

[`CONTRIBUTING.md`](CONTRIBUTING.md#requirements) lists the requirements and goals of envsetup.
Every change must keep the requirements true.

## Writing rules

All writing in this repo follows these five rules.
They cover docs, ADRs, messages that users see, commit messages and PR descriptions.

1. Use active voice.
2. Write all sentences in 20 words or fewer.
3. Include only one idea per sentence.
4. Use the same word for the same thing every time.
5. Do not use idioms or jargon.

Names of tools, commands, files and variables are not jargon.
Explain any other technical term the first time you use it.

## Comments

envsetup's code has no comments.
[ADR 0002](docs/adr/0002-no-code-comments.md) explains why.

- Do not add a comment to a `*.go`, `*.sh` or `*.yml` file.
- Make the code clear with names, types, small functions and tests.
- Record a design decision in an ADR (architecture decision record) in `docs/adr/`.
  [`docs/adr/README.md`](docs/adr/README.md) explains how.
- Record why a change happened in its commit message.
- Track a known problem or a shortcut in an issue, not in the code.
- Some lines look like comments, but tools read them.
  These stay: a shebang, a shellcheck directive, a Go directive such as `//go:embed`, and a Dependabot version after a pinned action.
- `config.example.sh` is documentation for users, so its comments stay.
- `.github/scripts/comments` finds the comments.
  It uses `go/parser` for Go and `shfmt --to-json` for shell, and it reads YAML line by line.
- `.github/comment-baseline` lists the comment lines that each file may still have.
  An empty file means that no file may have any.
- CI runs `go run ./.github/scripts/comments check`.
  It fails when a file has more comment lines than its baseline.
  It also fails when a file has fewer, so the baseline only goes down.
- After you delete comments, run `go run ./.github/scripts/comments update` and commit the baseline.
  `update` never raises a count.
- `go run ./.github/scripts/comments list [file...]` prints each comment.
  `go run ./.github/scripts/comments strip <file>...` deletes them.
- The `/delete-comment` skill (`.claude/skills/delete-comment/SKILL.md`) runs the audit again on files with comments.

## Commit messages

Every commit message uses Conventional Commits: `<type>(<scope>)?: <summary>`.
The release job reads these messages to pick the next version and write the release notes (see Releases).
CI checks every commit in a PR with commitizen (`.github/workflows/commits.yml`).
CI also checks the PR title.
`cz check --rev-range origin/main..HEAD` runs the same check locally.
`cz commit` helps you write a message step by step (`pipx install commitizen`).

- The common types are `feat`, `fix`, `chore`, `docs`, `refactor`, `test` and `ci`.
- The scope is usually the directory or area of the change: `home`, `work`, `packages` or `installers`.
  Leave out the scope when a change does not fit one area.
  A change to the root `README.md` alone is an example.
- A breaking change puts `!` after the type or scope: `feat!: ...`.
  A change is breaking when it changes envsetup's API in a way that is not backwards compatible.
  [`CONTRIBUTING.md`](CONTRIBUTING.md#breaking-changes) defines the API and gives examples.
  [`docs/interface.md`](docs/interface.md) lists each part of the API.
  A breaking change raises the major version (see Releases).
  The release notes list it under "Breaking changes".
- GitHub squash-merges PRs, so the PR title becomes the commit on `main`.
  The release job picks the version from that commit.
  So the PR title uses the same format.
  It takes the type and `!` of the most important change in the PR.
- The body explains *why* you made the change.
  Do not repeat the diff in words.
  Link the PR or issue behind the change, if there is one.

## Branches and PRs

- Never push directly to `main`.
  Every change goes through a feature branch and a PR.
  The release job's bump commit is the only exception (see Releases).
- A change may depend on another open PR.
  In that case, base the new branch on that PR's branch, not on `main`.
  The diff then shows only the new change.
  Say so in the PR description: "stacked on #N".
- Do not open a PR unless someone asks for one.
  A branch or a commit is not a request for a PR.
  When the request is unclear, ask which one the person wants.
- Every PR description has a "Test plan" section.
  The test plan states what you checked (see Testing).
  It does not just describe the change.

## Releases

The `release` job in `.github/workflows/ci.yml` releases each push to `main` that needs a new version.
It runs after CI passes, and it runs `.github/scripts/release.sh`.
commitizen (`.cz.toml`) reads the commits since the last release:

| Commits since the last release | Next version |
| --- | --- |
| any with `!` (or a `BREAKING CHANGE:` footer) | major: `v1.4.2` → `v2.0.0` |
| `feat` | minor: `v1.4.2` → `v1.5.0` |
| `fix`, `refactor`, `perf` | patch: `v1.4.2` → `v1.4.3` |
| only `docs`, `ci`, `test`, `chore`, `style`, `build` | no release |

A release has three parts:

- `github-actions[bot]` adds a `bump: version X → Y` commit to `main`.
  This commit adds the version's entry to `CHANGELOG.md`.
- An annotated `vX.Y.Z` tag marks that commit.
- A GitHub release uses the same entry as its notes.
  It also holds the binaries `envsetup-linux-amd64` and `envsetup-linux-arm64`, and their `SHA256SUMS`.
  The publish step builds them from the tag with `-X main.version=<tag>`.
  `tests/release.sh` checks the files and their checksums.

The newest tag sets the current version (`version_provider = "scm"`).
`install.sh` downloads the newest release, unless `ENVSETUP_VERSION` names another one.
So users run a release, not `main`.
`install.sh` clones the release into a temporary folder and downloads its binary there.
It checks the binary's sha256 against `SHA256SUMS`, runs `setup.sh` and deletes the folder when it ends.
A clone, a branch or a commit has no binary, so `setup.sh` builds one with Go.
A machine that is not amd64 or arm64 also builds one with Go.
"Link shell config" copies `shell/` to `$XDG_DATA_HOME/envsetup`.
New shells load that copy.
The file `version` next to the copy records the release.

- Only the release job writes `CHANGELOG.md`.
  An edit to it in a PR conflicts with the next bump commit.
  A later release fixes a wrong entry.
  Do not fix an entry by hand.
- Never create, move or delete a `v*` tag or a release by hand.
  People pin to versions.
  A moved tag changes what they install.
  The next release fixes a bad release (`fix: ...`).
  Do not tag a commit again.
- Do not run `cz bump` yourself.
  It commits and tags locally, and only CI pushes those.
  You can still see what a merge would release.
  Put the PR's commits on top of an up-to-date `main`.
  Then run `cz bump --get-next`.
- envsetup left 0.x with `v1.0.0`.
  `.cz.toml` sets `major_version_zero = false` for that reason.
  Do not set it back to `true`.
  On 0.x, a breaking change raised only the minor version.
- If the `release` job fails, run it again.
  If the commit already has a release, the job only creates the missing GitHub release.
  `main` may get a new commit while the job runs.
  In that case the job pushes nothing and prints a warning.
  The next commit on `main` that passes CI then releases both commits.
- `.github/actions/commitizen/requirements.txt` locks commitizen and all its dependencies by hash.
  To change the version, edit `requirements.in`.
  Then run the command at the top of the `.txt` file again.
  The lock keeps other people's code out of the job that can push to `main`.
  Do not loosen the lock.
- The job runs `release.sh bump` first.
  That step runs commitizen without a token in the checkout.
  The job then runs `release.sh publish`.
  That step pushes and creates the GitHub release, and it never runs commitizen.
  This split keeps the token away from commitizen.
  But all steps of one job share the runner, including `$GITHUB_PATH`, `$GITHUB_ENV` and the workspace.
  So the split adds a layer of protection, but it does not isolate the steps.
- `tests/release.sh` runs the release job's two steps against a local test remote.
  It covers a first release, a second run, a run with nothing to release, a race and a refused push.
  CI runs it on every push and PR, and the release job waits for it.
  Add to it whenever you change the release flow.
- Two rulesets protect the repo.
  The `main` ruleset requires a PR, a squash merge and three checks.
  The checks are `shell-checks`, `smoke` and `conventional-commits`.
  The `v*` ruleset protects the release tags.
  Only admins can bypass either ruleset.
- So the job pushes with the `RELEASE_TOKEN` secret, not with `GITHUB_TOKEN`.
  The token must belong to an admin, and it needs contents: write.
  Without the secret, the job falls back to `GITHUB_TOKEN`.
  The rulesets then refuse the push.

## Shell script standards

- Every executable script starts with the shebang `#!/usr/bin/env bash` and `set -euo pipefail`.
  Executable scripts are `setup.sh`, `install.sh` and everything under `installers/`.
  Test scripts under `tests/` may leave out `-e`.
  Then one failed check does not stop the rest.
- Indent with tabs, like the rest of the repo.
- Use `[[ ]]` instead of `[ ]`.
- Quote variable expansions.
- Use a bash builtin when one does the job, instead of an external tool.
  Examples are `readarray`, `[[ =~ ]]` and parameter expansion.
- Name functions `envsetup::<name>` (see `lib/common.sh` and `lib/config.sh`).
  Bash has one flat set of function names and no real modules.
  So the prefix keeps names from clashing.
- Variables that several files share use the prefix `ENVSETUP_`.
- A sourced file runs inside the user's own shell.
  `shell/init.sh` is an example.
  Its temporary variables use the prefix `_envsetup_`, and the file `unset`s them at the end.
- Under `set -e`, a function may end with `[[ ... ]] && x`.
  When the test is false, the function returns non-zero.
  Then `var=$(that_function)` stops the script.
  End such functions with `if ...; then ...; fi` instead.
- Never run a step as `step || handle_failure`.
  Bash turns off `set -e` inside everything that `step` calls.
  A failure halfway through then goes unnoticed, and the step keeps running.
- Every shell script must pass `bash -n <file>` and `shellcheck <file>` before you commit it.
  CI (`.github/workflows/ci.yml`) runs shellcheck on every push and PR.
  shellcheck also fails on syntax errors.
  So a script that fails locally also fails in CI.
- To silence one shellcheck warning, add `# shellcheck disable=SC____` on that line.
  Put the reason on the same line, after a second `#`: `# shellcheck disable=SC2086 # split on purpose`.
  The comment check treats the whole line as a directive.
  Do not silence a whole file.
  Fix the cause instead when the fix is simple.
  For example, SC2155 asks for `VAR=$(cmd); export VAR` instead of `export VAR=$(cmd)`.
- Some files are only ever `source`d and never run directly.
  The files under `shell/shared/` and `shell/profiles/` are examples.
  Their first line is `# shellcheck shell=bash`, so shellcheck knows the shell (see SC2148).
- `shfmt -i 0` sets the format: tabs, and shfmt's defaults for everything else.
  CI runs `shfmt -d -i 0 .` and fails on any diff.
  `shfmt -w -i 0 .` fixes the format locally.
- CI pins shellcheck v0.11.0 and shfmt v3.14.1 (see the install step in `ci.yml`).
  Use the same versions locally, because a newer version can disagree.
- Do not put a `#` comment at the end of a package name line in `packages/*.txt`.
  envsetup passes the whole line to the package manager.
  A comment on the same line breaks the install.
  Put the comment on the line above instead.

## Go standards

envsetup is a Go program: `cmd/envsetup`, `internal/setup` and `internal/ui`.
`setup.sh` runs it from a clone, and `install.sh` downloads a release's binary.

- `gofmt` sets the format.
  CI fails when `gofmt -l .` lists a file.
- Every change must pass `go vet ./...` and `go test -race -shuffle=on -count=1 ./...`.
  `-race` finds data races.
  In a data race, two goroutines use the same memory at once, and one of them writes.
  `-shuffle=on` runs the tests in a random order and prints the seed.
  `-shuffle=<seed>` repeats that order.
  `-count=1` turns off the test cache.
  CI's `go` job runs both commands and builds for `amd64` and `arm64`.
  It adds `-cover -coverpkg=./...` to `go test` for the `coverage` job (see Testing).
  With `-race`, the coverage data uses the `atomic` mode.
  So the smoke job builds its binary with `-covermode=atomic` too.
- Add a dependency only when the standard library or an installed module cannot do the job.
  The menu uses huh, BubbleTea and lipgloss.
- `internal/ui` draws every menu, question and message.
  A caller names what a message means, such as `ui.Warn` or `ui.Step`, and `term.go` picks the look.
  Change the look in the theme in `term.go`, never at a call site.
  With `SMOKE_CHOICES` set, the scripted UI answers from the test's lists and logs each call (see Testing).
  It is the only code that knows gum's flags.
  It logs each call in the same lines as the fake gum, `tests/gum.sh`.
- Each item in a picker says what it does.
  Build that text from the resolved config: `Config.ResolvedPackages` and `Config.ResolvedInstallers`.
  The actions use the same values.
  Never write a count by hand, because it can get out of date.
- A list item is a `ui.Option`.
  `Choose` returns its `Value`, so a caller never parses the label.
- A step changes the machine when it writes a file, installs, runs sudo or chsh, or uses the network.
  Every such step checks `s.DryRun` *before its first write*.
  In a dry run, it describes the change with `s.Would` instead.
  The smoke test's dry-run scenarios take a snapshot of `$HOME` and fail on any write.
  So the smoke test catches a missing check.
- Each menu action that changes the machine shows a screen of its changes first (issue #56).
  The user accepts or declines the changes on that screen.
  [ADR 0016](docs/adr/0016-confirm-screen.md) explains the design.
  `Setup.confirmed` (`internal/setup/confirm.go`) runs the action as a dry run first.
  It collects the output of the dry run.
  `ui.ConfirmList` shows that output on one screen.
  After a Yes, `Setup.confirmed` runs the action again for real.
- A new action that changes the machine must add its changes to this screen.
  Wrap it in `s.confirmed` in `MainMenu`.
  Describe each change with `s.Would`.
  List names, paths, and old and new values, not only counts.
- A dry run must not ask a question that the real run asks again.
  Describe the question with `s.Would("ask ...")` instead.
  Paste config is the exception.
  Its questions are its input, so its dry run asks them.
  The real run then reuses the answers.
- envsetup may write something new outside this repo, such as a file, an rc-file line or a git setting.
  `Uninstall` (`internal/setup/uninstall.go`) must also remove it.
  The smoke test's uninstall scenarios must check the removal.
- Uninstall removes only what envsetup created.
  It asks about anything the user may own, such as their `config.sh` or their login shell.
  The question reads "Keep …?", so the default answer is the safe one.
- Options that need no menu run before the menu opens.
  `--help`, `--status` and the error for an unknown option are examples.
- Menu actions go through `RunStep` (`internal/setup/main.go`).
  It shows one message when a step fails, and the menu stays open.
  A step that shows its own error returns `ErrFailed`.
  A failed command already showed its error, so the step returns that error as it is.
- config.sh is bash and can run any bash code.
  So `Load` runs `envsetup::load_config` (`lib/config.sh`) in bash and reads the settings back.
- Installers source `lib/common.sh`, and user installers can too.
  So its helpers stay bash, and the Go code calls them with `s.Lib` instead of a copy.
  Examples are `envsetup::pkg_install`, `envsetup::pin` and `envsetup::installed_version`.
- The Go code never reads `ENVSETUP_ROOT`.
  Each shell exports it as the copy of `shell/`.
  `setup.sh` passes its clone in `ENVSETUP_FILES` instead.
- Go tests use `t.TempDir()` for `HOME` and clear every `XDG_*` and `ENVSETUP_*` variable.
  Otherwise a test can write to your real `~/.config/envsetup`.

## Installer scripts (`installers/<profile-or-common>/*.sh`)

- An installer must be safe to run more than once.
  It first checks whether the tool is already installed.
  If the tool is installed, it runs `exit 0` before it uses the network.
  `installers/work/kubectl.sh` shows how.
- A pinned installer checks with `envsetup::up_to_date <name> <command>`, not `envsetup::has_cmd`.
  Then it updates a tool that envsetup installed at an older pin.
  It still skips a tool that the user installed.
- After a pinned installer installs its tool, it runs `envsetup::record_installed <name>`.
  That function writes `<name> <version>` to `$XDG_STATE_HOME/envsetup/installed` (by default `~/.local/state/envsetup/installed`).
  `<name>` is the installer's name and its name in `versions.txt`.
  **Run installers** lists an update when this record differs from the pin.
  Uninstall deletes the record and keeps the tools.
- Each installer runs in its own `bash` process and is not sourced.
  To use the helpers in `lib/common.sh`, run `source "$ENVSETUP_ROOT/lib/common.sh"` in the script.
- One failed installer must not stop the others.
  **Run installers** (`internal/setup/installers.go`) already handles this.
  Do not add a workaround inside an installer that turns off `set -e`.
- Every download that envsetup installs or runs has a pinned version.
  envsetup checks each download before it uses the file.
  A failed check stops the script.
- Never look up the latest version at install time.
  `installers/versions.txt` holds the version and the sha256 for each platform.
  Read them with `envsetup::pin`.
  Download through `envsetup::install_release`.
- A new tool gets a `pin_<name>` function in `.github/scripts/bump-versions.sh`.
  That function finds the newest release and reads its published checksums.
  Run that script to write the tool's line in `versions.txt`.
- Some projects publish only a signature, not a checksum (awscli).
  For those, pin only the version.
  Check the signature with `envsetup::gpg_verify` against the vendor's key.
  Keep the key next to the script, and pin its fingerprint in the script.
- A tool version bump is a PR.
  The `bump-versions` workflow opens this PR every Monday.
  It runs `.github/scripts/bump-versions.sh`, then `bump-pr.sh`.
  It uses `RELEASE_TOKEN`, so CI runs on the PR.
  It also starts the distros workflow on the PR's branch.
  To get a bump PR now, run the workflow from the Actions tab.
- Before you merge a bump PR, check the distros run and the list of changes.
  The same version with new checksums means the project replaced a release's files.
- A bump PR is a `fix(installers): ...`, so it makes a release.
- `RELEASE_TOKEN` needs write access to Contents, Pull requests and Actions.
- The `drop-eol-distros` workflow runs on the 2nd of each month.
  It runs `.github/scripts/drop-eol-distros.sh`, then `bump-pr.sh`.
  The script reads each release's end of security support from endoflife.date.
  It drops each release past that date from `tests/distros/run.sh`.
  It lists the docs that still name the release.
  Fix those docs on the PR's branch before you merge.
  The PR is a `feat(distros): ...`.
- Each image in `tests/distros/run.sh` needs a row in the script's table.
  The row names the endoflife.date field that means "security support ends".
  A missing row stops the workflow.
  `tests/eol.sh` tests the script, and CI's `shell-checks` job runs it.
- Download the build for the machine's architecture.
  `envsetup::arch` returns `amd64` or `arm64`.
- Run steps that need root through `envsetup::as_root`.
  It uses sudo or doas, or runs the step directly when the user is already root.
- Record any other assumption about the OS or architecture in [ADR 0006](docs/adr/0006-pinned-downloads-and-installers.md).

## Where new content goes

- A shell alias, export or function for every user goes in `shell/shared/`.
- One for a single profile goes in `shell/profiles/<profile>/`.
- Both bash and zsh source everything under `shell/`.
  Any profile can opt in to zsh.
- Some code works only in bash, such as arrays, `mapfile` and bash prompt escapes.
  Put it in a file that starts with `[[ -n "${BASH_VERSION:-}" ]] || return 0`.
  `shell/shared/ps1.sh` is an example.
- An alias or export that needs an optional tool exists only when that tool is installed.
  See `bat` in `shell/shared/aliases.sh`.
  Work lite installs nothing.
  A `cat` alias that points at a missing program breaks `cat` itself.
- Some tools install by name from the distros' package managers.
  List them in `packages/common.txt` or `packages/<profile>.txt`, by their Debian or Ubuntu name.
  Another package manager may use a different name, or may include the tool in its base system.
  The other managers are `dnf`, `zypper`, `pacman`, `apk`, `brew` and `nix`.
  In those cases, add a row to `packages/names.txt`.
- Everything else goes in `installers/common/` or `installers/<profile>/`.
  Examples are a vendor's install script, a binary download and a custom setup step.
- Some popular tools suit only some users, and major distros (Ubuntu LTS, Fedora) do not package them.
  Those go in `installers/extras/`.
  A user opts in to each one by name with `ENVSETUP_EXTRAS`.
  Extras are pinned and checked like every installer (see above).
- A tool that needs a shell hook goes in `shell/shared/tools.sh`.
  direnv and zoxide are examples.
  The hook runs only when the tool is installed.
- A shared git setting or alias goes in `git/gitconfig`, unless it is about identity.
  **Configure git** (`internal/setup/git.go`) merges this file with the user's `ENVSETUP_GIT_CONFIG` into `~/.config/envsetup/gitconfig`.
- Identity means `user.name` and `user.email`.
  envsetup asks for them at runtime, or the user sets them in their own `config.sh`.
  Never commit them to this repo.
- Settings for one *user* never go in a tracked file.
  They belong in that user's `~/.config/envsetup/config.sh`.
  `config.example.sh` is the template.
- An update erases edits to tracked files.
  `install.sh` deletes its download.
  "Link shell config" replaces the copy of `shell/`.
- New shells get a copy of `shell/` only.
  The rest of the repo is gone when `install.sh` ends.
  So nothing under `shell/` may read a file outside `shell/`, such as `lib/`, `git/` or `installers/`.
  A menu action generates anything else a shell needs into `$ENVSETUP_STATE`.
  `xdg.sh` is an example.
- The `ENVSETUP_*` variables in `config.sh` are part of the interface that users rely on.
  A new setting gets its default in `envsetup::load_config` (`lib/config.sh`).
  Document it in `config.example.sh`, in the README's settings table and in `docs/interface.md`.
- A setting with a new meaning breaks users' configs.
  So that change is a `!` change.
- A renamed setting gets an item in `ENVSETUP_RENAMED` (`lib/config.sh`).
  Then envsetup still reads the old name and asks to migrate `config.sh`.
  So that rename is not a `!` change.
  A rename without that item is a `!` change.
  Code under `shell/` does not read `ENVSETUP_RENAMED`.
  So code under `shell/` must read both the old name and the new name.
- `work`'s `lite` mode skips `packages/work.txt` and `installers/work/` completely.
  Lite mode does not assume sudo.
  So do not add something to either one that lite mode needs.
  Put it in `shell/shared/` or `shell/profiles/work/` instead.
- Lite mode still runs **Configure git** (`internal/setup/git.go`).
  It writes only to `$HOME/.gitconfig`, so it needs no sudo.

## Testing

CI (`.github/workflows/ci.yml`) runs four jobs on every push and PR.
On pushes to `main`, it also runs `release` after `shell-checks`, `smoke` and `go` pass (see Releases).
`.github/workflows/commits.yml` checks the commit messages and the PR title on every PR.

- `shell-checks` runs `shellcheck` and `shfmt` on every `*.sh` file.
  It also runs the comment check and its tests (see Comments).
  It also runs `tests/release.sh`.
  That script tests the release flow against a local test remote with the hash-locked commitizen.
  To run it locally, put `cz` on your PATH.
  It also runs `tests/eol.sh`.
  That script tests `drop-eol-distros.sh` and its PR step against fixed data and a local test remote.
  It also runs `tests/distros-report.sh`.
  That script tests the report and the exit status of `tests/distros/run.sh` with a fake docker.
- `go` checks the format with `gofmt`, runs `go vet` and `go test`, and builds for `amd64` and `arm64`.
- `smoke` runs `tests/smoke.sh` in a bare `ubuntu:24.04` container.
  The container has no Go, so the job builds the binary and mounts it at `/envsetup-bin/envsetup`.
  It runs these scenarios in order:
  - `install.sh` stops on macOS.
  - `install.sh` stops on a machine without git.
  - It picks a release, then switches to another one.
  - It runs "Run everything" for every profile.
  - It updates from the last 0.x release with the same `config.sh`.
  - A real bash and a real zsh load the result.
- `coverage` merges the coverage data of `go test` and the smoke test.
  The smoke job's binary writes that data, because the job builds it with `-cover`.
  The release builds without `-cover`.
  The job writes the coverage of each package to the job summary.
  The summary also shows `go test` alone, without a floor.
  That number shows the progress of the unit and integration tests.
  The job fails when the merged total is below the floor.
  `.github/coverage-floor` holds the floor as one number, in percent.
  A PR that raises the coverage may raise the floor.
  A PR that lowers the floor gives the reason in its description.
  The job uses no outside coverage service, so CI needs no token for it.
  After this job passes on 5 PRs, an admin adds it to the `main` ruleset.
- The smoke test replaces only the menu's answers, package installs and vendor downloads with fakes.
- CI runs the smoke test offline.
  It uses cached copies of the few packages that it installs with real apt.
  Ubuntu's package servers are often slow from CI.
- To run the smoke test locally, build the binary, then run the container:

  ```sh
  CGO_ENABLED=0 go build -trimpath -o bin/envsetup ./cmd/envsetup
  docker run --rm -t -v "$PWD:/src:ro" -v "$PWD/bin:/envsetup-bin:ro" ubuntu:24.04 bash /src/tests/smoke.sh
  ```

  The test clones the commit that `/src` has checked out, so commit your changes first.
- Every check must be able to fail.
  Compare against an expected value that is not empty.
  Never compare two values that could both be empty.
- `internal/setup/fuzz_test.go` holds fuzz tests for the functions that edit user files or read text from bash.
  A fuzz test feeds random input to a function to find crashes and broken rules.
  `go test` runs each fuzz test only with its seed inputs in `internal/setup/testdata/fuzz/`.
  CI does not run long fuzz sessions.
  Fuzz a function locally before you change it:
  `go test ./internal/setup -run '^$' -fuzz=FuzzX -fuzztime=60s`.
  Go saves each failing input as a new seed file.
  Commit that file, so the failure stays tested.
- Mutation testing checks that the tests check results, not only that they run the code.
  [gremlins](https://github.com/go-gremlins/gremlins) makes one small change to the code, such as `<` to `<=`.
  Each changed copy is a "mutant".
  gremlins runs `go test` against each mutant.
  A failed test "kills" the mutant.
  A mutant that passes every test "lives".
  CI does not run gremlins.
  A newer version of gremlins can add mutators and change the numbers.
  So install the pinned version, then run it from the repo root:

  ```sh
  go install github.com/go-gremlins/gremlins/cmd/gremlins@v0.6.0
  gremlins unleash --workers 4 --timeout-coefficient 10 .
  ```

  A full run takes about 20 minutes.
  Each mutant runs the tests of its whole package.
  Keep the test efficacy at 95% or more (killed mutants ÷ covered mutants).
  A live mutant needs a test that kills it.
  Some mutants change no behavior, such as `<` to `<=` where the two values are never equal.
  List each one in the PR with a reason, and do not test it.

The CI badge in `README.md` names `ci.yml` in its image URL and in its link URL.
If you rename `ci.yml`, update both URLs.

The README shows `docs/tapes/demo.gif`.
VHS records it from `docs/tapes/demo.tape`, a script of keystrokes.
Record it again after a release that changes the menu.
The GIF shows the newest release, so its header names a release.
Run these commands from the repo root:

```sh
release=$(mktemp -d) && chmod 755 "$release"
git clone --quiet --depth 1 --branch "$(git describe --tags --abbrev=0 origin/main)" "file://$PWD" "$release"
(cd "$release" && CGO_ENABLED=0 go build -trimpath -o bin/envsetup ./cmd/envsetup)
docker run --rm --hostname demo -v "$PWD:/vhs" -v "$release:/release:ro" ghcr.io/charmbracelet/vhs:v0.10.0 docs/tapes/demo.tape
rm -rf "$release"
```

The VHS image has no Go, so the commands build the binary first.
The tape runs a dry run in the container, so it changes nothing on your machine.
The hostname `demo` and the user `me` keep your own names out of the GIF.

`tests/distros/run.sh` runs the real tool on a dozen distros with real installs.
It does not run on every push (see `CONTRIBUTING.md`).
The `distros` workflow runs it every week and opens an issue when the run fails.
You can also start it from the Actions tab.
Run it after you change anything that depends on the distro.
Examples are the package lists, `envsetup::pkg_install`, `envsetup::pkg_manager`, the installers and `install.sh`.

With `SMOKE_CHOICES` set, envsetup answers its own menus (`internal/ui/script.go`).
It reads its answers from `$SMOKE_CHOICES` and `$SMOKE_CONFIRMS`.
It logs each call to `$SMOKE_LOG`, in the same lines as the fake gum, `tests/gum.sh`.
A toggle list's answer lists the values that end on, joined by commas, such as `k9s,uv`.
`NONE` turns every item off.
` | <action>` after the list picks an action, such as `k9s | Run installers`.
The smoke test still runs old bash releases with that fake gum.
The update from the last 0.x release is an example.
So keep the two in step.

The smoke test proves that the flows run.
It does not prove every branch.
So you still check the behavior yourself and describe it in the PR:

- Run `bash -n` and `shellcheck` on every script you change or add.
  CI checks this again, but catch problems before you push.
- Run the code itself: Go tests for Go code, and `source` for bash functions.
  Use fake versions of external commands: `curl`, `sudo`, `git` and package managers.
  Use a separate `$HOME`.
- Go tests of an action use the helpers in `internal/setup/harness_test.go` (see Test layers).
- Do not use real networks, install real system packages, or change the real shell or system during a test.
- Some steps are safe to run more than once.
  For each one, test the path where the work is already done.
  Also test the path where the step has work to do.
- If you change `setup.sh`, the Go code or the menu, also run `tests/smoke.sh` locally (see the command above).
  It drives the real `./setup.sh` from start to end, each time from a fresh `$HOME`.
  Function tests alone once missed a bug: `setup.sh` exited before the menu on every first run.
- Testing is local, and you throw it away afterwards.
  So a test must never change a PR or a commit, and it must never call the GitHub API.

### Test layers

envsetup has three layers of tests.
Each layer tests a different size of code.
Put each new check in the smallest layer that can test it.

| Layer | Where | What it tests |
| --- | --- | --- |
| Unit | `*_test.go` next to the code | One function: parsing, comparing, building text |
| Integration | `internal/setup/*_test.go` with the helpers in `harness_test.go` | One action: the four cases, error paths, each package manager |
| End to end | `tests/smoke.sh`, `tests/distros/run.sh` | The whole flow from `install.sh` to a real shell |

The helpers in `internal/setup/harness_test.go` give an integration test a fake UI, fake commands and a snapshot of `$HOME`:

- `newTestSetup(t, profile, mode)` returns a `Setup` in a separate `$HOME`, a `fakeUI` and the `fakes`.
  Call it only once in each test.
  Do not call it in a subtest of a test that already called it.
  A second call makes the git fakes start each other without end.
- `fakeUI.answer` adds the answers to the questions, in order.
  `fakeUI.log` holds each message and each question.
  A question with no answer left fails the test.
  An answer that is left at the end also fails the test.
- The test binary acts as each fake command, and each fake logs its call.
  `fakes.set` gives a fake its output and exit code.
  `remove` takes a command off `PATH`.
  `calls` returns the calls in order.
  A call to `sudo`, `curl`, `git` or a package manager that the test did not set fails the test.
- `passThrough` logs each call and runs the real command.
  `realGit` does this for git, and keeps git on the separate `~/.gitconfig`.
- `fakeScript`, `fakeKeygen` and `failingGit` make fakes that act more like the real commands.
- `snapshotHome` and `diffSnapshots` prove that a dry run wrote nothing.
- `writeTestFile`, `readTestFile` and `checkUILog` keep the tests short.
- `TestSetUpZshDryRun` shows how to use the helpers.

An integration test checks these four cases for each action:

1. Dry run: the snapshot of `$HOME` does not change.
   The action describes each change with `s.Would`.
2. First run: the action makes the change.
   The fake commands log the expected calls.
3. Second run: the action changes nothing more.
4. Uninstall: `Uninstall` removes what the action created.
   It keeps what the user owns.

A branch is one path through the code, such as one side of an `if`.
The smoke test is slow and needs Docker.
So it is not the place for a check of one branch.
Follow these rules:

- A new branch in an action gets an integration test.
- A new menu action, profile or mode still needs a scenario in the smoke test.
- A check in the smoke test that tests only one branch moves to an integration test.
