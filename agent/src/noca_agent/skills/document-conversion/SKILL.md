---
name: document-conversion
description: >-
  Converting documents between formats while keeping their structure and formatting: Markdown,
  HTML, RTF, ODT, PDF (text or scanned) and images of documents (screenshots, photos, scans) into
  editable Word/Writer .docx or .odt, with real headings, lists, tables and inline formatting (bold,
  italic, underline, strike, highlight, colour, fonts). Covers OCR with tesseract and LibreOffice
  headless conversion. Use whenever a file must be delivered as an editable document in another format.
kind: execution
profiles: [terminal_use, computer_use]
---
An editable document means text the reader can edit, with the source's structure. A picture of the
page, or text frames placed line by line, is not a conversion.

## What each route produces
- RTF, ODT, DOC, DOCX: `soffice --headless --convert-to docx:"MS Word 2007 XML" --outdir OUT in.rtf`
  keeps styles, lists, tables and inline formatting.
- HTML: `soffice --headless --infilter="HTML (StarWriter)" --convert-to docx:"MS Word 2007 XML" --outdir OUT in.html`.
  Without the infilter, HTML may open in Writer/Web and the export fails or loses styles. h1-h6
  become Heading 1-6, ul/ol become lists, table becomes a table, and b/i/u/s/span style colour/font are kept.
  Use `<b>/<i>`, not `<strong>/<em>`, which come in as character styles instead of bold and italic. A
  background colour (`<mark>`, `background-color`) comes in as character shading (`w:shd` in the .docx),
  not a highlight; for a real highlight set it afterwards with python-docx (`run.font.highlight_color =
  WD_COLOR_INDEX.YELLOW`) and check with `unzip -p out.docx word/document.xml | grep -c '<w:highlight'`.
- Markdown: Writer opens it as plain text (headings stay "# ..."). Convert it first:
  `pandoc -f gfm in.md -o out.docx`. If pandoc is missing,
  `python3 -m pip install --user markdown` and then
  `python3 -c "import markdown,sys;print(markdown.markdown(open(sys.argv[1]).read(),extensions=['tables','sane_lists']))" in.md > in.html`,
  then the HTML route. Strikethrough `~~x~~` needs `<del>`/`<s>`; check it survived.
- PDF with a text layer: LibreOffice opens PDFs in Draw, and the Writer PDF import also makes one text
  frame per line. Neither is editable flowing text. Instead extract the content (`pdftotext -layout`, or
  `python3 -c "import pdfplumber"` for words with font name/size, which identify headings and bold) and
  rebuild the document (see below). Underline, strike-through and highlight in a PDF are drawn lines
  and rectangles, not font properties: check pdfplumber's `page.lines`/`page.rects` under each word, or
  render the page and look. `pip install --user pdf2docx` (`from pdf2docx import parse;
  parse('in.pdf','out.docx')`) gives flowing text and tables. Its headings are usually not Heading
  styles, so check and fix them.
- Scanned PDF or image: OCR, then rebuild. `sudo apt-get install -y tesseract-ocr` if missing;
  `pdftoppm -r 300 -png in.pdf page` for scans; `tesseract page.png out --psm 3` (or `--psm 6` for a
  uniform block; `tsv` output gives positions to rebuild table columns).

## Rebuilding structure (PDF, images, or any route that lost it)
1. Look at the source (open the image or PDF and zoom in on screenshots), and write down: the title and heading
   levels, paragraphs, bullet vs numbered lists, tables (rows x columns, header row), and inline
   formatting: bold, italic, underline, strike-through, highlight, text colours, and the font kind
   (serif / sans / monospace, or the exact font if a text source names it).
2. Proofread the OCR text against the image: l/1/I, O/0, rn/m, lost bullets ("e", "«", "*"), dashes,
   quotes, ligatures, words split across lines, table cells merged into one line.
3. Build the document with python-docx (`pip install --user python-docx`): `doc.add_heading(t, level)`,
   `doc.add_paragraph(t, style='List Bullet' | 'List Number')`, `doc.add_table(rows, cols)` with cell
   text, runs with `.bold/.italic/.underline/.font.strike/.font.highlight_color/.font.color.rgb/.font.name`.
   Alternatively, write semantic HTML (h1-h3, ul/ol, table, b/i/u/s, span style="color:#hex;
   font-family:...") and use the HTML route, then add highlights with python-docx (see above).
4. If the user wants the document made with LibreOffice Writer, open the result in LibreOffice Writer and save it as
   Word 2007-365 .docx (Keep Current Format), or round-trip it headlessly with soffice. Then check
   that the formatting survived. If a Writer save turned highlights into shading, set Tools > Options >
   Load/Save > Microsoft Office > character highlighting "Export as: Highlighting" and save again.
5. Keep the full text. Do not summarise, and do not drop footers, captions or notes that are part of
   the document.

## Pitfalls
- Never deliver the source image inserted into a document as the "converted" file when editable text
  is wanted. If OCR is impossible, say so instead of reporting success.
- Typing a document in the GUI line by line is slow and error-prone; build it by script, then inspect
  it in Writer.
- Converting in place can overwrite the source. Write outputs to a new name or folder, and do not edit
  the source unless asked.

## Verification
Read the saved file back with python-docx:
- Headings: `[(p.style.name, p.text) for p in d.paragraphs if p.style.name.startswith('Heading')]`
  matches the source's heading levels.
- Lists use list styles or numbering (`p._p.pPr.numPr is not None` or style 'List ...'). Tables are real
  tables (`len(d.tables)` and each table's rows x cols match the source).
- Inline formatting: the runs that were bold/italic/strike/highlighted/coloured in the source are
  formatted the same way, and the fonts match. Bold and italic are direct run formatting, not
  character styles; a highlight is `w:highlight`, not shading (`w:shd`).
- There are no frames or images standing in for text: `unzip -p out.docx word/document.xml | grep -c 'w:txbxContent\|<w:drawing'`
  is 0 unless the source really had pictures.
- A word-level diff of the source text (or proofread OCR) against `docx` text shows nothing missing.
