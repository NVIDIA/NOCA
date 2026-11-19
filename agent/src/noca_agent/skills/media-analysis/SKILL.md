---
name: media-analysis
description: >-
  Measuring and reading audio/video precisely from a terminal with ffmpeg/ffprobe and Python: finding the
  exact time or frame where something appears or happens, reading on-screen text, numbers or key
  overlays, timing subtitles to speech or on-screen text, measuring silences, gaps and speech segments,
  transcribing speech, and comparing a video against a reference frame by frame.
kind: planning
profiles: [terminal_use, computer_use]
---
Values and times read from live playback are rough (players show whole seconds and skip frames).
Extract frames and audio levels instead and decide from numbers and still images.

## Planning
- Do measurement as its own terminal step before any editing step that depends on it. Its output is a
  table of exact times (seconds and frame numbers) with the evidence frames saved to a folder.

## Basics
- `ffprobe -v error -select_streams v -show_entries stream=r_frame_rate,avg_frame_rate,nb_frames,duration -of compact in.mp4`.
  If r_frame_rate and avg_frame_rate differ the video is variable-rate; use frame timestamps:
  `ffprobe -v error -select_streams v -show_entries frame=pts_time -of csv=p=0 in.mp4`.
- Frame n of a constant-rate video starts at n/fps. Exact frame by number:
  `ffmpeg -i in.mp4 -vf "select=eq(n\,1234)" -vsync 0 -frames:v 1 f.png`.
- Use `-ss T -copyts` before `-i` so drawn timestamps show source time.

## Finding when something happens
1. Overview: contact sheet with timestamps, e.g. 2 fps over the whole clip:
   `ffmpeg -i in.mp4 -vf "fps=2,scale=320:-1,drawtext=text='%{pts\:hms}':x=4:y=4:fontcolor=yellow:box=1:boxcolor=black,tile=6x5" sheet_%02d.png`
2. Narrow: all frames of a 2-3 s window, numbered by time:
   `ffmpeg -ss A -copyts -i in.mp4 -t 3 -vf "scale=640:-1,drawtext=text='%{pts\:hms}':x=4:y=4:fontcolor=yellow:box=1" w_%03d.png`
3. Decide numerically when the cue is a colour, brightness or motion change: crop the region, compute a
   per-frame value (mean colour, share of red pixels, frame difference) in Python from
   `ffmpeg ... -vf crop=w:h:x:y -f rawvideo -pix_fmt rgb24 -`, and find the first frame past a threshold.
4. Changes in a small region only (an overlay, a counter): `-vf "crop=...,select='gt(scene\,0.02)',showinfo" -f null -`
   prints the pts_time of each change.
- Choosing the moment: when a cue is described by several elements (a banner with text, a counter
  appearing), use the first frame where all of them are visible, not the first faint fade-in pixel.
  If the cue names a value on a changing element (a countdown at N, a score reaching N, a clock
  showing a time), the moment is the first frame that shows that value, not the frame where the
  element first appears.
  Record the frame before and after as evidence, and when the moment is ambiguous, state both
  candidate times and why you chose one.

## Reading text and numbers
- Crop the area and enlarge it 3-4x (`crop=...,scale=iw*4:ih*4:flags=neighbor`) before looking.
- OCR when available: `tesseract img.png - --psm 7` (one line) or `--psm 6` (block); install with
  `sudo apt-get install -y tesseract-ocr` plus a language pack (e.g. `tesseract-ocr-jpn`) if the network
  allows. Check OCR against the image; it misreads small or stylised text.
- Time on-screen text by its appear/disappear frames (step 4 above on the text region).

## Audio measurements
- Silences: `ffmpeg -i a.wav -af silencedetect=noise=-45dB:d=0.1 -f null - 2>&1 | grep -o "silence_[a-z]*: [0-9.]*"`.
  Speech segments are the spans between silences; gaps are the silence durations. Tune noise (-35 to
  -55 dB) to the recording's floor and say which threshold you used.
- Levels: `-af volumedetect` (mean/max), `-af ebur128=peak=true` (loudness). Fine envelopes: read
  samples with Python (`wave` + numpy) and compute RMS per 10 ms.
- Align two recordings (same take or render vs source): cross-correlate envelopes; report the lag.
- Speech to text: check for an installed recogniser first (`whisper`, `vosk`, python modules). If
  pip and the network work, `pip install --user faster-whisper` gives word timestamps; set the language
  explicitly. Word times are approximate (about 0.1 s): refine edges with the silence data.

## Subtitle timing
- A cue starts at the speech onset (or text appear frame) and ends at the speech offset (or disappear
  frame); cues must not overlap; one cue per on-screen caption or spoken line. Translate on-screen text
  as well as speech when subtitles are meant to cover both.

## Comparing a video with a reference
- First match frame rate, resolution and frame count; otherwise every later frame is offset.
- Per-frame similarity: `ffmpeg -i out.mp4 -i reference.mp4 -lavfi "[0:v][1:v]ssim=stats_file=ssim.log" -f null -`
  (also `psnr=stats_file=`). Sort by the per-frame value and inspect the worst frames and worst 1 s
  windows; a high average hides short wrong segments (titles, transitions).
- Look at the worst spots side by side: `-lavfi "[0:v][1:v]hstack"` at those times, or
  `blend=all_mode=difference` to see what differs.

## Verification
- Every reported time comes with its frame number, the threshold or method used, and a saved frame
  (or silence log line) that shows it.
