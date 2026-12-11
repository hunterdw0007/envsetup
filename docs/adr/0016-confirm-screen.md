# 0016. A screen of changes before each action

**Status:** proposed.

## Context

A menu action that changes the machine ran as soon as the user picked it.
Issue #56 asks for a screen that lists the changes first.
The user then accepts or declines them.

Each action already has a dry-run path.
A dry run describes each change with `s.Would` and changes nothing.
The issue names two designs.
The full design builds a plan once, shows it, and carries out only that plan.
The cheaper design runs the dry run, shows its lines, and then runs the action for real.

## Decisions

1. envsetup uses the cheaper design for now.
   `Setup.confirmed` (`internal/setup/confirm.go`) runs the action twice.
   The first run is a dry run.
   The second run makes the changes, and it runs only after a Yes.
2. A wrapper UI, `planUI`, collects the output of the dry run.
   `ui.ConfirmList` then shows that output on one screen.
   The default answer is No.
3. During the dry run, `planUI` does not answer a yes/no question or a toggle list.
   It adds the question to the screen as "would ask: …".
   The real run then asks the question once.
4. Paste config is the exception.
   Its questions are its input: the text, where it goes and the file name.
   The dry run asks them, and the real run reuses the answers.
5. When the dry run lists no change, envsetup says so and asks nothing.
6. `--dry-run` and Preview everything show the same list, without the question.

## Consequences

- The screen and the real run use the same code, so they describe the same steps.
- The screen is not a stored plan.
  The machine can change between the screen and the real run.
  Move dotfiles asks again when it finds a move that the screen did not list.
- Each action runs its read-only checks twice.
- A new action that changes the machine must describe each change with `s.Would`.
  AGENTS.md states this rule.
- The full plan-then-apply design stays a later rewrite.
