# 0011. User files, git, SSH, zsh and uninstall

**Status:** accepted, 2026-12-01. Recorded from code comments.

## Context

Requirements 6, 10 and 11 in CONTRIBUTING.md protect the user's files.
**Configure git**, **Set up SSH key** and **Set up zsh** change files that the user may also own.
`Uninstall` must remove what envsetup created and keep the rest.

## Decisions

### 1. Configure git

- envsetup writes `ENVSETUP_GIT_CONFIG` to a generated file, and `~/.gitconfig` includes it.
- It needs no sudo, so work lite gets it too.
- The step writes the file again from the start.
  So an entry that the user removes from `config.sh` also goes away.
- It writes to a temporary file first, so a bad entry leaves the last good file in place.
- `git config --add` keeps git's rules: the last value wins, and multi-value keys collect every value.
- An entry without `=` keeps the whole entry as its value.
- git keys are case-insensitive, so envsetup compares them in lower case.
- It asks for a missing name or email.
  It reads them with `--includes`, because `config.sh` may set them through the generated file.
- An empty answer, Esc or Ctrl-C skips the key.
  So `~/.gitconfig` never gets an empty `user.name` or `user.email`.

### 2. Set up SSH key

- envsetup creates one key for each machine, as GitHub advises.
  The key's comment names the machine, so the user can tell keys apart on GitHub.
- The hostname comes from `$HOSTNAME`, or from the kernel, as bash does.
- ssh-keygen asks for the passphrase itself, so it never shows in a process list.
- A marker file records that envsetup created the key.
  Uninstall then offers to delete only that key.
- The step needs no sudo, so work lite runs it too.
- envsetup leaves signing alone when git already signs or has a signing key, such as GPG.
- gh fails without a login or without the `admin:public_key` scope.
  The step then shows the key instead.
- GitHub marks a commit "Verified" only when it has the key as a signing key.
  gh exits 0 when GitHub already has the key.
  Without the `admin:ssh_signing_key` scope, the step says where to add the key.
- After a "no" to the upload, the step also uploads no signing key.

### 3. Set up zsh

- curl downloads the oh-my-zsh installer, and a new desktop may not have curl yet.
  So envsetup installs curl when needed.
- The base systems of Fedora and Alpine do not include chsh.
- envsetup never runs `sh -c "$(curl ...)"`.
  When the download fails, that runs an empty script and still succeeds.
  It would leave a `~/.zshrc`, and the next install would keep that file.
- The installer comes from the commit pinned in `installers/versions.txt`.
  It clones the newest oh-my-zsh, which then updates itself.
- `CHSH=no` stops the installer from asking about the login shell again.
- envsetup records a login shell change.
  Uninstall then offers to change back only a login shell that envsetup changed.

### 4. Uninstall removes only what envsetup created

- Uninstall removes the startup file block, the copy of `shell/`, the git include and its file, and the saved choices.
- It also removes the prompt's Kubernetes cache and the log of `fetchAll --quiet`.
- It cannot safely remove packages or the git name and email.
  So it keeps them, and says so.
- Each step reports its own failure, and the rest still runs.
- It removes signing settings only for a key that envsetup created, and only while they name that key.
- `git config --unset-all` takes a regular expression, so envsetup escapes the path.
  git exits 5 when the setting is already gone, which is not a failure.

### 5. Uninstall asks about the user's own things

- Each question reads "Keep …?", so the default answer is the safe one.
- A cancel (Esc or Ctrl-C) keeps the item, like the default answer.
- The config repo belongs to the user, so the default keeps it.
- A `config.sh` that links into the clone becomes a copy first, so the next question can keep it.
  A failed copy stops the delete.
- A link to a `config.sh` that is gone still counts as a link.
- `config.sh.bak`, which the config repo sync moved aside, is the user's file.
- The files in `shell.d` are the user's own.
  So uninstall removes the folder only when it is empty, and asks otherwise.
- It asks about the SSH key only if envsetup created it.
  It removes `~/.ssh` only when the folder is empty.
- It asks about the login shell only if envsetup changed it to zsh.
