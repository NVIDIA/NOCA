---
name: citation-checking
description: >-
  Finding, fetching and verifying bibliographic references: identifying exactly which work a paper,
  table or list refers to, getting BibTeX or metadata from authoritative sources (publisher DOI,
  Crossref, DBLP, ACL Anthology, arXiv, Semantic Scholar, OpenAlex), finding a paper's published
  venue, finding papers that cite a work, and checking a reference list for fabricated entries,
  truncated titles or incomplete author lists. Use for literature reviews, bibliography building,
  reviewing reports or papers, and before writing any citation into a document.
kind: execution
profiles: [terminal_use, computer_use, browser_use]
---
A citation is a factual claim. Identify the work from the source you were pointed at, get the record
from an authoritative database, and compare text by script, not by eye.

## Identifying the right work
- When asked for "the papers in Table N / Section X of paper P", open P and follow its citation
  markers (e.g. "[23]", "Lee et al., 2021") to P's own reference list. Use those works even when
  a method name brings a different, more famous paper to mind.
- When the user supplies a list (reading list, spreadsheet, email), it decides which work is meant
  and the title they use. If fetched metadata differs (different title, year or venue), keep the
  user's wording where they gave one, and mention the difference.
- Two works with the same authors and year (e.g. two "Chen et al. 2018" papers) are different works:
  check the title and topic of each before assigning keys.
- "Most recent papers citing X": sort by publication date, not by relevance or citation count.
  Semantic Scholar API:
  `https://api.semanticscholar.org/graph/v1/paper/arXiv:<id>/citations?fields=title,publicationDate,year,externalIds&limit=1000`
  then sort by `publicationDate` (missing dates go last; tell the user about ties).

## Getting records and BibTeX (use the source the user names)
- DOI: `wget -qO- --header="Accept: application/x-bibtex" https://doi.org/<doi>`
- Crossref search: `https://api.crossref.org/works?query.bibliographic=<title>&rows=3`
- DBLP: `https://dblp.org/search/publ/api?q=<title>&format=json`, then `https://dblp.org/rec/<key>.bib`
- ACL Anthology: `https://aclanthology.org/<anthology-id>.bib`
- arXiv: API `http://export.arxiv.org/api/query?id_list=<id>`; BibTeX `https://arxiv.org/bibtex/<id>`
- Semantic Scholar: `.../graph/v1/paper/<id>?fields=title,authors,venue,year,publicationVenue,externalIds,citationStyles`
  (`citationStyles.bibtex` is the BibTeX shown by the site's Cite button). Ids can be `arXiv:<id>`,
  `DOI:<doi>`, `CorpusId:<n>` or the 40-hex paper id. Unauthenticated calls hit HTTP 429; sleep and retry.
- If `curl` is missing, use `wget -qO-` or `python3 -c "import urllib.request; ..."`.
- If the user names a source ("Semantic Scholar BibTeX", "from DBLP"), take the entry from that
  source unchanged, including its key and url field, unless they ask you to edit it.

## Published venue vs preprint
- Many arXiv papers were later published. Before writing a venue, check DBLP, ACL Anthology,
  Semantic Scholar `venue`/`publicationVenue`, or the arXiv "Comments"/"Journal-ref" fields
  ("Accepted at ..."). The PDF you have may be the arXiv version even when a published one exists.
- Prefer the published entry (`@inproceedings`/`@article` with booktitle/journal and that year).
  Use `@misc`/`@article{journal={arXiv preprint arXiv:...}}` only when no published version exists.

## Checking a reference list (reviews, audits)
1. Extract the references: `pdftotext -layout report.pdf -`. Join wrapped lines and undo
   line-end hyphenation ("Multi-\nLingual" -> "Multi-Lingual"; "Recur-\nrent" -> "Recurrent").
2. Split each entry into authors, title, venue, year (quoted title, or text between authors and venue).
3. Look up each entry (DOI first, then exact-title search in two databases). An entry is
   **not real** if no database has a matching title and authors, or if the DOI/ID points to a
   different paper.
4. Compare by script and print the diffs:
   - Title: casefold, unify quotes/dashes, drop punctuation and LaTeX braces, then compare token
     sequences. Missing words, a dropped subtitle or a truncated tail means **incomplete title**.
   - Authors: compare the count and the surnames in order. Fewer authors than the record (without
     an "et al." the style allows) means **incomplete author list**. Also flag misspelt or swapped names.
   - Year and venue: flag mismatches separately.
5. Report each issue with the reference number, what the record says and what the document says.
   "Looks the same" is not evidence; the printed diff is.

## Verification
- Every cited work comes from the source the request names (paper's own reference list, user's list).
- Every BibTeX entry came from an authoritative record, with the published venue when one exists.
- For audits: a script printed title/author diffs for every reference, and each reported issue is
  backed by those lines. References with no differences are listed as checked.
