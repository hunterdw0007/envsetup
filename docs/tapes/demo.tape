# demo.tape records docs/tapes/demo.gif for the README.
# It runs in VHS's Docker image, and AGENTS.md shows the command.
# The command mounts a checkout of the newest release at /release.
# The recording is a dry run in an empty $HOME, so it changes nothing.

Output docs/tapes/demo.gif

Set Shell bash
Set FontSize 15
Set Width 1200
Set Height 760
Set Padding 20
Set TypingSpeed 60ms

# The image has no git or ssh-keygen, and envsetup uses both.
# The image's apt sources name "stable", so a new Debian release changes them.
# The user "me" keeps root out of the SSH key comment.
Hide
Type "apt-get update -qq --allow-releaseinfo-change && apt-get install -y -qq git openssh-client >/dev/null 2>&1 && useradd -m me && echo RE''ADY"
Enter
# The quotes keep the typed command itself from matching.
# A failed install prints no READY, so the recording stops.
Wait+Screen@180s /READY/
Type "exec su me"
Enter
Sleep 500ms
# safe.directory lets "me" read the mounted checkout.
Type "export PS1='$ ' GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=safe.directory GIT_CONFIG_VALUE_0='*' && cd /release && clear"
Enter
Sleep 500ms
Show

Type "./setup.sh --dry-run"
Sleep 500ms
Enter
Sleep 3s

# Select profile is the 1st menu item. home is the 2nd profile.
Enter
Sleep 1500ms
Down
Sleep 500ms
Enter
Sleep 1500ms

# Git is the 6th menu item. The right column shows its actions.
Down 5
Sleep 1500ms
# l opens the group, and h goes back.
Type "l"
Sleep 2s
Type "h"
Sleep 1s

# Software is the 7th menu item. Extras is its 3rd item.
Down
Sleep 1500ms
Type "l"
Sleep 1500ms
Down 2
Sleep 1500ms
Enter
Sleep 1500ms

# Space turns on lazygit, the 2nd extra. Enter saves the list and goes back.
Down
Sleep 500ms
Space
Sleep 1500ms
Enter
Sleep 1500ms

# After each action, the menu starts again at its 1st item.
# Preview everything is the 2nd menu item. It lists lazygit with the installers.
Down
Sleep 1s
Enter
Sleep 7s

# Quit is the 10th menu item.
Down 9
Sleep 1s
Enter
Sleep 1500ms
