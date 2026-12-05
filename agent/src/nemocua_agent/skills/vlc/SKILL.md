---
name: vlc
description: >-
  Using VLC media player: working in the running player, finding and changing preferences, where
  VLC keeps its settings, and producing changed media files. Use for any step that plays media in
  VLC or changes VLC's settings.
kind: execution
profiles: [computer_use, terminal_use]
apps: [VLC]
---
## How VLC behaves
- If VLC is already running, work in that window (its Media menu opens files and streams).
  Starting `vlc` from a terminal launches a second player and leaves the open one as it was.
- Tools > Preferences has a Simple view and, under "Show settings: All" (bottom left), the full
  tree of every option. Changes take effect when you click Save.
- Settings live in ~/.config/vlc/vlcrc. Each key has a comment with its label above it, so
  `grep -n -B1 -i 'WORDS' ~/.config/vlc/vlcrc` finds the key for a label shown in Preferences.
  VLC rewrites the file on Save and on exit, so edit it only while VLC is closed, and set only
  keys that exist.
- Path fields store the text as typed: use absolute paths (`/home/USER/...`) or Browse; `~` is not
  expanded.
- Playback effects and filters change only what is shown, not the file. A changed copy of a file
  must be written (ffmpeg or Media > Convert/Save).

## Verification
- Reopen Preferences, or `grep` the key in ~/.config/vlc/vlcrc, to confirm a setting stuck.
- Check a written file with `ffprobe` (streams, duration) and look at one frame.

## Finish
- Leave one VLC window open (and playing, if asked) with no dialog open.
- If the application cannot do what is asked, say so plainly; do not produce a substitute that
  only looks like the result.
