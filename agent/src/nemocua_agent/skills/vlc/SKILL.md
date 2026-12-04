---
name: vlc
description: >-
  Using VLC media player: playing files and network streams, snapshots, preferences (interface and
  appearance, recordings and snapshot folders, instances, hotkeys), and saving a converted or
  corrected copy of a video. Use for any step that plays media in VLC or changes VLC's settings.
kind: execution
profiles: [computer_use, terminal_use]
apps: [VLC]
---
## Do
- If VLC is already open, work in that window: Media > Open File and type the full path, or Media >
  Open Network Stream for a URL, then Play. Starting `vlc FILE` from a terminal launches a second
  player and leaves the open one idle; use the terminal only when VLC is not running. When asked to
  play something, leave it playing.
- Snapshot: Video > Take Snapshot saves the current frame to the snapshot folder (default
  ~/Pictures); folder, name prefix and format are in Tools > Preferences > Video. "This part" means
  the frame on screen: take one snapshot without seeking or restarting. Move or rename the file
  afterwards if a path is requested.
- Preferences: Tools > Preferences. The Simple view covers interface, audio, video, input and
  hotkeys; "Show settings: All" (bottom left) opens every option, grouped as Interface (main
  interface look and behaviour), Input / Codecs (including the record directory), Video, Audio and
  Hotkeys. Click Save.
- Folder fields take absolute paths (`/home/USER/...`) or Browse; VLC stores the text as typed, so
  `~` is not expanded.
- Settings live in ~/.config/vlc/vlcrc. Each key has a comment with its label above it, so
  `grep -n -B1 -i 'WORDS' ~/.config/vlc/vlcrc` finds the key for a label. VLC writes the file on Save
  and on exit, so edit it only while VLC is closed, and set only keys that exist.
- A changed or converted copy of a file: playback effects (Tools > Effects and Filters) do not change
  the file. Write a new file with ffmpeg or with Media > Convert/Save, and check it plays.

## Verification
- Check the setting stuck: reopen Tools > Preferences, or `grep` the key in ~/.config/vlc/vlcrc.
- For a written file, check it with `ffprobe` (streams, duration) and look at one frame.

## Finish
- Leave one VLC window open (and playing, if asked) with no dialog open.
