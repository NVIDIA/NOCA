---
name: media-conversion
description: >-
  Producing edited video files with ffmpeg from a terminal: covering, blurring or pixelating
  regions over time spans, text watermarks, subtitles (SRT files, burned-in or soft), joining
  clips, keeping length and frame count unchanged, and replacing an existing output safely.
kind: execution
profiles: [terminal_use, computer_use]
---
Do file-producing video work with ffmpeg; it is exact and repeatable. Check `command -v ffmpeg ffprobe`
first, use absolute paths, quote names with spaces, and never overwrite the input.

## Covering, blurring and overlays
- Cover a region for a time span: `-vf "drawbox=x=100:y=80:w=120:h=90:color=black:t=fill:enable='between(t,2.5,4.0)'"`.
  Many boxes: write one drawbox per line into a filter script and pass it with `-filter_script:v boxes.txt`
  (ffmpeg 7: `-/vf boxes.txt`).
- Keep covers tight: measure positions on full-resolution frames, add a small margin (about 10% of the
  object), and for moving objects use short time slices (0.2-0.5 s, or per frame when it moves fast) with
  a box per slice instead of one box over the whole path. The rest of the frame must stay untouched.
- Blur/pixelate instead of black: crop the area, `boxblur=10` or `scale=iw/16:-1,scale=iw*16:-1:flags=neighbor`,
  and overlay it back at the same x/y with the same enable expression.
- Text watermark: `drawtext=text='Label':fontcolor=black:fontsize=36:x=w-tw-24:y=24` (top-right);
  escape `:` and `'` in the text, or use `textfile=`.
- Keep length and frame count: copy audio (`-c:a copy`), keep the frame rate, no `-shortest`, re-encode
  video at high quality (`-c:v libx264 -crf 18 -preset medium -pix_fmt yuv420p`).

## Subtitles
- SRT: numbered blocks, `HH:MM:SS,mmm --> HH:MM:SS,mmm`, text lines, a blank line between blocks, UTF-8.
- Burn in: `ffmpeg -i in.mp4 -vf "subtitles=subs.srt:force_style='Fontsize=18,PrimaryColour=&H0000FFFF&,OutlineColour=&H00000000&,Outline=2,Alignment=2,MarginV=20'" -c:a copy out.mp4`.
  Colours are &HAABBGGRR (blue-green-red); Alignment uses numpad positions (2 bottom centre, 8 top
  centre); Fontsize is relative to a 288-line canvas, so check the size on an extracted frame.
- Soft subtitles in MP4: `-i subs.srt -c copy -c:s mov_text`.

## Joining clips
- Same codecs and size: concat demuxer (`file 'a.mp4'` lines in list.txt, `ffmpeg -f concat -safe 0 -i list.txt -c copy out.mp4`).
  Different sources: `-filter_complex "[0:v][0:a][1:v][1:a]concat=n=2:v=1:a=1"` and re-encode.

## Replacing an output safely
- Write to a temporary name next to the target (`out.new.mp4`), verify it, then `mv -f out.new.mp4 out.mp4`.
  Never start a new render over a good existing deliverable; an interrupted render leaves an unplayable file.

## Verification
- `ffprobe -v error -show_entries format=duration:stream=codec_type,codec_name,width,height,r_frame_rate -of compact out.mp4`
  shows the expected streams, size, frame rate and duration.
- Frame counts of input and output match when the length must not change
  (`ffprobe -v error -count_frames -select_streams v -show_entries stream=nb_read_frames -of csv=p=0 f.mp4`).
- For covers and overlays, extract frames at several times: the target is hidden and the rest of
  the frame matches the source. For subtitles, extract a frame during a cue and look at it.
