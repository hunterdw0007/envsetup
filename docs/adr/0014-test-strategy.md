# 0014. The test strategy

**Status:** accepted, 2026-12-01. Recorded from code comments.

## Context

AGENTS.md ("Testing" and "Test layers") gives the rules for tests.
This ADR records why the tests and CI work the way they do.

## Decisions

### 1. CI pins its own lint tools

- CI downloads shellcheck and shfmt at pinned versions and checks their sha256.
  So a new release, or the copy on the runner image, cannot change what passes.
- To update a tool, change its version and sha256 in `ci.yml` and in AGENTS.md.
- shellcheck also fails on syntax errors, so CI does not run `bash -n`.
- `shfmt -i 0` means tabs.
  Any explicit flag also makes shfmt ignore `.editorconfig`.
- `gofmt -l` exits 0 either way, so CI fails when its list is not empty.

### 2. Shell test scripts keep going after a failure

- Test scripts under `tests/` leave out `set -e`.
  So one failed check does not stop the rest.
- Each check compares against a value that cannot be empty.
  For example, two failed lookups must not count as equal, and two failed timings must not pass.

### 3. Go integration tests fake the outside world

- The test binary acts as each fake command (`TestMain`).
- Each fake logs its call as one JSON array, so an argument with a newline stays in one call.
- `guarded` lists the commands that reach the network, root or the system.
  Each one is a fake on PATH, and the real one is never on PATH.
  A call that the test did not set fails the test.
- The rest of PATH is a folder of links to the real commands, without the guarded ones.
  It takes thousands of links, so all test runs share one folder for each PATH.
  Its name comes from PATH, the guarded list and each PATH folder's change time.
  So a new tool on PATH gets a new folder.
- The folder is built under another name and then renamed, so no run sees half a folder.
- Like a PATH lookup, the links skip files that are not executable.
  The first folder on PATH wins.
- Tests use `t.Setenv`, so they never run in parallel.
- `lib/config.sh` reads `git/gitconfig` with git, so a load runs the real git.
  After the load, git is a guarded fake again, because git can reach the network.
- `realGit` runs the real git on the sandbox's `~/.gitconfig` and no system config.
- A race-built fake sleeps one second when it exits.
  The tests set `GORACE=atexit_sleep_ms=0` to drop that wait.
- The fake UI fails a test on a question with no answer, and on answers left at the end.
- `sandbox` gives each test its own `HOME` and no `XDG_*` or `ENVSETUP_*` variables.
  So no test can reach the real `~/.config/envsetup`.
- The bash helpers call sudo only for a normal user, so package tests leave sudo out of their checks.
- `TestMainSIGINT` runs `Main` in a child process, so the signal does not stop go test.

### 4. Fuzz tests guard the parsers

- Fuzz tests feed random input to the functions that edit user files or read text from bash.
- Their seeds are in `testdata/fuzz/<FuzzX>/`.
- `go test` runs the seeds only.
  `go test -fuzz=FuzzX -fuzztime=60s` runs one target with random input.

### 5. The scripted UI and the fake gum match

- `TestScriptMatchesFakeGum` runs each call on the scripted UI and on `tests/gum.sh`.
  Both must log the same line, give the same text, and succeed or fail alike.
- The fake gum exits 130 on "ESC", as real gum does on Ctrl-C, and 1 on a "No".
- `tests/ssh-keygen.sh` writes a key pair without a passphrase and logs each call.
  A real ssh-keygen would wait for a passphrase, and the smoke container has no openssh-client.

### 6. The smoke test runs the real tool offline

- It runs envsetup on a bare `ubuntu:24.04` container.
- Only the slow and the network parts are fakes: gum's menus, package installs and vendor downloads.
- The git install, the clone, the menu flow, the startup file links, bash and zsh are real.
- It needs a terminal (`-t`), because `install.sh` starts `setup.sh` through `/dev/tty`.
- It needs a temporary container, because it installs packages and writes to `/root`.
- Ubuntu's package servers are often slow from CI, so the test runs with `--network none`.
  CI caches the apt lists and `.deb` files for git, zsh and jq once for each image digest.
- A cache miss downloads from Ubuntu's archive, and a hit takes seconds.
- Offline, `apt-get update` would retry for about 8 seconds, so one try for each source is enough.
- dpkg skips fsync, and apt skips recommended packages, which halve git's packages.
- The container has no Go, so CI builds the binary and mounts it at `/envsetup-bin/envsetup`.
- The binary writes coverage data, so every user in the container can write to `/cover`.
- The fake curl serves only known files.
  Any other download is a bug in the test.
- The fake apt-get refuses a package called `smoke-conflict`, like a real conflict.
  Like the real one, it fails for a user who is not root.
- The fake `dpkg-query` reports every package as installed, because the fake apt-get installs none.

### 7. What the smoke test proves

- It finds the commit under test from the files in `/src`, because git is not installed yet.
  On a detached HEAD, as in CI, it uses the commit itself.
- It pins `ENVSETUP_VERSION`, or `install.sh` would pick the newest release.
- `install.sh` downloads into a temporary folder, which must be empty when it ends.
- Each folder on PATH holds one fake package manager, so `install.sh` finds only that one.
- The hint's command runs with real apt, and `yes` answers its question.
  `yes` reads from a process substitution, so its SIGPIPE cannot fail a pipeline under pipefail.
- A real zsh checks the shell config, and a real jq reads xdg-ninja's notes.
- Ctrl-C sends a signal to the terminal's foreground job.
  `set -m` gives `install.sh` its own process group, as a terminal would.
- `not_interactive` copies the startup block and runs it through `BASH_ENV`.
  That is what `ssh host cmd` does where `~/.bashrc` does not return early, as on Fedora.
- Startup file paths contain a space, `"`, `$(...)` and a backtick, so the block must quote them (#46).
- The update scenario starts from the newest `v0.*` tag below the commit under test.
  So the choice needs no edit at each release.
  `HEAD^` leaves out a tag on HEAD, and CI fetches every tag, so the test stays offline.
- The release scenario's binary for v1.0.0 has one byte too many, as after a broken download.
- The last bash release has no binary, so `install.sh` runs its own `setup.sh`.
- `git pull` writes into `.git`, so the dry-run snapshot leaves out the clone's `.git` folder.
- `gpg_verify` checks `tests/fixtures/signed.txt` with the real gpgv.
  The key was made for this test, and nobody kept its secret half.
- The sudo scenario uses fake sudo and doas, which run each step as root through a setuid copy of setpriv.
  A step that skips sudo then fails at the fake apt-get.

### 8. Timing the shell start

- Requirement 15 limits the shell config to 50 ms (#126).
- Work full loads the most files, so the test times it.
- Two copies of the home differ only in the envsetup block.
- CI runners vary in speed.
  So the test starts each shell many times, takes turns between the homes and compares the medians.
- An odd count of runs gives one median run.
- The shells run without a terminal and exit before the first prompt.
- PATH has no direnv, zoxide, mise or fzf, so their hooks do not run.
- An empty `~/.zshrc` stops zsh's new-user setup.

### 9. The distros test runs real installs

- `tests/distros/run.sh` tests envsetup on real distros, each in a new container.
- It is too slow for CI, because each distro takes minutes.
  The `distros` workflow runs it every Thursday, and on demand.
  Thursday keeps it apart from Monday's bump run and the run that bump starts.
- A failed weekly run opens an issue, or comments on the open issue.
  That job has `issues: write` and runs no repo code.
- The containers mount the checkout and run vendor installers.
  So the checkout keeps no token, and every clone in the tests is local.
- The workflow allows only image-name characters in `$IMAGES`, because the list splits into words.
- The images have no Go, so the host builds envsetup once and mounts it.
- `inside.sh` is POSIX sh, because some images (Alpine) have no bash yet.
  It adds what a real machine has: bash, sudo, a timezone and a user who is not root.
- `scenarios.sh` uses envsetup as a tester would: as a user with sudo.
  Only the menu's answers are scripted.
- The answer files live in a folder that the user owns.
  envsetup replaces them as it reads them, which it cannot do to root's files in `/tmp`.
- zypper ignores answers from a pipe, so it gets its no-questions flag.
- The README's distro table lists known gaps.
  The test skips them as the README tells users to, and reports them as WARN.
- Registries limit anonymous pulls, and Docker Hub then answers 429.
  That is not a problem with the distro, so the report lists it apart.
  A mirror avoids the limit, for example `public.ecr.aws/docker/library/debian:13`.
- With rootful Docker, root owns `summary.tsv`, so the host writes its rows to `host.tsv`.
- A distro without a result for each phase counts as a failure, never as a pass.
- The script tests the commit that is checked out, so commit first.
  It needs docker and network access.
- `tests/distros-report.sh` tests the report with a fake docker.
  It runs as a user who is not root, because root can write a read-only file.

### 10. Coverage

- The `coverage` job merges the coverage of go test and the smoke test.
- `go test -race` counts in atomic mode, and the merge needs the same mode in both.
  So the smoke job builds with `-covermode=atomic`.
- The release builds without `-cover`.

### 11. Settings of the distros test

| Variable | Meaning |
| --- | --- |
| `JOBS` | How many distros run at once (default 3) |
| `DISTROS_OUT` | Where reports go (default `./distros-report/<timestamp>`) |
| `DISTROS_SKIP` | Packages and installers to skip, as in `ENVSETUP_SKIP` |
| `DISTROS_PREHOOK` | A sh script that each container sources first, for a proxy, a CA or mirrors |
| `DISTROS_KEEP_ENV` | Set by the hook: variables that sudo keeps |
| `DISTROS_DOCKER_ARGS` | Extra `docker run` arguments, such as `--network host` |
| `ENVSETUP_BIN` | A binary to test; without it, the script builds one with Go |

`tests/release.sh` needs git, `cz` (commitizen) and go on PATH.
`tests/eol.sh` needs git, curl and jq.
