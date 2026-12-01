# 0007. Package managers and root

**Status:** accepted, 2026-12-01. Recorded from code comments.

## Context

envsetup supports apt, dnf, zypper, pacman, apk, brew and nix.
`lib/common.sh` holds the package helpers, and the installers use them too.
`internal/setup/packages.go` runs **Install packages**.

## Decisions

### 1. Root

- `envsetup::as_root` runs a command directly when the user is already root, as in containers and WSL.
- Otherwise it uses sudo, or doas on Alpine.

### 2. Names

- `packages/*.txt` names each package by its Debian or Ubuntu name.
- `packages/names.txt` holds the names for the other managers.
  An empty name means that the manager needs no package.
- The manager's name is short: `apt-get` becomes `apt`, and `nix-env` becomes `nix`.

### 3. Read-only systems

- Silverblue, Bazzite, SteamOS and Aeon/MicroOS mount `/usr` as read-only.
  Their own package manager cannot install into the running system.
  So envsetup does not use it.

### 4. Package lists

- apt updates its lists once in each envsetup run.
  The steps and installers of one run share `ENVSETUP_TMP`, which records that update.
- One broken source, such as a removed PPA, makes the update exit non-zero.
  The other sources still refresh, so the install goes ahead.
  The install still fails if the lists are broken.
- `DEBIAN_FRONTEND` passes through `env`, because sudo drops it.
  Without it, a debconf question (tzdata) would wait forever.
- A machine that never synced, such as a new container, has no package lists.
  A sync without an upgrade is a partial upgrade, which Arch does not support.
  So pacman uses `-Syu`.

### 5. nix

- New profiles (`nix profile`) and classic profiles (`nix-env`) do not work together.
  So envsetup uses the kind of profile that the machine already has.

### 6. One bad package

- One bad package fails the whole install.
  A conflict, or a name that this distro does not use, are examples.
- So envsetup retries the packages one at a time to find the bad one.

### 7. EPEL on RHEL-like systems

- RHEL and similar systems ship fewer packages.
  fzf, ripgrep, bat, htop, neovim and about ten more listed packages come from EPEL.
- So envsetup asks before it adds EPEL.
- RHEL's own repos have no `epel-release`.
  envsetup does not install it from a URL, because that URL names no version.
- Some EPEL packages need the CodeReady Builder repo.
  `epel-release` includes the helper that turns it on.

### 8. Downloads

- Ubuntu's desktop install has only wget.
  So `envsetup::fetch` uses curl, or wget when there is no curl.
