---
name: thunderbird
description: >-
  Using Mozilla Thunderbird: folders, message flags (star, read, tags), message filters, search,
  attachments, composing and replying, accounts and settings, and internal pages such as profiles
  and troubleshooting information. Use for any step in Thunderbird.
kind: execution
profiles: [computer_use, terminal_use]
apps: [Thunderbird]
---
## Do
- Work in the open Thunderbird window.
- Folders: right-click an account or Local Folders > New Folder.
- Flags: the star column and the Star toggle on and off; a second click removes it. For many
  messages, select them (Edit > Select > All in the folder), then Message > Mark > Starred (or As
  Read) once, and look at the column.
- Filters belong to an account: Tools > Message Filters, choose in "Filters for" the account whose
  Inbox they act on (not Local Folders unless that is the source), New, set the condition and the
  action (Move Message to a folder), keep it enabled. "Run Now" applies it to existing messages.
- Attachments: open the message, then the attachment's Save As; save to the requested folder.
- Internal pages (profiles, config editor, support) open as tabs from the menu: Help >
  Troubleshooting Information links to them. Launching Thunderbird from a terminal with a page
  argument does not open a tab in the running window.

## Verification
- Look at the folder pane and message list: the folder exists, flags show on every intended
  message, the filter is listed and enabled for the right account.
- Mail folders are mbox files under the profile's `Mail/` and `ImapMail/` folders (flags in
  `X-Mozilla-Status` headers); filters are in each account's `msgFilterRules.dat`.

## Finish
- Leave Thunderbird open with no dialog or compose window open, unless a compose window is the
  result.
