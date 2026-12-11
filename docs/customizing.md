# Customize envsetup

The [README](../README.md#customize) explains `config.sh` and lists its settings.
This page adds details.

## Where config.sh lives

`config.sh` is at `~/.config/envsetup/config.sh`.
If you set `XDG_CONFIG_HOME`, it is at `$XDG_CONFIG_HOME/envsetup/config.sh`.
If `~/.config/envsetup` already exists, envsetup keeps using that folder.

**Link shell config** writes the folder's path into your startup files.
So every shell uses the same folder, even a shell without `XDG_CONFIG_HOME`.

## Use config.sh on other machines

Keep `config.sh` at the top of your own git repo.
On a new machine, set `ENVSETUP_CONFIG_REPO` in the curl command from the [README](../README.md#install):

```sh
curl -fsSL https://raw.githubusercontent.com/hunterdw0007/envsetup/main/install.sh | ENVSETUP_CONFIG_REPO=github.com/me/dotfiles bash
```

- `ENVSETUP_CONFIG_REPO=me` is short for `github.com/me/envsetup-config`.
- `ENVSETUP_CONFIG_REPO=me/dotfiles` is short for `github.com/me/dotfiles`.
- A local repo needs an absolute path, such as `/srv/dotfiles`.
- A URL without a scheme uses https.
  An SSH URL such as `git@github.com:me/dotfiles.git` works too.
- You can also select **Config repo** under **Config** in the menu.
  When no clone exists, it asks for the URL.
  The short forms above work there too.
  It lists the clone and the links on a screen of changes before it clones.
- envsetup clones the repo into `~/.config/envsetup/repo` before the menu opens.
- Then `config.sh` becomes a symlink to the `config.sh` in the repo.
- `menu.sh` becomes a symlink to the `menu.sh` in the clone, too.
  So every machine that uses the config repo gets the same menu choices.
  If the clone has no `menu.sh`, envsetup moves your `menu.sh` into the clone.
  If the clone has its own `menu.sh`, its choices win.
  envsetup then moves your `menu.sh` to `menu.sh.bak`.
- If you delete the clone, the next run deletes the `menu.sh` symlink.
  The menu then saves its choices on this machine only.
- You may already have a `config.sh`.
  Then envsetup asks "Keep …?" first.
  The default answer keeps your file.
  If you answer no, envsetup moves your file to `config.sh.bak`.
  If you keep your file, later runs do not ask to pull.
- Each later run asks to pull the repo before the menu opens.
  Later runs do not need `ENVSETUP_CONFIG_REPO`.
  After a pull, envsetup lists the new and changed files.
- Your `config.sh` then lives in the clone.
  Commit and push your edits there.
  Otherwise a later pull can fail.
- A failed clone or pull shows a warning.
  The menu still opens.
- A dry run only describes the clone and the link.
  A dry-run edit changes a copy of `config.sh`, not the clone.
- `--status` reports changes in the clone that are not committed.

### Turn files in your config repo on or off

Once the clone exists, **Config repo** opens a list.
The list has an item for `config.sh` and for each file in `shell.d/` and `installers/`.
envsetup does not load or run a file that is off.

- The list saves the files that are off in `ENVSETUP_CONFIG_REPO_SKIP`, in `menu.sh`.
  A file that a pull brings is not in that list, so it starts on.
- `menu.sh` lives in the clone.
  So a file that is off is off on every machine that uses the config repo.
- The item **Push after each commit** sets `ENVSETUP_CONFIG_REPO_PUSH`.
  It is off by default.
- After an action changes the clone's `menu.sh`, envsetup offers one commit.
  It lists the commit and the push on a screen of changes, then asks once.
  Every action that changes `menu.sh` offers it, such as **Extras**.
  The commit holds only `menu.sh`.
  The default answer is No.
- With `ENVSETUP_CONFIG_REPO_PUSH=1`, envsetup pushes after the commit.
  A failed push keeps the commit and shows a warning.
- A dry run describes the commit and the push.
  It commits and pushes nothing.

### Shell files and installers in your config repo

Your config repo can hold more than `config.sh`.
envsetup uses these paths in the clone.
Each path is optional.

| Path in your config repo | What envsetup does with it |
| --- | --- |
| `config.sh` | Links `~/.config/envsetup/config.sh` to it. |
| `menu.sh` | Links `~/.config/envsetup/menu.sh` to it. The menu saves its choices there. |
| `shell.d/` | New interactive shells load its files, after `config.sh`. |
| `installers/` | **Run installers** runs its `*.sh` files. |

- The files in `shell.d/` follow the [rules of the local `shell.d`](shell.md#your-own-shell-files).
  A `.sh` file loads in bash and zsh.
  A `.bash` or `.zsh` file loads in one shell only.
- The local `~/.config/envsetup/shell.d` loads last.
  So a file there can change a setting for one machine.
- envsetup adds `installers/` to the default `ENVSETUP_INSTALLER_DIRS`.
  Once the clone exists, a dry run lists its installers.
  `work` in lite mode runs no installers.
- `--status` lists each of these folders that envsetup uses.
- New shells read the clone from disk.
  They never pull it.
- Your `config.sh` may already add the clone's `installers/` to `ENVSETUP_INSTALLER_DIRS`.
  envsetup still runs each installer once.
- Your `config.sh` may already source the files in the clone's `shell.d/`.
  Delete those lines.
  Otherwise new shells load those files twice.

envsetup runs the code in your config repo with your rights.
envsetup does not check that code.
So point `ENVSETUP_CONFIG_REPO` only at a config repo that you control.

## Popular packages

Most distros' package managers have the tools that people add.
Add these with `ENVSETUP_PACKAGES+=(...)`.
Use the Debian or Ubuntu name.
`packages/names.txt` translates the name for other package managers.

| Use | Packages |
| --- | --- |
| General | `fd-find` (fd), `zoxide`, `btop`, `git-delta`, `ncdu`, `tree` |
| Development | `golang-go`, `build-essential`, `python3-venv`, `pipx`, `make`, `podman` |
| Work | `ansible`, `kubectx` (Fedora and RHEL do not have it) |

Older LTS releases can miss the newest packages.
For example, Ubuntu 22.04 does not have `git-delta`.
**Install packages** lists each package that it could not install.

## Extras

Ubuntu LTS and Fedora do not have the tools below.
envsetup downloads them from each project's own releases.
It checks each download against a pinned sha256 checksum.
It gets the amd64 or arm64 build that matches the machine.
Add these tools with `ENVSETUP_EXTRAS`.

| `ENVSETUP_EXTRAS` | What it is |
| --- | --- |
| `starship` | A prompt for any shell. To use it, add `eval "$(starship init bash)"` to `config.sh`. |
| `lazygit` | A terminal app for git. |
| `k9s` | A terminal app for Kubernetes. |
| `yq` | mikefarah's YAML and JSON processor. Debian's `yq` is a different tool. |
| `mise` | Sets the runtime version for each project, for example node, python or go. New shells load it. |
| `uv` | A Python package and project manager. It includes `uvx`. |

## Your own installers

You can keep your own installer scripts in a folder outside this repo.
Add that folder to `ENVSETUP_INSTALLER_DIRS` in `config.sh`.
Or put the scripts in the `installers/` folder of [your config repo](#shell-files-and-installers-in-your-config-repo).
[CONTRIBUTING.md](../CONTRIBUTING.md#add-an-installer) explains how to write an installer.
