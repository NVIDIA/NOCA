---
name: zotero
description: >-
  Working with the Zotero reference manager and its add-ons (Better BibTeX, ZotMoov, Zotero
  Integration for Obsidian): adding items by identifier or PDF, collections and tags, attaching
  or relinking PDFs (linked vs stored files), fixing missing files, renaming attachments, citation
  key formulas, exporting .bib files, and reading the Zotero database safely. Use for
  bibliography and paper-library management.
kind: execution
profiles: [computer_use, terminal_use]
---
## Where things are
- The data directory holds `zotero.sqlite` and `storage/`. Default `~/Zotero`. For the snap package
  it is `~/snap/zotero-snap/common/Zotero`. The authoritative value is `extensions.zotero.dataDir` in
  the profile's `prefs.js` (`find ~ -name prefs.js -path '*zotero*'`). Settings > Advanced > Files
  and Folders also shows it.
- Launch Zotero the way the system does (`/snap/bin/zotero-snap` or `snap run zotero-snap` for the snap,
  the desktop launcher otherwise). Running the binary inside `/snap/zotero-snap/<rev>/` directly
  skips the snap environment and opens an empty library in `~/Zotero`. After a restart, check the
  window shows the expected library before going on.
- Add-ons: Tools > Plugins (Zotero 7+; "Add-ons" in 6): gear menu > Install Plugin From File (.xpi).

## Reading the database
- Zotero locks `zotero.sqlite` while running. To inspect it, copy it (with any `-journal`/`-wal`) to
  a temp folder and query the copy. Useful tables: `items`, `itemTypes`, `itemData`/`fields`/
  `itemDataValues` (title, date, ...), `itemAttachments` (`parentItemID`, `linkMode`, `path`,
  `contentType`), `collections`/`collectionItems`, `tags`/`itemTags`, `deletedItems` (trash).
- `linkMode`: 0 = stored file (path `storage:<name>` in `storage/<itemKey>/`), 1 = stored from URL,
  2 = linked file (absolute path, or `attachments:<rel>` relative to the base directory), 3 = link to URL.
- Prefer the GUI or plugins for changes. If a bulk change really needs SQL, quit Zotero first, back up
  the database, change it in one transaction, restart with the normal launcher and check in the GUI.

## Attachments and files
- Stored (imported) files are copied into Zotero's storage. Linked files stay where they are.
  "Use my PDFs in folder X" or "an external attachments folder" means linked files.
- Link a file: select the item > paperclip "Add Attachment" > "Link to File…" (wording varies by
  version). Dragging a file onto an item copies it by default.
- Missing file (greyed attachment / "File Not Found"): open it and choose Locate…, or relink from the
  item. With many files under one folder, set Settings > Advanced > Files and Folders > Linked
  Attachment Base Directory to that folder so paths become relative.
- A PDF without a `.pdf` extension is a broken file name, not a folder change. Many tools, and
  Zotero's reader, use the extension. Check with `file -b name` / the `%PDF` header and rename to
  `name.pdf`. Do this before linking, or relink after renaming.
- Renaming from metadata: right-click attachment > "Rename File from Parent Metadata"; the pattern is in
  Settings > General > File Renaming > Customize Filename Format. If renamed files look wrong, the
  template is broken; fix it first.
- ZotMoov moves/renames new attachments into a chosen folder (Settings > ZotMoov). For existing
  items: select > right-click > ZotMoov "Move Selected to Custom Directory".

## Items, collections, tags
- Add by identifier: magic-wand button > paste DOI, arXiv ID, ISBN or PMID (several, separated by
  spaces or new lines). For a PDF with no parent item: right-click > Retrieve Metadata for PDF, or Create
  Parent Item.
- Fetched metadata can differ from what the user wrote (arXiv title vs published title, preprint
  year vs conference year). Check every item against the user's list, and edit the fields to their
  values where they specify them (titles, years).
- New collection: right-click My Library > New Collection; select items and drag them in.
- Tags the user names should be on the Zotero items themselves (Tags pane or drag items onto a tag).
  They are exported as `keywords` and used by note templates.

## Better BibTeX (BBT)
- Key formula: Settings > Better BibTeX > Citation keys. Build the formula from the pattern the user describes (BBT docs list the available parts, e.g. `auth`, `year`, `shorttitle`).
- `shorttitle`/`veryshorttitle` skip function words ("a", "the", "do", "as", "on", ...). A title starting
  with one of them produces a key from a later word. Compare every generated key with the requested
  pattern. Pin individual keys by adding a line `Citation Key: <key>` to the item's Extra field.
- After changing the formula: select items > right-click > Better BibTeX > Refresh BibTeX Key.
- Export: right-click collection > Export Collection… > "Better BibTeX"; tick "Keep updated" for an
  auto-export. Re-export after metadata or key changes if not auto-updating.

## Verification
- In the GUI: each item shows the expected attachment icon (not greyed) and a couple open in the reader.
- On a database copy: every item has an attachment with the intended `linkMode` whose file exists
  and starts with `%PDF`. Collections hold the intended items, and the tags are present.
- File names on disk follow the requested pattern and all have the right extension.
- The exported .bib has one entry per item, with keys, titles, years and keywords as requested:
  `grep -o '^@[a-z]*{[^,]*' out.bib`.
