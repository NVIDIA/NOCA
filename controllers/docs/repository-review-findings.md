# Repository Review Findings

Date: 2026-04-29

This document records the current documentation and startup consistency review.
The review focused on how Nemocua services are started through executable
runners, source-mode scripts, and SSH setup helpers.

## Current Service Layout

- `browser_controller`: Browser Use API on port `8001`
- `computer_use`: Computer Use API on port `8000`
- `terminal_controller`: Terminal Use API on port `8002`

The local browser service directory is `browser_controller`. The name
`browser_use` is reserved for the third-party Python dependency and should not
be used as a repository path.

## Startup Paths

### Executable Runners

The recommended all-service startup path is the executable runner:

- Windows: `run_executables.bat`
- Linux packaged hosts: `sudo -E ./nemocua-host-setup.sh` once, then `./run_executables.sh`
- macOS: `./run_executables.sh`

The runners expect prebuilt binaries under `dist/` or the repository root.
The Linux host setup script prepares privileged system dependencies; the Linux
runtime runner verifies dependencies and then starts services as the desktop user.

Windows behavior:

- Locates the prebuilt service executables under `dist/` or the repository root.
- Provisions cached Chromium under `C:\nemocua-browsers` when needed.
- Starts `browser_controller.exe`, `computer-use-service.exe`, and
  `terminal_controller.exe` minimized.
- Sets hidden-console environment flags for the service processes.

Linux behavior:

- Defaults to background mode through `NEMOCUA_EXECUTABLE_START_MODE`, falling
  back to `NEMOCUA_START_MODE`, then `background`.
- Starts or reuses a persistent Chromium CDP process.
- Ensures a screenshot tool is installed.
- Preserves `DISPLAY` and `XAUTHORITY` for desktop automation.
- Stops stale Nemocua service processes before restart.
- Writes logs and PID files under `logs/`.

### Source-Mode Startup

For direct source runs, start services individually from their service
directories:

```bash
cd browser_controller && python launcher.py
cd computer_use && python run_server.py
cd terminal_controller && python run_server.py
```

The root `start.sh` and `start.bat` scripts are legacy source-mode helpers. The
executable runners are the maintained all-service deployment path.

### Linux SSH Setup

`linux_ssh_setup.py` runs `setup.sh`, prepares environment variables, then
starts each source service directly with `nohup` and the service launcher. It
does not start services by running `start.sh`.

For existing VNC sessions:

- Set `VNC_MODE=existing`.
- Set `VNC_PORT` to the VNC TCP port, commonly `5900`.
- Set `VNC_DISPLAY` if the X display differs from the port-derived display.
- Set `VNC_XAUTHORITY` when the display requires a readable Xauthority file.
- If the desktop has been authorized with `xhost +SI:localuser:<account>`,
  Xauthority may not be required.

Services must run as the regular desktop user, not with `sudo`, so they retain
access to `DISPLAY` and `XAUTHORITY`.

### Windows SSH Setup

`windows_ssh_setup.py` runs `setup.bat`, creates `set_env.bat`, then starts
source services through `start.bat` in an interactive desktop session using
PsExec. It currently does not run `run_executables.bat`.

## Screenshot Behavior

Computer Use no longer calls NVCF or OmniParser. `GET /screenshot/` returns:

```json
{"status": "success", "screenshot": "<base64_png>"}
```

Screenshot analysis is expected to happen outside the Computer Use service.
The legacy `/mouse/clickElement` and `/mouse/doubleClickElement` endpoints still
read parsed-element state if another component provides it, but `/screenshot/`
does not populate that state.

## Verification

Current verification command:

```bash
python3 -m unittest discover -s tests -p 'test*.py' -v
```

The suite currently covers startup-script expectations, Linux SSH existing-VNC
behavior, screenshot runtime behavior, and build artifact page generation.
