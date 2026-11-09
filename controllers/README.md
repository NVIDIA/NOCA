# NeMoCUA Controllers

NeMoCUA Controllers provides HTTP APIs for computer interaction, browser
automation, and terminal operations on the target computer.

## 🏗 Architecture Overview

NeMoCUA controller source is under `controllers/` in NVIDIA/NemoCUA.
Run the commands below from that directory. See [the migration record](docs/repository-migration.md)
for source provenance, tests, and build/release boundaries.

The three controllers run as independent FastAPI processes:

```text
controllers/
├── computer_controller/   # Computer interaction API, port 8000
│   └── legacy/            # Prior computer-use implementation and baselines
├── browser_controller/    # Browser automation API, port 8001
└── terminal_controller/   # Terminal operations API, port 8002
```

Native builds produce `computer_controller`, `browser_controller`, and
`terminal_controller` executables, with `.exe` on Windows. The legacy computer
implementation is excluded from the current computer controller executable.

HTTP contracts, authentication settings, ports, and transport-profile IDs remain
compatible. Package archives use `nemocua-controllers-<platform>-v<version>`.
Controller-only release tags use `services-v<version>`; CLI releases use
`v<version>`. The CLI requires the controller archive name and matching signed
manifest.

The [controller build workflow](../.github/workflows/build-controllers.yml) supports
on-demand Linux AMD64, Linux ARM64, Windows AMD64, and macOS ARM64 builds. Select
one platform or `all`. Manual builds produce unsigned review archives. Publishing
a CLI `v<version>` or controller-only `services-v<version>` GitHub Release builds
all four packages and publishes signed manifests after all required builds pass.
See [CI and signing setup](docs/repository-migration.md#continuous-integration-and-builds).

## Controllers

### Browser controller (port 8001)
A powerful browser automation service built on top of Playwright, providing:
- **Session Management**: Create and manage multiple browser sessions
- **Navigation**: URL navigation, history control, page refresh
- **Interaction**: Click elements, input text, scroll pages, dropdown handling
- **State Management**: Get page content, screenshots, and current state
- **Download Management**: Track and manage file downloads

### Computer controller (port 8000)
A comprehensive computer control service for GUI automation:
- **Mouse Control**: Move, click, double-click, drag operations
- **Keyboard Control**: Type text, press keys, use hotkeys
- **Screenshot Capture**: Take screenshots and return raw PNG data as base64
- **Coordinate Systems**: Convert between different coordinate systems
- **Cross-platform**: Works on Windows, macOS, and Linux

### Terminal controller (port 8002)
A terminal automation service for command execution and file operations:
- **Command Execution**: Run terminal commands asynchronously
- **Process Management**: Track command execution status and output
- **File Operations**: Create, read, write, delete files and directories
- **Cross-platform**: Supports Windows (cmd/PowerShell) and Unix shells

## 📋 Requirements

- **Python 3.11 or higher** (required for browser-use package)
- **Operating System**: Windows, macOS, or Linux
- **For GUI features**: Display server (X11 on Linux)
- **For Linux screenshots**: one of `scrot`, ImageMagick `import`, `xfce4-screenshooter`, `gnome-screenshot`, or `maim`

## 🔧 Installation

### Quick Setup

1. **Clone the repository**:
   ```bash
   git clone https://github.com/NVIDIA/NemoCUA.git
   cd NemoCUA/controllers
   ```

2. **Run the setup script**:
   
   **Linux/macOS**:
   ```bash
   chmod +x setup.sh
   ./setup.sh
   ```
   
   **Windows**:
   ```batch
   setup.bat
   ```

The setup script will:
- Verify Python 3.11+ is installed
- Create a virtual environment
- Install all dependencies
- Install Playwright browsers
- Configure the environment

CI images with preinstalled OS dependencies can set
`SKIP_SYSTEM_DEPENDENCIES=1`. Setup still creates the virtual environment,
installs Python packages, and checks Tkinter. Both Linux build jobs use this
option after installing OS packages and before running setup with the patched
native libraries.

Linux native builds keep full compiler and Python installation output in
`build/logs/linux-native-build.log`. The job trace shows component progress and
a bounded log tail on failure. Both Linux jobs upload `build/logs/` as artifacts
even when the build fails.

Linux builds also rebuild Fontconfig with the patched Expat backend. This keeps
font support without importing the system Fontconfig dependency on the older
`libxml2.so.2` ABI. Archive checks verify the rebuilt Fontconfig hash and still
reject unapproved XML libraries.

The browser service uses CDP directly. Service archives exclude Playwright and
its unused Node/V8 driver; release checks reject these files if they return.
Playwright remains available for source setup and browser installation tools.
Native security patches can retain the upstream version string. Review those
scan results against the CI patch evidence and the hashes of the bundled files.
The [October 28 rescan review](security/rescan-review-2026-10-28.json) records
the decisions and binary checks for the remaining high severity findings.

### Manual Installation

If you prefer manual installation:

```bash
# Create virtual environment
python3.11 -m venv venv

# Activate virtual environment
# Linux/macOS:
source venv/bin/activate
# Windows:
venv\Scripts\activate

# Install dependencies
pip install -r requirements.txt

# Install Playwright browsers
playwright install
```

## ⚙️ Configuration

### Environment Variables

Create a `.env` or `config.env` file in the root directory:

```bash
# Browser configuration
BROWSER_HEADLESS=false
BROWSER_DISABLE_SECURITY=true
MAX_SESSIONS=5

# Paths (optional)
BROWSER_USER_DATA_DIR=/path/to/user/data
BROWSER_DOWNLOADS_PATH=/path/to/downloads
```

### Service Configuration

Each service has its own configuration file:

- **Browser Use**: `browser_controller/config/config.toml`
- **Terminal Use**: `terminal_controller/config/config.toml`

## 🚀 Starting the Services

### Option 1: Executable Deployment (Recommended)

For deployment with prebuilt service executables:

#### Build Executables
```bash
# Windows
scripts\build_executables.bat

# Linux/macOS  
./scripts/build_executables.sh
```

#### Run Executables
**Windows**:
```batch
run_executables.bat
```

**Linux/macOS**:
```bash
# Linux packaged hosts only, run once with sudo/root:
sudo -E ./nemocua-host-setup.sh

# Then start services as the desktop user:
./run_executables.sh
```

The executable runners are the recommended all-service startup path. They locate the built binaries in `dist/`, prepare the runtime environment, and start:

- **Browser Use** on `0.0.0.0:8001`
- **Computer Interaction** on `0.0.0.0:8000`
- **Terminal Use** on `0.0.0.0:8002`

Runner behavior:

- `nemocua-host-setup.sh` installs Linux host prerequisites with sudo/root. It is bundled only for packaged Linux deployments.
- `run_executables.sh` defaults to background mode, writes logs and PID files under `logs/`, stops stale Nemocua services before restart, starts persistent Chromium/CDP on Linux, and preserves `DISPLAY`/`XAUTHORITY` for GUI access. Run it as the desktop user, not with sudo.
- `run_executables.bat` starts the executables minimized, provisions cached Chromium under `C:\nemocua-browsers` when needed, and sets the Windows hidden-console flags for each service.

**Notes:**
- Browser binaries are host-provisioned and are not bundled into the service binaries.
- Deployable packages contain the service binaries plus runtime launch/provision scripts; source setup files and `requirements.txt` are not required on the target machine.
- Release archives have signed sidecar manifests. See [Signed service-package manifests](docs/service-package-signing.md).
- On Linux, run from an unlocked desktop/VNC session with valid `DISPLAY` and `XAUTHORITY`.

### Native macOS packages and NeMoCUA CLI

Apple Silicon uses `arm64` (the same CPU family called `aarch64` in the Linux
CI job), but requires **Mach-O macOS binaries built on a Mac**. The Linux
manylinux job produces ELF binaries and cannot supply this package. The shared
PyInstaller build selects native dependencies on the build host; despite its
historical name, `browser_controller_linux.spec` also packages the macOS driver.
The dependency pins currently select browser-use 0.9.1 on macOS and 0.11.11 on
Linux, so these are not identical runtime environments.

```bash
python3 -m venv venv                 # Python 3.11+, native arm64 on Apple Silicon
./scripts/build_executables.sh      # installs runtime and build dependencies
./scripts/package_macos.sh
# dist/nemocua-controllers-macos-arm64-v0.0.0-dev-macos.tar.gz
```

The builder also recognizes `.venv`, or `NEMOCUA_BUILD_VENV=/path/to/venv`.
`NEMOCUA_SKIP_BUILD_INSTALL=1` skips dependency installation for an already
prepared environment. Set `NEMOCUA_PACKAGE_TAG=vX.Y.Z` for a versioned archive.
Packaging checks the native architecture and code signature; no upload occurs.
These development executables are ad-hoc signed, not notarized distribution
builds. GitHub CI runs macOS source tests. Native Mac package builds remain a
manual qualification step; the package helper includes notices and attribution
without uploading the result.

Extract into a stable directory. Install Chrome/Chromium, or set
`BROWSER_EXECUTABLE_PATH` to its executable (paths with spaces are supported).
The launcher uses a separate automation browser profile under `logs/macos-browser`.
Provision `service-auth-token` and `service-tls/{ca.pem,server-cert.pem,server-key.pem}`
in the package root. NeMoCUA CLI provisioning supplies these files. For a local
test, equivalent existing credentials can be selected with
`NEMOCUA_SERVICE_AUTH_TOKEN_FILE`, `NEMOCUA_SERVICE_TLS_CERT_FILE`,
`NEMOCUA_SERVICE_TLS_KEY_FILE`, and `NEMOCUA_SERVICE_TLS_CA_FILE`. The certificate
must cover `localhost`, or the host selected by `NEMOCUA_SERVICE_HEALTH_HOST`.

```bash
./run_executables.sh start          # on Darwin, delegates to run_macos.sh
./run_executables.sh status
./run_executables.sh stop
# With the companion CLI macOS support:
nemocua vm add local --name my-mac --service-tag v0.0.0-dev-macos
nemocua vm services status my-mac
nemocua vm services stop my-mac
nemocua vm services start my-mac
nemocua vm services restart my-mac
```

Run as the logged-in desktop user, without sudo. The launcher creates user
`launchd` jobs in `gui/<uid>`, so they survive the initiating CLI/SSH connection.
Jobs are loaded for the current login session; this does not install login or
boot persistence. Job definitions, PID files, and logs live under `logs/`.
Startup checks all three authenticated HTTPS endpoints, refuses conflicting
listeners, and rolls back newly started jobs if startup fails. `status` returns
success for live services and prints desktop readiness separately; automation
must check `/health/ready` before attempting native input. Stop removes only this
package's jobs. After a forcibly killed launcher, inspect/remove its empty
`logs/macos-launcher.lock` before retrying.

In System Settings → Privacy & Security, grant **Screen Recording** and
**Accessibility** to `computer_controller`, then stop/start the services.
Keep an unlocked Aqua session available. Development Python and the packaged
executable have separate permissions; rebuilding or moving an ad-hoc signed
binary may require granting them again. A live HTTPS service can correctly
report desktop readiness as unavailable until these grants are present.

The companion CLI supports `vm add local` on macOS, Linux, and Windows. It
registers the current machine using the usual package download/cache and TLS
provisioning flow, bypassing SSH. It detects Mac targets as `macos-arm64` or `macos-x86_64`,
installs under the desktop user's `~/.nemocua/services/<version>`, and uses
`run_macos.sh`. Remote BYOVM registration additionally requires Remote Login;
local registration does not. The CLI prints the macOS permission requirements.
For unpublished builds, place the versioned archive in
`~/.nemocua/cache/services/` on the CLI machine and pass the matching explicit
`--service-tag`; `latest` requires a published package. Use the Mac's address
reachable from the sandbox, since sandbox `localhost` is not the Mac. Local
registration detects the host address automatically; use `--host` to override
it for a VPN or a different sandbox-reachable interface.

### Option 2: Traditional Python Deployment

Use this when running from source instead of packaged executables. Start each service from its own directory:

```bash
# Activate virtual environment first
source venv/bin/activate  # Linux/macOS
# or
venv\Scripts\activate     # Windows

# Start individual services from the repository root, usually in separate terminals
(cd browser_controller && python launcher.py) # Port 8001
python -m computer_controller.run_server  # Port 8000
(cd terminal_controller && python run_server.py)  # Port 8002
```

The legacy all-in-one source scripts `start.sh` and `start.bat` exist, but the executable runners are the maintained all-service startup path.

## 📖 API Documentation

Once services are running, interactive API documentation is available at:

- **Browser Use**: https://localhost:8001/docs
- **Computer Interaction**: https://localhost:8000/docs
- **Terminal Use**: https://localhost:8002/docs

All three services require `NEMOCUA_SERVICE_TLS_CERT_FILE` and
`NEMOCUA_SERVICE_TLS_KEY_FILE` for both source and packaged launches; startup fails
when either value is absent or invalid. HTTPS clients must trust the CA that
issued the configured server certificate.

## 🔌 API Usage Examples

### Browser Automation

```python
import requests

# Create a browser session
response = requests.post("https://localhost:8001/session/initiate")
session_id = response.json()["session_id"]

# Navigate to a URL
requests.post("https://localhost:8001/navigation/go_to_url",
              json={"url": "https://example.com", "session_id": session_id})

# Get page content
response = requests.post("https://localhost:8001/state/get_page_content",
                        json={"session_id": session_id})
content = response.json()["content"]
```

### Computer Control

```python
client = requests.Session()
client.verify = "/path/to/issuing-ca.pem"
client.headers["Authorization"] = "Bearer <service-token>"
base = "https://localhost:8000"

# Choose the focused visual window, then observe before typing into it.
roots = client.get(base + "/accessibility/windows").json()["data"]["roots"]
root = next(r for r in roots if r["focused"] and "visual_observe" in r["capabilities"])
response = client.get(base + "/screenshot/", params={"root_id": root["root_id"]})
response.raise_for_status()
state = response.json()["data"]["state"]
response = client.post(base + "/keyboard/type", json={
    "state_id": state["header"]["state_id"],
    "target": {"focused": True},
    "text": "Hello, World!",
})
response.raise_for_status()
```

Computer Interaction replaces Computer Use in packaged launches. It serves HTTPS
on port 8000 and uses state-bound request/response schemas; older clients need to
adopt its `/openapi.json` contract. The transport manifest retains the logical
`computer_use` key for existing service discovery and now advertises `https`.

### Terminal Operations

```python
# Execute a command
response = requests.post("https://localhost:8002/command/execute",
                        json={"command": "ls -la"})
operation_id = response.json()["operation_id"]

# Check command status
response = requests.get(f"https://localhost:8002/operation/{operation_id}")
status = response.json()["status"]
output = response.json()["result"]["output"]
```

## 🌐 Remote Deployment

### SSH Setup for Remote Machines

The project includes automated SSH setup scripts for deploying to remote machines:

#### Windows Remote Setup
```bash
python windows_ssh_setup.py <ip> <username> <password>
```

#### Linux Remote Setup
```bash
python linux_ssh_setup.py <ip> <username> <password>
```

These scripts will:
- Connect to the remote machine via SSH
- Install all required dependencies
- Clone and set up the repository
- Configure environment variables
- Start all services

### Configuration for Remote Deployment

Edit `config.env` before running SSH setup:

```bash
# GitHub access token for private repository access
GIT_TOKEN=your-github-token

# Repository URL
REPO_URL=github.com/NVIDIA/NemoCUA.git

# Target directory
TARGET_DIR=/opt/nemocua-services  # Linux
# or
TARGET_DIR=D:\nemocua-services     # Windows

# Linux existing VNC example
VNC_MODE=existing
VNC_PORT=5900
VNC_DISPLAY=:1
VNC_XAUTHORITY=/run/user/<uid>/gdm/Xauthority
```

## 🐛 Troubleshooting

### Python Version Issues
- Ensure Python 3.11+ is installed and in PATH
- On Linux: `sudo apt install python3.11` or `sudo dnf install python3.11`
- On macOS: `brew install python@3.11`
- On Windows: Download from [python.org](https://www.python.org)

### Linux GUI Issues
- Install tkinter: `sudo apt install python3-tk` (Ubuntu/Debian)
- Install X11 libraries if running headless
- For screenshots: `sudo apt install xfce4-screenshooter`

### Service Won't Start
- Check if ports 8000, 8001, 8002 are already in use
- Verify virtual environment is activated
- Check logs in terminal output

### Browser Issues
- Executable packages use host-provisioned Chrome/Chromium, not bundled browser binaries
- On Windows, `run_executables.bat` downloads cached Chromium to `C:\nemocua-browsers\chromium` and sets `BROWSER_EXECUTABLE_PATH`
- On Linux, run `sudo -E ./nemocua-host-setup.sh` once to install Chromium and GUI prerequisites; `run_executables.sh` then starts the shared Chromium process as the desktop user.
- Check browser configuration in `browser_controller/config/config.toml`

## 📋 Known Issues

### Linux-Specific
- PyAutoGUI may fail on certain distributions ([Issue #683](https://github.com/asweigart/pyautogui/issues/683))
- X11 authentication issues may occur (see KNOWN_ISSUES.md for fixes)

### Windows-Specific
- Administrator privileges may be required for some operations
- Antivirus software may flag automation tools

## 🛑 Stopping Services

For source-based Linux/macOS runs:
```bash
./stop.sh
```

For source-based Windows runs:
```batch
stop.bat
```

For executable runs, use the process names:

```bash
# Linux/macOS
pkill -f browser_controller
pkill -f computer_controller
pkill -f terminal_controller
```

```batch
rem Windows
taskkill /IM browser_controller.exe /F
taskkill /IM computer_controller.exe /F
taskkill /IM terminal_controller.exe /F
```

## 📦 Project Structure

```text
nemocua-controllers/
├── browser_controller/      # Browser automation service
│   ├── api/             # API route handlers
│   ├── core/            # Core configuration
│   ├── models/          # Data models
│   ├── controllers/        # Business logic
│   └── main.py          # FastAPI app
├── computer_controller/ # Computer control service
│   ├── api/             # API route handlers
│   ├── core/            # State, scheduling and lifecycle
│   ├── contracts/       # Strict Pydantic request/response models
│   ├── platforms/       # Native desktop adapters
│   ├── packaging/       # Executable specification
│   ├── controllers/        # Business logic
│   └── main.py          # FastAPI app
├── terminal_controller/        # Terminal operations service
│   ├── api/             # API route handlers
│   ├── core/            # Core configuration
│   ├── models/          # Data models
│   ├── controllers/        # Business logic
│   └── main.py          # FastAPI app
├── setup.sh/bat         # Setup scripts
├── start.sh/bat         # Start scripts
├── stop.sh/bat          # Stop scripts
├── requirements.txt     # Python dependencies
└── README.md            # This file
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Merge Request

## 📄 License

This project is proprietary to NVIDIA Corporation.

## 👥 Support

For issues, questions, or contributions, please contact the Compiler AI Engineering Solution team.

---

**Note**: This project is designed for automation and testing purposes. Please ensure you have appropriate permissions before automating any systems or applications.


## Monorepo development and CI

Run source tests from `controllers/` with an independent Python 3.12 environment:

```sh
uv venv --python 3.12 .venv
uv pip sync --python .venv/bin/python --require-hashes requirements-test.lock
.venv/bin/python -m unittest discover -s tests -p 'test*.py' -v
.venv/bin/python -m unittest discover -s computer_controller/tests -p 'test*.py' -v
.venv/bin/python -m computer_controller.scripts.generate_openapi --check
```

On Windows, use `.venv/Scripts/python.exe`. GitHub Actions runs these checks on
Linux AMD64/ARM64, Windows, and macOS. The separate manual build workflow retains
patched native release builds for Linux and Windows. See [migration details](docs/repository-migration.md)
for provenance, notices, package staging and release boundaries. Native release
requirements are separate from this test lock.

## License and external materials

NVIDIA-authored source uses [Apache-2.0](LICENSE), with [NOTICE](NOTICE) and
[third-party scope](THIRD_PARTY_NOTICES.md). Dependencies retain their own terms.

NOTICE AND DISCLAIMER: This software automatically retrieves, accesses or interacts with external materials.  Those retrieved materials are not distributed with this software and are governed solely by separate terms, conditions and licenses.  You are solely responsible for finding, reviewing and complying with all applicable terms, conditions, and licenses, and for verifying the security, integrity and suitability of any retrieved materials for your specific use case. This software is provided "AS IS", without warranty of any kind. The author makes no representations or warranties regarding any retrieved materials, and assumes no liability for any losses, damages, liabilities or legal consequences from your use or inability to use this software or any retrieved materials. Use this software and the retrieved materials at your own risk.

Source setup can download Python packages and Playwright browser components.
Windows launchers can obtain [Chromium snapshots](https://download-chromium.appspot.com/).
Linux launchers provision host packages through the configured OS repositories.
The services source is at [NVIDIA/NemoCUA](https://github.com/NVIDIA/NemoCUA/tree/main/services).
Host browsers and user-selected external services have separate terms.
