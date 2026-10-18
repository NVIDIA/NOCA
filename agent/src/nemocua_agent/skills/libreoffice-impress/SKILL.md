---
name: libreoffice-impress
description: >-
  Editing presentations in LibreOffice Impress so new or changed slides match the rest of the
  deck (fonts, colours, bullets, footers, slide numbers, citation links), handling lists and lines
  that carry their own labels, extending existing diagrams, and checking an exported PDF.
kind: execution
profiles: [computer_use, terminal_use]
---
## Matching an existing style
- "Make these slides match the deck" means every attribute the original slides carry: font,
  size, colour, bold/italic, underline, alignment, line spacing, bullet character, bullet font,
  colour and indent per level, box positions, footer and slide-number fields, and hyperlinks.
- Inventory them first: copy the file to /tmp and list each original slide's runs and paragraph
  properties with a script (python-pptx on a .pptx, or unzip the file and read the slide XML). Do the same for the new slides and compare
  the two lists side by side.
- Citations and references: if the originals link each citation to its source (and underline
  it), give new citations the same link and look. Select the text, press Ctrl+K, and enter the
  source's URL (for a paper, its arXiv/DOI page).
- Clone Formatting (paintbrush) copies paragraph and character formatting together and can undo
  bold or move a box. Prefer setting attributes explicitly.
- Slide numbers and footers take their look from the master. Edit them in View > Master Slide
  on the master the new slides use, not the one the old slides use.

## Lists and labels
- Text typed in Outline view or in a content placeholder gets bullets. When lines carry their
  own labels (A) to D), 1. 2. 3., Step 1), turn bullets off for those paragraphs: select them and
  toggle off Unordered List (sidebar Lists panel or Formatting toolbar), or use Format > Bullets
  and Numbering. Otherwise the slide and its PDF show "• A) ...".
- Bullet properties (character, font, colour, size) are separate from the text's. Set them in
  Format > Bullets and Numbering for the selected level only. Applying to "all levels" can
  replace sub-level bullets.

## Diagrams
- To add a row, branch or step to an existing diagram, duplicate a complete sibling (Edit >
  Duplicate, Shift+F3, or copy/paste the group). Then edit it and re-space the siblings with
  Shape > Align Objects / Distribute Selection.

## Verification
- After exporting a PDF, run `pdftotext -layout f.pdf -` and check that labelled lines start
  with their own label, with no stray bullet glyphs.
- Re-run the attribute inventory on the saved file. New slides should match the originals on
  every attribute in the list, including hyperlinks and underline.
