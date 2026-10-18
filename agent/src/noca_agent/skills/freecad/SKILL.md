---
name: freecad
description: >-
  Modelling mechanical parts in FreeCAD from a technical drawing, sketch or description, by
  scripting (freecadcmd / FreeCAD Python console: Part and PartDesign) or in the GUI, then
  exporting STEP/STL/FCStd and checking the solid. Use for recreating a part from a PDF
  drawing, adding holes, slots, grooves, fillets and chamfers, and verifying a CAD export.
kind: execution
profiles: [terminal_use, computer_use]
---
FreeCAD has a full Python API. A script run with `freecadcmd` is the most reliable way to
build an exact solid; the GUI is useful for looking at the result.

## Reading the drawing
- Text and dimensions: `pdftotext -layout plan.pdf -` and `pdftotext -bbox plan.pdf out.html`
  (positions show which view a value belongs to). Vector geometry: `pdftocairo -svg plan.pdf p.svg`
  (lines, circles and arcs with coordinates). Images: `pdftoppm -r 200 -png plan.pdf p`.
- Drawing symbols are often set in a symbol font, so extracted text shows them as letters:
  a lone `n` or `ø` before a number is usually Ø (diameter), and `v`/`w` near a hole callout
  is often a countersink/counterbore sign. `4x` means four identical features.
- Identify the projection (first-angle vs third-angle symbol in the title block) before
  mapping views to axes. Section views (A-A, B-B) show internal features: bores, grooves,
  undercuts and slot floors.
- Notes ("Technical requirements", general tolerances) list real features: general chamfers,
  casting rounds, runout/undercut grooves, thread reliefs. Model every one. If a note's feature
  has no obvious location, look in the section views for a small step or recess. If it is still
  unclear, put it where that feature normally sits (a runout groove at the inner end of a
  thread or bore, a general chamfer on the free outer edges), and state the assumption.
  Do not leave it out.
- Before building, write a checklist: every dimension, callout and note, each with the
  feature it creates.

## Building with Part (script)
- Run: `freecadcmd build.py` (FreeCAD 0.19/0.20) or `FreeCADCmd`/`freecad.cmd`. Put the code at
  top level, not under `if __name__ == "__main__":`. Start with `import FreeCAD as App, Part`
  and `from FreeCAD import Vector as V`.
- Primitives: `Part.makeBox(l,w,h,V(x,y,z))`, `Part.makeCylinder(r,h,V(base),V(dir))`,
  `Part.makeCone(r1,r2,h,pnt,dir)`, `Part.makeTorus(R,r,pnt,dir)`. Booleans: `a.fuse(b)`,
  `a.cut(b)`, `a.common(b)`. Profiles: `Part.makePolygon([...])` → `Part.Face(wire)` →
  `face.extrude(V(0,0,h))` or `face.revolve(V(0,0,0),V(1,0,0),360)` (good for turned parts).
- Fillets and chamfers: `shape.makeFillet(r, [edges])` and `shape.makeChamfer(d, [edges])` on
  the real edges, found by geometry, e.g. `[e for e in s.Edges if abs(e.Curve.Radius-30)<1e-6]`
  for circular edges. Real fillets produce Toroid/Cylinder faces. Do not imitate them with
  separately built rings or swept profiles.
- Milled slots and keyways have semicircular ends of radius width/2 unless the drawing shows
  square ends. Build them as a box plus a cylinder at each end, all fused, then cut. Open
  slots that run off an edge have a round end only on the closed side.
- Holes: a cylinder cut to the stated depth. Add a 118° cone for a drilled tip only if the
  drawing shows one. Pattern holes with a loop over angles on the pitch circle.
- Check edge distance. A hole's rim should lie entirely on one face. If it breaks into a
  chamfer, fillet or another hole, re-read the drawing (feature size, which edge carries the
  chamfer, hole position) before accepting it.
- `shape.removeSplitter()` merges coplanar faces but can produce an invalid shape. Check
  `isValid()` after it and drop it if the check fails. `shape.fix(1e-7,1e-7,1e-7)` can repair
  small defects.
- Keep one solid: `len(shape.Solids) == 1`. Fuse touching bodies. Coincident faces sometimes
  leave two solids; overlap by 0.01 mm or fuse in a different order.

## Building in the GUI (PartDesign)
- Part Design workbench: Create body → Create sketch (pick a plane) → constrain fully (the
  sketch turns green) → Pad/Pocket/Revolution/Groove → Hole (with depth and counterbore) →
  Fillet/Chamfer on selected edges → Polar/Linear pattern.
- Export: select the Body (or final feature) in the tree → File > Export → "STEP with colors
  (*.step *.stp)". Also save the .FCStd if asked.

## Export
- Script: `shape.exportStep('/path/part.step')` (or `Import.export([obj], path)` for document
  objects). Create the folder first. STL: `shape.exportStl(path)`, or `Mesh` for tessellation control.

## Verification
- Re-import in a fresh run: `s = Part.read(path)`. Check `len(s.Solids)==1`, `s.isValid()`,
  `s.BoundBox` (XLength/YLength/ZLength) against the overall dimensions, and `s.Volume`.
- List features from the file, not the script: count cylindrical faces by radius and axis
  (`f.Surface` is `Part.Cylinder`, with `.Radius`, `.Axis`, `.Center`), and list Toroid and Cone
  faces. Compare them with the checklist: every hole count and diameter, slot end radii,
  grooves, fillets and chamfers.
- Probe key points with `s.isInside(V(x,y,z), 1e-6, True)` to confirm walls and pockets sit
  where the drawing puts them.
- Report every assumption about features the drawing leaves ambiguous.
