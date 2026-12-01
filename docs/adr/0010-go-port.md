# 0010. The Go program

**Status:** accepted, 2026-12-01. Recorded from code comments.

## Context

Releases up to v1.0.1 were bash.
v2 ported each action to Go (`internal/setup`), one bash function at a time.
The same machine and the same `config.sh` gave the same result.
Some code still copies bash behavior on purpose.
Some of it copies bash only by accident, and an issue tracks that.

## Decisions

### 1. Bash stays where bash is the interface

- `config.sh` is bash, so bash loads it (see [ADR 0008](0008-config-sh-is-bash.md)).
- Installers source `lib/common.sh`, so its helpers stay bash.
  `s.Lib` calls them, so Go and the installers share one copy.
- Every command gets `ENVSETUP_ROOT` and `ENVSETUP_TMP` in its environment.
  Installers source `$ENVSETUP_ROOT/lib/common.sh`.
- bash always runs, because envsetup needs it for `config.sh`.

### 2. Where the files come from

- `setup.sh` passes its clone in `ENVSETUP_FILES`.
- Without it, the files are in the parent of the binary's folder, as in `<clone>/bin/envsetup`.
- The Go code never reads `ENVSETUP_ROOT`.
  Each shell exports that variable as the copy of `shell/`.
- The version is `git describe` in a clone, the build's version in a binary, or the copy's recorded release.

### 3. Temporary folders and signals

- Each run has one temporary folder, and the installers share it.
- Every exit deletes the temporary folders.
- A signal (Ctrl-C, a closed terminal, kill) deletes them too.
  envsetup then ends by the same signal, so its parent sees 128+n.
- The signal handler runs on another goroutine, so a mutex guards the list of folders.
- The handler stops when `Main` returns, so a test leaks no goroutine.
- Package variables wrap `os.Exit`, `os.Executable` and `os.Geteuid`, so a test can replace them.

### 4. Dry runs

- A dry run's profile choices and config edits go to a temporary copy of the state folder.
  So the menu works as usual, and `~/.config/envsetup` does not change.
- The copy follows links, so a dry-run edit never reaches the config repo.

### 5. Menu and steps

- `RunStep` runs each action.
  A failure returns to the menu and does not end envsetup.
- **Run everything** runs each step on its own, so a failed step does not stop the others.
- The steps of **Run everything**, their order and the action names are part of the API (`docs/interface.md`).
- **Select profile** saves nothing until both the profile and the mode are chosen.
  So a cancel changes nothing.
- A cancelled uninstall is not an error.
- After a real uninstall, the menu has nothing left to work on, so it ends.
- `--config` runs after the config repo sync.
  So the text goes to the end of the repo's `config.sh`.

### 6. Status

- **Check status** and `setup.sh --status` only read the machine, so they need no dry-run checks.
- Each line starts with "ok" or "missing".
- Work lite installs nothing, and a machine without a profile has chosen nothing yet.
  So neither gets package or installer lines.
- Versions compare like `sort -V` (GNU filevercmp without file suffixes).
  Runs of digits compare as numbers.
  Other characters follow Debian's version order: the end and digits first, then letters, then the rest.
  Equal versions fall back to plain string order.

### 7. Startup file blocks

- `RemoveRCBlock` removes each complete block, from the begin marker to the end marker.
- It keeps a begin marker without an end marker.
  Otherwise it would remove everything after that marker.
- A second begin marker drops the lines held so far, like the awk script it replaced.
- A last line without a newline still counts as a line.
- Writes keep the file's mode and write through a link, like `cat tmp >file`.

### 8. XDG paths

- The XDG specification tells programs to ignore a relative value.
  So envsetup ignores a relative `XDG_*` variable.
