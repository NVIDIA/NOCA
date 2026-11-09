---
title: Artifact Access and Authentication
description: Configure separate GitHub release, GHCR image, and model-provider credentials.
---

Set up access on the operator host before target provisioning and sandbox creation. Repository, image, and model-provider access are independent. A browser login used to download the CLI does not authenticate Docker or subsequent CLI release requests.

## GitHub releases

CLI archives and signed controller archive/manifest pairs come from [NVIDIA/NemoCUA Releases](https://github.com/NVIDIA/NemoCUA/releases). Controller packages can accompany CLI `v<version>` releases or controller-only `services-v<version>` releases. Select the intended artifact and version; CLI, controller, and agent-image deployment remain separate operations.

For private releases, authenticate GitHub CLI with an account that has repository access:

```bash
gh auth login --hostname github.com
gh auth status --hostname github.com
gh release list --repo NVIDIA/NemoCUA
```

Controller downloads first try anonymous access. On GitHub 401, 403, or 404, NeMoCUA retries using `GH_TOKEN`, then `GITHUB_TOKEN`, then the active `gh auth` credential. If GitHub CLI is unavailable, supply a token through a protected environment source. Do not put token values in command arguments.

These credentials do not configure Docker. An explicit controller version with a verified cached archive/manifest pair can avoid a GitHub request; `latest` still needs release resolution.

## Image registry

Native/Lite images use `ghcr.io/nvidia/nemocua`; the default tag is `latest`. Private image and signature access needs the corresponding package permission, including `read:packages`, and access to the package.

One supported path is a Docker login. Replace `<github-user>` with your GitHub login. The token passes through stdin:

```bash
gh auth refresh --hostname github.com -s read:packages
gh auth token --hostname github.com |
  docker login ghcr.io -u '<github-user>' --password-stdin
```

Alternatively, populate `NEMOCUA_REGISTRY_USERNAME` and `NEMOCUA_REGISTRY_TOKEN` from a protected secret source. When a pull uses them, NeMoCUA creates a temporary Docker configuration and removes it afterward. Custom registries use the operator's Docker credentials.

Native/Lite creation verifies the resolved manifest digest with Cosign and the embedded public key. Signatures normally reside in the image repository's `/signatures` repository. Cached images still need signature access. When no temporary login is created for a cached image, Cosign uses existing Docker credentials.

Keep image verification enabled for normal onboarding. Explicit unsigned-development-image behavior is described in [Agent sandboxes](/docs/docs/managed#images).

## Model providers

Artifact credentials do not grant inference access. The host router needs a provider API key or supported saved reference. Native tasks need planning and general aliases; screenshot-consuming models need image support. Codex additionally needs the Responses API.

For the NVIDIA example, obtain a key and permitted model IDs from your provider account. In Bash or Zsh, you can read the key without placing its value in shell history:

```bash
printf 'NVIDIA API key: '
read -r -s NVIDIA_API_KEY
printf '\n'
export NVIDIA_API_KEY
```

Run provider configuration and router startup in that terminal. The router inherits its environment when launched; changing another shell does not update an existing daemon.

See [Inference](/docs/docs/inference) for other provider credential inputs and lifetime. Parser access can require a separate deployment and key.

## Controllers and MCP

Target SSH credentials, controller token/CA trust, MCP OAuth, and saved references have separate owners. Linking delivers controller configuration; it does not copy the host vault or Docker login into the agent. Use [Credentials](/docs/docs/credentials), [Target machines](/docs/docs/vm-byovm), and [MCP](/docs/docs/mcp).

Continue with [Install and verify](/docs/quickstart/installation).
