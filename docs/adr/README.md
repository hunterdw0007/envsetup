# Architecture decision records

An ADR (architecture decision record) records one design decision and why we made it.
envsetup keeps the reasons behind its code here, not in code comments.
[ADR 0002](0002-no-code-comments.md) explains this rule.

Each ADR has a number, a status, its context and its decisions.
Nobody edits an accepted ADR, except to fix a link or a typo.
A new ADR replaces an old one, and the old one's status names the new one.

ADRs 0003 to 0014 hold the decisions that code comments recorded before ADR 0002.

| ADR | Decision | Status |
| --- | --- | --- |
| [0001](0001-menu-tree.md) | The menu tree and its types of item | accepted |
| [0002](0002-no-code-comments.md) | No code comments | accepted |
| [0003](0003-release-flow.md) | The release flow | accepted |
| [0004](0004-automated-update-prs.md) | Automated update PRs | accepted |
| [0005](0005-bootstrap.md) | Bootstrap: install.sh, setup.sh and the envsetup command | accepted |
| [0006](0006-pinned-downloads-and-installers.md) | Pinned downloads and installers | accepted |
| [0007](0007-package-managers.md) | Package managers and root | accepted |
| [0008](0008-config-sh-is-bash.md) | config.sh is bash | accepted |
| [0009](0009-shell-startup.md) | Shell startup | accepted |
| [0010](0010-go-port.md) | The Go program | accepted |
| [0011](0011-user-files-and-uninstall.md) | User files, git, SSH, zsh and uninstall | accepted |
| [0012](0012-xdg-moves.md) | Moving dotfiles to XDG folders | accepted |
| [0013](0013-terminal-ui.md) | The terminal UI | accepted |
| [0014](0014-test-strategy.md) | The test strategy | accepted |
| [0015](0015-unstable-menu-path-ids.md) | Menu path IDs stay unstable until user testing ends | proposed |
| [0016](0016-confirm-screen.md) | A screen of changes before each action | proposed |
| [0017](0017-config-repo-menu.md) | The config repo in the menu | proposed |
| [0018](0018-full-screen-menu.md) | The menu uses the whole terminal | proposed |
| [0019](0019-tui-design.md) | The design of the envsetup TUI | proposed |

## Write a new ADR

1. Copy the format of an existing ADR.
2. Take the next free number.
3. Add a row to the table above.
4. Open a PR. The ADR's status is "proposed" until the PR merges.
