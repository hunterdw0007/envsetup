# 0005. Bootstrap: install.sh, setup.sh and the envsetup command

**Status:** accepted, 2026-12-01. Recorded from code comments.

## Context

A new machine runs `curl -fsSL .../install.sh | bash`.
`install.sh` clones a release, downloads its binary and runs `setup.sh`.
A clone runs `./setup.sh` directly.
Each shell gets an `envsetup` command that runs `install.sh` again.

## Decisions

### 1. The download is temporary

- `install.sh` clones the release into a temporary folder.
- It deletes the folder when the menu ends, in any way.
- A signal would skip the EXIT trap, so the script traps signals too.
- Before the end, "Link shell config" copies what new shells need out of the folder.
- So the `envsetup` command runs the curl command from the README again.

### 2. Which version runs

- By default, `install.sh` runs the newest release.
- `ENVSETUP_VERSION` picks a release (`v1.2.0` or `1.2.0`), a branch or a commit.
- The list of releases leaves out test releases, such as `v1.2.0-rc.1`.
- Before the first release, "latest" means the default branch.
- The `envsetup` command uses the release that the shells use, not the newest one.

### 3. Only a release has a binary

- `install.sh` downloads the release's binary for this machine.
- It checks the sha256 against the release's `SHA256SUMS` before anything runs the binary.
- `sha256sum` marks a binary file with a `*` before its name, so the check accepts both forms.
- A branch or a commit has no binary.
  So `setup.sh` builds one with Go, or says how to get a release.
- A release before Go (v1.0.1 and older) has no `cmd/envsetup`.
  Its own `setup.sh` runs, as before.
- `ENVSETUP_DOWNLOAD_URL` names the binaries for a clone that is not on GitHub.
- `ENVSETUP_BIN` names a binary to run instead, for example in tests.
- `go build` reuses its cache, so a second build of a clone takes under a second.

### 4. Linux only, checked first

- The Linux check runs before any other code.
  So the old bash 3.2 on a Mac can still parse the script and stop.
- On a Mac, nothing changes.

### 5. Nothing installs before the user chooses

- Without git, `install.sh` stops with a hint and installs nothing.
- The hint names the package manager's command, with sudo or doas when needed.
- The system's package managers need root, but brew and nix-env do not.
- A new machine may have no package lists yet, so the hint syncs them first.
- Arch needs `-u` together with `-y`.

### 6. Git in the download ignores the user's global config

- An older envsetup wrote `zdiff3` into the global config, and git 2.34 then fails on checkout.
- So git in the download runs without the global config.
- The clone itself keeps the global config, because it can hold a proxy or a URL rewrite.

### 7. Downloads work with curl or wget

- Ubuntu's desktop install has only wget.
- So `install.sh` uses curl, or wget when there is no curl.

### 8. The menu reads from the terminal

- Under `curl ... | bash`, stdin is the pipe from curl.
- So `install.sh` starts `setup.sh` with `/dev/tty` as stdin.
- That line does not use `exec`, so the traps still run.
- Arguments go on to `setup.sh`, for example `bash -s -- --dry-run`.

### 9. The envsetup command

- Every profile and mode gets the command, in bash and zsh.
- An interactive shell has no pipefail.
  So the command checks the download itself, because `curl | bash` would hide a failure.
- `eval` splits `$EDITOR` into words in both bash and zsh, for example `code --wait`.
- `config.sh` may set `ENVSETUP_REPO_URL` without `export`.
  So the command passes it on.
