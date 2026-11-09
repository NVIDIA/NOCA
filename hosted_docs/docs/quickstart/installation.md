---
title: Installation
description: Select a CLI release, verify its archive, and install the executable.
---

Run these steps on the operator host after checking [requirements](/docs/quickstart/requirements) and [artifact access](/docs/quickstart/access).

## Select a CLI release

Choose a CLI release from [NVIDIA/NemoCUA Releases](https://github.com/NVIDIA/NemoCUA/releases). CLI tags use `vX.Y.Z` or development variants such as `vX.Y.Z-dev-vN`. These releases can also carry controller packages; controller-only releases use `services-v<version>` tags. Check that the selected release contains the CLI archive you need.

Download the matching `checksums.txt` and `nemocua_<version>_<os>_<arch>.tar.gz` into a fresh directory. Choose `linux` or `darwin`, and `amd64` or `arm64`, for the environment running the CLI. WSL2 uses Linux.

Authenticated GitHub CLI can retrieve selected assets. Replace the tag/archive placeholders with exact release values:

```bash
gh release list --repo NVIDIA/NemoCUA
gh release download '<cli-tag>' --repo NVIDIA/NemoCUA \
  --pattern '<matching-cli-archive>.tar.gz' --pattern checksums.txt \
  --dir ./nemocua-release
```

Retain the selected tag with your installation record. Hosted installer URLs marked pending migration are not installation endpoints.

## Verify before extraction

On Linux, change into the download directory and verify:

```bash
cd nemocua-release
sha256sum --ignore-missing --check checksums.txt
```

On macOS:

```bash
cd nemocua-release
shasum -a 256 --ignore-missing --check checksums.txt
```

Require the selected archive to appear in the output with `OK`. Stop if its hash differs. Extract that verified archive and install:

```bash
tar -xzf '<matching-cli-archive>.tar.gz'
mkdir -p "$HOME/.local/bin"
install -m 0755 nemocua "$HOME/.local/bin/nemocua"
export PATH="$HOME/.local/bin:$PATH"
nemocua version
```

Retain the included legal notices and third-party records. Add the PATH setting to your shell configuration if needed. Compare printed build/version information with the selected release.

## Build from source

Use the Go version declared by the selected repository revision/CI. From an authenticated [NVIDIA/NemoCUA](https://github.com/NVIDIA/NemoCUA) checkout:

```bash
go version
go build -o nemocua .
./nemocua version
```

A local build can report development metadata. Record `git rev-parse HEAD` with it; a branch name does not identify a release. Use that executable consistently during validation.

## Optional local-agent skill

```bash
nemocua agent-skill install --dry-run
nemocua agent-skill install
```

This installs guidance for local coding agents. It does not configure inference, create a target, or launch a task. See [Agent Skills](/docs/docs/agent-skills).

Continue with [First autonomous task](/docs/quickstart) or [First Lite session](/docs/docs/lite).
