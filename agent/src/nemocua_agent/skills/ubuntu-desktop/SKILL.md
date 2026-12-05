---
name: ubuntu-desktop
description: >-
  Working on the Ubuntu GNOME desktop itself and in its terminal: which directory "here" means,
  running commands in the open terminal safely, working with files and folders, and finding,
  changing and checking the operating system's own (GNOME) settings. Use for steps that work with
  files from a terminal or change operating-system settings. Not for an application's own
  settings or content (a browser, editor or office application has its own skill).
kind: execution
profiles: [computer_use, terminal_use]
apps: [terminal, GNOME, Ubuntu, file manager]
fallback: true
---
## Terminal and files
- "Here" or "the current directory" is the one open on screen: the prompt path of the terminal
  that is already open, or the folder shown in the file manager. A new terminal and the terminal
  tool start in `~`; change to that directory first. Prefer typing into the terminal that is
  already open.
- After each command, check that the normal prompt came back. A `>` prompt means an unclosed quote
  or heredoc: press Ctrl+C and retype the command.
- Use absolute paths for files a command writes, and list them afterwards (`ls -l`, `find DIR`)
  rather than trusting earlier output.
- When the request names a folder, look for an existing one with that name before creating it.
  New files go next to the related files or where the user said.
- Start a graphical program from the visible terminal as `program file &` so it stays attached
  to that terminal.

## Settings
- GNOME settings are gsettings keys; the Settings app shows most of them and has a search box.
  `gsettings list-recursively | grep -i WORD` finds keys by name, and `gsettings get` reads one
  back.
- Changes made in the Settings app apply immediately.

## Verification
- Read settings back with `gsettings get`; list the files and folders you created or changed.

## Finish
- Leave windows the user opened as they were, with no dialog open.
- If the application cannot do what is asked, say so plainly; do not produce a substitute that
  only looks like the result.
