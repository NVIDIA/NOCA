---
name: libreoffice-writer
description: >-
  Editing an open LibreOffice Writer document: selecting text, character and paragraph formatting,
  line spacing, indents and tab stops, inserting tables, images and page breaks at the cursor,
  converting text to a table, regular-expression find and replace, numbered lists and
  cross-references, colouring or formatting words by pattern, and saving .docx files. Use for any
  step that changes a text document.
kind: execution
profiles: [computer_use, terminal_use]
apps: [LibreOffice Writer, Writer]
---
## Do
- Work in the open document, in Writer, and change it in place. Change only what the request names;
  keep the user's existing text when only formatting is asked for.
- "At the cursor" means where the text cursor already is: do not click in the document first; use
  the menus so the cursor stays put.
- Selecting: a double-click selects a word, a triple-click a sentence, four clicks a paragraph. For
  several lines, click at the start and Shift+click at the end. Check the status bar count before
  formatting.
- Table at the cursor: Table > Insert Table, set columns and rows, Insert.
- Text to table: select the lines, Table > Convert > Text to Table, choose the separator the text
  uses (Tabs, Semicolons, Paragraph, or Other with any character).
- Image at the cursor: Insert > Image, choose the file.
- Page break: Insert > More Breaks > Manual Break > Page break where the new page should start.
- Line spacing and indents: select the paragraphs, Format > Paragraph > Indents & Spacing.
- Tab stops: select every paragraph concerned, Format > Paragraph > Tabs, add a position and type
  (Left, Right, Centre), then put a tab character between the parts of each line.
- Many lines at once: Edit > Find & Replace with Regular expressions (`^`, `$`, groups and `$1`,
  `\t` inserts a tab). Find All selects every match; close the dialog, then Format > Character.
  Word start `\<` and end `\>` work in Writer.
- Numbered lists number themselves: put the cursor at the end of the last entry and press Enter; do
  not type the number. A reference to a numbered item: Insert > Cross-reference.
- New entries in a list (references, items): copy an existing entry's style (paragraph style,
  punctuation, italics, order, line breaks; View > Formatting Marks shows them).
- Data from Calc: copy the exact cell range from Calc and paste it into Writer; it becomes a table.
  AutoCorrect may capitalise or change pasted or typed text: undo the correction straight away when
  text must match its source.

## Verification
- Look at the result on the page; for spacing and tabs reopen Format > Paragraph and read the values;
  for tables check rows × columns and the first and last cells.
- After saving, read the file from a terminal without changing it, e.g. with python-docx:
  paragraphs, their line spacing and tab stops, tables (rows × columns and cell text), run colours.

## Finish
- File > Save, and choose "Use Word 2007-365!" to keep .docx. Leave the document open in Writer
  with no dialog open.
