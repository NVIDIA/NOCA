---
name: thunderbird
description: >-
  Using Mozilla Thunderbird: working in the open window, how accounts, folders and message flags
  behave, where Thunderbird keeps its data, and checking the result. Use for any step in
  Thunderbird.
kind: execution
profiles: [computer_use, terminal_use]
apps: [Thunderbird]
---
## How Thunderbird behaves
- Mail is organised by account (each mail account, plus Local Folders), each with its own folders
  and settings. Make sure an action targets the account and folder the request means.
- Message flags (starred, read, tags) toggle: applying one again removes it. Look at the message
  list columns before and after acting, and act on a multi-message selection once.
- The menu bar (or the ≡ menu) reaches every feature.
- Thunderbird keeps its data in its profile folder (under ~/.thunderbird/): mail in mbox files
  under `Mail/` and `ImapMail/`, settings in prefs.js. Thunderbird rewrites these while running.

## Working safely
- Work in the open Thunderbird window. Change only the messages, folders and settings the request
  names.

## Verification
- Look at the folder pane and message list to confirm the folders and flags; reopen a settings
  dialog to confirm a setting.

## Finish
- Leave Thunderbird open with no dialog open, unless a compose window is the result.
- If the application cannot do what is asked, say so plainly; do not produce a substitute that
  only looks like the result.
