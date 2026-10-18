---
name: latex-bibtex
description: >-
  Editing LaTeX documents and BibTeX bibliographies: adding entries to a .bib file, inserting or
  replacing citations (natbib \citet/\citep, biblatex \textcite/\parencite, plain \cite), writing
  paragraphs that cite papers, and compiling to PDF with pdflatex/bibtex/biber/latexmk in a
  terminal, VS Code LaTeX Workshop or Overleaf, then checking for undefined citations. Use with
  citation-checking when the entries must first be found or verified.
kind: execution
profiles: [terminal_use, computer_use]
---
## Before editing
- Read the preamble and existing citations so new ones match:
  `grep -n 'usepackage.*\(natbib\|biblatex\|cite\)\|bibliographystyle\|addbibresource' *.tex` and
  `grep -o '\\[a-zA-Z]*cite[a-z]*\*\?{[^}]*}' main.tex | sort | uniq -c`.
- List the existing keys: `grep -o '^@[a-zA-Z]*{[^,]*' refs.bib`. Reuse a key when the work is already there.

## Choosing the citation command
- natbib (`plainnat`, `abbrvnat`, author-year styles):
  - `\citet{k}` gives "Smith et al. (2019)". Use it only when the authors act in the sentence:
    "\citet{k} showed / proposed / introduced ...".
  - `\citep{k}` gives "(Smith et al., 2019)". Use it when the work is cited as support or as a
    source: put it at the end of the claim it supports, e.g. "... was later improved \citep{k}".
  - Several works in one place: `\citep{a,b}`.
- biblatex: `\textcite` (textual) / `\parencite` (parenthetical) / `\autocite`.
- Numeric styles (`\cite` only, IEEEtran, plain): use `\cite{k}` or `~\cite{k}`, as the document does.
- When replacing a descriptive phrase ("the X paper", "Smith's technique") with a citation, rewrite
  the sentence so it still reads well when compiled. Remove the phrase completely, so no nickname stays
  next to the citation. Read the result aloud in its compiled form.

## Editing .bib files
- Append entries; never reorder or reformat the user's existing ones. Keep keys unique and exactly
  as cited (case-sensitive).
- Use the entry from the source the user names, unchanged (see citation-checking). Otherwise use the
  published version: `@inproceedings{key, title, author, booktitle, year, pages}` or `@article{...}`.
- Protect capitals with braces: `title = {{GPU} Methods for ...}`. Escape `&` and `%`. Use
  `{\"o}` or UTF-8 consistently.
- After a scripted edit, check the braces balance and each entry parses:
  `python3 -c "import re,sys;s=open('refs.bib').read();print(s.count('{')==s.count('}'), len(re.findall(r'^@',s,re.M)))"`.

## Compiling
- Terminal: `latexmk -pdf main.tex`, or `pdflatex main && bibtex main && pdflatex main && pdflatex main`
  (`biber main` instead of bibtex for biblatex). Add `-interaction=nonstopmode` so errors do not hang.
- VS Code LaTeX Workshop: Ctrl+Alt+B builds; the log appears in the Problems/Output panel.
- Overleaf: Recompile (Ctrl+Enter); open "Logs and output files". Use the editor itself when the
  project lives there or the user has asked you not to use a terminal.
- If the user wants the PDF somewhere else, copy the built PDF there after a clean build.

## Pitfalls
- Editing a .tex/.bib in a terminal while an editor has it open with unsaved changes: the editor
  may overwrite your change. Save/close in the editor first, or make the edit in the editor.
- A new paragraph "after subsection X" goes after the last paragraph of X and before the next
  heading or `\noindent\textbf{...}` run-in heading.
- `\citet` with a numeric style prints "Author [n]". Check that it reads well.

## Verification
- `grep -nE "Citation .* undefined|There were undefined|Reference .* undefined" main.log` is empty,
  and `main.blg` has no "I didn't find a database entry".
- Every key used in the .tex exists in the .bib, and every newly added entry is cited where requested.
- Search the source for each phrase you were asked to replace: none remain.
- For each new citation, read the sentence and check the textual/parenthetical choice against the
  rules above. Check the compiled PDF text (`pdftotext main.pdf - | grep -n '\[?\]\|(?)'`) for "?" markers.
