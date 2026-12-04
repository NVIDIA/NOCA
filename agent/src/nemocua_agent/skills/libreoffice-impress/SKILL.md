---
name: libreoffice-impress
description: >-
  Changing an open LibreOffice Impress presentation: slide backgrounds, orientation and size,
  speaker notes, titles and text formatting (font, size, colour, bold, underline), bullets, layouts,
  inserting tables and images, moving or resizing objects, and saving .pptx files. Use for any step
  that edits slides.
kind: execution
profiles: [computer_use, terminal_use]
apps: [LibreOffice Impress, Impress, presentation, slides, slide]
---
## Do
- Work in the open presentation, in Impress, through its menus. Change only the slides, objects and
  properties the request names; never change the file from outside Impress while it is open.
- Go to a slide by clicking it in the Slides pane; check its number there.
- Text: double-click into the one text box (cursor blinking) before selecting its text with
  Edit > Select All. With no box in edit mode, Select All selects every object on the slide.
- Character formatting: Format > Character sets font, size, colour, bold (Font > Style) and
  underline (Font Effects) to explicit values. The Bold/Underline buttons toggle: look at their state
  first, and never press them again when redoing or checking a step.
- Colours: hover a palette swatch to read its name and pick the one whose name is exactly the colour
  requested; neighbouring swatches and "Light/Dark" tints look alike. To match an existing colour,
  read its hex value (Custom Color) and enter that hex.
- Slide background: Slide > Slide Properties > Background, in Normal view. Impress then asks whether
  to apply it to all slides: Yes for every slide, No for this one. The sidebar's Area/Fill colours
  the selected object, not the slide.
- Orientation and size: Slide > Slide Properties > Slide tab. Check that width and height swapped and
  the slide changed shape.
- Speaker notes: View > Notes, click the notes box under the slide, type, then View > Normal.
- New bullet: click at the end of the last bullet, Enter. Type only text the user gave.
- Blank slides: Slide > Layout > Blank Slide; no "Click to add" placeholder should remain.
- Image: Insert > Image, once. Select the picture itself (its own handles), then Format > Position
  and Size. Check whether an image is already there before inserting again.
- Position: Format > Position and Size. For "bottom of the slide", Y + height = slide height (Slide
  Properties shows it). Click into a dialog field before typing a value.

## Verification
- After each change, read every text box you touched: its words must be exactly as before apart from
  the requested change.
- Confirm each property in the dialog that shows it (Format > Character, Slide Properties) instead
  of by eye; reopen to check, do not re-apply. Check the Slides pane for slides you did not mean to
  change.

## Finish
- Press Esc to close any menu, dropdown or text edit, click an empty part of the slide, then File >
  Save and choose "Use PowerPoint Format!". The save worked when the modified mark in the status bar
  clears. Leave the presentation open in Normal view with no dialog open.
