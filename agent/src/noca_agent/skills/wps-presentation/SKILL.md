---
name: wps-presentation
description: >-
  Editing presentations in WPS Presentation (wpp, Kingsoft WPS Office on Linux): opening and saving
  .pptx safely, exact position/size, connectors and callout handles, grouping, layering, 3-D
  rotation and perspective, Morph transitions and the Custom Animation pane (motion paths, timing,
  repeat), equations, hyperlinks between slides, and reproducing designs from a tutorial or
  reference slides. Use for any step that changes a deck in WPS.
kind: execution
profiles: [computer_use, terminal_use]
---
WPS Presentation edits .pptx natively, but some actions silently change more than you asked for.
Work in the app, then read the saved file back to confirm.

## Opening and saving
- Open with `wpp ~/Desktop/file.pptx &` or right-click > Open With > WPS Presentation.
  Double-clicking a .pptx may open LibreOffice instead.
- While a deck is open, WPS keeps a lock file `.~file.pptx` next to it.
- Save: click an empty area of the slide, then Ctrl+S. If focus is in a side pane, Ctrl+S is
  ignored. The save worked when the dot on the document tab disappears. Menu > Save is a reliable
  fallback.
- Before editing, copy the original to /tmp so you can diff the saved file against it later.

## Exact geometry
- Right-click > Format Object opens the Object Formatting pane. Use Size & Properties for
  position and size; type a value and press Tab to commit it. Re-select the object and read the
  values back.
- Home > Select > Selection Pane lists objects (front at the top). Use it to pick hidden or
  overlapping objects, to rename them, and to change stacking.
- Ctrl+G groups and Ctrl+Shift+G ungroups. Moving a group moves its parts together.

## Connectors and handles
- Dragging a connector end can snap it to a shape. It can also rewrite a curved or elbow
  connector's type, rotation and flips. When only endpoints may change, compare the connector XML
  before and after, and repair any change you were not asked for (see pptx-ooxml).
- Callout tails, arcs, pie angles and rounded corners are set by yellow handles. For exact values,
  set the shape's adjust values in the file instead of dragging.

## Adding to an existing diagram
- To add a row, branch, bar or step, duplicate a complete existing sibling: its group, or every
  part of it (shape, connector, label, icon). Then edit the text and colour and re-space all the
  siblings evenly. Do not draw a stand-in from scratch.
- To animate or move something drawn from several shapes, group the parts and work on the
  group.

## 3-D rotation and perspective
- Object Formatting > Effects > 3-D Rotation holds X/Y/Z and Perspective. Typed angles must be
  below 360; enter 0 for 360.
- 3-D rotation turns about the object's centre. To swing an object about one edge (a hinge,
  door, lid or page), duplicate it, make the copy fully transparent (no fill, no line, picture
  transparency 100%), place it mirrored on the other side of the hinge, and group the two. The
  group's centre is now on the hinge; rotate the group.
- If a 3-D control is missing or greyed out (bevel, depth), set it in the file (pptx-ooxml).
  Perspective is saved as a camera preset; when an exact field of view matters, make sure the
  saved camera has an explicit `fov`.

## Morph and slide animation patterns
- Transitions tab > Morph; Effect Options > By Object; set Duration in the ribbon. WPS may reset
  the duration when Morph is clicked again, so re-check it.
- Morph pairs objects across adjacent slides by name and type. Build the next state with Slide >
  New From Duplicate (or copy and paste objects), then move, resize or rotate. Deleting an object
  and redrawing it breaks the pairing.

## Custom Animation pane
- Animation tab > Custom Animation. Add Effect > Entrance / Emphasis / Exit / Motion Paths. Set
  Start (On Click / With Previous / After Previous), Speed or duration, and in Effect Options set
  Repeat (e.g. Until End of Slide) and Auto-reverse.
- To make effects start together, put them in the same click group with "With Previous".
- Motion paths use WPS's default length. Drag the path's end point, or set the path in the file,
  so the distance matches what is needed.
- "Match slide N's animation": read slide N's effects (pane or `p:timing`) and copy their effect
  types, durations, delays, path lengths and repeat settings. Do not keep WPS defaults.

## Text, equations, links
- For long or non-ASCII text, paste from the clipboard instead of typing; typed input can
  duplicate or drop characters. Re-read the text after editing.
- Insert > Equation creates a real equation object (Equation Tools tab). Typing `_`, `^` or `/`
  stays literal; use the structure buttons. A faster route is to copy an existing equation
  object and edit it, or write the math in the file (pptx-ooxml).
- Hyperlink to a slide: select the whole shape (not text inside it), press Ctrl+K, choose Place in
  this Document, then pick the slide.

## Reproducing a tutorial or reference design
- Before building, list the reference's object structure from the Selection Pane, format panels
  and frames: groups, hidden helpers, masks and frames, what moves, and what stays fixed. Build
  that structure, then apply the numbers.

## Verification
- Confirm the tab has no unsaved dot, then copy the saved file to /tmp and read it back (unzip
  plus a script, e.g. python-pptx or the slide XML).
- Diff every slide against the original copy. Only the requested objects and attributes may
  differ: watch for connector types, rotations, sizes, fonts and links.
- Check transitions (`p:transition`, morph) and animations (`p:timing`) on each slide that should
  have them. Play the slide show (F5, Esc to leave) to see motion.
- Compare each changed slide with its reference image or frame side by side.
