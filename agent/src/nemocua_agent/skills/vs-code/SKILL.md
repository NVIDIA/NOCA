---
name: vs-code
description: >-
  Using Visual Studio Code: opening folders and files, user and workspace settings, settings.json
  and keybindings.json, extensions, explorer and search excludes, editing and indenting code, the
  integrated terminal. Use for any step in VS Code.
kind: execution
profiles: [computer_use, terminal_use]
apps: [VS Code, Visual Studio Code, VSCode]
---
## Do
- If VS Code is already open, work in that window: File > Open Folder, or `code -r DIR` from a
  terminal. Plain `code DIR` opens a second window and leaves the first unchanged.
- User settings live in `~/.config/Code/User/settings.json` (what "my settings" means); workspace
  settings in `.vscode/settings.json` of the open folder. Change them in the Settings UI (File >
  Preferences > Settings, search the setting) or through "Preferences: Open User Settings (JSON)".
- Never type JSON into the editor key by key: it auto-closes brackets and quotes and auto-indents,
  which corrupts the file. Use the Settings UI, or rewrite the file from a terminal with a short
  Python load / set / dump that keeps the existing keys.
- Exclude globs (`files.exclude`, `search.exclude`): `**/NAME` matches the file or folder itself;
  `**/NAME/**` matches only what is inside it.
- Shortcuts live in `~/.config/Code/User/keybindings.json` as a list of `{key, command, when}`. Add a
  new entry instead of re-binding a row in the Keyboard Shortcuts editor, which drops the command's
  default key. Find a command's id in that editor (right-click > Copy Command ID) and limit where the
  key works with `when`.
- Extensions: the Extensions view (search, Install) or `code --install-extension ID`.
- Indent selected lines with Edit > Indent Line / Outdent Line, one level per use, then check.

## Verification
- After editing settings or keybindings, parse the file from a terminal (`python3 -m json.tool FILE`)
  and confirm the key and value. After editing source, `sed -n 'A,Bp' FILE | cat -A` shows tabs,
  spaces and indentation exactly.

## Finish
- File > Save (no unsaved dot on the tab); same window, no Command Palette or dialog open.
