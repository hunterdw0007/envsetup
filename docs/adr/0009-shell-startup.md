# 0009. Shell startup

**Status:** accepted, 2026-12-01. Recorded from code comments.

## Context

"Link shell config" copies `shell/` to `$XDG_DATA_HOME/envsetup` and adds a block to each startup file.
New shells load `shell/init.sh` from that copy.
Requirement 15 in CONTRIBUTING.md limits the shell config to 50 ms at each start.
AGENTS.md ("Where new content goes") says which file gets new content.

## Decisions

### 1. New shells load a copy of shell/

- `install.sh` deletes its download, so new shells load a copy, not the clone.
- Each run replaces the copy, and a `version` file next to it records the release.
- Nothing under `shell/` reads a file outside `shell/`.

### 2. The startup file block

- envsetup always links `~/.bashrc`, so every bash gets the config.
- It also links the login shell's startup file, so new terminals get the config.
- It sets up zsh and oh-my-zsh only when `ENVSETUP_SHELL=zsh` opts in.
- It also creates `shell.d` for the user's own shell files.
- The block quotes each path with `printf %q`, which both bash and zsh read.
  So a space, `"`, `$` or a backtick in a path cannot break the startup file.
- The block adds itself only once.
- Older releases loaded `shell/` from a checkout (`~/envsetup`).
  envsetup rewrites such an old block in place.
  It finds the old checkout by running the block's own export line in bash, which undoes the quotes.
- envsetup then offers to delete the old checkout, once in each step.
  The default answer and a cancel keep it.

### 3. One state folder for every shell

- `shell/state.sh` sets `ENVSETUP_STATE`, the folder with the profile, the mode and `config.sh`.
- `shell/init.sh` and `lib/common.sh` both use it, so they always agree.
- The block exports `ENVSETUP_STATE` with the folder that setup used.
  So each shell uses the same folder, even when only some shells set `XDG_CONFIG_HOME`.
  The desktop session may set it, while a shell over ssh may not.
- The block also exports `ENVSETUP_STATE_HOME`, the `$HOME` that the value belongs to.
  A process with another `$HOME`, such as a test, does not keep the value.
- The XDG specification tells programs to ignore a relative `XDG_CONFIG_HOME`.
- An existing `~/.config/envsetup` stays in use when the XDG folder has none.

### 4. What each shell loads

- The order is: shared config, profile config, the user's `config.sh`, then `shell.d`.
  So the user's settings win.
- Every shell gets the exports, interactive or not, except on work lite.
  `ssh host git commit` needs `EDITOR`, for example.
- Every shell also gets the exports for dotfiles that "Move dotfiles to XDG dirs" moved.
  Without them, programs would create the dotfiles in `$HOME` again.
- None of those files prints anything or runs a program.
  So commands over ssh stay fast, and scp's silent remote shell stays silent.
- The rest loads only in interactive shells.
  Some distros' `~/.bashrc` (Fedora's) does not return early for non-interactive shells.
- Every mode gets the prompt, the aliases, the functions, the `envsetup` command and the tool hooks.
  The functions need only git, so work lite gets them too.
- `config.sh` loads in every shell.
  Code for interactive shells only goes under `[[ $- == *i* ]]`.
- `shell.d` files load in name order, in interactive shells only.
  `.sh` files load in bash and zsh, and `.bash` or `.zsh` files only in that shell.
  Other files, such as a README or a backup, do not load.
- zsh needs `(N)` so that an empty folder matches nothing.
  bash cannot parse `(N)`, so `eval` hides it from bash.

### 5. Defaults never override the user

- Each export and color variable is only a default.
  A value from `~/.profile`, an earlier startup file or the desktop session stays.
- A machine without vim gets no `EDITOR`, so git and **Edit config** use their own fallback.

### 6. Optional tools

- An alias or export for an optional tool exists only when the tool is installed.
  Work lite installs nothing, and a `cat` alias to a missing program breaks `cat`.
- Debian and Ubuntu install bat as `batcat`, and fd as `fdfind`.
- `MANPAGER` names the real bat program.
  `sh -c` cannot see an alias that `aliases.sh` made.
- Some tools work only after the shell loads their hook: direnv, zoxide, fzf and mise.
  Each hook loads only when its tool is installed.
- fzf 0.48 and newer prints its own key bindings.
  Older versions (Ubuntu 22.04 and 24.04) ship a file, whose path differs by distro.
- Key bindings need a terminal, because zsh's zle fails without one.

### 7. The prompt

- The prompt works only in bash.
  zsh uses other prompt escapes, and the oh-my-zsh theme sets zsh's prompt.
- PS1 is not exported, so shells that cannot read it do not get it.
- Only the ahead and behind count runs a program: one git command, inside a repo.
  bash itself reads the path, the branch and the Kubernetes context, to keep the prompt fast.
- The branch comes from the HEAD file.
  In worktrees and submodules, `.git` is a file that names the real git folder.
  In a repo with the reftable format, the HEAD file holds no real branch, so git answers instead.
- The path shortens each folder to one character, or two for a folder that starts with a dot.
- The `~` sits in a variable, so no version of bash keeps a backslash or expands it.
- The Kubernetes context comes from the first kubeconfig file that sets one.
  kubectl adds every cluster to the kubeconfig, so the file can get big.
  So a cache keeps the context while it is newer than each kubeconfig file.
  A change in the same second as the cache counts as a change.
- A newline joins the prompt command to an existing `PROMPT_COMMAND`, which may end in `;`.

### 8. Git functions

- The git functions (`branchAll`, `fetchAll`, `pullMainAll`, `mainOriginAll`, `pruneBranches`) use bash arrays.
  So they work only in bash, and zsh skips them.
- Each works on the git repos directly under the current folder.
- `branchAll` uses the same ahead and behind count as the prompt.
- `branchAll` uses its own colors, because the user can change the colors in `colors.sh`.
  It uses no color when `NO_COLOR` is set or the output is not a terminal.
- A newer `column` from util-linux names the columns and shortens the last one.
  An older `column` cannot, so the functions print a heading row instead.
- Some machines have no `column`, and a user without sudo cannot install it.
  Work lite mode installs no packages, for example.
  There, the functions align the table in plain bash, with a heading row.
  The plain bash table does not shorten the last column.
  It leaves out color codes when it measures a field, because they take no space on screen.
- Each function returns git's status, not the status of the formatter at the end of the pipe.
- `fetchAll --quiet` writes the same log each time, so old logs do not pile up.
  Uninstall removes the log.
- `pruneBranches` keeps main, master, the current branch and the newest N branches (default 5).
  It keeps unmerged branches unless `--force`.
  Merged means what it means to `git branch -d`: merged into its upstream, or into HEAD.
- `resetNode` stops when the folder has no `Chart.yaml`.
  So it cannot delete a `charts/` folder somewhere else.
