---
name: web-layout-matching
description: >-
  Fixing or building a web page (HTML/CSS/JS) so it matches reference screenshots or a written
  spec, and repairing interactive behaviour: navigation state, keyboard handlers, CSS
  transitions and animations. Covers measuring references in pixels, measuring the live page,
  serving locally, and verifying behaviour with scripts instead of by eye.
kind: execution
profiles: [terminal_use, computer_use, browser_use]
---
Judging layout by eye is not reliable at the 10–20% level, and screenshots cannot show that
an animation ran. Measure both the reference and the page.

## Measuring a reference screenshot
- Note the image size. A full-window screenshot's width is the viewport width × device pixel
  ratio. Compare at the same viewport.
- Find box edges with PIL: load the image, then scan a row or column for background-colour
  changes (e.g. `np.where(np.abs(np.diff(row.astype(int),axis=0)).sum(1)>30)`). Crop and zoom to
  confirm. Record x/y/width/height of the sidebar, columns, cards and images, and the gaps.
- Turn the measurements into ratios (column A : column B, gap, sidebar width ÷ viewport) and
  font sizes (cap height ≈ 0.7 × font-size). Write them down before editing CSS.

## Measuring the live page
- DevTools console (F12):
  `[...document.querySelectorAll('sel')].map(e=>{const r=e.getBoundingClientRect();return [e.className,r.x,r.y,r.width,r.height]})`
  and `getComputedStyle(el).gridTemplateColumns`, `.fontSize`, `.opacity`.
- Set the browser zoom to 100% (Ctrl+0) and use the reference's window size. Compare the
  numbers with the reference ratios and adjust until they agree within a few pixels.

## CSS that produces exact proportions
- Grid: `grid-template-columns: 2fr 1fr` gives 2:1 of the space left after the gap, but only
  if items can shrink. Add `min-width:0` on the items or use `minmax(0,2fr) minmax(0,1fr)`.
  Flex: `flex: 2 1 0` / `flex: 1 1 0` (basis 0).
- Keep layout in normal flow: a sidebar that should push content uses flex or grid, not
  `position:fixed/absolute` plus a magic margin.
- Images: `max-width:100%; height:auto; object-fit:contain` keeps the whole image. `cover` crops.

## Interactive state and animation
- Keep one source of truth (current index). Render title, body, sidebar highlight and button
  states from it in one function. Clamp at both ends and check for off-by-one in
  `i === current` comparisons.
- Keyboard: listen on `document` (`keydown`, `e.key === 'ArrowRight'`). Make sure focus inside
  inputs or buttons doesn't swallow keys. Call `preventDefault` only for handled keys.
- Restarting a CSS transition: removing and re-adding a class in the same frame does nothing,
  and replacing innerHTML of an already-visible element shows no fade. Either set the start
  state, force a reflow (`void el.offsetWidth`), then add the end class, or use the Web
  Animations API: `el.getAnimations().forEach(a=>a.cancel()); el.animate([{opacity:0},{opacity:1}],{duration:300,easing:'ease',fill:'both'})`.
- Rapid repeated navigation: cancel the previous animation or timer, and make the last request
  win (store a token or the latest index and ignore stale callbacks). Always end at full
  opacity with no transform.

## Serving
- `cd <project> && nohup python3 -m http.server 8000 >/tmp/http.log 2>&1 &`, then
  `curl -sI localhost:8000/` and fetch every referenced asset. Hard-reload (Ctrl+Shift+R) after edits.

## Verification
- Layout: measured boxes match the reference ratios and alignment (e.g. vertical centres)
  on every slide or state, not only the first.
- Animation: during a change, run
  `(()=>{const o=[];const t=performance.now();(function f(){o.push(getComputedStyle(el).opacity);if(performance.now()-t<800)requestAnimationFrame(f)})();setTimeout(()=>console.log(o),900)})()`
  or check `document.getAnimations().length > 0`. Intermediate values must appear, and the
  final value must be 1.
- Navigation: click every sidebar item and button, press both arrow keys at both ends, and do
  a fast double click. Content and highlight agree each time.
