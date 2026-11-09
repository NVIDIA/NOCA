---
title: Platform Requirements
description: Prepare the operator host, target session, artifact access, and model capabilities.
---

Operator-host support and target-machine support are separate. Check both before creating resources.

## Operator host

| Requirement | Purpose |
| --- | --- |
| Linux or macOS, amd64 or arm64 | Run the matching CLI release archive |
| Windows through WSL2 | Run the Linux CLI artifact with the Linux prerequisites; no Windows CLI archive is supplied |
| Docker CLI and reachable engine | Run the managed OpenShell gateway and sandboxes |
| OpenShell v0.1.4 | The CLI resolves this exact release and verifies downloaded artifacts |
| Cosign | Verify native and Lite image signatures |
| GitHub CLI (`gh`) | Use the documented authenticated release-download and GHCR-login workflow |
| GitHub release and GHCR access | Retrieve private packages, images, and signatures |
| Multipass | Create local targets with `vm create` |
| SSH target access | Register remote targets and perform SSH/SFTP operations |

The gateway runs as the intended operator user's launchd service on macOS or systemd user service on Linux. WSL2 does not itself provide the target's Windows interactive desktop.

### Docker on macOS

With Colima installed:

```bash
colima start
docker ps
```

If Docker's default socket does not resolve, select the absolute socket before gateway startup:

```bash
export DOCKER_HOST="unix://$HOME/.colima/default/docker.sock"
docker info
```

Use that terminal environment for `nemocua gateway start`. The managed gateway records the selected Unix Docker endpoint.

### Cosign lookup

The CLI checks `/usr/bin`, `/usr/local/bin`, and `/opt/homebrew/bin` for Cosign. For another installation, set its absolute path:

```bash
export NEMOCUA_COSIGN_BIN="$HOME/go/bin/cosign"
```

The current private signing format is tested with Cosign v3.1.3. Cached images still require signature verification/access; `--pull-policy never` does not establish offline verification.

## Target session

| Target | Desktop prerequisite |
| --- | --- |
| Managed Multipass VM | `vm create` provisions Ubuntu 24.04 with Xfce |
| Existing Linux | Accessible X11 session, correct display/X authority; Wayland is unsupported |
| Windows | Logged-in interactive desktop; SSH alone is insufficient |
| macOS | Unlocked Aqua session and Screen Recording/Accessibility permissions for the installed computer controller |

The controller release workflow builds Linux AMD64, Linux ARM64, Windows AMD64, and macOS ARM64 packages. Select a controller package matching the target; the operator CLI has its own platform and architecture selection.

Remote registration currently uses SSH password authentication. Local registration provisions controllers without SSH and does not establish SFTP transport. BYOVM/local registration uses an existing desktop; it does not install a noVNC desktop server. See [Target machines](/docs/docs/vm-byovm).

## Model capability

Native tasks need planning and general aliases; screenshot observations require a vision-capable general model. Codex requires a vision-capable general route supporting the Responses API. A Chat Completions-only endpoint is insufficient for Codex.

Direct Lite requests use reasoning supplied by your local coding agent and do not require a NeMoCUA model route. Optional screenshot parsing has separate deployment and route requirements.

Continue with [Artifact access](/docs/quickstart/access), then [Installation](/docs/quickstart/installation).
