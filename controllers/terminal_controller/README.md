# Terminal controller

Runs on port `8002`.

## Windows Background Mode

For the executable:

```batch
set TERMINAL_USE_HIDE_CONSOLE=1
start "" /MIN dist\terminal_controller.exe
```

For source-based runs:

```batch
set TERMINAL_USE_HIDE_CONSOLE=1
set TERMINAL_USE_RELOAD=0
python run_server.py
```

Notes:
- logs are written to `logs/terminal_controller.log` relative to the launch directory
- `run_executables.bat` now sets `TERMINAL_USE_HIDE_CONSOLE=1` automatically before launch
- Linux executable runs use `run_executables.sh`, which defaults to background mode and writes `logs/terminal_controller.log` plus `logs/terminal_controller.pid`
