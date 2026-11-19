---
name: pptx-ooxml
description: >-
  Editing .pptx files directly as XML (zip + lxml, or python-pptx) for changes that are slow,
  imprecise or impossible in a presentation app's UI: many text replacements, drop shadows and
  3-D effects, equations (Office Math m:oMath), shape adjust values (arcs, pies, callout tails),
  connector geometry, transitions (Morph) and animation timing (p:timing). Also for repairing
  attributes an app changed silently. Use with WPS Presentation, PowerPoint-format files in
  LibreOffice, or any .pptx.
kind: execution
profiles: [terminal_use]
---
A .pptx is a zip. Slides are `ppt/slides/slideN.xml`, and slide order is in
`ppt/presentation.xml` plus its rels. Editing the XML is exact and fast, but only safe when no
app has the file open.

## Rules
- Close the deck in the app first (no `wpp`/`soffice` process, lock file `.~name`/`.~lock` gone).
  Otherwise the app overwrites your edit on its next save.
- Back up first: `cp f.pptx /tmp/f.orig.pptx`.
- If the user asked for the work in a particular app, still do it there. Use XML for what the
  app cannot set, for bulk repetition, or to repair what the app changed. Afterwards, reopen the
  file in the app and look.
- Use lxml, which keeps namespace prefixes. Plain ElementTree renames prefixes (`ns0:`), which
  breaks `mc:Ignorable`. Rewrite the zip by name, copying every other entry unchanged:
  `zin=zipfile.ZipFile(src); zout=zipfile.ZipFile(dst,'w',zipfile.ZIP_DEFLATED)`, then
  `for name in zin.namelist(): zout.writestr(name, edits.get(name, zin.read(name)))`, in the
  original order. Don't pass the source's ZipInfo objects to `writestr`: writing changes them,
  and later reads from the source zip fail (BadZipFile).
- python-pptx may be missing: `pip install --user python-pptx` (needs internet), or use zip +
  lxml.
- Copy XML from a shape that already looks right (same deck or another slide) rather than
  writing it from memory. Change only ids, names, positions and the values you need.
- Keep schema order inside `p:spPr`: `a:xfrm`, geometry, fill, `a:ln`, `a:effectLst`,
  `a:scene3d`, `a:sp3d`. Out-of-order elements may be dropped or "repaired".
- New shapes need a `cNvPr id` unique on that slide. Animations refer to shapes by this id
  (`spid`).
- Units: EMU (914400 per inch, 12700 per pt); angles in 60000ths of a degree; percentages in
  1000ths (50000 = 50%).

## Recipes
- **Text:** replace `a:t` text run by run, keeping `a:rPr`. Do not delete runs that carry
  formatting.
- **Shadow:** `<a:effectLst><a:outerShdw blurRad="50800" dist="38100" dir="2700000" algn="tl"
  rotWithShape="0"><a:prstClr val="black"><a:alpha val="40000"/></a:prstClr></a:outerShdw></a:effectLst>`
- **3-D:** `<a:scene3d><a:camera prst="perspectiveFront" fov="2700000"><a:rot lat=".." lon=".."
  rev=".."/></a:camera><a:lightRig rig="threePt" dir="t"/></a:scene3d><a:sp3d extrusionH="38100">
  <a:bevelB w="63500" h="63500"/></a:sp3d>`. UI X maps to `lon`, Y to `lat`, Z to `rev`;
  fov 45° = 2700000.
- **Adjust values:** in `a:prstGeom/a:avLst`, `<a:gd name="adj1" fmla="val N"/>`. For `blockArc`
  and `pie`, adj1/adj2 are start/end angles measured clockwise from 3 o'clock (a 75% ring from
  12 o'clock: start 16200000, end 16200000+0.75*21600000, taken mod 21600000). For
  `wedgeRectCallout` and similar, adj1/adj2 are the tail tip's offset from the shape centre in
  1/100000 of the width/height.
- **Connectors (`p:cxnSp`):** the endpoints are the corners of `a:xfrm` (`off`, `ext`) after
  `flipH`/`flipV`; the shape is `prstGeom prst` (straightConnector1, bentConnector3,
  curvedConnector3, ...). To restore a changed connector, put back the original `prst`, `rot`
  and flips, and recompute `off`/`ext` from the new endpoints.
- **Equations:** an equation is a text shape whose paragraph holds
  `<a14:m><m:oMathPara><m:oMath>...</m:oMath></m:oMathPara></a14:m>`, usually wrapped in
  `mc:AlternateContent` (Choice Requires="a14"). Clone an equation shape from the deck; if there
  is none, insert a one-character equation in the app, save, and clone that. Then replace its
  `m:oMath`. Building blocks: `m:r/m:t` text, `m:f` (`m:num`, `m:den`), `m:sSub` (`m:e`,
  `m:sub`), `m:sSup` (`m:e`, `m:sup`), `m:rad` (`m:radPr/m:degHide m:val="1"`, `m:deg`, `m:e`),
  `m:d` (brackets, `m:e`). Keep the `a:rPr` of the cloned runs for size, colour and bold.
- **Morph:** `<mc:AlternateContent><mc:Choice Requires="p159"><p:transition spd="slow"
  p14:dur="2000"><p159:morph option="byObject"/></p:transition></mc:Choice><mc:Fallback>
  <p:transition spd="slow"><p:fade/></p:transition></mc:Fallback></mc:AlternateContent>`, after
  `p:clrMapOvr`. p159 = `http://schemas.microsoft.com/office/powerpoint/2015/09/main`.
- **Animations:** `p:timing` follows the transition. The main sequence holds one `p:par` per
  click. Each effect's `p:cTn` has `presetClass` (entr/exit/emph/path), `presetID`, `nodeType`
  (clickEffect/withEffect/afterEffect), `dur`, `delay` (in the `p:stCondLst`), `repeatCount`
  ("indefinite") and `autoRev`. `p:animMotion path="M 0 0 L 0.25 0 E"` is in fractions of slide
  width/height. The easiest reliable route is to add the effect in the app, then edit these
  values in the XML, or copy a `p:par` from another slide and change its `spid`.

## Verification
- `python3 -c "import pptx; pptx.Presentation('f.pptx')"` loads without error (if available),
  and `unzip -t f.pptx` is clean.
- Reopen the file in the app: it opens without a repair prompt, the edited slides look right,
  and equations open in the equation editor.
- Diff each edited slide's XML against the backup. Only the intended elements changed, and every
  `spid` in `p:timing` exists on its slide.
