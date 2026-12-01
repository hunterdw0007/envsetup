# Contributing

[`AGENTS.md`](AGENTS.md) sets the rules for this repo.
It covers commit messages, branches, code style, releases and tests.
This page lists the requirements and goals of envsetup.
It also gives an overview of the repo.

## Requirements

Every change must keep these requirements true.
To break a requirement, first change it in its own PR.

1. **Linux only.**
   envsetup supports the Linux systems in the README table, including WSL.
2. **Nothing to install first.**
   A machine with bash, curl and git can run envsetup.
   `install.sh` downloads the envsetup binary of a release and checks its sha256.
   Releases have binaries for amd64 and arm64.
   A clone, a branch or a commit has no binary, so it needs Go.
   Another architecture, such as armv7, also needs Go.
3. **Same release, same result.**
   A second run of the same release with the same `config.sh` changes nothing.
4. **No change without a choice.**
   envsetup changes nothing until the user selects an action.
5. **A preview for each change.**
   A dry run shows each change and makes none.
6. **A full uninstall.**
   Uninstall removes everything that envsetup created.
   Uninstall asks before it removes anything that belongs to the user.
7. **Only the shell config stays.**
   After a run, the machine keeps only the shell config, the user's files and the files that envsetup created.
8. **Pinned and checked downloads.**
   Each download has a pinned version and a checksum.
   envsetup never downloads "latest" during a run.
9. **No root for the shell config.**
   The shell config and git settings work without sudo.
   Only packages and installers use root.
10. **User files in one place.**
    The user's files live only in `~/.config/envsetup`.
    An update never changes them.
11. **No lost user files.**
    envsetup asks before it deletes or replaces a user file.
12. **One failure stops one step.**
    A failed step shows its error.
    The other steps still run.
13. **Clear choices.**
    Each menu choice says what it does on this machine.
14. **Breaking changes come first.**
    The changelog lists each breaking change first, under "Breaking changes".
15. **Fast shell start.**
    The shell config adds less than 50 ms to each new shell, in bash and in zsh.
    It makes no network calls.
    The smoke test times new shells with the shell config and without it.
    It fails when the difference of the medians is 50 ms or more.
    The test leaves out the first prompt and the hooks for optional tools, such as direnv and zoxide.

## Goals

New work moves envsetup toward these goals.

- **Easy to set up for each user.**
  Each user can change envsetup for their own needs.
  A user can paste their own settings and shell code from the menu.
  [#105](https://github.com/hunterdw0007/envsetup/issues/105) and [#106](https://github.com/hunterdw0007/envsetup/issues/106) track this.
- **Runs without a person.**
  Each action can run from options, without the menu.
  [#42](https://github.com/hunterdw0007/envsetup/issues/42) tracks this.
- **Tested on each supported system.**
  The tests cover each system in the README table.
  A distro release leaves the tests when its security support ends.
  [Supported systems](README.md#supported-systems) explains this rule.
  Then a `feat:` PR removes the distro release.
  That PR changes `tests/distros/run.sh` and every doc that names the distro release.
  It is not a breaking change (see [docs/interface.md](docs/interface.md#changes-that-are-not-breaking)).

## Layout

```
install.sh           # the script that the curl command runs: downloads a release and its binary, runs setup.sh, deletes the download
setup.sh             # runs the envsetup binary from this clone; builds it with Go when Go is installed
cmd/envsetup/        # the binary's main package
internal/setup/      # the menu, its actions and the options (Go)
internal/ui/         # the menu and questions on BubbleTea (huh), and the scripted answers for the tests
lib/                 # bash: common.sh holds the installer helpers; config.sh loads the defaults, then menu.sh, then the user's config.sh
config.example.sh    # template for ~/.config/envsetup/config.sh
AGENTS.md            # the rules for this repo
CHANGELOG.md         # the changes in each release (CI writes it)
.github/scripts/comments/  # the comment check (docs/adr/0002-no-code-comments.md)
.github/comment-baseline   # the comment lines that each file may still have
docs/                # user docs that the README links to
  adr/               # architecture decision records: why the code works the way it does
  tapes/             # the VHS tape and the demo GIF that the README shows
tests/               # smoke.sh and release.sh (CI), distros/ (manual)
shell/
  shared/            # prompt, aliases, tool hooks, environment variables and functions
                     # for every machine (work lite skips the environment variables),
                     # plus colors.sh
  profiles/
    work/            # config for the work profile only
    home/            # config for the home profile only
  init.sh            # your startup file loads this file, and this file loads the rest
packages/
  common.txt         # packages for every profile
  work.txt           # extra packages for the work profile
  home.txt           # extra packages for the home profile
  names.txt          # package names that differ from Debian's, for each package manager
installers/
  common/            # scripts for every profile (none yet, so the folder does not exist)
  work/              # scripts for the work profile, in full mode only
  home/              # scripts for the home profile only
  extras/            # scripts that users select with ENVSETUP_EXTRAS
  versions.txt       # the version and sha256 of each download (bump-versions.sh writes it)
git/
  gitconfig          # default git aliases and settings, with no name or email
```

The package lists use Debian and Ubuntu names.
`packages/names.txt` lists the names that other package managers use instead.
Users change packages in `config.sh`, not in these files.

## Add an installer

Package managers do not have some tools, for example `terraform`, `kubectl` and `awscli`.
You can also use an installer for any other setup step, for example to clone a repo.
Installers go in `installers/`:

1. Add a script at `installers/common/<name>.sh` for every profile.
   Or add it at `installers/<profile>/<name>.sh` for one profile.
2. Make the script safe to run again.
   It must check whether the tool is already present.
   If so, it must exit before it does anything else.
   `installers/work/kubectl.sh` is an example.
   A pinned tool uses `envsetup::up_to_date` for this check.
   After the install, the script runs `envsetup::record_installed`.
   Then a later release can update the tool to its new pin.
   `AGENTS.md` describes this record.
3. The script runs in its own `bash` process.
   To use helpers like `envsetup::has_cmd`, source `$ENVSETUP_ROOT/lib/common.sh` in the script.
4. Check every download before you install or run it:
   - In this repo, pin the version and checksums in `installers/versions.txt`.
     Read them with `envsetup::pin`, like `kubectl.sh` does.
     `AGENTS.md` explains the rest.
   - In your own installers, use `envsetup::release_sha256` and `envsetup::install_release`.
     They work if the project publishes checksums.
   - Some projects only sign their releases.
     For those, keep the project's public key next to the script.
     Then call `envsetup::gpg_verify` with the key's fingerprint, like `awscli.sh` does.

**Run installers** runs each folder in order.
Inside a folder, it runs the scripts in alphabetical order.
If one script fails, the other scripts still run.
**Run installers** lists the failures at the end.

## Commits and releases

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org).
The commit types decide the next release number:

- `fix` adds a patch release, for example `v1.4.2` to `v1.4.3`.
- `feat` adds a minor release, for example `v1.4.2` to `v1.5.0`.
- A breaking change, for example `feat!:`, adds a major release, for example `v1.4.2` to `v2.0.0`.
- `docs`, `ci`, `test` and `chore` do not add a release.

### Breaking changes

envsetup's API is everything that a user directly uses while using envsetup.
A change to the API that is not backwards compatible is a breaking change.
A breaking change needs a new major version.

[docs/interface.md](docs/interface.md) lists each part of the API.
It also lists the changes that are not breaking.

Some examples of breaking changes:

- A setting gets a new meaning.
- A setting gets a new name, and `ENVSETUP_RENAMED` does not list the old name.
- A default value changes.
- A package or installer leaves a profile.
- An option, menu action, alias or function gets a new name or goes away.

CI makes the release after the checks on `main` pass.
CI adds the release to `CHANGELOG.md`, tags it and publishes it on GitHub.
[commitizen](https://commitizen-tools.github.io/commitizen/) does this work, with the settings in `.cz.toml`.
The Releases section of `AGENTS.md` has the details.

## Tests

CI runs `shellcheck` and `shfmt` on every shell script.
It also runs `tests/smoke.sh` and `tests/release.sh`.
To run them on your machine:

```sh
shellcheck setup.sh                    # or any other script
docker run --rm -t -v "$PWD:/src:ro" ubuntu:24.04 bash /src/tests/smoke.sh
tests/release.sh                       # needs commitizen's cz on PATH
```

The Testing section of `AGENTS.md` has the details.
[Test layers](AGENTS.md#test-layers) says which layer tests what.

One more test runs real installs.
It takes too long for CI, so you run it yourself.

### Test on other distros

`tests/distros/run.sh` runs envsetup on about a dozen distros.
Each distro runs in a new container.
The distros are Ubuntu, Debian, Mint, Fedora, Alma, Rocky, Amazon Linux, Arch, openSUSE and Alpine.

The test answers the menu from a script.
It installs real packages and downloads real tools.
It runs as a user with sudo, not as root.
It checks these things:

- `install.sh` on a machine without git
- **Run everything** for home, work full and work lite
- which commands each run installed
- whether bash and zsh start without errors
- uninstall

Each distro takes a few minutes.
Run the test before you give a build to testers:

```sh
tests/distros/run.sh                               # every distro, 3 at a time
tests/distros/run.sh fedora:latest archlinux:latest
```

The test uses the commit that you have checked out.
It writes `distros-report/<time>/report.md`, with logs next to it.
The report has a pass or fail table and lists every problem.

You can also run the test from GitHub's Actions tab.
Open "distros" and select "Run workflow".
The run summary then shows the report.

Behind a proxy, set `DISTROS_PREHOOK` to a script that sets up the proxy in each container.
The top of `run.sh` explains how.
