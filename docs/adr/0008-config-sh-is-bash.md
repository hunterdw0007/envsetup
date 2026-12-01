# 0008. config.sh is bash

**Status:** accepted, 2026-12-01. Recorded from code comments.

## Context

Each user's settings live in `~/.config/envsetup/config.sh`.
`config.example.sh` documents the settings.
Every interactive shell sources `config.sh`, and the menu loads it too.

## Decisions

### 1. Bash loads config.sh, and Go reads the result

- `config.sh` is bash and can run any bash code.
- So `Load` runs `envsetup::load_config` (`lib/config.sh`) in bash and reads the settings back.
- Bash writes each value to a file, not a pipe.
  A background job of `config.sh` would hold a pipe open, and Go would wait for that job.
- `config.sh`'s own output still goes to stdout and stderr.
- Each value is `<name>\0<count>\0<item>\0...`.
- The parser rejects a negative count and an overflow, which would panic.
- Each load starts from the environment that envsetup started with.
  So a variable that `config.sh` no longer sets is gone.

### 2. config.sh runs without -e and -u

- Each interactive shell sources `config.sh`, so it may not work under `set -e` or `set -u`.
- `load_config` turns `-e` and `-u` off, then turns the caller's options back on.
- A syntax error or a failed command gives one warning.
- Only a failed command in `config.sh` itself counts.
  A `config.sh` may end with a false `[[ ... ]] && ...`, and that is not an error.
- `config.sh` can see the function's local variables, so their names have a prefix.
- A warning shows once, until its text changes.
  The menu loads `config.sh` each time it shows, so the warning would repeat.
- `settings_of` runs in a subshell, so the menu's own settings stay the same.
  An `exit` in `config.sh` then ends only the subshell.

### 3. Renamed settings keep working

- `ENVSETUP_RENAMED` lists items of the form `<old name>=<new name>`.
- `load_config` still reads each old name.
  Each old name starts with the new name's default, so `OLD+=(x)` adds to the default.
- An old name that `config.sh` changed sets the new name.
  If `config.sh` changes both, the old name wins.
- `MigrateConfig` asks to write the new names into `config.sh`.
  It changes only whole words.
  "No" is the safe default, because the old names still work.
- With an item in `ENVSETUP_RENAMED`, a rename is not a breaking change (see `docs/interface.md`).

### 4. Resolved lists drive both labels and actions

- `envsetup::resolved_packages` prints what **Install packages** installs.
  That is `ENVSETUP_PACKAGES`, without duplicates and without `ENVSETUP_SKIP`.
- `envsetup::resolved_installers` prints what **Run installers** runs, in order.
  First come the scripts in `ENVSETUP_INSTALLER_DIRS`, then the extras that `ENVSETUP_EXTRAS` names.
- Menu labels use the same lists, so they always match what runs.
- Work lite does not assume sudo, so it gets no packages and no installers.

### 5. The config repo

- Setting `ENVSETUP_CONFIG_REPO` is the user's choice to clone.
- The first run clones it, and `config.sh` becomes a link into the clone.
- Later runs ask before they pull, and do not need `ENVSETUP_CONFIG_REPO`.
- envsetup asks before it replaces a `config.sh` of the user's own.
  It moves that file to `config.sh.bak` first.
  Only a clear "no" to "Keep …?" replaces it, and Ctrl-C keeps it.
- If the user keeps their own `config.sh`, later runs neither ask nor pull.
- A failed clone or pull shows a warning, and the menu still opens.
- The short form `me` means `github.com/me/envsetup-config`.
  `me/dotfiles` means `github.com/me/dotfiles`.
  A URL without a scheme uses https.
- envsetup warns when `config.sh` links into the clone, because an edit changes the repo.

### 6. Edits never save a broken config.sh

- **Edit config** opens `$EDITOR`, or nano, or vi.
  `$EDITOR` splits into words, from its first line only.
- A link to a file that is gone becomes a new `config.sh`.
  So an edit never writes into the clone by accident.
- **Paste config** and `setup.sh --config` add text to the end of `config.sh`.
  They save nothing if the text is empty, or if `bash -n` finds an error.
  They also save nothing if `config.sh` would stop early, for example at an `exit`.
- A paste from Windows (WSL) has `\r` at each line end.
  bash would read it as part of the command.
  So envsetup removes each `\r`.
- A last line without a newline would join the first new line, so envsetup adds one.
- A pasted file in `shell.d` must end in `.sh`, `.bash` or `.zsh`, because `shell/init.sh` skips other files.
  Each shell that loads it checks its syntax.
  A file that runs `exit` would close every new shell, so envsetup refuses it.
  `zsh -f` skips the user's startup files, and bash gets only `-c` (bash's `-f` turns off globs).
- envsetup asks before it replaces a file, and the default keeps the old file.
- The check runs the text, so a dry run checks only the syntax.
- A syntax error names only the line.
  bash writes `<file>: line 2: …`, and zsh writes `<file>:2: …`.
- A write keeps the file's mode and writes through a link, like `cat new >file`.
  A replace replaces a link itself, like `ln -sfn`.
- A dry run edits a temporary copy, so its messages name the real file.
