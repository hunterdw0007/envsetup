# 0018. The menu uses the whole terminal

**Status:** proposed. [ADR 0019](0019-tui-design.md) replaces decisions 1, 6, 7, 8 and 9.
This ADR adds details to decision 4 of [ADR 0001](0001-menu-tree.md).

## Context

The menu printed its columns below the text that was already on the screen.
The columns had no borders.
In user testing, the three columns looked like one list.
At the top level, the left column held only the profile name.

## Decisions

1. The menu, each toggle list and the screen of changes use the alternate screen.
   The alternate screen is a second screen that the terminal restores when the program ends.
   So these screens fill the whole terminal, and the output of earlier steps stays.
2. Each of these screens has the same frame.
   The first line names envsetup and its version.
   In a dry run, it also says that nothing changes.
   The second line shows the path in the menu.
   The last lines list the keys.
3. Each column has a rounded border with a title.
   The border of the column with the cursor uses the accent color.
4. At the top level, the left column shows the welcome text on a first run.
   The welcome shows in the first menu only.
   Otherwise, the top level shows two columns.
   A list without descriptions shows one column.
5. Under 110 columns, the current list and its description stack in two boxes.
   On a very small terminal, the menu drops the frame and shows the list alone.
6. An action prints its output on the normal screen.
   The menu would hide that output when it returns.
   So envsetup asks "Press enter to continue." first, when an action printed something.
   The title and the welcome text go into the frame, so they cause no pause.
7. Only the menu waits for enter.
   A list or a screen of changes in the middle of an action does not wait.
   It hides the output only until it closes.
   So a short message, such as "Searching apt for git...", needs no key press.
8. A list asks its question in its own header, not in a line that it prints first.
9. Short questions, such as Yes or No and text input, stay on the normal screen.
   They belong to the output of the action that asks them.

## Consequences

- An action that prints nothing returns to the menu at once.
- A command that writes to the terminal without `ui.Print` does not cause the pause.
  Each step prints a message with `ui.Print` before it runs a command, so this has not mattered yet.
- `TERM=dumb` and the scripted UI keep their old output.
  So the smoke test does not change.
