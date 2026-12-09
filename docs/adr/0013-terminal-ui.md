# 0013. The terminal UI

**Status:** accepted, 2026-12-01. Recorded from code comments.

## Context

`internal/ui` draws every menu, question and message.
The terminal UI uses huh (on BubbleTea) for forms and lipgloss for messages.
The scripted UI answers from lists for the smoke test.

## Decisions

### 1. Callers say what, the theme says how

- A caller names what a message means (a `Kind`), and the theme in `term.go` picks its look.
- The messages use the colors of huh's Charm theme, so they match the forms.
- lipgloss picks the nearest color on terminals with fewer colors.
- lipgloss drops the colors when `NO_COLOR` is set or the output is not a terminal.

### 2. Lists return values, not labels

- `Choose` shows each option's `Label`, or its `Value` when the label is empty.
- It returns the `Value`, so a caller never parses a label.

### 3. Every question can be cancelled

- Esc cancels, because it is the key that people try first.
  Ctrl-C cancels too.
- The list filter also uses Esc, so the filter is off.
  A binding without keys stays off, even when huh turns it on again.
- A cancel is not the same as a clear "No".
  `Confirm` reports the two apart, so a caller can keep an item on a cancel.
- A toggle list is the exception, because ADR 0001 decision 6 saves each change at once.
  Every way out of a toggle list saves: enter, h, left, esc and ctrl+c.
  So no toggle is lost.
  `Toggle` has no cancel result.
  Esc while filtering only closes the filter.

### 4. Forms draw on stderr

- The forms draw on stderr, so they still show when stdout goes to a pipe or a file.
- BubbleTea reads stdin, or `/dev/tty` when stdin is not a terminal.
- BubbleTea uses a fixed size only when the output is not a terminal.
  Without it, huh gets a width of 0, and an input with a placeholder panics.
- `WithProgramOptions` replaces all options, so it comes before `WithOutput` and `WithInput`.
- With `TERM=dumb`, huh asks in plain text for screen readers (accessible mode).
  A toggle list then uses huh's multi-select in the same mode.
- The text box's help line shows the keys to save and to add a line.

### 5. The scripted UI speaks gum's log format

- With `SMOKE_CHOICES` set, `New` returns the scripted UI.
- It reads answers from `$SMOKE_CHOICES` and `$SMOKE_CONFIRMS`, one per line.
  `$SMOKE_INPUT` and `$SMOKE_WRITE` answer text questions.
- "ESC", or no answer left, cancels a list.
  Only "yes" accepts a question, and no answer left declines it.
- "SIGINT" or "SIGTERM" sends that signal to the process group, like Ctrl-C or a kill.
- A toggle list logs `gum choose --no-limit --header <h> [--selected <a,b>] <items...>`.
  Its answer lists the values that end on, joined by commas, such as `k9s,uv`.
  `NONE` turns every item off.
  ` | <action>` after the list picks an action.
  "ESC", or no answer left, keeps the current set.
- It logs each call to `$SMOKE_LOG` in the same line as the fake gum, `tests/gum.sh`.
- The smoke test still runs old bash releases with the fake gum.
  So the two logs must match, line for line.

### 6. The menu tree draws as columns

#224 added this decision.
ADR 0001 decisions 4 and 5 set the columns and the keys.

- An option with `Children` is a group.
  `Choose` returns the `Value` of an option without children.
- A BubbleTea model of our own draws the columns, not huh.
  A huh field draws one list, and huh's form keeps esc for itself.
- Each column is a plain list of `Option`s.
  So later types of item fit in the same model.
- One keymap table, `menuKeys`, holds every key.
  The help line reads the same table, so it lists every key.
- Inside a group, esc goes back one column.
  At the top level, esc closes the menu.
  Ctrl-C closes the menu from any column.
- For a group, the right column shows its whole preview, then its children.
  A summary of one line cut words in half.
  The one-column layout shows the same text below the list.
- A terminal of 110 columns or more shows three columns.
  At that width, the longest label, "Select profile (current: work (full))", fits whole.
  A narrower terminal shows the current list, with the preview below it.
  The header then holds the content of the left column: the profile and the path of groups.
  #225 added this layout.
- The preview has the same height for every item in a list.
  So the list does not move when the cursor moves.
- The help line wraps on a narrow terminal, so it still lists every key.
- A short terminal drops the help line first, then the header.
  The row with the cursor always shows.
  A terminal under 8 lines uses the one-column layout, even when it is wide.
- The header of a tree names the profile and the mode for the left column.
  The scripted UI does not log it, because gum has no left column.
- `ui.Walk` asks for a tree one list at a time.
  The scripted UI, the fake UI of the Go tests and `TERM=dumb` use it.
  So the smoke log keeps one `gum choose` line for each list.
