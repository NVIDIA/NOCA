---
name: vs-code
description: >-
  Using Visual Studio Code: working in the open window, where its configuration lives, editing
  configuration files safely, editing code without side effects from editor automation, and
  checking the result. Use for any step in VS Code.
kind: execution
profiles: [computer_use, terminal_use]
apps: [VS Code, Visual Studio Code, VSCode]
---
## How VS Code behaves
- If VS Code is already open, work in that window. Launching it again from a terminal can open a
  second window and leave the first one as it was.
- User configuration lives in `~/.config/Code/User/` (settings.json, keybindings.json); a
  folder's own settings live in its `.vscode/` folder. Requests about "my" settings mean the user
  files.
- The Settings editor (File > Preferences > Settings) has a search box and shows each setting's
  key; the Command Palette (View > Command Palette) runs any command by name.
- The editor auto-closes brackets and quotes and auto-indents as you type. Typing structured text
  such as JSON key by key into it produces broken files. Change settings in the Settings editor,
  or write the whole file from a terminal with a short script that loads the JSON, changes the
  keys and dumps it, keeping existing keys.
- Repeating an editing action repeats its effect (another indent, another toggle). Check the
  current state before doing it again.

## Verification
- Parse configuration files after editing them (`python3 -m json.tool FILE`) and confirm the keys
  and values. Inspect edited source exactly from a terminal, e.g. `sed -n 'A,Bp' FILE | cat -A`
  shows tabs and spaces.

## Finish
- File > Save (no unsaved dot on the tab), same window, no Command Palette or dialog left open.
- If the application cannot do what is asked, say so plainly; do not produce a substitute that
  only looks like the result.
