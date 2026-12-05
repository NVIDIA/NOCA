---
name: libreoffice-writer
description: >-
  Working in an open LibreOffice Writer document: how the cursor, selection, paragraph and
  character formatting, lists and AutoCorrect behave, editing in place without changing
  unrelated text, and saving .docx/.odt files and checking them. Use for any step that changes a
  text document.
kind: execution
profiles: [computer_use, terminal_use]
apps: [LibreOffice Writer, Writer]
---
## How Writer behaves
- The text cursor marks where inserted content goes. Clicking in the document moves it; menus and
  dialogs do not.
- Selection granularity: a double-click selects a word, a triple-click a sentence, four clicks a
  paragraph. For a span of lines, click at its start and Shift+click at its end. The status bar
  shows how much is selected.
- Paragraph formatting (alignment, spacing, indents, tabs) applies to every paragraph that is
  selected or contains the cursor; character formatting applies to the selected text only.
- Lists number and bullet themselves; typing the numbers or bullet characters by hand makes plain
  text that looks like a list.
- AutoCorrect may change what you type or paste (capital letters, quotes, dashes). Undo a
  correction straight away when text must stay exactly as given.
- Formatting marks (View > Formatting Marks) show paragraph ends, line breaks and tabs.

## Working safely
- Work in the open document, in Writer, and change it in place. Change only what the request
  names; keep the user's text when only formatting is asked for. Never write a new file or a
  summary instead of editing the document.
- New content that joins existing entries follows their style: paragraph style, punctuation,
  italics, order and line breaks.

## Verification
- Look at the result on the page and reopen the dialog that shows a value (Format > Paragraph,
  Format > Character) to read it.
- After saving, read the file from a terminal without changing it, e.g. with python-docx:
  paragraphs and their styles, alignment, spacing and tab stops, tables and their cells, run fonts
  and colours.

## Finish
- File > Save; for a .docx file choose "Use Word 2007-365!" to keep the format. Leave the document
  open in Writer with no dialog open.
- If the application cannot do what is asked, say so plainly; do not produce a substitute that
  only looks like the result.
