---
name: reaper
description: >-
  REAPER digital audio workstation on Linux. Use for building or editing a REAPER project (.rpp):
  importing audio, splitting/trimming/moving items, removing sections, crossfades and fades, gaps between
  items, item playback rate and pitch, track volume, folders/buses, sends and sidechain routing, FX
  (ReaEQ, ReaComp, JS effects, custom JSFX code), rendering to WAV/FLAC/MP3 with render statistics,
  ReaScript (Lua) automation, and verifying rendered audio.
kind: execution
profiles: [computer_use, terminal_use]
---
REAPER projects are plain text (.rpp) and REAPER has a full scripting API, so precise work is best done
by script or by writing the .rpp, then opened and rendered in REAPER and checked from the terminal.

## Setup and navigation
- Binary `reaper` (often /opt/REAPER/reaper); resource folder ~/.config/REAPER (reaper.ini, Effects/
  for JSFX, Scripts/). Start detached: `setsid reaper /path/project.rpp >/dev/null 2>&1 &` or `reaper -new`.
- First start may show an update notice, About box and "Error opening devices" (no sound card): close
  them; offline rendering still works.
- If the menu bar does not open on click, use keys: Ctrl+O open, Ctrl+S save, Ctrl+Alt+S save as,
  Ctrl+Alt+R render dialog, Ctrl+Q quit, ? opens the Actions list (search any command, incl. ReaScript:
  "Load ReaScript" / running a loaded script).
- Item properties: double-click the item (rate, preserve pitch, pitch, fades, source offset).

## Project file (.rpp) essentials
- Tracks: `<TRACK` with `NAME`, `VOLPAN <linear vol> <pan> ...` (linear = 10^(dB/20), e.g. +6 dB ~= 2.0, -6 dB ~= 0.5),
  `NCHAN` (4 for a sidechain input), `ISBUS 1 1` opens a folder and `ISBUS 2 -1` closes it on the last
  child, `AUXRECV <src track index> ...` is a receive (destination channel offset 2 = channels 3/4).
- Items: `<ITEM` with `POSITION` (timeline s), `LENGTH` (timeline s), `SOFFS` (offset into the source,
  s), `FADEIN`/`FADEOUT <shape> <len> ...`, `MUTE 1 0`, `PLAYRATE <rate> <preserve 0/1> <semitones> -1 0 0.0025`,
  and `<SOURCE WAVE|FLAC|MP3 FILE "path">`. Take FX go in `<TAKEFX`, track FX in `<FXCHAIN`.
  With PLAYRATE r, LENGTH = source span / r.
- Write the file with a script, then open it in REAPER and save once from REAPER so it is normalised.
- Render from the command line with the project's saved render settings: `reaper -renderproject file.rpp`
  (check the output exists afterwards; fall back to the Render dialog).

## Editing recipes
- Remove a section and close the gap on several tracks at once: split every track at both edges,
  delete the middle items, move all later items left by the removed length. Keep all tracks in sync:
  do the same edit on every synced track, by script.
- Silence a short interval on one track: split there and mute (or delete) that piece; do not touch other tracks.
- Choose speech cut points from the audio, not from transcript word times alone: end a phrase at the
  start of the following silence (level below about -45 dBFS for 50 ms or more), start one at the end
  of the preceding silence. Transcript word boundaries can be off by 0.1 s.
- Crossfade: overlap the two items by the crossfade length and give the earlier one a FADEOUT and the
  later one a FADEIN of that length.
- Gap of exactly N s between phrases: position the next item at (end of last audible sound + N), where the
  audible end/start is measured on the source (an item may begin with its own silence).
- Loop/extend music: item property Loop source, then lengthen the item; trim its end to the last vocal end.

## FX and parameters
- Script it (Actions > Load ReaScript, Lua): `reaper.TrackFX_AddByName(tr, "ReaComp (Cockos)", false, -1)`,
  list params with `TrackFX_GetNumParams`/`TrackFX_GetParamName`, set with `TrackFX_SetParam` (JS effects
  take native slider units; Cockos VST params are normalised 0-1) or `TrackFX_SetParamNormalized`, and
  ReaEQ band type/enable with `TrackFX_SetNamedConfigParm(tr, fx, "BANDTYPE0", ...)`.
- Normalised values do not map linearly to dB/ms. Find the normalised value whose
  `TrackFX_FormatParamValue`/`TrackFX_GetFormattedParamValue` text equals the target exactly (bisection),
  then print every parameter's name and formatted value with `reaper.ShowConsoleMsg` and compare
  with the spec. VST settings in the .rpp are an opaque base64 blob; read them back only through the API.
- Typing into a plugin field: select the whole field first (Ctrl+A), type, Enter; read it back.
- Sidechain ducking: music track NCHAN 4, send from the voice/bus to channels 3/4, ReaComp Detector
  input = Auxiliary inputs; set wet/dry as asked and leave other controls at defaults.
- JSFX: a file in ~/.config/REAPER/Effects with `desc:`, `sliderN:var=default<min,max,step>Name`,
  sections `@init @slider @block @sample`, channels `spl0 spl1`, `srate`, `$pi`. When repairing to a
  written spec, implement its formulas, clamps, names and order literally; do not add extra behaviour.
  Load it in REAPER: a compile error is shown in the FX window/editor; a working one lists as "JS: <desc>".

## Render
- Render dialog (Ctrl+Alt+R): Source = Master mix, Bounds = Entire project or a time range, untick Tail
  when the length must be exact, set directory, file name, format (WAV/FLAC), rate and channels. Enable
  the render statistics/report option if a report is wanted; the stats window can save it as HTML.
- After rendering, save the project (Ctrl+S) if the project file is a deliverable.

## Verification
- `ffprobe` the render: duration, sample rate, channels, codec.
- Gaps and onsets: `ffmpeg -i out.wav -af silencedetect=noise=-45dB:d=0.1 -f null - 2>&1 | grep silence_`
  and compare silence durations with the requested gaps; check levels with `-af volumedetect`.
- Re-read the saved .rpp: track names, item POSITION/LENGTH/SOFFS/PLAYRATE, fades, routing lines.
- For FX values, print them from REAPER via ReaScript as above.
