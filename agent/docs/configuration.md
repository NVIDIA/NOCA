# Configuration

This page covers the `noca-agent` commands and settings. MCP settings are in
[MCP servers](guides/mcp.md). For a first run, see the
[quickstart](../README.md#quickstart).

## Commands

Global options come before the command:

```sh
noca-agent [--config PATH] [--state-dir PATH] [--mcp-registry PATH] <command> ...
```

| Command | Purpose |
|---|---|
| `config` | Show the resolved configuration with secrets redacted. Add `--check` to also verify that model and service settings are complete and the state directory is usable. Offline; creates nothing. |
| `run --task-id ID --query TEXT --mode sequential\|parallel [--approve-tools]` | Create and run a task. A query and a mode are required; there is no default objective. Without `--approve-tools`, actions that could change the target pause for your approval. With it, tool execution is pre-approved for the whole task (the choice is saved, so `resume` keeps it), except file transfers that overwrite an existing destination. |
| `list` | List saved tasks without running anything. |
| `status`, `result --task-id ID` | Show a task's progress or final result. |
| `events --task-id ID [--after N] [--limit N]` | Page through the event log. `--after` is an exclusive sequence number; `--limit` is 1–1000. |
| `pause`, `stop`, `resume --task-id ID` | Control a task. See [Architecture](architecture.md#commands). |
| `respond --task-id ID --request-id ID (--answer TEXT \| --decision approve\|deny)` | Answer a question or approve or deny an action. Give exactly one of answer or decision. |
| `replan --task-id ID --message TEXT` | Give a task new instructions. |
| `lite-*` | Model-free direct requests. See [Lite mode](guides/lite.md). |
| `mcp-check`, `mcp-login`, `mcp-logout` | Test and sign in to MCP servers. See [MCP servers](guides/mcp.md). |
| `mcp-relay`, `mcp-control`, `secure-launch` | Host relay and sandbox plumbing that the NOCA CLI runs for you. You normally do not call these. See [MCP servers](guides/mcp.md#linked-sandboxes-and-host-credentials). |

Task and server IDs are 1–128 ASCII letters, digits, dots, underscores or hyphens,
starting with a letter or digit. Unknown or abbreviated flags are errors.

### Output and exit codes

Every command except `--help`, `mcp-relay` and `mcp-login` prints a single JSON object
to stdout (`mcp-login` prints progress lines first, then the result):

```json
{"command": "status", "task_id": "demo", "ok": true, "data": {"...": "..."}}
```

On failure `ok` is `false` and `error` holds `code`, `message` and `retryable`.
Diagnostics also go to stderr. Exit code `0` means the command worked, not that the
task succeeded: read the task's `status`.

| Exit code | Meaning |
|---|---|
| `0` | The command worked. |
| `2` | Argument or configuration errors, and Lite input errors. |
| `4` | Task and store errors, and Lite storage errors. |
| `5` | MCP, relay and Lite target-service failures. |
| `130` | Interrupted with Ctrl-C. |

## Where settings come from

From lowest to highest priority:

1. Built-in defaults
2. The TOML file selected with `--config` (or `NOCA_AGENT_CONFIG`)
3. Environment variables
4. Command-line path options

Notes:

- There is no automatic file search. Files are not merged: only the selected one is read.
- Relative paths in the TOML file resolve against the file's directory. Paths from the
  environment or command line resolve against the current directory.
- Environment variables start with `NOCA_AGENT_`, and a double underscore separates
  nested names. For example `NOCA_AGENT_MODELS__DEFAULT__MODEL`,
  `NOCA_AGENT_SERVICES__CA_FILE`, `NOCA_AGENT_LIMITS__MAX_MODEL_REQUESTS`.
  `NOCA_AGENT_STATE_DIR` sets the state directory.
- Unknown settings are errors, which catches typos. Environment variables without the
  `NOCA_AGENT_` prefix are ignored, but an unrecognized `NOCA_AGENT_` variable is an error.
- `--help` works even when the configuration is missing or broken.

## Example

```toml
# Paths are relative to this file. Choose persistent storage for real use.
state_dir = "./agent-state"

[models.default]
model = "your-model-or-router-alias"
base_url = "https://your-model-endpoint.example/v1"
# api = "responses"          # default is "chat"
# stream = true              # optional for the chat API, off by default
# max_output_tokens = 8192
# context_window = 200000
# temperature = 0.2
# reasoning_effort = "medium"
# ca_file = "/path/to/model-ca.pem"
# Set NOCA_AGENT_MODELS__DEFAULT__API_KEY in the environment if required.

# Optional dedicated models for individual roles:
# [models.browser_use]
# model = "your-browser-model"
# base_url = "https://your-browser-model-endpoint.example/v1"

[services]
# Supply the host at launch with NOCA_AGENT_SERVICES__BASE_HOST, or set it here.
# base_host = "target.example"
computer_use_port = 8000
browser_port = 8001
terminal_use_port = 8002
# ca_file = "/path/to/service-ca.pem"
# auth_header = "Authorization"
# Set NOCA_AGENT_SERVICES__AUTH_TOKEN in the environment if required.

[parser]
enabled = false

[limits]
max_steps = 400
max_substeps = 400
concurrency = 4
request_timeout_seconds = 60
# max_model_requests = 400
# tool_retries = 3
# model_retries = 4
# model_retry_seconds = 120
# context_compaction_fraction = 0.7
```

## Models

Each role can have its own model: `planner`, `computer_use`, `browser_use`,
`terminal_use` and `vision`. `models.default` is a shared fallback for any role you
do not configure. It can be left out if every role has an entry.

- An explicit role entry is complete on its own. It needs `model` and `base_url`, and
  it does not borrow another role's endpoint or credentials.
- Optional settings: `profile_model` (a `provider:model` identity, used when `model` is a
  routing alias so the agent can look up the model's capabilities), `api_key`, `ca_file`, `max_output_tokens`, `context_window`,
  `temperature`, `reasoning_effort` and `api` (`chat` or `responses`). Anything you
  leave unset is omitted from requests, so the provider's defaults apply. If you set
  both token limits, `context_window` must be larger than `max_output_tokens`.
  `context_window` is local information used by [context compaction](guides/context-compaction.md);
  it is never sent to the provider.
- Set `stream = true` on a model entry if your gateway times out while waiting for
  long chat responses. The agent assembles the complete response before processing
  it. The agent stops a chat stream if the decoded response exceeds 50 MiB,
  including event framing. This setting defaults to `false` and has no effect
  with `api = "responses"`.
- **Resuming and downgrading.** Keep the same streaming setting when resuming a
  chat task. Before downgrading to an agent that predates streaming, finish active
  streaming tasks or keep a compatible agent and their original configuration
  available for recovery. Older agents reject the `stream` key. Removing it lets
  them read the configuration but cannot restore a streaming chat checkpoint.
- Authentication is optional for endpoints that accept anonymous requests.
- **Tool schema compatibility.** By default tool schemas are sent in the model SDK's
  native form. If an endpoint cannot handle tagged unions, set
  `schema_compatibility = "tagged_unions"` on that model's entry (for example
  `models.computer_use`). It rewrites unions that carry distinct string tags from `oneOf`
  to `anyOf`, and lone `const` values to single-value `enum`, keeping array bounds and
  local validation. Changing this setting changes the execution configuration, so it
  applies to new tasks, not continuations of existing ones.

## Services

The agent controls the target through three HTTPS services.

- Set `base_host` (no scheme, port or path; put IPv6 addresses in brackets) and the
  agent builds HTTPS URLs for the computer, browser and terminal services using
  ports 8000, 8001 and 8002. Change the ports with `computer_use_port`,
  `browser_port` and `terminal_use_port`.
- To use separate hosts, schemes or proxy paths, give a service its full URL, such as
  `browser_url`. A full URL takes precedence over `base_host` and the port for that service.
- Set `ca_file` to trust the CA that signed the services' certificates. Certificate
  verification is always on.
- `auth_header` (default `Authorization`) and a bearer token authenticate requests to
  the services.

The agent does not discover or provision targets. Use the [NOCA CLI](../../docs/cli/README.md)
to set up a VM and its services.

## File transfers and skills

Transfers between the sandbox and the linked VM go through the host relay. The host owns
the SSH credentials and verifies host keys, so the agent's `[transfer]` table holds only the
relay socket path:

```toml
[transfer]
relay_socket = "/sandbox/.noca/mcp/relay/socket"
```

`NOCA_AGENT_TRANSFER__RELAY_SOCKET` sets the same path. The older `host`, `username`,
`port`, `identity_file` and `password` settings are no longer accepted. See
[Host VM transfers](guides/host-vm-transfer.md).

`[skills] enabled` (default `true`) lets executors see and load the skill catalog. See
[Skills](architecture.md#skills).

## Parser

An optional parser can help locate interface elements in screenshots. It is disabled by
default. When you enable it (`enabled = true`), set its `base_url`. Optional settings are
`model`, `api_key`, `ca_file` and `timeout_seconds` (default 30).

## Limits and storage

| Setting | Default | Meaning |
|---|---|---|
| `max_steps` | 400 | Plan-step attempts across a task's plans. |
| `max_substeps` | 400 | Model predictions per executor. |
| `max_model_requests` | none | Cap on all model requests in the task. |
| `concurrency` | 4 | Steps that may run at once in parallel mode. |
| `request_timeout_seconds` | 60 | Timeout for one HTTP request to a service or a model endpoint. |
| `tool_retries`, `model_retries`, `model_retry_seconds` | 3, 4, 120 | Retry behavior. |
| `context_compaction_fraction`, `context_compaction_tokens` | off | Context compaction. |

These are explained in [Budgets, retries and audit](guides/budgets-and-audit.md) and
[Context compaction](guides/context-compaction.md). Limits bound requests, not tokens, cost
or wall-clock time.

`state_dir` defaults to `~/.noca-agent`. In a sandbox or container, mount a
persistent volume there so tasks survive restarts.

## Secrets

API keys and tokens are secret values. They are redacted in `config` output and in
validation errors. URLs cannot contain credentials, query strings or fragments; use the
credential fields instead. CA paths must point to existing regular files.
