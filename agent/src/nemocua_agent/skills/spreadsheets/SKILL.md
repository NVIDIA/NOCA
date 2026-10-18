---
name: spreadsheets
description: >-
  Editing spreadsheet models in LibreOffice Calc and WPS Spreadsheets (.xlsx/.ods): rolling a
  workbook forward from a previous period's template, repairing formulas, links to other workbooks,
  named ranges, pivot tables and charts (data ranges, series names, legends, titles), keeping number
  formats and table styling consistent, Basic macros with form buttons, and checking the saved file
  with openpyxl. Use for financial or planning models and any multi-sheet workbook change.
kind: execution
profiles: [computer_use, terminal_use]
---
## Working from a template or previous version
- Copy the previous file and change it; do not rebuild it. Keep the sheet names, layout, row order,
  number formats and styles.
- Keep each cell's kind. Where the template has a typed value (a date, rate or label), enter the new
  typed value. Where it has a formula, keep a formula with the same structure. Change a kind only when
  the request asks (e.g. "link the rates to the market workbook").
- Before saving, diff the new file against the template by script (see Verification) and explain every
  cell whose kind changed.
- Data types: numbers stored as text ("$1,200", "12%"), and dates stored as text, break SUM/SUMIF and
  charts. Convert them (Data > Text to Columns, or VALUE/DATEVALUE) and apply a number format instead.

## Formulas, links and names
- Calc external reference: `='file:///home/user/dir/Book.xlsx'#$Sheet1.B2`; manage with Edit > Links to
  External Files. In .xlsx it is saved as `[1]Sheet1!B2`. Copying the whole source sheet into the
  model (right-click tab > Move or Copy Sheet) is a self-contained alternative.
- Named ranges: Calc Sheet > Named Ranges and Expressions > Manage (Ctrl+F3); WPS Formulas > Name
  Manager. Inserting rows inside a named or summed range extends it. Adding rows below its end does not:
  update the names and the SUM ranges.
- Totals must cover every item row. Check that they are not stale pasted values: replace hard-coded
  outputs with formulas when the model should stay live.
- No error values may remain (#REF!, #VALUE!, #N/A, Err:502).

## Charts
- A chart title, its series names (legend entries), its data ranges and its categories are separate
  settings. When rows or meanings change, update all four.
  - Calc: double-click the chart > right-click > Data Ranges > Data Series tab (Name, Y-values,
    Categories). Insert > Titles / Legend while in chart edit mode.
  - WPS: select chart > Chart Tools > Select Data (legend entries/series and axis labels); click a
    title to edit it.
- A series name linked to a header cell changes when that cell changes. A typed series name must be
  edited in the chart. Charts based on named ranges follow the names.
- Pivot tables: update the source range (Calc: right-click > Properties/Edit Layout > Source; WPS:
  Analyze > Change Data Source), then Refresh.

## Formatting conventions
- Extend formats to new rows with Clone Formatting / Format Painter from an existing row (borders,
  number format, alignment, fill), so the new rows look like their neighbours.
- Currency, percentage and count columns keep their own number formats (Format > Cells > Numbers).
  Total rows stay visually distinct (bold/fill/border) like the template.

## Macros and form buttons (Calc)
- Tools > Macros > Edit Macros. Put the module in the document's own Standard library so it travels
  with the file. Save as .ods (or .xlsm); a plain .xlsx drops macros.
- View > Toolbars > Form Controls > Push Button. In Design Mode, right-click > Control Properties:
  set the Label, then Events > Execute action > Macro. Leave Design Mode to test the button.

## Saving
- Calc: Ctrl+S, then "Use Excel 2007-365!" to keep .xlsx. WPS: Ctrl+S keeps the current format.
  Save under the requested name and folder; do not leave the original changed if a new file was asked for.

## Verification
Check a copy of the saved file:
- Formula/value diff against the template:
  `python3 - <<'E'` with `openpyxl.load_workbook(new)` and `(old)`: for each sheet and cell print the
  changes in value and changes of kind (`str(v).startswith('=')`). Load `data_only=True` to read the cached results.
- Totals and key outputs: cached values equal an independent recomputation from the inputs.
- Charts: `ws._charts` in openpyxl, or `unzip -p f.xlsx xl/charts/chart1.xml`. Check each series
  `tx` (name), `cat` and `val` references cover the new rows, and that titles and legend names
  describe the new content.
- Defined names: `wb.defined_names` point to the intended ranges. No external link remains to a file the
  request said to replace.
