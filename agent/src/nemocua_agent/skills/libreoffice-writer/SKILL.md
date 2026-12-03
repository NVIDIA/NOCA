---
name: libreoffice-writer
description: >-
  Editing an open LibreOffice Writer document: line spacing, indents and tab stops, inserting tables,
  images and page breaks at the cursor, converting text to a table, colouring or formatting words by
  pattern, adding entries that match existing ones, and saving .docx files. Use for any step that
  changes a text document.
kind: execution
profiles: [computer_use, terminal_use]
---
## Do
- Work in the open document, in Writer. Change only the text the request names.
- "At the cursor" means where the text cursor already is: do not click in the document first. Use the
  menu or keyboard so the cursor stays put.
- Table at the cursor: Table > Insert Table (Ctrl+F12), set columns and rows, Insert.
- Text to table: select the lines, Table > Convert > Text to Table, choose the separator the text
  uses (Tabs, Semicolons, Paragraph, or Other with any character).
- Image at the cursor: Insert > Image, choose the file.
- Page break: Insert > Page Break (Ctrl+Enter) at the point where the new page should start.
- Line spacing: select the paragraphs, Format > Paragraph > Indents & Spacing > Line spacing.
- Tab stops: Format > Paragraph > Tabs, add a position and its type (Left, Right, Centre), then put a
  Tab character between the parts of the line.
- Words matching a pattern: Edit > Find & Replace, tick Regular expressions, Find All (selects every
  match), close the dialog, then Format > Character. Regex word start `\<` and end `\>` work in Writer.
- New entries in a list (references, items): copy the style of an existing entry (same paragraph
  style, punctuation, italics, order).

## Verification
- Look at the result on the page; for spacing and tabs open Format > Paragraph again and read the
  values.
- After saving, read the file from a terminal without changing it, e.g. with python-docx: paragraphs,
  their line spacing and tab stops, tables (rows × columns and cell text), run colours.

## Finish
- Save with Ctrl+S and choose "Use Word 2007-365!" to keep .docx. Leave the document open in Writer
  with no dialog open.
