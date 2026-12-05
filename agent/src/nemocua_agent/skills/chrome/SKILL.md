---
name: chrome
description: >-
  Using Google Chrome: telling apart requests about the browser itself (its settings, history,
  data, tabs and extensions) from requests about a website, doing a task on the website that is
  already open, and leaving the result where the user will see it. Use for any step in Chrome.
kind: execution
profiles: [computer_use, terminal_use, browser_use]
apps: [Chrome, Google Chrome, browser]
---
## The browser or the website?
- Decide first which one the request is about. Chrome's own behaviour (its settings, appearance,
  history, saved data, tabs, downloads, extensions) belongs to the browser; content, accounts and
  searches belong to a website.
- Browser requests are done in Chrome itself, through its menu and its settings pages, not through
  the operating system's settings, a website's own pages, or by editing files.
- Website requests are done on the website the request means.

## Websites
- When a site is already open, the task is on that site: use its own search box, menus, filters
  and sort controls. Do not switch to a search engine or another site, and do not answer from
  memory.
- Lists on sites can be sorted and filtered; use those controls to find the largest, newest or
  cheapest item instead of comparing the rows you happen to see.
- A site's state lives in its page and address bar: after choosing filters, dates or sorting,
  the address and the page show them.
- Stop where the request stops: do not open further pages, items or results it did not ask for.

## Tabs
- Opening a link in a new tab adds one tab; check the tab strip afterwards and close any
  duplicate you made. Leave the user's other tabs alone.

## Chrome's own settings
- Chrome settings are pages at chrome://settings, grouped into sections (privacy and security,
  appearance, search engine, on startup, downloads, languages, and more), with a search box at the
  top. Search there, and look through the relevant section, before deciding a setting does not
  exist.
- Changes in Settings apply immediately; there is no Save button. Leave Chrome running afterwards.
- Do not edit profile files, use command-line flags or kill Chrome to change its settings.

## Verification
- Reload the settings page and confirm the control shows the new state.
- For a website task, the active tab is on the intended site and its page and address reflect
  what you did.

## Finish
- Leave the result in the active tab of the front Chrome window, with no dialog or menu open.
- If an option truly does not exist, say so plainly; do not imitate it with workarounds that do
  not change the real setting.
