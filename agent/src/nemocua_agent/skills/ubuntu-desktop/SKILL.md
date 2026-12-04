---
name: ubuntu-desktop
description: >-
  Working on the Ubuntu GNOME desktop and in its terminal: files and folders, copying and finding
  files, running commands in the open terminal, GNOME Settings (default applications, background,
  accessibility and text size, display, power), gsettings, and GNOME Terminal preferences. Use for
  any step that changes system settings or works with files from a terminal or the file manager.
kind: execution
profiles: [computer_use, terminal_use]
apps: [terminal, GNOME, Ubuntu, file manager, desktop background, wallpaper, default application]
---
## Do
- "Here" or "the current directory" is the one open on screen: the prompt path of the terminal
  already open, or the folder shown in the file manager. A new terminal and the terminal tool start
  in `~`; `cd` to that directory first, and prefer typing into the terminal that is already open.
- Before creating a folder the request names, look for an existing one with that name and use it.
  New files go next to the related files or where the user said.
- Typing commands: after each one, check the normal prompt came back. A `>` prompt means an
  unclosed quote or heredoc: Ctrl+C and retype. Use absolute output paths, and `ls -l` the result.
  Start a GUI program from the visible terminal as `program file &`.
- Copying a tree: `find SRC -name 'PATTERN'` with `cp --parents` (or `rsync -a --include ...`) keeps
  directory structure; plain `cp` flattens it.
- Default applications: Settings > Default Applications sets every file type of a category. From a
  terminal, set each type in the program's .desktop `MimeType=` list with `xdg-mime default`.
- Background: Settings > Background (click the picture to apply it), or set both
  `org.gnome.desktop.background picture-uri` and `picture-uri-dark` to a `file://` URI.
- Text and zoom: Settings > Accessibility > Large Text changes the text scaling factor; Zoom is the
  magnifier; Settings > Displays > Scale resizes everything and is a different setting.
- GNOME Terminal defaults are per profile: Terminal > Preferences > the profile (initial size, font,
  colours), or gsettings on that profile's path, with the profile id read by command substitution.

## Verification
- Read settings back with `gsettings get`; list files with `find DIR` or `ls -l`; open a new
  terminal to check a terminal default.

## Finish
- Leave windows the user opened as they were, with no dialog open.
