---
name: vlc
description: >-
  Using VLC media player: playing files and network streams, snapshots, preferences (interface and
  appearance, instances, hotkeys), and saving a converted or corrected copy of a video. Use for any
  step that plays media in VLC or changes VLC's settings.
kind: execution
profiles: [computer_use, terminal_use]
---
## Do
- Play a file: Media > Open File, or from a terminal `setsid vlc FILE >/dev/null 2>&1 &`. A stream:
  Media > Open Network Stream (Ctrl+N), paste the URL, Play. When asked to play something, leave it
  playing.
- Snapshot: Video > Take Snapshot (Shift+S) saves to the snapshot folder (default ~/Pictures); the
  folder, name prefix and format are in Tools > Preferences > Video. Move or rename the file to the
  requested path afterwards.
- Preferences: Tools > Preferences. The Simple view covers interface, audio, video and hotkeys;
  "Show settings: All" (bottom left) opens every option:
  - Interface > Main interfaces > Qt: options of the main window's look and behaviour.
  - Interface and Playlist: options for how VLC starts and handles files.
  - Hotkeys: each action's key, and keys that work while another app has focus.
  Click Save. Settings live in ~/.config/vlc/vlcrc; VLC writes it on Save and on exit, so edit that
  file only while VLC is closed.
- A changed or converted copy of a file: playback effects (Tools > Effects and Filters) do not change
  the file. Write a new file with ffmpeg or with Media > Convert/Save, and check it plays.

## Verification
- Check the setting stuck: reopen Tools > Preferences, or `grep` the key in ~/.config/vlc/vlcrc.
- For a written file, check it with `ffprobe` (streams, duration) and look at one frame.

## Finish
- Leave VLC open (and playing, if asked) with no dialog open.
