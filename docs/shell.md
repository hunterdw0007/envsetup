# What your shell gets

This page lists what envsetup adds to your shell.
"Work lite" means the `work` profile in `lite` mode.

## Startup files

**Link shell config** adds a block to your shell startup files.
That block loads `shell/init.sh` in each new shell.
`shell/init.sh` loads the shared config and then your profile's config.

**Link shell config** always changes `~/.bashrc`.
It also changes `~/.zshrc` if your login shell is zsh.

zsh is optional.
**Set up zsh + oh-my-zsh** installs zsh and [oh-my-zsh](https://ohmyz.sh) if they are missing.
It offers to make zsh your login shell.
It also adds the envsetup block to `~/.zshrc`.
To include this action in **Link shell config** and **Run everything**, set `ENVSETUP_SHELL=zsh` in `config.sh`.

## Your own shell files

You can keep your own aliases, functions and exports in separate files.
Put them in `~/.config/envsetup/shell.d`.
If you set `XDG_CONFIG_HOME`, the folder is `$XDG_CONFIG_HOME/envsetup/shell.d`.
The folder is next to `config.sh`.
**Link shell config** creates the folder.
**Paste config** can save the text that you paste as a new file in it.
Updates never change it.

Each new interactive shell loads the files in name order:

- A file that ends in `.sh` loads in bash and zsh.
- A file that ends in `.bash` loads only in bash.
- A file that ends in `.zsh` loads only in zsh.
- The shell skips every other file, for example a `README` or a backup file.

The files load after `config.sh`, so they can use its variables.
Your config repo can have a `shell.d` folder too.
Its files load before the files in the local folder.
[docs/customizing.md](customizing.md#shell-files-and-installers-in-your-config-repo) explains it.
A non-interactive shell loads none of them.
So `ssh host cmd` stays fast.
A file with an error does not stop the other files.
To control the order, start each name with a number, for example `10-aliases.sh`.

## Which shells get what

Interactive shells get the most.
Every profile gets the prompt, the aliases, the functions, the `envsetup` command and the tool hooks.
Every profile except work lite also gets the environment variables.

A non-interactive shell gets less.
Examples are `ssh host cmd`, `scp`, `rsync` and scripts.
A non-interactive shell gets only these things:

- the environment variables, except on work lite
- the variables for dotfiles that envsetup moved to XDG folders
- your `config.sh`

A non-interactive shell does not get the tool hooks.
So tools that mise installs are not on `PATH` there.
To fix this, add `eval "$(mise activate bash --shims)"` to `config.sh`.

## Prompt

The prompt is for bash.
In zsh, the oh-my-zsh theme sets the prompt instead.

The prompt shows these things in order:

1. the time
2. the Kubernetes context
3. a short path, for example `~/d/envsetup`
4. the git branch, and how many commits it is ahead of or behind its remote
5. `❯` on its own line

envsetup sets the prompt from `PROMPT_COMMAND`.
It adds to any `PROMPT_COMMAND` that you already have.
The prompt reads the Kubernetes context and the git branch from their files.
It saves the context in `~/.cache/envsetup` until your kubeconfig changes.
So the prompt runs only one program: one `git` command inside a repo.

## Aliases

- `ls` shows colors.
- `la` and `ll` list files in more detail.
- `..`, `...` and `....` go up one, two or three folders.
- `cat` and `less` use `bat` if you have `bat`.
- The `work` profile also adds kubectl aliases, for example `kc` and `kcaMem`.

## The envsetup command

Every profile gets an `envsetup` command, in bash and zsh.
It runs the curl command from the README for you.

| Command | What it does |
| --- | --- |
| `envsetup` | Downloads the newest release and opens the menu. |
| `envsetup update` | Does the same as `envsetup`. |
| `envsetup status` | Runs `setup.sh --status`, which shows what envsetup set up. It checks the release that your shells use. |
| `envsetup config` | Runs `setup.sh --edit-config`, which works like **Edit config**. It uses the release that your shells use. |
| `envsetup uninstall` | Runs `setup.sh --uninstall`. |
| `envsetup version` | Shows the release that your shells use. |
| `envsetup --help` | Lists these commands. |

`envsetup` passes other options to `setup.sh`.
For example, `envsetup --dry-run` opens the menu but changes nothing.
`ENVSETUP_REPO_URL` and `ENVSETUP_VERSION` work as they do in the curl command.
You can set `ENVSETUP_REPO_URL` in `config.sh`.

`envsetup status` and `envsetup config` read the release from `~/.local/share/envsetup/version`.
They download that release and run its `setup.sh`.
`envsetup status` checks this machine against that release's packages and pins.
Without that file, both commands use the newest release.
If the download fails, `envsetup config` still opens `config.sh`, but it checks nothing.
`ENVSETUP_VERSION` selects another release.

Every command except `version` needs a terminal.
`install.sh` runs `setup.sh` with its input from the terminal.
So `envsetup status` does not work in a script or a cron job.

## Tool hooks

envsetup adds a hook for each of these tools that you have:

- `direnv` loads `.envrc` files.
- `zoxide` adds the `z` command.
- `fzf` adds key bindings: Ctrl-R for history, Ctrl-T for files and Alt-C to change folders.
- `mise` sets the runtime versions for each project.

On Debian and Ubuntu, `fd` runs `fdfind`.

## Environment variables

envsetup sets these environment variables:

- the XDG base folder variables
- `EDITOR=vim`, if you have `vim`
- a `MANPAGER` that shows man pages with `bat`, if you have `bat`

Each value is only a default.
You can set one of these variables before the envsetup block.
For example, set it in `~/.profile` or earlier in your startup file.
Then envsetup keeps your value.

## Functions

The functions work in bash.
They help you work with a folder that contains many git repos.

| Function | Short name |
| --- | --- |
| `branchAll` | `ba` |
| `fetchAll` | `fa` |
| `pullMainAll` | `pma` |
| `mainOriginAll` | |
| `pruneBranches` | `pb` |
| `pruneBranchesAll` | `pba` |

`pruneBranches` and `pruneBranchesAll` list old branches first.
They ask before they delete a branch.
They keep unmerged branches unless you add `--force`.
Most functions accept `--help`.

The `work` profile also adds `resetNode` for Helm charts.

## Colors

The functions come with `shell/shared/colors.sh`.
That file sets color variables for your interactive shell and for `config.sh`.
For example, `echo -e "${RED}text${RESET}"` prints red text.
Run `show_colors` to see every color.

envsetup does not export the color variables.
So a script that you run does not get them.
Each value is only a default.
If you set a variable with the same name before the envsetup block, envsetup keeps your value.

## Git settings

`git/gitconfig` holds envsetup's git aliases and settings.
**Configure git** installs them.
The git aliases are git commands, for example `git s`, `git d` and `git l`.
They are not shell aliases.

Some settings change what git does by default:

- `pull.rebase = true`: `git pull` rebases your commits. It does not merge.
- `fetch.all = true`: each fetch gets every remote.
- `fetch.prune = true`: each fetch removes remote branches that the remote deleted. Local tags stay.
- `push.default = current`: `git push` pushes the current branch to a branch with the same name.
- `status.showUntrackedFiles = all`: `git status` lists every untracked file, also inside new folders.
- `credential.helper = cache --timeout=3600`: git keeps HTTPS passwords in memory for one hour.
- `git p`, `git pf` and `git su` expect a remote named `origin` and a branch named `main`.
- `git aa` runs `git add .`. It adds every file that `.gitignore` does not exclude, for example an `.env` file.

On WSL, you can use the credential helper of Windows instead.
`config.example.sh` shows how.

To change a setting, add your own value to `ENVSETUP_GIT_CONFIG` in `config.sh`.
For example, add `"pull.rebase=false"`.
Then run **Configure git** again.
To leave a setting out, turn it off in **Git settings**, under **Git**.
That list saves the key in `ENVSETUP_GIT_SKIP`.
