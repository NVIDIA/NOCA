---
name: libreoffice-calc
description: >-
  Working in an open LibreOffice Calc spreadsheet: reading its layout, addressing cells and ranges,
  writing formulas and filling them, working across sheets, keeping everything outside the target
  unchanged, and saving .xlsx/.ods files and checking them. Use for any step that changes a
  spreadsheet.
kind: execution
profiles: [computer_use, terminal_use]
apps: [LibreOffice Calc, Calc, spreadsheet, workbook]
---
## Reading the sheet
- Before writing anything, read the layout: which row holds the headers, which column holds which
  field, where the data starts and ends, and which sheets exist. Tables often do not start at
  column A, and blank columns or rows shift addresses.
- Get a cell's address from the Name Box (left of the formula bar) after clicking it, not by
  counting rows or columns on screen.
- The Name Box only takes typed input when it has focus (its text is highlighted). If typed text
  lands in a cell instead, undo it at once.

## Changing cells
- Work in the open workbook, in Calc. Change only the cells the request names; leave every other
  cell, sheet, format and header as it was, even when it looks wrong or empty. Undo a mistake
  (Edit > Undo) rather than overwriting around it.
- A column of results is one formula written for the first row and filled down to the last data
  row, not values typed row by row. Typing row by row skips and shifts rows.
- Prefer formulas that keep results live, and reference cells instead of retyping their contents,
  unless the request asks for fixed values.
- Dates and times are numbers formatted for display (a time is a fraction of a day); what a cell
  shows is not necessarily what it holds. Check the formula bar and the cell format.
- Dialogs that create output (new sheets, tables, charts) can place it somewhere other than where
  the request wants; check where it went and move or redo it there.

## Verification
- Click the first, a middle and the last cell you changed and read the formula bar: right
  formula, right references, nothing beyond the last data row, no error values.
- Check the sheet tabs (names and order) and that cells outside the target, headers included,
  still hold exactly their original content with no stray characters.
- After saving, read the file back from a terminal without changing it, e.g.
  `python3 -c "import openpyxl; wb=openpyxl.load_workbook('FILE'); print(wb.sheetnames); ws=wb.active; print([[c.value for c in r] for r in ws.iter_rows(max_row=8)])"`.

## Finish
- File > Save; for an .xlsx file choose "Use Excel 2007-365!" to keep the format. Leave the
  workbook open in Calc with no dialog open.
- If the application cannot do what is asked, say so plainly; do not produce a substitute that
  only looks like the result.
