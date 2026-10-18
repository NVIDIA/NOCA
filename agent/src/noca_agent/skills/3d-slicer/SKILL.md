---
name: 3d-slicer
description: >-
  Working with medical images in 3D Slicer: loading CT/MRI volumes (NIfTI, NRRD, DICOM),
  segmenting organs, lesions and vessels with the Segment Editor or Slicer's Python,
  reviewing and correcting AI segmentations, measuring volumes and distances, and exporting
  multi-label labelmaps (.nii.gz/.nrrd). Use for segmentation, segmentation QC and
  image measurement work in Slicer.
kind: execution
profiles: [computer_use, terminal_use]
---
Slicer bundles its own Python with numpy, scipy, SimpleITK and VTK. Do the analysis there.
Confirm every judgment visually in Slicer's slice views before writing the result.

## Python access
- Inside the GUI: View > Python Console (Ctrl+3). Run a file with
  `exec(open('/path/x.py').read())`.
- Headless: `<Slicer dir>/bin/PythonSlicer x.py` (find it with
  `ls -d ~/.local/opt/Slicer*/bin /opt/Slicer*/bin 2>/dev/null`), or
  `Slicer --no-main-window --python-script x.py`. System python3 often lacks nibabel/SimpleITK.
- Common API: `slicer.util.loadVolume(p)`, `loadLabelVolume(p)`, `loadSegmentation(p)`,
  `getNode('name*')`, `arrayFromVolume(node)` (array order is [slice k, row j, column i]),
  `updateVolumeFromArray(node, arr)`, `saveNode(node, '/path/out.nii.gz')`,
  `setSliceViewerLayers(background=vol, label=lab, labelOpacity=0.4)`.
  Methods are CamelCase (`GetSliceCompositeNode`, not `getSliceCompositeNode`).
- Geometry: Slicer works in RAS, while ITK/SimpleITK and DICOM use LPS. When writing a
  labelmap outside Slicer, copy the reference geometry (`seg.CopyInformation(ct)` in
  SimpleITK) and keep the reference's size, spacing, origin and direction.

## Segment Editor (GUI)
- Modules > Segment Editor: pick the master/source volume, add one segment per label, name
  them as the protocol does.
- Effects: Threshold (set the range, then "Use for masking" or Apply), Paint/Draw/Erase,
  Islands (keep largest, remove small, keep selected island), Grow from seeds (paint a few
  strokes inside each structure and in the background, then Initialize/Apply), Margin,
  Smoothing (median or closing), Scissors, Logical operators, Fill between slices.
- Masking: set "Editable area" to inside another segment (e.g. the organ) so lesion and
  vessel edits stay inside it.

## Exporting labelmaps
- GUI: Data module, right-click the segmentation → "Export visible segments to binary
  labelmap", or Segmentations module > Export/import > Labelmap with the CT as reference volume.
- Python: `slicer.modules.segmentations.logic().ExportSegmentsToLabelmapNode(segNode, ids,
  labelNode, refVolume, slicer.vtkSegmentation.EXTENT_REFERENCE_GEOMETRY, colorTableNode)`.
  Label values follow segment order unless a color table maps names to values. Read the
  saved file back and check the values.
- To control values exactly, build the label array yourself and write it on the reference
  grid (SimpleITK `CopyInformation`, uint8), then load it in Slicer to review it.

## Judging candidates (lesions, vessels, artefacts)
- Use a suitable window: CT abdomen W400/L40, liver W150/L60 (Volumes module > Display, or
  drag with the Window/Level tool). Look at every candidate in axial, coronal and sagittal
  views (layout "Four-Up" or "Three over three").
- Shape checks. A focal lesion is roughly compact: its largest extent is near the
  equivalent-sphere diameter d = (6V/π)^(1/3). An extent 2x or more larger means it has
  spread into vessels or strands; tighten seeds or thresholds. Tubular structures that
  continue and branch across slices are vessels. Simple cysts are uniform, near water
  (0–20 HU) and sharply marginated. Perfusion artefacts are often wedge-shaped, at the
  periphery, and fade on other phases or slices.
- When the protocol asks for "the largest" or "main" lesion, measure each candidate's volume
  after it is properly segmented, and compare them before choosing.
- Vessel systems: follow each tree from its trunk (portal vein from the hilum, hepatic veins
  into the IVC) slice by slice and assign branches by connection, not by position alone.

## Measurements
- Volume: voxel count × voxel volume (spacing product, mm³ → ml / 1000), or Quantification >
  Segment Statistics (Labelmap statistics: volume cm³ = ml).
- Minimum distance between structures: `scipy.ndimage.distance_transform_edt(~B,
  sampling=spacing_zyx)` evaluated on A's voxels, or surface-to-surface with model distances.

## Verification
- Reload the saved file in Slicer over the reference volume. Check that its labels line up
  with the anatomy in all three views, at several levels through each structure.
- Script check: same shape, spacing, origin and direction as the reference; only the expected
  label values; connected-component counts per label as the protocol requires; volumes are
  plausible.
- Reported numbers come from the saved file, not from intermediate arrays.
