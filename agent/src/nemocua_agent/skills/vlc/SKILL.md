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
  - Interface > Main interfaces > Qt: look and behaviour of the Qt window (splash screen, slider and
    system tray options).
  - Playlist and Interface > Instances: whether VLC reuses one window or opens one per file.
  - Hotkeys (Simple view): the Global column sets keys that work while another app has focus.
  Click Save. Settings live in ~/.config/vlc/vlcrc; VLC writes it on Save and on exit, so edit that
  file only while VLC is closed.
- A corrected or converted copy (rotate, flip, extract audio, change format): playback effects do not
  change the file. Write a new file with ffmpeg (e.g. `-vf hflip`, `-vf vflip`, `-vf transpose=1`;
  audio only: `-vn` with the target codec) or with Media > Convert/Save.

## Verification
- Check the setting stuck: reopen Tools > Preferences, or `grep` the key in ~/.config/vlc/vlcrc.
- For a written file, check it with `ffprobe` (streams, duration) and look at one frame.

## Finish
- Leave VLC open (and playing, if asked) with no dialog open.
