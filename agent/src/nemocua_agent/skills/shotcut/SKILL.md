---
name: shotcut
description: >-
  Shotcut video editor (MLT based; on Ubuntu usually the snap). Use for building or changing a Shotcut
  project (.mlt): new project and Video Mode, placing clips on video/audio tracks, cutting and splitting
  at exact times, speed and reverse, transitions and crossfades, filters (contrast, brightness, color,
  Size Position & Rotate, fades, text, Reframe), keyframe animation, music and volume, and exporting
  video. Also reading or carefully patching the .mlt file and checking an exported video.
kind: planning
profiles: [computer_use, terminal_use]
---
Shotcut edits are GUI work, but the project is a readable XML file (.mlt) and every result can be
checked from a terminal. Measure first, edit second, verify from the file.

## Planning
- Put measurement first, as terminal work: probe inputs with ffprobe and find every cut time or visual
  cue with ffmpeg (see the media-analysis skill). Give the GUI steps exact times, not descriptions.
- Then the GUI build, saved often. Then export to a temporary file name, verify it, and only then move
  it to the requested name. Leave room for the export itself: a 1080p60 minute can take several minutes.
- Once a valid export and a saved project exist, keep them. Later polishing must not delete or overwrite
  them until its replacement is verified.

## Project basics
- New project screen: Projects folder, project name, Video Mode, then Start. Shotcut creates
  `<folder>/<name>/<name>.mlt`. Pick the Video Mode explicitly (Settings > Video Mode); "Automatic"
  copies the first clip's size and frame rate. The title bar shows the active mode, e.g. `1920x1080 60.00fps`.
- Save with Ctrl+S; the title loses its `*` and the status bar says "Saved <path>". Shotcut can crash on
  fast timeline edits: do one drag or undo per action and save after each finished part. On restart it
  offers to restore the autosave; prefer the last saved file if unsure, then redo the missing part.
- It is a snap: Shotcut and its tools (`shotcut.melt`, `shotcut.ffprobe`) see your home folder but have
  a private /tmp. Exchange files through a folder under ~, not /tmp.

## Timeline editing
- Open File (Ctrl+O) loads into the Source player. Add to the timeline by dragging from the player, or
  the timeline toolbar's Append (+). Toolbar also has Ripple delete (-), Lift, Split at playhead, Snap
  (magnet) and Ripple mode toggles. S splits the selected clip at the playhead.
- Go to an exact time: click the position field under the player, Ctrl+A, type the full time, Enter, and
  read it back before splitting. Left/Right step one frame. Settings > Time Format chooses frames or clock.
- A click on a track name selects it for renaming: anything typed then renames the track. Press Escape
  and check names stay V1/V2/A1.
- Speed: select the timeline clip > Properties > Speed, apply. Length becomes source length / speed. With
  Ripple off this leaves a gap or overlap after the clip; close it and recheck the total length.
- Reverse: Properties > Reverse makes a converted reversed file (a job) and swaps it into the selected
  clip. To keep a forward copy too, duplicate the clip first or add the reversed file separately.
- Copy/paste a clip: select, Ctrl+C, put the playhead where it goes, Ctrl+V; then check whether later
  clips moved (total length) and undo if it overwrote instead of inserting.
- Exact durations: frames are 1/fps (0.0167 s at 60 fps). Type times rather than dragging; zoom in
  (Ctrl+-/+) and hover a clip or transition for its exact duration tooltip.

## Transitions
- A crossfade is made by overlapping two adjacent clips on the same track; the overlap is the
  transition length (Properties shows its type and softness, not an editable duration). For an exact
  length: turn Snap on, put the playhead exactly that much before the end of the first clip, and drag the
  second clip left until its start snaps to the playhead. Confirm with the tooltip and in the .mlt.

## Filters and keyframes
- Filters attach to whatever is selected: a timeline clip, a track header, or the Output header (whole
  video, e.g. a color grade or Reframe). The Playlist item and the timeline clip are separate copies:
  filters, speed and edits on one do not affect the other. Apply them to the timeline clip.
- Filters panel > + > search by name: Contrast, Brightness, Size Position & Rotate, Fade In/Out Video,
  Fade In/Out Audio, Gain/Volume, Gradient Map, Sepia Tone, Text: Simple, Text: Rich. Fade filters have
  a Duration; Fade Out is anchored to the clip end.
- Keyframes: enable the keyframe button beside a parameter, move the playhead, change the value; each
  change at a new time adds a keyframe (View > Keyframes shows them). Check the first and last value.
- Text: Simple is for short text: it cuts long text off (its panel keeps about 256 characters).
  For anything longer than a line or two, such as multi-line or rolling credits, use Text: Rich;
  text pasted into it can lose its colour, so select all text in the editor and set the colour
  explicitly, then look at a rendered frame. Don't switch a text filter's engine by editing the
  .mlt; change the filter in Shotcut.
- Size Position & Rotate: Zoom %, position (x, y), size, rotation; "top-left" means position 0,0.

## Export
- Export panel: choose a preset (Default = H.264/AAC MP4 at the project mode), check Advanced for
  resolution, frame rate, codec and rate control (average bitrate for a size limit), "From: Timeline",
  then Export File and pick the folder and name. Type the full path slowly; autocomplete can mangle it.
- The job runs in the Jobs panel. It can sit at 99% while finishing; wait for the green check, then
  check the file. Never export over a good earlier deliverable: export to `name.new.mp4`, verify, then
  `mv -f name.new.mp4 name.mp4`.

## The .mlt file
- `<profile>` holds width, height, frame_rate_num/den. Playlists: `main_bin` is the Playlist panel,
  `background`, then one playlist per track with property `shotcut:name` (V1, A1 ...). Entries are
  `<entry producer=... in= out=>` and `<blank length=>`; times are clock strings or frame numbers and
  `out` is inclusive (a 25 s piece at 60 fps is in 00:00:00.000, out 00:00:24.983).
- Each timeline clip is its own `<chain>`/`<producer>`; its filters are child `<filter>` elements with
  `mlt_service` and `shotcut:filter` properties; keyframed values look like `00:00:00.000=...;00:00:05.000=...`.
  A speed change is a producer with `mlt_service` timewarp, `warp_speed`, and resource `<speed>:<path>`.
  A crossfade is a small `<tractor>` entry between the clips holding both overlapping pieces.
- Exact fixes (one frame, transition length) are easier in the file: close Shotcut, back the file up,
  edit with a script (python xml.etree), keep every dependent in/out and length consistent, reopen in
  Shotcut to confirm it loads and the totals are right, save, then export from Shotcut.
- Render a project from a terminal: `shotcut.melt project.mlt -consumer avformat:out.mp4`. For XML
  strings or test renders pass the profile explicitly, or melt uses its 25 fps default. Use melt
  for test renders only; make the deliverable with Shotcut's Export, so it matches what the project
  shows in Shotcut.

## Verification
- `ffprobe -v error -show_entries format=duration:stream=codec_type,width,height,r_frame_rate,nb_frames -of compact out.mp4`
  matches the requested size, fps and duration; the file plays to the end (decode it:
  `ffmpeg -v error -i out.mp4 -f null -` prints nothing).
- List the saved timeline from the .mlt (per track: producer, resource, in, out, speed, filters) and
  compare it with the plan's times; the profile and track names are right.
- Extract frames at each cut and at each effect's start/end and look at them.
