---
name: libreoffice-calc
description: >-
  Working in an open LibreOffice Calc spreadsheet: filling columns with formulas, lookups and
  totals, time and date arithmetic, new sheets, pivot tables, charts, conditional formatting,
  validity lists, number formats, freezing, transposing, hiding rows, exporting a sheet to CSV, and
  saving .xlsx files. Use for any step that changes a spreadsheet's cells, sheets or charts.
kind: execution
profiles: [computer_use, terminal_use]
apps: [LibreOffice Calc, Calc, spreadsheet, workbook]
---
## Do
- Work in the open workbook, in Calc. Change only the cells the request names; leave every other
  cell, sheet and format as it was. Undo a mistake (Edit > Undo) instead of overwriting around it.
- Read the layout first: header row, which column holds which field, where the data ends. Tables
  need not start at column A: click a header cell and read its address in the Name Box (left of the
  formula bar) instead of counting columns on screen.
- Select a range by clicking into the Name Box (its text highlights), typing the range, Enter. If
  the range text appears in a cell instead, undo it.
- A whole column of results is one formula: write it in the first data cell, select that cell down
  to the last data row, Sheet > Fill Cells > Fill Down. Never type values row by row. Text that
  repeats header or label words references those cells (`$A$1&" "&B2`) instead of retyping them.
- Keep results live: formulas (`=SUM(...)`, `=VLOOKUP(...)`), not computed numbers, unless values
  are asked for. Dates and times are numbers (a time is a fraction of a day); convert units explicitly.
- New sheet: Sheet > Insert Sheet, with the exact name and position requested.
- Pivot table: select the data with its header row, Insert > Pivot Table > Current selection, drag
  fields to Row / Column / Data Fields. Under Source and Destination choose Destination > Selection
  and type the target sheet's cell (`$SheetName.$A$1`); create and name that sheet first. "New sheet"
  makes an extra auto-named sheet instead.
- Chart: select only the requested category and value cells with headers (Ctrl+click for separate
  ranges), Insert > Chart, pick the type, set "Data series in rows" or "in columns" to match the data,
  check the categories range, set titles.
- Rules that depend on values (highlight, colour): Format > Conditional > Condition, "Formula is",
  with a formula written for the top-left cell of the selection. One rule covers the range.
- Dropdown list: Data > Validity > Allow: List, one entry per line.
- Freeze: click the cell just below and right of the block to keep visible, View > Freeze Cells >
  Freeze Rows and Columns.
- Transpose: copy the source, click the destination's top-left cell, Edit > Paste Special > Paste
  Special, tick Transpose.
- Rows chosen by content: Edit > Find & Replace, Find All selects every match; close the dialog, then
  Format > Rows > Hide (or Delete Rows). Blank cells in a selection: regular expression `^$` with
  "Current selection only"; Find All, type a formula, Alt+Enter fills every selected cell.
- Display without changing values: Format > Cells > Numbers > Format code (each trailing comma after
  the digits divides the display by 1000; text in quotes). Decimal and thousands separators follow
  the cell's Language or the locale (Tools > Options > Language Settings).
- CSV export of the current sheet: File > Save a Copy, type "Text CSV (.csv)", same folder and base
  name as the workbook unless told otherwise, default options.
- New workbook: keep the default sheet name and plain layout unless the request says otherwise. One
  value per cell; delimited text goes through Data > Text to Columns.

## Verification
- Click the first, a middle and the last result cell and read the formula bar: right formula, right
  range, filled exactly to the last data row and no further, no error values.
- Check the sheet tabs (only the original sheets plus the requested ones, named as requested) and
  that cells outside the target, headers included, still hold their original text with no stray
  letters.
- After saving, read the file back from a terminal without changing it, e.g.
  `python3 -c "import openpyxl; wb=openpyxl.load_workbook('FILE'); print(wb.sheetnames); ws=wb.active; print([[c.value for c in r] for r in ws.iter_rows(max_row=8)])"`.

## Finish
- File > Save, and choose "Use Excel 2007-365!" to keep .xlsx. Leave the workbook open in Calc with
  no dialog open.
