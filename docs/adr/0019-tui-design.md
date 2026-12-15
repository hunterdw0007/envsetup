# 0019. The design of the envsetup TUI

**Status:** proposed.
This ADR replaces decisions 1, 6, 7, 8 and 9 of [ADR 0018](0018-full-screen-menu.md).
It adds details to decision 4 of [ADR 0013](0013-terminal-ui.md).
It is the design record for the TUI.
A TUI (terminal user interface) is a program that draws its own screens in the terminal.
A later ADR replaces this one when user testing changes the design.

## Context

The milestone "Miller columns" started without a written design for the TUI.
ADR 0018 made the menu fill the terminal, but each screen was still a separate program.
An action closed the columns and printed its output on the normal screen.
Then the user pressed enter to get the columns back.
Edit config left the TUI completely and opened the editor on the normal screen.
In user testing, these jumps made it unclear whether envsetup was still running.

## Rules

These rules hold for every screen.
A change that breaks one needs a new ADR.

1. The user never leaves the TUI until envsetup exits.
2. A border always shows that the user is inside envsetup.
3. The three columns stay on screen.
   One column may take the whole width, but it keeps its border and title.
4. The title bar and the key line stay on screen.

## Decisions

### 1. One TUI for the whole run

- envsetup opens its TUI at its first message or question.
  It closes the TUI only when envsetup exits.
- One BubbleTea program draws every screen.
  Each action runs in a second goroutine and sends its messages and questions to that program.
  A goroutine is a function that Go runs at the same time as the rest of the program.
- `--help`, `--status` and the errors for wrong options run before the TUI opens.
  They print on the normal screen, as before.

### 2. The layout

- The first line is the title bar.
  It names envsetup and its version, and it says when a dry run is on.
- The second line shows the path in the menu.
- The last lines list the keys that work now.
- The body between them holds three columns, each with a border and a title.

| Column | While you browse | While an action runs |
| --- | --- | --- |
| Left | The parent list, or the welcome on a first run | The parent list |
| Middle | The current list, with the cursor | The current list, with the action under the cursor |
| Right | What the highlighted item does | The action: its messages, its questions and its commands |

- This ADR calls the right column the work pane.
- The column that gets the keys has the accent color on its border.
  The other columns have a grey border.

### 3. The work pane runs the action

- When you select an action, the work pane gets the keys.
  Its title names the action.
  The menu takes no keys until the action ends.
- Each message of the action prints in the work pane, in order.
- Each question of the action shows inside the work pane:
  - a Yes or No question,
  - a line of text, such as a search term,
  - a list or a toggle list,
  - the screen of changes (ADR 0016),
  - the box for pasted text.
- When the action ends, its title says whether it worked or failed.
  The output stays in the work pane.
  The keys go back to the menu.
  When you move the cursor, the work pane shows previews again.

### 4. Commands run inside the work pane

- envsetup creates a pty for its commands.
  A pty is a pair of devices that acts like a terminal for the program on the other end.
- Each command runs with the pty as its terminal.
  So sudo, chsh, ssh-keygen, apt, the installers and the editor work as on a real terminal.
- A terminal emulator draws the pty's screen inside the work pane.
  A terminal emulator reads a program's output and keeps the screen that the output draws.
  envsetup uses `charm.land/cvt` for this.
  It is Charm's emulator, from the same project as BubbleTea.
- While a command runs, each key goes to the command.
  So you type a sudo password in the work pane.
- The messages of the action print into the same emulator.
  So messages and command output keep their order.
- Code that writes to stdout or stderr directly also lands in the work pane.
  The TUI points `os.Stdout` and `os.Stderr` at the pty while it runs.
- Each command starts in a new session with the pty as its controlling terminal.
  A controlling terminal is the terminal that `/dev/tty` opens, where sudo asks for a password.
  The pty is also the command's file 3, so a caller can still send stdin or stdout elsewhere.
- Before each command starts, envsetup drops any keys that no command read.
  So a stray key never answers the next question.

### 5. The work pane can take over the body

- A command may switch to its own full screen, as an editor does.
  While it does, the work pane takes the whole body.
  The work pane keeps its border and title, and the title bar stays.
  So the editor in Edit config gets the whole body with no special code.
- On a terminal under 110 columns, the work pane takes the whole body while an action runs.
- When the action ends, the columns come back.

### 6. Leaving envsetup

- Quit, esc in the top list, and ctrl+c in the menu close envsetup.
- The terminal gets its normal screen back.
- envsetup then prints the output of its last action on the normal screen.
  So the result of the last action, such as Uninstall, stays in the scrollback.

### 7. Where the old output stays

- `TERM=dumb` keeps the plain line output of ADR 0013 decision 4, for screen readers.
- The scripted UI of the smoke test keeps gum's log format.
- When stderr is not a terminal, each question runs as its own screen, as in ADR 0018.
  The Go tests use this path, with keys from a string.

## Consequences

- envsetup depends on `charm.land/cvt` and `github.com/creack/pty`.
  Most of their own dependencies are already in envsetup's build.
- The "Press enter to continue." step of ADR 0018 stays only where each question runs as its own screen.
- A command that envsetup runs sees a terminal of the work pane's size, not the window's size.
- The smoke test does not see the TUI, so the Go tests in `internal/ui` cover it.

## Open questions for user testing

- Should the work pane scroll back through a long output after the action ends?
  Which keys should scroll it?
- Should the menu take keys while a long action runs, such as Run everything?
- What should `r` do on a group (ADR 0001 decision 5)?
