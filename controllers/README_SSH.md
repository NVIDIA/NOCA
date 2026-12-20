# SSH-accessible targets

SSH provides remote setup and a way to start processes; clients call the controller
HTTPS APIs directly once those processes are running. You can deploy from source
or copy a native package without registering a NOCA VM or creating a sandbox.
For computer input and visible browser operation, start processes as the intended
interactive desktop user.

## Source setup utilities

Run from `controllers/` on the operator machine, using a Python environment with
the SSH dependencies installed:

```bash
python -m pip install -r ssh_requirements.txt
python linux_ssh_setup.py --help
python windows_ssh_setup.py --help
```

On Linux, run `python linux_ssh_setup.py <ip> <username>` and enter the SSH
password at the hidden prompt. For automation, pass one password line from your
secret source with `--password-stdin`. Add the verified target host key to your
SSH known-hosts file before setup. The Linux utility rejects unknown host keys.
Both utilities accept `--port` (default 22).

The Windows utility still takes the password as a positional argument. For
key-based access without a password argument, use your own SSH session and the
manual source commands below.

The utilities clone `NVIDIA/NOCA` into `TARGET_DIR`, then run setup from its
`controllers/` subdirectory. `REPO_SUBDIR` selects that relative directory.
They install host software and configure the target environment; inspect the
script before running it on a development host. Configuration is read from
`config.env`, then the platform-specific file (`config.env.linux` or
`config.env.windows`), then `config.env.example`, using the first available file.

| Variable | Purpose |
| --- | --- |
| `REPO_URL` | Repository URL; default `github.com/NVIDIA/NOCA.git` |
| `REPO_SUBDIR` | Setup directory within the checkout; default `controllers` |
| `TARGET_DIR` | Checkout location on the remote machine |
| `GIT_TOKEN` | Optional credential for repository cloning |
| `SERVICE_PORTS` | Ports to check; normally `8000,8001,8002` |
| `VNC_MODE` | Linux `managed` setup or `existing` desktop reuse |
| `VNC_PORT`, `VNC_DISPLAY`, `VNC_XAUTHORITY` | Existing Linux desktop connection/session settings |

For example, a Linux host with an existing VNC desktop may use:

```bash
REPO_URL=github.com/NVIDIA/NOCA.git
REPO_SUBDIR=controllers
TARGET_DIR=/opt/noca-services
VNC_MODE=existing
VNC_PORT=5900
VNC_DISPLAY=:1
VNC_XAUTHORITY=/absolute/path/to/the/session/Xauthority
```

Use the display and authority file belonging to the actual session. Windows setup
runs `setup.bat` and uses PsExec to start source processes in the interactive
session; it does not start `run_executables.bat`.

## What the source setup changes

### Linux

The utility installs host packages and Python prerequisites, clones the checkout,
runs `setup.sh` with privilege, and writes controller configuration to a
user-owned `0600` `.env`. Set controller authentication and TLS through the
file paths in [controller configuration](docs/configuration.md).
The Git token is used only for cloning. The VNC password is sent to
`vncpasswd` through stdin. The utility no longer forwards `NVCF_API_KEY` or
edits `/etc/environment`.

If you used an earlier version with credentials configured, review the target's
`.env`, `/etc/environment`, Git remote URL, and any retained setup logs.
Remove obsolete credential entries and rotate any secrets those files exposed.

The later service startup uses the SSH user's session with `nohup`, rather than
launching the GUI processes with sudo. Logs and PID files go under the controller
source directory's `logs/`, using the controller names.

`VNC_MODE=managed` provisions TigerVNC/desktop components. `VNC_MODE=existing`
skips that installation/startup and checks the configured existing port. The
existing-desktop path defaults to `:0` if no `VNC_DISPLAY` is supplied; always set
it explicitly when the real session differs. `VNC_RESOLUTION` and `VNC_PASSWORD`
apply to managed setup. `VNC_PORT` is a VNC listener port, not an X display ID.

Before starting computer input, the utility probes X access with the configured
or discovered readable authority file. `VNC_XAUTHORITY` should identify the real
session's file. A session explicitly authorizing the service user may work
without that file; do not disable access control globally to solve a failed
probe. Inspect the user's actual desktop environment and permissions instead.

### Windows

The utility installs/checks WinGet, Git, and PsTools, runs `setup.bat`, writes
`set_env.bat` in the controller source directory, and persists configured values
with `setx /M`. It locates an interactive session and invokes `start.bat` through
PsExec. The implementation uses PsExec `-s -i`: processes run as LocalSystem in
the selected session, not automatically as the desktop user's account. Check
that identity's file permissions, credentials, and desktop access before relying
on the result. For direct user-owned execution, use the standalone commands in
that user's interactive session.

Both utilities can change persistent host configuration. A failed automated
setup can leave installed packages, configuration, or running processes behind;
inspect the utility's output and target state before running it again. Missing
TLS credentials are not repaired by rerunning dependency installation.

## Credentials and transport

Prepare the target's server certificate/key and private token file using
[standalone deployment](docs/deployment.md#standalone-credentials-and-tls).
Configure absolute **target-side** paths in the launched processes. Source setup
does not generate those credentials automatically. Supply the issuing CA and
token to clients, and ensure the certificate covers the hostname/IP they use.
An open SSH port or a successful repository clone does not establish authenticated
controller readiness.

Native package deployment instead uses the [packaged launchers](docs/deployment.md#packaged-launchers)
with the same transport requirements. The optional `noca vm add` workflow can
manage signed packages and target registration; see [SSH trust](../docs/ssh-transport.md)
and [package compatibility](docs/deployment.md#secure-linux-package-compatibility).

An SSH connection does not itself establish desktop readiness. Controllers must run with the intended interactive user's display/session environment. Check authenticated HTTPS health, then root discovery and observations before input.

## Manual source startup

After installing source dependencies into `controllers/venv`, run each command in a separate terminal from `controllers/`. Export absolute TLS certificate, key, and token-file paths as described in [deployment](docs/deployment.md), and preserve the interactive desktop environment. Browser and terminal imports require the controllers directory on `PYTHONPATH`:

```bash
export PYTHONPATH="$PWD${PYTHONPATH:+:$PYTHONPATH}"
(cd browser_controller && exec ../venv/bin/python launcher.py)
```

```bash
exec venv/bin/python -m computer_controller.run_server
```

```bash
export PYTHONPATH="$PWD${PYTHONPATH:+:$PYTHONPATH}"
(cd terminal_controller && exec ../venv/bin/python run_server.py)
```

These commands run in the foreground. For unattended operation, configure the platform process manager with the same
working directory, credentials, and desktop-session environment, or use the
packaged launchers. The CLI can optionally manage that deployment. A remote shell must have access to the intended desktop session before the computer or graphical browser controller can work.
