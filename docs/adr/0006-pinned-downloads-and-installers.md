# 0006. Pinned downloads and installers

**Status:** accepted, 2026-12-01. Recorded from code comments.

## Context

Requirement 8 in CONTRIBUTING.md says each download has a pinned version and a checksum.
Installers under `installers/` install tools that a package list cannot.
AGENTS.md ("Installer scripts") gives the rules for writing one.
This ADR records why the helpers in `lib/common.sh` and the installers work as they do.

## Decisions

### 1. Installers are separate bash scripts

- Installers handle anything that a package manager cannot install.
- Each installer runs in its own bash process and is safe to run more than once.
- Installers and the Go code share the helpers in `lib/common.sh`.
  So those helpers stay in bash.

### 2. Pins and checks

- `envsetup::pin <name>` prints the version from `installers/versions.txt`.
  `envsetup::pin <name> <platform>` prints that platform's sha256, for example for `linux-amd64`.
- `envsetup::release_sha256` reads a project's published list.
  It accepts `<hash>  <file>`, `*file`, `./file` and a `.sha256` file with one hash.
- `envsetup::install_release` downloads a `.tar.gz`, a `.zip` or a single binary and checks its hash.
  It installs each member into `/usr/local/bin` under its base name.
- The extras ship static builds, so one download works on every distro.

### 3. Signatures for vendors without checksums

- AWS publishes a signature, not a checksum.
  So `awscli.sh` checks the download against AWS's key in `awscli.asc`.
- The check comes before the AWS installer runs as root.
- AWS publishes the key and its fingerprint in its install guide:
  <https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html>.
- `envsetup::gpg_verify` passes only for a valid signature by exactly the pinned key.
- An expired key alone does not fail the check.
  Vendors extend a key's expiry date and keep signing with the same key.
  So the copy in this repo gets old, but the key stays the same.
- Debian and Ubuntu always have `gpgv`, but often not `gpg`.
  `gpgv` reads only binary keyrings, so the function converts the text key first.

### 4. Updates touch only what envsetup installed

- Each pinned installer records `<name> <version>` after it installs (`envsetup::record_installed`).
  The name is the installer's name, which is also its name in `versions.txt`.
- The XDG specification tells programs to ignore a relative `XDG_STATE_HOME`.
  So the record ignores one.
- `envsetup::up_to_date <name> <command>` succeeds when the installer has nothing to do.
  - The command is on PATH, and envsetup did not install it.
    The user installed that tool, so envsetup leaves it alone.
  - Or envsetup installed the pinned version.
- **Run installers** lists an update when the record differs from the pin.
- The user's own installers have no pin, so they have no updates.
- `awscli.sh` passes `--update`, which replaces an older AWS CLI and also works for a first install.

### 5. Tool notes

- **Docker** needs an installer, not a package line.
  The package differs for each distro, and RHEL-like systems ship podman instead.
  The installer leaves an installed Docker CE or Docker Desktop alone.
  On RHEL-like systems, it writes the repo file itself, so nothing unchecked runs as root.
  dnf then checks each package against Docker's key in `docker.asc`.
  Docker publishes the fingerprint at <https://docs.docker.com/engine/install/rhel/>.
  The fingerprint of `docker.asc` is `060A 61C5 1B55 8A7F 742B 77AA C52F EB6B 621E 9F35`.
  If Docker changes its key, replace `docker.asc` with <https://download.docker.com/linux/centos/gpg>.
- **AWS CLI**'s build needs glibc.
  Alpine uses musl, so it packages its own build.
- **Helm** does not use `get-helm-3`, because that script needs sudo and openssl.
  Minimal images have no openssl.
- **yq** does not come from the package manager.
  Debian's and Ubuntu's `yq` package is a different tool: a Python program around jq.
- **uv**'s release tags do not start with "v".
- **mise** turns on in new shells through `shell/shared/tools.sh`.
- **starship** does not change the prompt by itself.
  A user adds `eval "$(starship init bash)"` (or zsh) to `config.sh`.
  `config.sh` loads after envsetup's own prompt, so starship's prompt wins.
