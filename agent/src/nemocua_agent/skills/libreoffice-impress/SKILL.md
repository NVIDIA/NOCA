---
name: libreoffice-impress
description: >-
  Changing an open LibreOffice Impress presentation: slide backgrounds, orientation, speaker notes,
  titles and text formatting (font, size, colour, bold, underline), bullets, inserting tables and
  images, moving or resizing objects, and saving .pptx files. Use for any step that edits slides.
kind: execution
profiles: [computer_use, terminal_use]
---
## Do
- Work in the open presentation, in Impress. Change only the slides and objects the request names.
- Go to a slide by clicking it in the Slides pane on the left; check its number there.
- Background: Slide > Slide Properties > Background > Color, pick the colour, OK. Impress then asks
  whether to apply it to all slides: Yes for every slide, No for the current slide only.
- Orientation: Slide > Slide Properties > Slide tab > Orientation (Portrait or Landscape).
- Speaker notes: View > Notes, click the notes box under the slide, type, then View > Normal.
- Text formatting: click into the text box, Ctrl+A selects its text (or select part of it), then
  Format > Character for font, size, colour, bold and underline. Format each box the request covers;
  editing the master slide only changes boxes that still follow it.
- Title: click the title placeholder ("Click to add Title") and type.
- Bullets: click at the end of the last bullet, Enter, type the new line.
- Table: Insert > Table, set columns and rows.
- Position and size: select the object, Format > Position and Size (F4). For "bottom of the slide",
  set Y so that Y + height equals the slide height (Slide > Slide Properties shows it), or use
  Shape > Align Objects > Bottom with only that object selected. For an image that should cover the
  slide, set position 0, 0 and the slide's width and height.
- Press Esc to leave text editing before moving to another slide or saving.

## Verification
- Look at the slide again after each change and check the Slides pane for other slides you did not
  mean to change.
- After saving, read the file from a terminal without changing it, e.g. with python-pptx: list each
  slide's shapes, their text, font size/colour/bold, positions, background fill and notes text.

## Finish
- Save with Ctrl+S and choose "Use PowerPoint Format!" to keep .pptx. Leave the presentation open in
  Impress, in Normal view, with no dialog or text box in edit mode.
