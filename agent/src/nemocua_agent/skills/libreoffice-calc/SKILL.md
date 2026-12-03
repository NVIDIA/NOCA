---
name: libreoffice-calc
description: >-
  Working in an open LibreOffice Calc spreadsheet: filling columns with formulas, lookups and
  totals, time and date arithmetic, new sheets, pivot tables, charts, hiding rows, exporting a sheet
  to CSV, and saving .xlsx files. Use for any step that changes a spreadsheet's cells, sheets or
  charts.
kind: execution
profiles: [computer_use, terminal_use]
---
## Do
- Work in the open workbook, in Calc. Change only the cells the request names; leave every other
  cell, sheet and format as it was. Undo a mistake with Ctrl+Z instead of overwriting around it.
- Read the layout first: which row holds the headers, which columns hold which fields, where the
  data ends. Name cells by their address (column letter and row) before writing anything.
- Select ranges by typing them in the Name Box (left of the formula bar), e.g. `D2:D40`, then Enter.
- Fill a column with one formula: type it in the first cell, select that cell down to the last data
  row in the Name Box, press Ctrl+D. Do not type cells one by one.
- Keep results live: enter formulas (`=SUM(...)`, `=VLOOKUP(...)`, `=B2*C2`), not computed numbers,
  unless the request asks for values. A total's range must cover every item row and nothing else.
- Dates and times are numbers (a time is a fraction of a day): check a cell's type before doing
  arithmetic with it, and convert units explicitly.
- Several rows at once: Ctrl+click their row headers, then right-click > Hide Rows (or Delete Rows).
- New sheet: Sheet > Insert Sheet, set its name exactly as requested and its position.
- Pivot table: select the data with its header row, Insert > Pivot Table > Current selection. Drag
  fields to Row Fields / Column Fields / Data Fields (Sum is the default). Under Source and Destination
  choose the destination (a new sheet, or a named sheet's A1). One pivot table per dialog.
- Chart: select the data with headers, Insert > Chart, pick the type (Column > Normal is a clustered
  column chart), confirm the ranges (series in columns, first row as label), set titles.
- CSV export of the current sheet: File > Save a Copy, type "Text CSV (.csv)", same folder and same
  base name as the workbook unless told otherwise, keep the default options.

## Verification
- Click a few result cells and read the formula bar: right cells, right ranges, no error values.
- Add up one total by hand from the numbers you can see and compare.
- After saving, read the file back from a terminal without changing it, e.g.
  `python3 -c "import openpyxl; ws=openpyxl.load_workbook('FILE').active; print([[c.value for c in r] for r in ws.iter_rows(max_row=8)])"`.

## Finish
- Save with Ctrl+S and choose "Use Excel 2007-365!" to keep .xlsx. Leave the workbook open in Calc
  with no dialog open.
