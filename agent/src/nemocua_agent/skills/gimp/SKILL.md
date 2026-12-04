---
name: gimp
description: >-
  Editing the image open in GIMP: brightness, contrast and colour adjustments, flip, rotate and
  scale, layers (select, fill, move, align), transparency, colours by value, export and overwrite,
  and GIMP Preferences. Use for any step in GIMP.
kind: execution
profiles: [computer_use, terminal_use]
apps: [GIMP]
---
## Do
- Edit the image that is open in the GIMP window, through GIMP's menus. Command-line or batch
  scripts write a different file and leave the open image unchanged; use them only when the request
  asks for processing outside GIMP.
- Know the active layer (Windows > Dockable Dialogs > Layers): fills and adjustments apply to the
  active layer, or to its selection.
- Adjustments: Colors > Brightness-Contrast, Hue-Saturation, Levels, Curves, Desaturate.
- Transforms: Image > Transform for the whole image, Layer > Transform for one layer; Image > Scale
  Image and Canvas Size change dimensions. A flip or rotation applied twice cancels: check
  Edit > Undo History before applying one again in a later step.
- Colours by value: click the foreground swatch, type the hex in "HTML notation", OK; then Edit >
  Fill with FG Color fills the active layer or selection.
- Position: the Align tool with "Relative to: Image" and its centre buttons, or Layer > Layer
  Attributes offsets.
- Transparency: Layer > Transparency > Add Alpha Channel, select the area (Fuzzy Select or Select by
  Color; Shift-click adds, Threshold widens), Edit > Clear. Only PNG keeps transparency.
- Scaling up interpolates pixels; it cannot add real detail.
- Preferences: Edit > Preferences (System Resources, Tool Options, Interface, Image Windows, Input
  Devices, Folders). Click OK; GIMP writes gimprc when it quits.
- Saving: File > Save writes only .xcf. For PNG or JPEG use File > Overwrite (the file that was
  opened) or File > Export As, and confirm Replace and the format dialog.

## Verification
- Look at the canvas and the title bar ("(exported)" or "(overwritten)" with no "*"), and check in
  Undo History that each edit happened exactly once.

## Finish
- Leave GIMP open and focused with the edited image open and no dialog or menu open.
