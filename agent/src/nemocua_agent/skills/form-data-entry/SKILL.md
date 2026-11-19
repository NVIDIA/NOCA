---
name: form-data-entry
description: >-
  Filling in and submitting web or desktop forms from documents and instructions:
  applications, registrations, research-output or grant submissions, visa or HR forms,
  checkout and booking forms, including choosing seats on seat maps. Covers tracing every field to a source, reading guideline
  documents (including their screenshots), checking suspicious values, asking the user for
  missing or doubtful information in one batch, reviewing, then submitting. Filling in a form
  includes submitting it unless the user says to leave it for their review.
kind: execution
profiles: [computer_use, browser_use, terminal_use]
---
Forms reward precision. Each field should hold a value you can point to in a source or in
the user's answer. Guesses, memory and silent fixes are what make submissions wrong.
Copy values exactly as the source has them (case, spacing, punctuation, full paths and
identifiers); a value is either copied, derived with a stated rule, or asked for.

## Before filling
- Read every instruction document fully, including embedded images: in a .docx, `unzip -l f.docx`
  lists `word/media/*`. Extract them and view each one. Screenshots in a guide often show the
  exact option to pick, an example value format, or a field the text does not mention.
- Build a field table: field → value → source (document and location, web page, user
  message) → status (sourced / derived / missing / doubtful).
- Get facts from the primary source, not memory: author lists and each author's affiliation
  from the paper itself (first-page affiliation block and footnotes), event dates from the
  venue's page, amounts from the certificate or offer letter. When a rule depends on a
  person's status ("staff", "student", "member as of year X"), find that status for every person
  it could apply to, not only the user.

## Sanity checks (on every value before typing)
- Email: a real top-level domain that matches the organisation's domain used elsewhere in
  the documents (a doubled or truncated domain is a typo). Phone: digit count and country
  format. Names: same spelling across documents.
- Dates: day/month order the form expects, start before end, within stated windows, not in
  the past where that matters. Durations agree with start/end dates.
- Money: totals equal the sum of the items; amounts within caps; currency stated. Each row's
  unit price × quantity equals its subtotal. A rate, rating, percentage or discount that changes
  the amount and has no column of its own goes into the unit price, so the row adds up.
- Documents: names, numbers and dates agree across passport, letters and certificates, and
  documents are not expired. Funds cover the stated costs.
- A value that fails a check is "doubtful". Do not silently correct it and do not silently
  copy it. Put it in the question to the user with the value and the suspected fix.

## Asking the user
- Collect every missing, doubtful or conflicting item and ask once, before submitting,
  numbered, with what you found and what you propose for each.
- If the pre-submit review finds a blocker (insufficient funds, a missing or outdated
  document, an eligibility mismatch), ask the user how to resolve it; the user may have
  information you don't. Use the answer, re-check, and then complete the submission.
- Do the review and any questions before Submit, not after, then submit. Don't end with a
  filled but unsubmitted form unless the user asked you to stop before sending. Paying or
  placing an order the user did not ask for still needs their go-ahead.

## Filling
- Choose options by their exact label text (dropdowns, radio buttons, checkboxes). Use the
  form's own "+ Add row"/"+" controls for repeating entries such as authors or budget lines,
  one entry per row, in source order.
- Long text: respect character counters. If the source is longer than the limit, ask or
  summarise faithfully, and say which.
- Uploads: in the file dialog press Ctrl+L and type the full path. Confirm the file name
  appears next to the field afterwards.
- Multi-page forms: after each page, check that no field shows a validation message, then save.

## Seat maps (events, cinemas, flights, trains)
- Consecutive numbers are not necessarily neighbours: venues often number from the centre
  outward alternating sides, or odd on one side and even on the other, and aisles create gaps.
  Hover several seats in a row to learn the scheme; two seats are adjacent only if no seat or
  aisle lies between them on the map.
- Centrality is horizontal distance from the stage's centre line. Compare every section of a
  tier (and the price of the specific seats) before choosing; do not stop at the first fit.
- Before paying, list the planned seats per party, confirm adjacency on the map, and check the
  cart holds exactly those seats; resolve doubts before the purchase, not after.

## Verification
- Before submitting, compare every field on screen with the field table, including fields on
  other tabs or pages.
- After submitting, read the stored record back (confirmation page, list view, or the app's
  saved data) and compare it field by field with the table. Report any field filled from an
  assumption.
