---
name: chrome
description: >-
  Using Google Chrome: Settings pages (privacy, cookies and site data, security, search engine,
  appearance, downloads), removing data a site stored, extensions (from the Web Store or a local
  folder), saving pages and PDFs, tabs, and doing a task on a website that is already open. Use for
  any step in Chrome.
kind: execution
profiles: [computer_use, terminal_use, browser_use]
apps: [Chrome, Google Chrome, browser]
---
## Do
- When a website is already open, do the task on that site with its own search box, menus,
  filters and sort controls. Do not switch to a search engine or another site, and do not answer
  from memory. To find the largest, smallest or most recent item in a list, use the page's sort
  control instead of comparing the rows you can see.
- Settings open by address; changes apply at once (no Save button). Privacy and security
  (chrome://settings/privacy) leads to: Third-party cookies (chrome://settings/cookies: cookie
  blocking and the "Do Not Track" request), Site settings (chrome://settings/content), On-device site
  data (chrome://settings/content/siteData: what sites may store and clearing it when all windows
  close), All sites (chrome://settings/content/all), Security, and Delete browsing data. Other
  areas: Search engine, Appearance, On startup, Downloads, Languages. Use the search box at the top
  of Settings, and check these pages, before deciding an option does not exist.
- Data one site stored: chrome://settings/content/all, search the site, delete its entries. Delete
  browsing data clears everything; set its time range to All time. Afterwards do not reload or visit
  that site: an open tab of it saves new cookies.
- Extension from a local folder: chrome://extensions, turn on Developer mode, Load unpacked, choose
  the folder that holds manifest.json. From the Web Store: the item's page, Add to Chrome, Add
  extension. Do not use command-line flags, edit profile files or kill Chrome.
- A PDF: open the PDF's own address and use the viewer's Download button (or download that address
  from a terminal); saving an HTML page with File > Save page as gives HTML, not PDF.
- Open a link in a new tab once, then read the tab strip and close any duplicate you made; leave the
  user's other tabs alone.

## Verification
- Reload the settings page and confirm the toggle shows the new state; check chrome://extensions
  lists an installed extension; check a downloaded file with `file`.
- For a website task, the active tab is on the opened site and its page and address show the
  filters, dates and sort you chose.

## Finish
- Leave the result in the active tab of the front Chrome window, with no dialog or menu open, and
  Chrome running.
- If no such option exists in these pages or the Settings search, say so plainly; do not fake it
  with URL parameters, flags or extensions.
