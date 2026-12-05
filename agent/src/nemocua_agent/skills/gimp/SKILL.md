---
name: gimp
description: >-
  Editing the image open in GIMP: how layers, selections, transforms, undo and saving versus
  exporting behave, editing in place, and checking the result. Use for any step in GIMP.
kind: execution
profiles: [computer_use, terminal_use]
apps: [GIMP, GNU Image Manipulation Program]
---
## How GIMP behaves
- Edits apply to the active layer, and only inside the selection if there is one. The Layers dock
  (Windows > Dockable Dialogs > Layers) shows which layer is active.
- Image > ... menus act on the whole image; Layer > ... menus act on the active layer.
- Many operations reverse themselves when applied twice (flips, some rotations, inverting).
  Edit > Undo History lists what has been done; check it before applying something again in a
  later step.
- File > Save writes GIMP's own .xcf format only. Writing PNG, JPEG or the originally opened file
  goes through File > Export As or File > Overwrite, followed by the format's options dialog.
- The title bar marks unsaved changes with "*" and shows "(exported)" or "(overwritten)" after an
  export.

## Working safely
- Edit the image that is open in the GIMP window, through GIMP's menus. Command-line or batch
  scripts write a different file and leave the open image unchanged; use them only when the
  request asks for processing outside GIMP.
- Change only what the request names; keep other layers as they are.

## Verification
- Look at the canvas, the Layers dock and Undo History: each edit happened exactly once, on the
  intended layer. For a written file, check it from a terminal (`file`, `identify`) without
  changing it.

## Finish
- Leave GIMP open and focused with the edited image open and no dialog or menu open.
- If the application cannot do what is asked, say so plainly; do not produce a substitute that
  only looks like the result.
