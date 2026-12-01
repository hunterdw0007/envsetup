# 0012. Moving dotfiles to XDG folders

**Status:** accepted, 2026-12-01. Recorded from code comments.

## Context

"Move dotfiles to XDG dirs" moves dotfiles out of `$HOME` into the XDG base folders.
It uses xdg-ninja's notes on each program (<https://github.com/b3nj5m1n/xdg-ninja>).
`docs/xdg.md` describes the action for users.

## Decisions

### 1. Only two simple kinds of note

The notes are text for people.
So envsetup applies only two kinds of note:

- Exactly one `export VAR="$XDG_*_HOME"/path` and nothing else: move and export.
- The program already reads the XDG path, and the note names it: move only.

A second "move ... to" means more than one target, so that note is not simple.

### 2. Skip and list everything else

envsetup leaves a dotfile in place and lists it when:

- the note mentions a version or extra steps;
- the move clashes with something;
- the user's startup files mention the dotfile.

### 3. The notes are untrusted data

- The notes are downloaded data.
- envsetup only matches them against strict patterns and never runs them.
- It rejects a path that leads out of the XDG folder.
- It rejects a variable that makes the shell or the program loader run a file, such as `BASH_ENV`.
- It never moves some files and variables by itself.
  A shell or envsetup reads those files before any exports load.
  More than one program, or a running agent, depends on those variables.
- Without a network, envsetup uses the copy of the notes that it already has.

### 4. Every move can go back

- envsetup records every move, so uninstall can move it back.
- A failed write of the record ends the step.
  Uninstall moves a dotfile back only from the record.
- Uninstall moves the newest move back first.
  Then it deletes the exports, the record and the notes.
- A move that it cannot undo stays in the record, with its export.
  So a later uninstall can try again.
- Uninstall removes a folder that a move created, if it is empty.
