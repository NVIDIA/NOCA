---
title: Architecture
description: CLI commands, execution runtimes, trust boundaries, inference routing, target controllers, and persisted state.
toc_max_heading_level: 3
---

## System overview

NeMoCUA is a Go/Cobra CLI that provisions agent sandboxes through OpenShell, prepares target machines, routes inference requests, and manages persisted computer-use tasks.

It has two operator-facing roles:

- **Infrastructure and configuration:** manage the gateway, sandboxes, targets, credentials, inference routes, MCP registrations, and optional input guardrails.
- **Execution and inspection:** launch autonomous tasks, supply approvals or feedback, execute Lite requests chosen by local coding agents, and inspect task events, artifacts, and transfers.

The operator machine hosts the CLI, OpenShell gateway, sandbox containers, inference router, and host relay processes. A target can be a separate VM or physical machine, or the operator machine itself. The target hosts the computer, browser, and terminal controllers. These are separate roles even when they share one machine.

![Operator tools manage OpenShell sandboxes; sandboxes reach target controllers directly, inference through the host router, and host MCP servers and target files through the host relay.](../../static/img/workflow.svg)

*Default managed paths. Native and Codex tasks use inference; local coding agents choose and submit Lite controller requests. The managed host relay serves autonomous native sandboxes. MCP placement cases are shown below.*

## Components

<a id="three-layer-architecture" />

**Three-layer architecture**

![Three layers: operators and local coding agents; the CLI and host control services; and sandbox runtimes, target controllers, and upstream providers. The OpenShell gateway manages sandboxes rather than proxying model requests.](../../static/img/arch_simple.svg)

<a id="runtime-and-target-services" />

Execution spans the sandbox runtime, target controllers, and host inference/relay services. Network policy and runtime authorization govern different boundaries: permission to contact an endpoint does not itself approve a tool call.

<a id="external-harness" />

### Operators and local coding agents

Human operators and local coding agents invoke CLI commands and consume their output and exit status. Local coding agents can coordinate work across independent sandbox/target pairs. With Lite, the local coding agent owns reasoning, observation interpretation, and action selection.

The public task interface uses command arguments and persisted state. It does not expose a stdin-driven task bridge or a token-streaming stdout protocol. `task events` and `task logs` retrieve recorded events; callers poll them for updates. The interactive TUI provides a separate operator interface.

### CLI and host services

The CLI owns configuration, lifecycle operations, and host-side coordination:

- **Gateway and sandbox management:** provision the managed gateway, build/select sandbox images, apply network policy, and reconcile local sandbox records with OpenShell inventory.
- **Target management:** create or register machines, install signed controller packages, manage controller lifecycle, and establish SSH and HTTPS trust.
- **Task management:** check links and active tasks, start or resume the in-sandbox runtime, and record the active task pointer in `sandboxes.yaml`.
- **Inference and credentials:** manage route aliases, provider records, credential references, router lifecycle, and optional input checks.
- **Host relay:** authorize protected MCP calls and file transfers without placing host MCP or VM SSH credentials in the agent sandbox.
- **Inspection:** expose task state, plans, feedback, events, transfer status, and interactive views.

The CLI does not execute the agent's planning loop. Task records and execution history belong to the runtime inside the sandbox; the host registry stores sandbox identity, target links, and active-task metadata.

#### OpenShell managed gateway

NeMoCUA uses OpenShell `v0.1.4` and creates sandboxes in its default workspace. It provisions one managed user service with TLS, mTLS user RPC authorization, OpenShell-managed sandbox bearer tokens, gateway signing keys, a persisted Docker Unix endpoint, and a digest-pinned supervisor.

The service identity derives from the canonical gateway-state directory. Commands use the gateway name and endpoint in its manifest, independently of an externally selected OpenShell registration. Sandbox records without gateway fields can use that manifest; incomplete or conflicting bindings fail before OpenShell operations run.

Lifecycle commands verify service ownership, PID, listener, and SQLite database holders before mutation. A stopped state requires all four to be inactive. Processes that hold the gateway database open are not terminated unless the lifecycle manager recognizes them as NeMoCUA processes. Recognized prior NeMoCUA service identities can be migrated without replacing the gateway database or sandbox records; unrelated services are not adopted.

`gateway select <gateway>` restores or selects the manifest's managed gateway; it does not switch NeMoCUA to an arbitrary gateway. `gateway destroy` requires confirmation, or `--yes`, and removes every sandbox hosted by that gateway across all workspaces, the local sandbox registry, service registration, and gateway state. The pinned binary cache remains.

Sandbox creation waits for OpenShell to report `Ready`; the CLI validates the returned sandbox object before saving local metadata. The inference router has its own lifecycle and can run without the gateway. Router startup does not register an OpenShell inference provider.

#### Host components

| Component | Responsibility |
|---|---|
| **Config and registry stores** | Persist CLI configuration, sandbox/target records, active-task pointers, and cached assets on the host. Autonomous task state remains inside the sandbox. |
| **Credential store** | Resolve versioned secret references through the Linux `secret-service` or `systemd` credential backend. Configuration and recovery journals store references and metadata. Environment-based provider credentials remain a separate option. |
| **Gateway manager** | Own the OpenShell user service, manifest, registration, trust material, lifecycle locks, and destructive cleanup. |
| **Sandbox manager** | Verify/select images, build derived runtime images, provision through OpenShell, apply policy, and reconcile sandbox identity. |
| **Sandbox linker** | Bind a registered target, deliver controller credentials and CA trust, update controller endpoints/policy, and reconcile relay lifecycle. |
| **Target manager** | Provision Multipass, BYOVM, or local targets; manage controllers, SSH host trust, and desktop access. |
| **Managed task launcher** | Check active tasks, repair linked-target configuration, synchronize managed model profiles, launch the runtime, and maintain the host's active-task pointer. |
| **Host MCP relay and transfer broker** | Authenticate runtime-scoped requests, enforce authorization, invoke host MCP servers, and manage verified file publication to the linked target. |
| **Inference router** | Resolve aliases and credentials, translate protocols, run optional input checks, forward requests, and collect metrics. |
| **Action catalog** | Describe controller routes and request shapes. `actions` is static; `sandbox tools` queries the deployed Lite or Codex runtime. |
| **TUI and log viewer** | Inspect registry state and persisted execution events. Runtime diagnostics and model/tool transcripts are distinct sources. |

### Agent sandboxes

```mermaid
flowchart LR
  cli["NeMoCUA CLI"] --> gateway["Managed OpenShell gateway"]
  gateway --> native["Native agent sandbox"]
  gateway --> lite["Lite sandbox<br>native agent image"]
  gateway --> codex["Codex sandbox"]
```

Each sandbox contains its runtime, tool configuration, and persisted execution state. Desktop controllers run on the linked target, not inside the agent sandbox. `sandbox create` provisions the sandbox; `task start` launches a persisted task afterward. Interactive creation may offer to link a registered target.

| Runtime | Execution interface | Approval and parser behavior |
|---|---|---|
| Native agent | Persisted planning, execution, assessment, and recovery through `task` commands. | Tool approvals are enabled unless a task is created with `--approve-tools`. Overwrites through the transfer tool still require explicit approval. Screenshot parsing is optional. |
| Lite | Native agent's `lite-*` entrypoints behind `task session`, `view`, and `send`. | No autonomous model loop; the local coding agent selects each controller request. The session has its own request history. |
| Codex | Codex task runner behind the common task interface. | Tools run without approval prompts by default. `--approve-tools` and sandbox parser flags are rejected. |

`--lite` and `--codex` are mutually exclusive. Runtime conversion with `sandbox edit --lite` is unsupported; create a replacement sandbox. Register and link targets with `vm` and `sandbox link`; configure model routing with `router`.

#### Runtime components

| Component | Responsibility |
|---|---|
| **Native orchestrator** | Plan, execute, assess, request feedback/approval, and recover using persisted checkpoints and tool-effect tracking. |
| **Lite request runner** | Invoke one native-agent process per command; persist session/request history and send allowlisted target-controller requests. |
| **Codex task runner** | Launch Codex through the common task interface and persist task state for inspection and control. |

### Target machines

```mermaid
flowchart LR
  agent["Sandbox runtime"] --> policy["OpenShell network policy"]
  subgraph target["Linked target: VM, physical machine, or operator machine"]
    computer["Computer controller<br>HTTPS :8000"]
    browser["Browser controller<br>HTTPS :8001"]
    terminal["Terminal controller<br>HTTPS :8002"]
    desktop["Desktop session"]
    chromium["Chrome / Chromium"]
    shell["Target commands and files"]
    computer --> desktop
    browser -->|CDP| chromium
    terminal --> shell
  end
  policy --> computer
  policy --> browser
  policy --> terminal
```

The sandbox calls target controllers directly over HTTPS, using the delivered controller credential and trusted CA. Controller API traffic is not tunneled through SSH. Host-side SSH is used for remote provisioning, validation, noVNC forwarding, and relayed file transfers.

#### Browser runtime

The target browser controller owns browser sessions and CDP control. The packaged Windows launcher provisions dedicated Chromium when needed. Linux provisioning supplies host prerequisites; normal controller startup requires an available browser. The macOS launcher requires installed Chrome/Chromium or a configured executable/CDP endpoint. The agent does not contain a general browser installer. Linux desktop control requires X11; macOS desktop control requires an unlocked user session and Screen Recording/Accessibility permissions. See [Target machines](/docs/docs/vm-byovm).

<details id="target-lifecycle">
<summary>Target lifecycle</summary>

| Target operation | Behavior |
|---|---|
| `vm create` | Creates and provisions a local Multipass VM, including target controllers and desktop access. |
| `vm add --kind byovm` | Registers an existing remote VM or physical machine and deploys its controller bundle over SSH. |
| `vm add --kind multipass` | Registers an existing Multipass instance through the desktop-access provisioning path; it does not perform the BYOVM controller deployment. |
| `vm add local` | Registers the operator machine and provisions controllers locally without SSH. The advertised controller address is detected automatically or supplied with `--host`. |
| `vm test` | Checks SSH connectivity for remote targets; local-target checks use controller health. It is not a model or task test. |
| `vm remove` | Unlinks associated sandboxes, removes the stored controller CA and target registry record, and leaves the machine and its installed controllers in place. |
| `vm destroy` | Performs the same cleanup and deletes the instance for a Multipass target. For BYOVM and local targets, it removes the registration without deleting the machine. |

`sandbox link` enforces one linked sandbox per registered target within the CLI registry. It updates controller configuration and network policy, delivers controller authentication and CA material, and reconciles the native host relay. Unlink removes the linked endpoints and authentication configuration, restores the placeholder controller host, and removes the managed relay for a native sandbox. SSH host-key trust (`vm trust`) and HTTPS controller-CA trust are separate.

```mermaid
flowchart LR
  command["vm remove / vm destroy"] --> unlink["Unlink associated sandboxes<br>Remove controller access and managed relay"]
  unlink --> kind{"destroy a Multipass target?"}
  kind -->|yes| delete["Delete Multipass instance"]
  kind -->|no| cleanup["Delete stored controller CA<br>and target registry record"]
  delete --> cleanup
```

Unlink failure aborts removal. If instance deletion or later cleanup fails, completed unlink operations are not undone.

</details>

### Technology stack

| Technology | Responsibility |
|---|---|
| **Go, Cobra, Viper** | CLI commands, configuration, lifecycle management, host routing, and relay/broker services. |
| **OpenShell** | Managed gateway, sandbox provisioning, execution transport, and network-policy enforcement. |
| **Python, Pydantic AI** | Native task planning and execution, validated tool arguments, model API calls, checkpoint recovery, and Lite requests. |
| **Codex binary and Python runner** | Optional Codex execution through the common task interface. |
| **SQLite and artifact files** | Persisted task/session state, audit history, checkpoints, and observations inside the sandbox. |
| **Bubble Tea / Lip Gloss** | Operator TUI and execution-log views. |
| **Go HTTP clients/server** | OpenAI-format forwarding, Anthropic Messages translation, parser requests, optional input checks, and router metrics. |
| **Python HTTP clients / FastAPI controllers** | Sandbox-to-target controller requests and target API implementations. |
| **SSH / SFTP** | Remote provisioning, host-key-verified access, noVNC forwarding, and host-managed file transfer. |
| **CDP / Chrome or Chromium** | Browser-controller automation on the target. |
| **NeMo Guardrails** | Optional host-side user-input validation before model dispatch. |
| **GitHub Actions / Docusaurus / Markdown** | Repository checks, release packaging, and documentation validation/hosting configuration. |

<details id="installation-and-releases">
<summary>Installation and releases</summary>

CLI releases build Linux and macOS archives for x86-64 and ARM64. Publishing a stable or development CLI release through the CLI release workflow produces `nemocua_<version>_<os>_<arch>.tar.gz`, checksums, installer scripts, and the `nemocua-cli.tar.gz` guidance-skill archive. Binary metadata includes version, source commit, and build date; distributions include license and notice material.

CLI and signed controller packages use [NVIDIA/NemoCUA GitHub Releases](https://github.com/NVIDIA/NemoCUA/releases). Controller archive/manifest pairs can accompany CLI `v<version>` releases or controller-only `services-v<version>` releases; archives use the `nemocua-controllers-<platform>-v<version>` prefix. The controller source and native build scripts live under `controllers/` in this repository.

CLI releases also qualify and publish signed native/Lite agent images for Linux AMD64 and ARM64, with image digests recorded in `agent-image.json`. Native/Lite agent images use `ghcr.io/nvidia/nemocua`; image signature verification is enabled by default. `--skip-image-verification` explicitly permits unsigned development images. The optional Codex image is pinned to `ghcr.io/nvidia/nemocua:v0.1.0-dev-codex-v1`. Image selection, pull policy, and verification are separate controls.

The CLI binary, deployed agent image, target controller bundle, and external model configuration have independent versions and lifecycles. Updating CLI source does not update an existing sandbox's installed agent. Pin installer versions with `NEMOCUA_INSTALL_VERSION` or `NEMOCUA_AGENT_SKILL_VERSION` when the latest repository release is not a CLI release.

Repository access, image-registry access, model-provider credentials, target-controller credentials, and MCP authentication are separate. Docusaurus builds the static documentation; the GitHub Pages workflow publishes main-branch builds. A local build alone does not publish the site. See [Installation](/docs/quickstart/installation).

</details>

## Execution flow

<a id="execution-interfaces" />

<a id="data-flows" />

### Sandbox and target setup

```mermaid
sequenceDiagram
  participant User
  participant CLI
  participant OpenShell
  participant Target
  User->>CLI: vm create or vm add
  alt Remote target controller deployment
    CLI->>Target: Provision over SSH
  else Local target
    CLI->>Target: Provision without SSH
  end
  CLI-->>User: Registered target and setup result
  User->>CLI: sandbox create
  CLI->>OpenShell: Create runtime sandbox
  OpenShell-->>CLI: Ready identity
  User->>CLI: sandbox link sandbox target
  CLI->>OpenShell: Configure endpoints, credentials, CA, and policy
  CLI->>CLI: Persist link, reconcile native host relay
  CLI-->>User: Link result
```

Existing Multipass registration uses its desktop-access path rather than the remote controller-deployment branch shown above.

### Autonomous tasks

`task start` requires a linked target and a native or Codex sandbox. Before launch, the CLI validates the target link and updates the sandbox controller configuration to match it. For a native sandbox, it also ensures that the host relay is running. It does not guarantee that every target controller or model provider is reachable.

The CLI checks persisted tasks before launching. `starting`, `running`, `awaiting_feedback`, `paused`, and `interrupted` tasks can block a different task ID. Use the existing task's control/resume flow rather than launching competing work. The task runtime owns runner locks and checkpoints; the host registry records `active_task_id`, `active_task_runs_dir`, and `last_task_start_at`.

Task output retains the runtime's `status` and adds a common CLI `state`: `planning` becomes `starting`, `pausing` becomes `running`, `awaiting_input` becomes `awaiting_feedback`, and `succeeded` becomes `completed`. Read both fields to distinguish a requested transition, such as `pausing`, from a completed transition, such as `paused`.

A native task's tool approvals can be pre-approved at creation with `--approve-tools`; explicit transfer-overwrite approval remains required. `task respond` supplies a message or an approval decision to a specific feedback request. Resume restores persisted policy rather than broadening it through a launch flag.

#### Native execution

The orchestrator creates a plan with computer, browser, or terminal profiles, executes steps, records observations and tool results, and assesses the outcome against the task requirements. It persists checkpoints and feedback requests for pause, resume, approval, and recovery. A tool result with an uncertain effect requires reconciliation; a rejected input before dispatch must not be treated as an uncertain write.

`task_command` executes Bash/Python inside the agent sandbox, with task-workspace write restrictions. The target terminal tool executes on the linked machine. Linux command supervision reaps detached descendants after command completion, timeout, cancellation, or agent exit. It is process cleanup within the sandbox, not a separate sandbox per command.

#### Task execution

```mermaid
sequenceDiagram
  participant User as User / harness
  participant CLI
  participant Agent as Sandbox runtime
  participant Router as Host inference router
  participant Target as Target controllers
  participant Relay as Host relay
  User->>CLI: task start sandbox --task-id id --query ...
  CLI->>CLI: Reconcile link and relay
  CLI->>Agent: Check tasks, sync managed model profiles
  CLI->>Agent: Launch task and authorize protected runtime
  Agent-->>CLI: Startup acknowledgement
  CLI->>CLI: Record active-task pointer
  CLI-->>User: Started, completion is asynchronous
  Agent->>Router: Planning request through configured alias
  Router-->>Agent: Provider model response
  loop Observe and act
    Agent->>Router: Model request with observations and tool context
    Router-->>Agent: Provider model response
    Agent->>Target: HTTPS controller calls
    Target-->>Agent: Observations and action results
    opt Native host MCP or transfer operation
      Agent->>Relay: Authenticated, authorized request
      Relay-->>Agent: MCP result or transfer status
    end
    Agent->>Agent: Persist checkpoints, events, and artifacts
  end
```

Protected-runtime authorization applies to native host-relay execution. Codex uses its task runner through the common CLI interface. Target controller operations, model inference, and host-relayed calls have distinct transports and failure states.

#### Task concurrency

The CLI rejects a second active task within a sandbox, and the registry enforces one sandbox link per registered target. Parallel work should use separate sandbox/target pairs. These checks are not a global lock against independent registries, direct controller clients, or unrelated programs controlling the same machine. No target-local task queue is implemented.

### Lite sessions

Lite allows local coding agents to control a target machine through explicit computer, browser, and terminal requests. Create a Lite sandbox with `sandbox create --lite`, link it, and start a session with `task session start`. Each `view` or `send` invokes the sandbox runtime to execute a request. Reasoning remains with the local coding agent; Lite has no resident HTTP proxy or autonomous planning loop.

The session and request history live in `lite.sqlite3`, separate from autonomous tasks. `session start --force` explicitly replaces a running session. `session status` inspects it; `session terminate` records its final status. Browser sessions have their own controller-issued `session_id`; a Lite session does not substitute for it.

#### Session context

The local coding agent manages reasoning, action sequencing, and visual context. The Lite runtime persists requests and screenshot artifacts; the local coding agent uses those observations to choose the next action. Use a fresh computer observation and its `state_id` when required by the action contract. See [Lite mode](/docs/docs/lite).

### Task control

#### Concurrent launch prevention

```mermaid
sequenceDiagram
  participant User
  participant CLI
  participant Agent as Sandbox task store
  User->>CLI: task start sandbox --task-id other --query ...
  CLI->>Agent: List persisted task states
  Agent-->>CLI: Conflicting active task
  CLI-->>User: Reject conflicting launch
```

The guard also treats paused, interrupted, and awaiting-feedback tasks as active. Stop the existing task or resume it when eligible. A request for the same task ID proceeds to resume validation only when `--query` is omitted; it does not bypass runtime ownership or terminal-state checks. The conflict error also suggests task destruction, but `task destroy` is rejected by the runtime adapter.

#### Task stop

```mermaid
sequenceDiagram
  participant User
  participant CLI
  participant Agent as Sandbox runtime
  User->>CLI: task stop sandbox --task-id id
  CLI->>Agent: Request cooperative stop
  Agent->>Agent: Settle execution and persist state
  Agent-->>CLI: Stop acknowledged
  CLI->>CLI: Clear matching active-task pointer
  CLI-->>User: Stopped
```

The CLI waits for a persisted stopped state before clearing the active-task pointer. Stopping retains task history and does not undo target changes or prove that an uncertain action had no effect. `task destroy` is unsupported; `sandbox destroy` removes the entire sandbox.

### Commands

The following inventory covers public command groups. Use each command's `--help` for arguments and flags. Global flags are `--config`, `--verbose`, and `--output text|json`; individual commands determine their output schema. Task inspection commands return structured persisted data.

<details id="command-inventory-and-conventions">
<summary>Command inventory and conventions</summary>

| Command group | Commands | Purpose |
|---|---|---|
| Root | `version`, `tui`; `status`, `upgrade` placeholders | Version/build information and the operator TUI. Root status and self-update return unimplemented errors. |
| `gateway` | `status`, `start`, `stop`, `destroy`, `info`, `select` | Lifecycle and registration of the single managed gateway. |
| `sandbox` | `create`, `destroy`, `edit`, `list`, `status`, `info`, `link`, `unlink`, `log`, `tools`, `upload` | Sandbox lifecycle, target links, parser state, inspection, and file upload. |
| Sandbox extensions | `mcp sync`, `skill upload` | Synchronize MCP configuration/policy or upload an agent skill directory. |
| `task` | `list`, `start`, `status`, `result`, `events`, `logs`, `pause`, `stop`, `inject`, `respond`; `destroy` unsupported | Persisted task execution, inspection, and cooperative control. Task deletion is rejected by the runtime adapter. |
| Task inspection | `feedback list/show`; `plan list/show` unsupported | Inspect input requests. Use `task status` for approval requests and persisted plan state; dedicated plan commands are rejected by the runtime adapter. |
| Lite entrypoints | `task session start/status/terminate`, `task view`, `task send` | Execute requests selected by a local coding agent within a Lite session. |
| `router` | `start`, `stop`, `status`, `probe`; `route add/update/list/remove`; `provider create/update/list/delete` | Inference lifecycle, routes, credentials, and connectivity probes. |
| `vm` | `create`, `add`, `add local`, `list`, `test`, `trust`, `credentials`, `remove`, `destroy`, `dashboard`, `tunnel`; `services status/start/stop/restart` | Target registration, provisioning, trust, controller lifecycle, and desktop access. |
| `mcp` | `add`, `remove`, `list`, `check`, `login`, `logout`, `audit`, `relay` | MCP registration, connection/authentication checks, audit, and host relay. |
| `transfer` | `list`, `status` | Inspect host-managed transfers by sandbox, task, or transfer ID. |
| `credentials` | `configure`, `doctor`, `put`, `read`, `delete`, `inspect`, `generations`, `migrate`, `prepare-gateway`, `retire-service-tokens` | Saved credential references, backend diagnostics, migration, and rotation. |
| `guardrail` | `setup`, `configure`, `start`, `enable`, `disable`, `status`, `stop` | Optional host-side NeMo Guardrails input checks. |
| `agent-skill` | `install`, `uninstall` | Install or remove the CLI guidance skill for Codex, Claude, or the shared `agents` skill directory. |
| `actions` | `actions` | Print the static Lite action catalog and request examples. |

Root `login`/`logout` are hidden, unimplemented placeholders, not an authentication workflow. Root `status`/`upgrade` also return errors. Command visibility in `--help` does not imply implementation or support in every runtime. MCP authentication uses `mcp login/logout`; provider, controller, registry, and gateway credentials have separate owners.

#### Command conventions

| Surface | Contract |
|---|---|
| `task start <sandbox> --task-id <id> --query "..."` | Create a task with a previously unused ID. Returns after startup is acknowledged, not after task completion. |
| `task start <sandbox> --task-id <id>` | Resume a resumable persisted task. Omit `--query`; completed, failed, or stopped tasks cannot be resumed as fresh tasks. |
| `task status/result/events/logs` | Read persisted state. Event/log retrieval is a snapshot, not token streaming. `task events` and `task logs` accept a positive `--limit` to bound the returned event list. |
| `task pause/stop/inject/respond` | Queue cooperative controls, corrections, or responses. Use `--task-id`; responses also identify the request. |
| `task destroy`, `task plan list/show` | Exposed command surfaces, rejected for native and Codex runtimes. Stop a task with `task stop`; inspect plan state through `task status/result`. |
| `task feedback list/show` | Return input requests; approval requests are available in `task status`. Respond with `--message` for input or `--decision approve\|deny` for approval. |
| `sandbox list/status/info` | Reconcile live inventory, read a single live state, or show configuration and identity details. |
| `sandbox upload` | Upload through OpenShell. For a directory, the destination is its parent; the source basename is appended. Existing destinations are rejected. |
| `sandbox skill upload` | Upload a directory containing `SKILL.md` and resources. Start another task to load the uploaded skill. |
| `sandbox mcp sync` | Synchronize MCP discovery and network policy; restart the managed relay for a linked native sandbox. |
| `sandbox tools` | Read the deployed Lite allowlist or Codex tool catalog. Autonomous native sandboxes return an unsupported-operation error. |
| `mcp relay` | Ensure the managed relay for a linked native sandbox; run a foreground MCP relay for an unlinked native sandbox. |
| `task session/view/send` | Require a Lite sandbox. `send` uses controller, HTTP method, route, and structured body/query arguments; action-string shorthand is deprecated. |
| `gateway select` | Restore/select only the manifest's managed gateway. |

</details>

## Inference and tool access

### Inference routing

```mermaid
flowchart LR
  agent["Native / Codex model client<br>Optional native parser"] --> policy["OpenShell network policy"]
  policy --> router["Host router<br>HTTP :8090"]
  router -->|"optional user-text input check"| guardrail["Guardrails Docker container<br>Host loopback port"]
  guardrail -->|"direct inference request"| safety["Separately configured safety-model endpoint"]
  router -->|"permitted request, provider credentials"| upstream["Model / parser provider"]
```

Managed clients use `http://host.openshell.internal:8090/v1`. OpenShell enforces binary, destination, and HTTP-path rules. The host router resolves model aliases, obtains provider credentials, checks user text when Guardrails is enabled, and forwards requests using the OpenAI-format or Anthropic adapter. The gateway manages sandbox lifecycle; it is not the model-request proxy.

The router accepts the following HTTP POST requests:

| Route and provider type | Client request | Upstream behavior |
|---|---|---|
| `chat` routes with `openai`, `nvidia`, `nvcf`, or `local` | `/v1/chat/completions`, `/v1/responses`, `/v1/embeddings`, or `/v1/completions` | Replace `model` with the route's upstream model ID and append the request path to the provider's `base_url`. Add bearer authentication when a key is configured. Return JSON bodies or server-sent event (SSE) streams without translating their content. |
| `chat` routes with `anthropic` | `/v1/chat/completions` only | Convert OpenAI Chat Completions requests to Anthropic Messages at `/v1/messages`. Convert successful responses and SSE events back to OpenAI Chat Completions format. Authenticate with `x-api-key`. |
| `parser` routes | `/v1/completions` with a nonempty `image` string | POST only the `image` field to the provider's complete `base_url`, using bearer authentication when configured. Return the upstream status and body without model API translation or streaming. |

The configured upstream endpoint must implement the requested API and model capabilities. Selecting `nvidia`, `nvcf`, or `local` does not add Responses or embeddings support to that endpoint. The router does not convert between OpenAI Responses and Chat Completions. Anthropic routes reject Responses, embeddings, and text-completion requests; the agent must use `api=chat` for those routes.

Parser requests are sent by the native agent. Desktop controllers do not call the parser on the agent's behalf. Model and parser inference run at the configured provider endpoints; the router does not load or execute model weights.

Guardrails runs in a host-managed Docker container and calls its configured model endpoint directly. Its model endpoint and credentials are independent of the task's router alias; the check must not recurse through the router. The default host binding is `127.0.0.1:8000`, which can conflict with local computer controllers. While Guardrails is stopped, select an available port with `guardrail configure --port <port>`, then run `guardrail start` to start the service and enable router checks.

#### Request processing

1. `router start` binds fixed port `8090` and loads configuration independently of gateway state.
2. Sandbox creation supplies access policy and the fixed base URL `http://host.openshell.internal:8090/v1`.
3. The runtime sends a request; OpenShell enforces the configured binary, destination, and HTTP rules.
4. The router reads `X-Model-Id`, falling back to the JSON `model` field, and resolves the route and provider.
5. If enabled, Guardrails checks user-message text from Chat Completions or Responses requests before upstream dispatch. The router joins text from all user messages, including history. User content must be a string or an array of text blocks; image or other non-text user blocks return HTTP 400. Requests without user text bypass the check. Tool results and model outputs are not checked.
6. For model requests, the adapter resolves credentials and replaces the alias with the upstream model ID. OpenAI-format providers retain the request API; the Anthropic adapter converts Chat Completions to Messages. Parser routes use the separate image-only POST described above.
7. The router returns the response and records the alias, model, provider, HTTP status, and elapsed time. A configured route or healthy local listener alone does not prove valid upstream credentials.

#### Inference requests

```mermaid
sequenceDiagram
  participant Agent as Sandbox runtime
  participant Policy as OpenShell network policy
  participant Router as Host router
  participant Guardrails as Optional input checks
  participant Safety as Safety-model endpoint
  participant Upstream
  Agent->>Policy: HTTP request with alias
  Policy->>Router: Permit configured destination and path
  Router->>Router: Resolve alias, route, and provider
  opt Input checks enabled and request contains user text
    Router->>Guardrails: Check user-message text
    Guardrails->>Safety: Direct request with Guardrails configuration
    Safety-->>Guardrails: Safety-model response
    Guardrails-->>Router: Pass, block, or failure
  end
  alt Request permitted
    Router->>Router: Apply credentials and select API adapter
    Router->>Upstream: OpenAI-format request or Anthropic Messages
    Upstream-->>Router: Response
    Router-->>Agent: Response in the requested OpenAI API format
  else Blocked or check unavailable
    Router-->>Agent: Error without upstream dispatch
  end
```

#### Design properties

- **Separated control and data paths:** gateway management does not proxy inference or target-controller traffic.
- **Alias-based routing:** multiple aliases can map to different providers and models.
- **API adapters:** forward OpenAI-format requests for `openai`, `nvidia`, `nvcf`, and `local`; translate Chat Completions requests, responses, and SSE streams for `anthropic`; send parser images to their configured endpoint. Providers execute model inference.
- **Config reload:** route/config-file changes can reload without recreating sandboxes. Credential changes may require process restart or backend access; failed credential reloads are surfaced separately.
- **Optional input checks:** a blocked Guardrails result returns HTTP 403. An unavailable service, failed check, or modified input returns HTTP 503 without forwarding to the task model. `guardrail stop` leaves checks enabled; `guardrail disable` disables them.
- **No task ownership:** task history belongs to the sandbox. The router keeps configuration, credential snapshots, connection pools, and telemetry, not autonomous task checkpoints.
- **Owned lifecycle:** startup rejects conflicting listeners; shutdown signals only a verified owned router process.

### Host relay

#### MCP placement

Native MCP registration selects `auto`, `host`, or `agent` placement. Host placement runs MCP clients or server processes on the operator machine; agent placement runs them inside the sandbox. HTTP clients contact the configured MCP endpoint from the selected machine. Sandbox network policy must permit direct HTTP connections.

Saved credential references and stored authorization force host placement. Otherwise, `agent` selects sandbox execution with independently provisioned authentication; `auto` selects the host for OAuth, configured environment bindings, and loopback endpoints. Host-managed credentials are not copied into the sandbox.

```mermaid
flowchart LR
  native["Native runtime"] -->|"host placement: authenticated relay"| host["Host MCP client"]
  native -->|"agent placement"| agent["Sandbox MCP client"]
  host -->|stdio| hostProcess["Host server process"]
  agent -->|stdio| agentProcess["Sandbox server process"]
  host -->|HTTP| remote["MCP endpoint"]
  agent -->|"HTTP allowed by sandbox policy"| remote
```

The managed relay serves autonomous native sandboxes. The host opens an SSH channel into the sandbox through OpenShell; the runtime reaches it through a protected Unix socket. This channel is separate from host-to-target SSH. The relay binds requests to a protected runtime identity and authorization scope. Synchronizing MCP discovery does not authorize every tool call.

#### Artifact transfers

`transfer_artifact` uploads files from the task workspace or registered sandbox uploads to the linked target's task-specific transfer directory, and downloads from that directory into the task workspace. Both directions stream through the host transfer broker, which works without registered MCP servers. Target access requires SSH/SFTP with host-owned credentials and host-key verification. `vm add local` provisions controllers without SSH, but the transfer broker has no direct host-filesystem transport; local registration alone does not enable artifact transfers.

Transfers validate paths, reject symbolic links and special files, reject hard-linked sandbox upload sources, enforce limits of 1 GiB and 10,000 manifest entries, stream chunks up to 256 KiB, and verify SHA-256. Target checks use SFTP metadata and assume a trusted target account; they do not provide the sandbox's no-follow file-open guarantees. Destinations are not merged; replacing one requires explicit approval. `transfer_status` and host `transfer list/status` inspect state before an explicit resume. Missing upload sources are correctable input errors before transfer begins. A lost response after dispatch does not prove that publication failed.

### Screen observations and parsing

The Computer Interaction controller returns a screenshot, geometry, and a `state_id`. Desktop actions reference that observed state and use coordinates, regions, or retained accessibility references. Browser element indices, parser indices, and accessibility references are different identifiers.

When screenshot parsing is enabled, the native agent sends a computer screenshot to the configured parser and attaches its JSON output alongside the image in the model's tool context. The model interprets element descriptions and bounding boxes; the parser does not dispatch clicks or create accessibility references. `sandbox create --parser` and `sandbox edit --parser/--no-parser` change only `[parser].enabled`. Link/unlink preserves that setting. See [Screen parser](/docs/docs/inference#screen-parser).

### Inference reference



<details id="router-setup">
<summary>Router setup</summary>

Sandboxes need a stable inference endpoint while provider endpoints, credentials, model IDs, and capabilities vary. Network authorization, model routing, and model availability are separate concerns.

The host router exposes a fixed API base and resolves model aliases per request. The packaged agent expects `nemocua/planning` and `nemocua/general`; an unconfigured router has no provider records or routes. Create those mappings explicitly using model IDs available to the provider account.

```bash
# Run in a shell where NVIDIA_API_KEY is already exported.
nemocua router provider create --name nvidia-prod --type nvidia --base-url https://integrate.api.nvidia.com --from-existing
nemocua router route add --alias nemocua/planning --provider nvidia-prod --model '<available-model-id>' --timeout 60
nemocua router route add --alias nemocua/general --provider nvidia-prod --model '<available-vision-model-id>' --timeout 60
nemocua router start
nemocua router probe <sandbox-id>
```

Screenshot-consuming models must support images. The probe checks sandbox-to-router connectivity using a built-in response; test a configured model separately to establish upstream access. See [Inference](/docs/docs/inference) for setup.

#### Inference setup

```mermaid
sequenceDiagram
  participant User
  participant CLI
  participant Config as Host router configuration
  participant Router
  participant OpenShell
  User->>CLI: router provider create
  CLI->>Config: Save provider and credential source
  User->>CLI: router route add
  CLI->>Config: Save alias referencing provider
  User->>CLI: router start
  CLI->>Router: Launch with configuration and environment
  CLI-->>User: Router startup result
  User->>CLI: sandbox create
  CLI->>OpenShell: Create sandbox with router URL and policy
  OpenShell-->>CLI: Ready sandbox identity
  CLI-->>User: Sandbox creation result
```

</details>

<details id="routes-providers-and-model-aliases">
<summary>Routes, providers, and model aliases</summary>

#### Route table

`router.yaml` contains provider configuration and alias mappings. Each route names an existing provider, upstream model, capability (`chat` or `parser`), and timeout. `route update` can change a mapping or rename its alias. Provider deletion is blocked while routes reference it.

The agent's default model aliases do not create router routes automatically. The `capability` field selects the router handler: `chat` is the default for model APIs, including embeddings; `parser` selects the image handler at `/v1/completions`. This field does not describe whether an upstream model supports images, tools, or a particular API.

#### Provider types

| Type | Default base URL | Default key environment variable |
|---|---|---|
| `nvidia` | `https://inference-api.nvidia.com` | `NVIDIA_API_KEY` |
| `nvcf` | `https://api.nvcf.nvidia.com` | `NVCF_API_KEY` |
| `openai` | `https://api.openai.com` | `OPENAI_API_KEY` |
| `anthropic` | `https://api.anthropic.com` | `ANTHROPIC_API_KEY` |
| `local` | Explicit `--base-url` required | None required |

Use the endpoint assigned to the account or deployment; public NVIDIA examples use `https://integrate.api.nvidia.com`. For model APIs, the router appends `/v1/...` to `base_url`; do not include that suffix twice. Parser providers require the complete function POST URL rather than only the NVCF origin.

The Anthropic adapter converts system messages, base64 image data URIs, tool definitions, tool calls/results, and tool-selection controls. It maps text, tool calls, stop reasons, and token usage back to Chat Completions responses; streaming converts text and tool-argument deltas to Chat Completions SSE chunks. Remote image URLs are not converted to Anthropic image blocks.

Anthropic translation rejects `n > 1` and removes `frequency_penalty`, `presence_penalty`, `logprobs`, `top_logprobs`, and `response_format`. A `response_format` of `json_object` adds a system instruction to return JSON; it does not enforce a JSON schema. Other model parameters still depend on the upstream API and model.

##### Credential lifetime

Provider records select an environment variable or a saved `--api-key-ref`; raw keys are not stored in `router.yaml`. `--from-existing` checks the invoking command's environment. `provider create --api-key-stdin` sets only that command's process environment: it does not export a key into the parent shell or persist it for a later `router start`.

The router inherits environment variables when launched. Changing an exported variable elsewhere does not update an already running daemon. `provider update` restarts an owned running router using the updating CLI process's environment; supply all required environment-based credentials to that process. Saved references are resolved through their credential backend. Provider-list credential status reflects the inspecting process/backend, not proof of a successful upstream request.

#### Model aliases

Models configured with the managed router URL use route aliases. Before native task launch, the CLI updates each model's `profile_model` with the upstream provider/model identity used to select the agent SDK's model capability profile; the request still uses the alias. Models configured with a direct provider URL retain their configuration and require network-policy access and provider credentials.

```python
from openai import OpenAI

client = OpenAI(
    base_url="http://host.openshell.internal:8090/v1",
    api_key="unused",
)
response = client.chat.completions.create(
    model="nemocua/general",
    messages=[{"role": "user", "content": "Reply OK"}],
)
```

An optional `X-Model-Id` header takes precedence over the body model. Model parameters and the agent-to-router API selection remain part of agent configuration.

#### Configuration example

Default location: `~/.nemocua/router.yaml`.

```yaml
listen: ":8090"
public_url: http://host.openshell.internal:8090/v1
routes:
  nemocua/planning:
    provider: nvidia-prod
    model: <available-model-id>
    capability: chat
    timeout: 60
  nemocua/general:
    provider: nvidia-prod
    model: <available-vision-model-id>
    capability: chat
    timeout: 60
providers:
  nvidia-prod:
    type: nvidia
    base_url: https://integrate.api.nvidia.com
    api_key_env: NVIDIA_API_KEY
```

An omitted `public_url` uses the same fixed endpoint; it is not computed from an arbitrary listener port. Incompatible endpoint settings fail validation. Parser enablement and a parser-capability route are separate configuration steps.

</details>

<details id="router-commands">
<summary>Router commands</summary>

| Command | Behavior |
|---|---|
| `router start [--foreground]` | Run on fixed port 8090; daemonize by default. Write ownership state and watch `router.yaml`. |
| `router stop` | Verify the PID file, listener, and router health before stopping. Do not stop an unverified process based only on its port. |
| `router status` | Report health, ownership/runtime information, routes, providers, and available metrics; support JSON output. |
| `router route add` | Require `--alias`, `--provider`, and `--model`; accept `--capability chat\|parser` and `--timeout`. |
| `router route update <alias>` | Change the alias or route fields while preserving unspecified values. |
| `router route list/remove` | Inspect mappings or remove one alias. |
| `router provider create` | Configure provider type/URL and an environment variable or saved credential reference. Support `--from-existing` and process-local `--api-key-stdin`; reject raw `--api-key` arguments. |
| `router provider update <name>` | Update supplied fields; restart an owned running router with the current process environment. |
| `router provider list/delete` | Inspect records and credential availability, or remove an unreferenced provider. |
| `router probe <sandbox-id>` | Repair owned router policy and managed inference URLs, ensure the router is running, and verify its built-in probe response from the sandbox. Does not validate an upstream model. |

</details>



## State and observability

### Local state

The default host state root is `~/.nemocua/`. `--config` selects the CLI configuration file; it does not relocate every registry. `NEMOCUA_CREDENTIAL_ROOT` overrides paths resolved through the shared config/credential root; some runtime-managed paths remain under their explicit home directories.

#### Host state

| Host path | Purpose |
|---|---|
| `config.yaml` | CLI defaults and integration settings. |
| `sandboxes.yaml` | Sandbox identity, gateway binding, target link, and active-task metadata. |
| `vms.yaml` | Registered target identity, connection/controller metadata, and credential references where configured. |
| `router.yaml`, `router.pid`, `router.log` | Inference configuration, process ownership, and runtime diagnostics. |
| `guardrails/` | Optional input-check service configuration, policy, and credential source. |
| `known_hosts`, `service-tls/` | SSH host-key pins and public target-controller CA material. |
| `credentials.json` | VM credential records; storage format depends on credential configuration/migration. |
| `credential-store.json`, `credential-generations/`, `credential-migrations/` | Saved-credential backend selection, generation records, and migration journals. Secret storage is backend-specific. |
| `mcp/` | MCP registry, authentication/authorization state, audit, and transfer-broker records. |
| `relay/` | Managed host-relay state and macOS worker logs; Linux workers use the systemd user journal. |
| `openshell/` | Versioned binaries, managed gateway manifest, database, and runtime trust/key material. |
| `operations/` | Durable lifecycle-operation records used for recovery. |
| `cache/`, `services/` | Downloaded setup packages and locally installed controller bundles where applicable. |

#### Sandbox state

| Sandbox path | Purpose |
|---|---|
| `/app/config/config.toml` | Runtime models, controllers, parser, and limits; linking updates controller settings and trust. |
| `/sandbox/.nemocua/mcp/` | Synchronized MCP registry and protected relay socket. |
| `/app/.nemocua_runs/tasks.sqlite3` | Autonomous tasks, plans, checkpoints, feedback, and audit events. |
| `/app/.nemocua_runs/lite.sqlite3` | Lite sessions and request history. |
| `/app/.nemocua_runs/` | Runtime-managed artifacts and per-task diagnostics, including `<task-id>/agent.log`. |
| `/tmp/nemocua-agent-<uid>/` | Task-specific local command workspaces. These are temporary and do not replace durable task history. |

Target-side transfer directories and installed controllers remain on the target. Host registry records are not backups of sandbox task databases or target files. See [Local state](/docs/docs/local-state) for operational inspection.

### Log inspection

```mermaid
sequenceDiagram
  participant User
  participant CLI as Log viewer
  participant OpenShell
  participant Agent as Sandbox inspection command
  participant Store as Persisted task events
  User->>CLI: sandbox log sandbox
  CLI->>OpenShell: Execute task list/events queries
  OpenShell->>Agent: Read persisted state
  Agent->>Store: Query tasks and audit records
  Store-->>Agent: Structured events
  Agent-->>CLI: JSON through OpenShell
  CLI-->>User: Event summaries and per-run details
```

For managed sandboxes, the viewer's scrolling and execution views use persisted task events. With no active pointer, it displays history across tasks. `sandbox log --tail N` prints recent formatted rows; `task logs/events` returns structured event data.

Native audit records include model requests/responses, tool arguments/results, errors, and execution outcomes. The compact viewer does not summarize every native payload field; inspect execution details or structured CLI output for the full recorded content. Model events are recorded at request/response boundaries, not token by token. Configured secrets and opaque image payloads are filtered; artifacts are referenced separately.

`agent.log` captures runtime stdout/stderr and can be empty during a successful task because audit events are written to SQLite. It is not the model/tool transcript. Host router and relay diagnostics have their own log files.

## Related guides

[Tasks](/docs/cua-task-management) describes task commands, feedback, and runtime controls. Related guides cover [agent sandboxes](/docs/docs/managed), [target machines](/docs/docs/vm-byovm), [inference](/docs/docs/inference), [Lite mode](/docs/docs/lite), and [Codex](/docs/docs/managed#codex).
