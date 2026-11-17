# NemoCUA

[![License](https://img.shields.io/badge/License-Apache_2.0-blue)](LICENSE)
[![Security Policy](https://img.shields.io/badge/Security-Report%20a%20Vulnerability-red)](SECURITY.md)

NemoCUA is a computer-use agent that plans and carries out tasks on a real desktop, browser and terminal, together with the tooling to run it safely at scale. You describe a goal in plain language. The agent breaks it into steps, controls a target machine to complete them, checks its own work against what you asked for, and saves every step so a task can be paused, inspected and resumed.

https://github.com/user-attachments/assets/d6643463-1858-4f4f-a8e6-17afe879b778

Eight VMs, eight sandboxes and eight tasks running in parallel, all scripted from one terminal.

## What is in this repository

| Component | What it does | Start here |
| --- | --- | --- |
| **CLI** (Go) | Creates and manages VMs and agent sandboxes, routes model requests, and starts and monitors tasks. | [CLI documentation](docs/cli/README.md) |
| **Agent** (Python) | Plans, executes and verifies tasks with computer, browser and terminal tools. Runs inside an [OpenShell](https://github.com/NVIDIA/OpenShell) sandbox. | [`agent/`](agent/) and [agent documentation](agent/docs/README.md) |
| **VM services** | HTTPS services on the target machine that let the agent control its screen, browser and terminal. Published as GitHub release archives and installed by the CLI. | [VM usage](docs/cli/README.md#vm-usage) |
| **Documentation site** | Operator handbook with quickstart, guides and CLI reference, built with Fern from `hosted_docs/`. | [`hosted_docs/`](hosted_docs/README.md) |

## How it works

![NemoCUA architecture: the operator drives the CLI, which creates an OpenShell sandbox running the agent, which controls the target VM through HTTPS tool services](docs/architecture.png)

1. You or your automation run CLI commands. The CLI provisions a target VM (Multipass, or your own machine over SSH) and starts the computer, browser and terminal services on it.
2. The CLI creates an OpenShell sandbox from the agent image and links it to the VM.
3. The agent in the sandbox calls the VM's services over HTTPS and asks the model endpoint you configured what to do next. The CLI's router keeps provider credentials out of the sandbox.
4. Task state is saved as it goes, so you can read events and logs, answer questions or approve actions, and pause, resume or stop at any point.

See the [architecture overview](docs/architecture.md) and the [agent architecture](agent/docs/architecture.md) for details.

## Quick start

You need Docker (Docker Engine, Docker Desktop or Colima), network access to download OpenShell, and either [Multipass](https://multipass.run) or an SSH-reachable machine to use as the target.

Build the CLI from source, or download an archive from [GitHub Releases](https://github.com/NVIDIA/NemoCUA/releases):

```bash
git clone https://github.com/NVIDIA/NemoCUA.git
cd NemoCUA
go build -o nemocua .
```

Create a target VM and a sandbox, then run a task:

```bash
nemocua vm create                  # provision a local Ubuntu VM with the desktop services
nemocua sandbox create             # create the agent sandbox and link it to the VM
nemocua task start <sandbox-name> --task-id demo-task --query "open settings"
nemocua task logs <sandbox-name> --task-id demo-task
nemocua sandbox destroy <sandbox-name>
```

Tasks need a model endpoint. Configure a provider and route first with the [model router setup](docs/cli/README.md#model-router-clean-start). Every command and option is in the [CLI documentation](docs/cli/README.md).

## The agent

The agent is a Python package in [`agent/`](agent/), built on [Pydantic AI](https://ai.pydantic.dev). It is published as the container image `ghcr.io/nvidia/nemocua`, which the CLI pulls and verifies when it creates a sandbox.

- **Plan, act, verify.** A planner turns your request into steps. Executors run them with computer, browser or terminal tools, and an assessor checks each requirement against evidence before a task counts as done.
- **You stay in control.** Anything that could change the target pauses for approval, and the agent can stop to ask you a question.
- **Bring your own models.** Each role can use a different OpenAI-compatible endpoint. No model weights are bundled.
- **Extensible.** Add tools from [MCP servers](agent/docs/guides/mcp.md), or drive the target directly with no model in [Lite mode](agent/docs/guides/lite.md).

To run the agent on its own, follow the [agent README](agent/README.md).

## Task demos

Each demo is a real NemoCUA run, sped up to about three minutes with the steps captioned on screen.

### Find where a photo was taken

From a single street photo, the agent reads the signs, matches the scene in Google Street View and returns the coordinates.

https://github.com/user-attachments/assets/8cd154a8-71b7-4f92-9f50-07876b8655f0

### Book a train trip for two

It plans a multi-leg rail journey on a booking site while following the traveler's constraints on dates, transfers and cost.

https://github.com/user-attachments/assets/da739ef7-cf95-408b-bf85-b91bb732b55d

### Rebuild a 3D part from a video

It watches a reference video of a CAD session, then reproduces the part in SolveSpace and saves it.

https://github.com/user-attachments/assets/bb4b1d4b-ee4a-4f1d-8ef5-3a388094662e

### Resolve co-author comments in Overleaf

It works through review comments in a shared LaTeX project while other authors are editing.

https://github.com/user-attachments/assets/39b2c3c6-46de-4866-8d55-f90cdb7512fe

### Fix a heart-rate monitor circuit board

In KiCad, it adds the missing analog front-end chip, wires it into the schematic and routes the copper on the board.

https://github.com/user-attachments/assets/2b87ab4d-2849-4391-a2aa-ca0aa6e4cf0b

## Documentation

| Topic | Where |
| --- | --- |
| CLI commands, configuration, sandboxes and VMs | [CLI documentation](docs/cli/README.md) |
| Web portal for agents and their work | [Agent monitoring portal](hosted_docs/docs/docs/portal.mdx) |
| Agent install, configuration and architecture | [Agent documentation](agent/docs/README.md) |
| CLI architecture and task protocol | [Architecture](docs/architecture.md), [CLI protocol](docs/cli-protocol-spec.md) |
| MCP servers in sandboxes | [MCP support](docs/mcp-support.md) |
| Signed agent images | [Signed agent](docs/signed-agent.md) |
| Credential storage, SSH and file transfer | [Credential storage](docs/credential-storage.md), [SSH transport](docs/ssh-transport.md), [VM transfer](docs/vm-transfer.md) |
| Dev container and local CI | [Dev container](docs/dev-container.md), [Local GitHub Actions](docs/local-github-actions.md) |

## Community

- **Bugs and feature requests:** [GitHub Issues](https://github.com/NVIDIA/NemoCUA/issues). See [SUPPORT.md](SUPPORT.md) for what we can help with.
- **Security vulnerabilities:** follow [SECURITY.md](SECURITY.md). Do not open a public issue.
- **Contributing, conduct and governance:** [CONTRIBUTING.md](CONTRIBUTING.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md), [GOVERNANCE.md](GOVERNANCE.md) and [MAINTAINERS.md](MAINTAINERS.md).

## License

Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.

NVIDIA-authored project code is licensed under the Apache License 2.0; see [LICENSE](LICENSE). Third-party components retain their own license terms.

| Source or collection | Component | License terms | License and notice files |
| --- | --- | --- | --- |
| [`agent/`](agent/) | NeMoCUA Python agent source | Apache-2.0 for NVIDIA-authored code; dependencies retain their own terms | [`agent/LICENSE`](agent/LICENSE), [`agent/NOTICE`](agent/NOTICE), and [agent dependency scope](THIRD_PARTY_NOTICES.md#agent-source) |
| [`internal/vmdashboard/assets/vendor/novnc/`](internal/vmdashboard/assets/vendor/novnc/) | noVNC 1.6.0 and incorporated DES code | MPL-2.0, BSD-2-Clause, and BSD-3-Clause | [`LICENSE.txt`](internal/vmdashboard/assets/vendor/novnc/LICENSE.txt), [`LICENSE.MPL-2.0`](internal/vmdashboard/assets/vendor/novnc/docs/LICENSE.MPL-2.0), [`LICENSE.BSD-2-Clause`](internal/vmdashboard/assets/vendor/novnc/docs/LICENSE.BSD-2-Clause), [`LICENSE.BSD-3-Clause`](internal/vmdashboard/assets/vendor/novnc/docs/LICENSE.BSD-3-Clause), and retained copies under [`third_party/licenses/vendor/noVNC/`](third_party/licenses/vendor/noVNC/) |
| [`internal/vmdashboard/assets/vendor/novnc/lib/vendor/pako/`](internal/vmdashboard/assets/vendor/novnc/lib/vendor/pako/) | pako | MIT | [`internal/vmdashboard/assets/vendor/novnc/lib/vendor/pako/LICENSE`](internal/vmdashboard/assets/vendor/novnc/lib/vendor/pako/LICENSE) and retained copy [`third_party/licenses/vendor/noVNC/LICENSE.pako-MIT`](third_party/licenses/vendor/noVNC/LICENSE.pako-MIT) |
| Generated noVNC bundle | Babel helpers | MIT | [`internal/vmdashboard/assets/vendor/novnc/licenses/babel/LICENSE`](internal/vmdashboard/assets/vendor/novnc/licenses/babel/LICENSE) and retained copy [`third_party/licenses/vendor/babel/LICENSE`](third_party/licenses/vendor/babel/LICENSE) |
| Generated noVNC bundle | regenerator-runtime | MIT | [`internal/vmdashboard/assets/vendor/novnc/licenses/regenerator-runtime/LICENSE`](internal/vmdashboard/assets/vendor/novnc/licenses/regenerator-runtime/LICENSE) and retained copy [`third_party/licenses/vendor/regenerator-runtime/LICENSE`](third_party/licenses/vendor/regenerator-runtime/LICENSE) |
| [`third_party/licenses/go-stdlib/go1.26.11/`](third_party/licenses/go-stdlib/go1.26.11/) | Go 1.26.11 runtime and standard library | BSD-3-Clause and additional permissive notices | [`LICENSE`](third_party/licenses/go-stdlib/go1.26.11/LICENSE), [`PATENTS`](third_party/licenses/go-stdlib/go1.26.11/PATENTS), and [`THIRD_PARTY_NOTICES`](third_party/licenses/go-stdlib/go1.26.11/THIRD_PARTY_NOTICES) |
| [`third_party/licenses/go/`](third_party/licenses/go/) | Versioned Go modules listed in [`THIRD_PARTY_DEPENDENCIES.csv`](THIRD_PARTY_DEPENDENCIES.csv) | Per component: MIT, BSD-2-Clause, BSD-3-Clause, or Apache-2.0 | Retained `LICENSE`, `LICENSE.txt`, `NOTICE`, `PATENTS`, and license-declaration `README.md` files in the versioned module directories |
| [`third_party/licenses/npm/`](third_party/licenses/npm/) | `eval`, `format`, `khroma`, `require-like`, minimatch, and its matcher and brace-expansion dependencies | MIT and BlueOak-1.0.0, per component | Retained upstream license files or README declarations in each versioned package directory |
| [Shared package licenses](third_party/licenses/README.md) | Python, Rust, native, and Ubuntu package notices used by the controllers and agent image | Per-component terms, including GPL/LGPL, runtime exceptions, and Microsoft runtime terms | [Combined summary](third_party/licenses/SUMMARY.csv), retained notices grouped by package/version, and source provenance |
| [Artifact inventories](third_party/inventories/README.md) | Inspected controller archives and Ubuntu 24.04 agent image additions | Component and platform scope is recorded for each artifact | Archive/image identities, original source and member paths, source-delivery records, and open review items |

See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for attribution and distribution scope, [third_party/licenses/README.md](third_party/licenses/README.md) for the retained-license index, and [THIRD_PARTY_NPM_DEPENDENCIES.csv](THIRD_PARTY_NPM_DEPENDENCIES.csv) for the complete documentation dependency inventory. Public-release preparation is tracked in [OPEN_SOURCE_CHECKLIST.md](OPEN_SOURCE_CHECKLIST.md).

## External materials

NOTICE AND DISCLAIMER: This software automatically retrieves, accesses or interacts with external materials.  Those retrieved materials are not distributed with this software and are governed solely by separate terms, conditions and licenses.  You are solely responsible for finding, reviewing and complying with all applicable terms, conditions, and licenses, and for verifying the security, integrity and suitability of any retrieved materials for your specific use case. This software is provided "AS IS", without warranty of any kind. The author makes no representations or warranties regarding any retrieved materials, and assumes no liability for any losses, damages, liabilities or legal consequences from your use or inability to use this software or any retrieved materials. Use this software and the retrieved materials at your own risk.

Automatic NVIDIA retrievals include [OpenShell releases](https://github.com/NVIDIA/OpenShell/releases),
[NeMoCUA agent images](https://github.com/NVIDIA/NemoCUA/pkgs/container/nemocua),
and [NeMoCUA services release archives](https://github.com/NVIDIA/NemoCUA/releases).
The agent image build uses `nvcr.io/nvidia/base/ubuntu:24.04` from NVIDIA's registry.
Configured model providers, MCP servers, and remote services retain their own
terms. See [agent container publishing evidence](agent/docs/container-publishing.md)
for the image's base, source delivery, and attribution locations.
