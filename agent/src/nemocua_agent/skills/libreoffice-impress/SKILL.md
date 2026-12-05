---
name: libreoffice-impress
description: >-
  Working in an open LibreOffice Impress presentation: how selection, text editing, views,
  formatting and slide-level versus object-level settings behave, changing only what was asked,
  and saving .pptx/.odp files and checking them. Use for any step that edits slides.
kind: execution
profiles: [computer_use, terminal_use]
apps: [LibreOffice Impress, Impress, presentation, slides, slide]
---
## How Impress behaves
- Selection has two levels. With a text box in edit mode (cursor blinking inside it), selection
  and formatting apply to its text. With no box in edit mode, Select All selects every object on
  the slide and formatting goes to all of them.
- Some settings belong to the slide as a whole, others to the selected object. The sidebar and
  the Format menu act on whatever is selected; check which one a request is about.
- Views change what you edit: Normal edits slides, Notes the notes page, Master the master slide.
  Return to Normal view when done.
- Bold, italic, underline and similar buttons toggle: pressing one again undoes it. Look at the
  current state before acting, set values explicitly in the Format menu dialogs, and do not
  re-apply formatting when redoing or checking an earlier step.
- Palette swatches next to each other look alike; hover to read a swatch's name and pick by name.
  Dialogs show exact values (colour codes, sizes, positions) when they matter.

## Working safely
- Work in the open presentation, in Impress, through its menus. Never change the file from
  outside while Impress has it open.
- Change only the slides, objects and properties the request names. Type only text the user gave.
- Before inserting or adding something again after a failed step, check whether it is already
  there.
- Click into a dialog or sidebar field before typing a value; with an object selected and no
  field focused, typing goes into the object.

## Verification
- After each change, read every text box you touched: its words must be exactly as before apart
  from the requested change.
- Confirm properties in the dialog that shows them instead of by eye; reopen to check, do not
  re-apply. Check the Slides pane for slides you did not mean to change.

## Finish
- Press Esc to leave menus and text editing, then File > Save; for a .pptx file choose "Use
  PowerPoint Format!". The save worked when the document-modified mark in the status bar clears.
  Leave the presentation open in Normal view with no dialog open.
- If the application cannot do what is asked, say so plainly; do not produce a substitute that
  only looks like the result.
