# SSH Setup Configuration

This guide covers SSH setup for both Windows and Linux environments. The setup scripts use environment-based configuration for better security and flexibility.

When using Collossus ensure that the image is:

```bash 
windows-2025-26100-x86_64-standard-uefi
```

For Linux tested with:

```bash
oraclelinux-9.5-x86_64-standard-uefi
```

## Windows Configuration Files

### `config.env`
The main configuration file that you should edit for your Windows environment.

### `config.env.example` 
A template/example file showing all available configuration options.

## Configuration Options

| Variable | Description | Default |
|----------|-------------|---------|
| `GIT_TOKEN` | GitHub personal access token for cloning | - |
| `REPO_URL` | Repository URL (without token) | `github.com/NVIDIA/NemoCUA.git` |
| `REPO_SUBDIR` | Controller source directory inside the checkout; empty for a standalone layout | `controllers` |
| `TARGET_DIR` | Target directory for cloning | `D:\nemocua-services` |
| `SERVICE_PORTS` | Ports to check (comma-separated) | `8000,8001,8002` |

## Windows Setup

1. **Copy the example file:**
   ```bash
   cp config.env.example config.env
   ```

2. **Edit the configuration:**
   ```bash
   # Edit config.env with your values
   GIT_TOKEN=your-actual-token-here
   TARGET_DIR=C:\your-preferred-directory
   SERVICE_PORTS=8000,8001,8002
   ```

3. **Run the script:**
   ```bash
   python windows_ssh_setup.py <ip> <username> <password>
   ```

The script will:
1. Install WinGet, Git, and PsTools
2. Clone the repository
3. **Set up environment variables from config files**
4. Run setup and start scripts with the configured environment

### Windows Environment Variables

The SSH setup script automatically:
- Loads variables from `config.env`, `config.env.windows`, or `config.env.example`
- Sets them as system environment variables using `setx`
- Creates a `set_env.bat` file that's called before starting services

The current Windows SSH setup runs `setup.bat` and starts the source-based services via `start.bat` in an interactive desktop session using PsExec. It does not run `run_executables.bat`.
   
### Fallback Behavior (Windows)

The Windows script will:
1. Try to load `config.env`
2. If not found, fallback to `config.env.example`
3. If neither exists, use hardcoded defaults

This ensures the script works even without configuration files.

## Linux Setup

Run the Linux SSH setup script:

```bash
python linux_ssh_setup.py <ip> <username> <password>
```

The script will:
1. Install required packages (Python, pip, Git, etc.)
2. Clone NVIDIA/NemoCUA to `/opt/nemocua-services` and use its `controllers/` directory
3. Run the setup script to install dependencies
4. **Set up environment variables from config files**
5. Start all services with the configured environment

### Environment Variables

The SSH setup script automatically:
- Loads variables from `config.env`, `config.env.linux`, or `config.env.example`
- Sets them both in `/etc/environment` (system-wide) and creates a `.env` file in the project

### Linux SSH Setup Notes

The Linux SSH setup script (`linux_ssh_setup.py`) has been updated to:
- **Fix the sudo PATH issue**: Now uses absolute paths (`sudo /opt/nemocua-services/controllers/setup.sh`) instead of relative paths
- **Automatically set environment variables**: Loads from config files and sets them system-wide
- **Start services without sudo**: Starts each service directly with `nohup ... launcher.py` so the process keeps user-session X11 access

If the remote Ubuntu machine already has VNC running, set:

```bash
VNC_MODE=existing
VNC_PORT=5900
```

This skips TigerVNC installation/startup, verifies port `5900`, and starts services with `DISPLAY=:0`.
If the VNC desktop uses a different X display, set `VNC_DISPLAY` explicitly, for example `VNC_DISPLAY=:1`.
If the existing display requires Xauthority, also set `VNC_XAUTHORITY` to the readable Xauthority file for that VNC session.
If the display has been authorized with `xhost +SI:localuser:<account>`, the setup can run without `VNC_XAUTHORITY`.

### Manual Troubleshooting

If the setup script fails, you can manually run:

```bash
# For setup
sudo /opt/nemocua-services/controllers/setup.sh

# For starting source services in the same style as linux_ssh_setup.py
cd /opt/nemocua-services/controllers
source /opt/nemocua-services/controllers/.env
export DISPLAY=:1
export XAUTHORITY=/run/user/<uid>/gdm/Xauthority
mkdir -p logs
nohup bash -lc 'cd browser_controller && exec ../venv/bin/python launcher.py' > logs/browser_use.log 2>&1 & echo $! > logs/browser_use.pid
nohup bash -lc 'exec venv/bin/python -m computer_controller.run_server' > logs/computer_controller.log 2>&1 & echo $! > logs/computer_controller.pid
nohup bash -lc 'cd terminal_controller && exec ../venv/bin/python run_server.py' > logs/terminal_controller.log 2>&1 & echo $! > logs/terminal_controller.pid
```

Do not start GUI services with `sudo`; doing so usually breaks `DISPLAY`/`XAUTHORITY` access.
