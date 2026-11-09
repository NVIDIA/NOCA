# NeMoCUA Computer Controllers Design

**Status:** proposed new Computer Interaction sibling service

**Scope:** service implementation and service contracts; agent prompting and task planning remain outside the service

**Prepared:** 2026-07-16

**Updated:** 2026-07-20

**Target repository:** `lumina-services`

**Document role:** authoritative for behavioral requirements, rationale,
invariants, limits, failure policy, adoption, and acceptance criteria.

**Companion documents:**

- [`services-architecture.md`](./services-architecture.md) maps these
  requirements to components, ownership boundaries, and execution flows.
- [`contract.md`](./contract.md) defines the implementation-ready wire and
  in-process schemas.
- [`implementation-plan.md`](./implementation-plan.md) defines delivery phases,
  engineer-sized work packages, dependencies, and release gates.
- [`pi-computer-use/design.md`](./pi-computer-use/design.md) is a
  non-normative source analysis and must not override this design.

When documents disagree, behavior is resolved here, architecture and ownership
in `services-architecture.md`, and serialized or in-process interfaces in
`contract.md`. Any resolution that changes another document's concern must
update all affected documents in the same change.

<a id="external-source-revisions"></a>
## 1. External source revisions

The external source analysis is pinned to these exact commits:

| Project | Repository scope | Inspected commit |
|---|---|---|
| Pi Computer Use | [`injaneity/pi-computer-use`](https://github.com/injaneity/pi-computer-use/tree/230d2e2c364ee76c0b7492a0588353f2fd064b67) | `230d2e2c364ee76c0b7492a0588353f2fd064b67` |
| OSWorld | [`xlang-ai/OSWorld`](https://github.com/xlang-ai/OSWorld/tree/aa02ac63968f9dbea1c03be2a1a3d33c94960c22) | `aa02ac63968f9dbea1c03be2a1a3d33c94960c22` |
| CUA Driver Rust crates | [`trycua/cua/libs/cua-driver/rust/crates`](https://github.com/trycua/cua/tree/f11e572fca6f048f6f296a0e775942bd3b91e9cf/libs/cua-driver/rust/crates) | `f11e572fca6f048f6f296a0e775942bd3b91e9cf` |
| Anthropic computer-use best practices | [`anthropics/claude-quickstarts/computer-use-best-practices`](https://github.com/anthropics/claude-quickstarts/tree/f37f1685e256d61b2982b8ae69c857b51efe11bf/computer-use-best-practices) | `f37f1685e256d61b2982b8ae69c857b51efe11bf` |

Each link uses the complete 40-character commit identifier. No claim in this design depends on a moving branch, tag, or repository default branch.

The local [`pi-computer-use` design guide](./pi-computer-use/design.md) explains
which ideas were adopted, adapted, or deliberately excluded.

<a id="overall-goal"></a>
## 2. Overall goal

Create a new state-aware Computer Interaction service without modifying the
current Computer Use, Browser Use, or Terminal Use services.

The working source package is `computer_controller/`, the packaged executable
is `computer_controller`, and the default listen port is `8003`,
configurable through `COMPUTER_INTERACTION_PORT`. The service is opt-in and is
not added to the existing all-service startup path by default.

The new service must provide five hard contracts:

1. A root identifies the desktop, a native UI surface, or an explicitly supplied browser page.
2. A semantic or visual observation creates one immutable, lane-specific state.
3. An action transaction names the state against which its targets were chosen.
4. A resource scheduler prevents unsafe interleaving even when HTTP requests and native workers run concurrently.
5. A result separates request admission, target resolution, native dispatch, execution evidence, verification evidence, uncertainty, and successor state.

The service must not equate a successful native call with a successful UI effect.

The service must not click whichever point the global pointer happens to occupy when a request reaches the listener.

The service must not combine semantic and visual observations into a service-created fused state.

The service must not resolve a semantic reference through pixels or resolve a visual target through accessibility semantics.

The model chooses whether to observe and act through the semantic lane or the visual lane.

<a id="scope-and-non-goals"></a>
## 3. Scope and non-goals

### 3.1 In scope

- A new FastAPI API in the sibling `computer_controller/` package.
- Root discovery and explicit root identity.
- Separate semantic and visual observation lanes.
- Immutable observation state and retained native look ownership.
- Progressive semantic disclosure through observe, search, expand, inspect, and read-text operations.
- State-bound semantic and coordinate actions.
- Bounded action batches with optional per-action or batch-level expectations.
- Confidence-triggered asynchronous verification.
- Successor observations, reference stabilization, and diffs.
- A fixed, configuration-driven AX worker pool with eight workers by default.
- Strict semantic and visual action routes with no cross-lane substitution.
- Physical-input arbitration across all current and new routes.
- Existing browser sessions and Browser Use service ownership.
- Existing real-cursor screenshot behavior.
- Recording correlation, artifact ownership, and cleanup.
- Clipboard authorization and redaction.
- Cross-platform failure, concurrency, security, and conformance rules.

### 3.2 Out of scope

- A public Computer Use session lifecycle.
- Replacing or changing existing Browser Use sessions.
- Service-side fusion of screenshots and accessibility trees.
- A public `detail=compact|full` representation choice.
- A fake, animated, logical, or per-agent cursor.
- Model prompting, reasoning strategy, or image-history compaction.
- OSWorld task reset, evaluator reward, or benchmark orchestration in the production service.
- Arbitrary Python or shell execution under a Computer Interaction credential.
- Replacing the Terminal Use service.
- Merging Browser Use into the Computer Interaction process.
- Automatic replay of an uncertain action.
- MCP as the first transport.
- Modifying, wrapping, migrating, deprecating, or removing routes in the
  existing `computer_controller/legacy/`, `browser_controller/`, or `terminal_controller/` packages.
- Replacing the existing `computer-use-service` executable or starting the new
  executable from existing all-service runners by default.
- Concurrent control of the same interactive desktop by the existing Computer
  Use executable and the new Computer Interaction executable.

<a id="notes-and-clarifications"></a>
## 4. Notes and clarifications

### 4.1 Pi's retained limits describe different objects

Pi's TypeScript store retains up to 128 saved observation states.

Pi's native helper retains up to eight native look records.

A saved observation is model-facing state.

A native look record is helper-owned native context used for later scoped reads or actions.

Evicting a native look does not necessarily erase the TypeScript state immediately.

The saved outline may remain readable while a native action that requires the evicted look becomes stale.

NeMoCUA must therefore track observation retention separately from native-look retention.

### 4.2 Root mappings are not saved observation states

A root mapping records a targetable surface and the native identity from which it was discovered.

It is not a screenshot, AX tree, or action transaction.

It is not keyed only by PID.

PID is one identity input because one process can own several windows, dialogs, sheets, popovers, menus, or browser pages.

The root key must include the provider, native surface identity, process identity where applicable, and generation.

Repeated discovery reconciles mappings by native identity.

It refreshes metadata for roots that still exist, creates mappings for new roots, and retires mappings whose native surfaces disappeared.

### 4.3 An initial semantic observation is not the complete tree

The worker retains a bounded normalized tree.

The initial response returns a deterministic folded outline intended for the model's first decision.

The model uses search, expand, inspect, and read-text to retrieve additional retained content.

This avoids transferring every desktop descendant when only a few actionable controls are relevant.

### 4.4 Browser JavaScript is privileged mutation

JavaScript can read sensitive page state, mutate the DOM, trigger network requests, or bypass normal input behavior.

It requires a distinct scope, an existing authorized browser session, a target deadline, output bounds, audit metadata, and explicit result classification.

### 4.5 Computer sessions and browser sessions are different concepts

This design does not add a public Computer Interaction session.

The existing Browser Use session model remains unchanged.

Computer observations are owned by `state_id`.

Computer actions are correlated by `transaction_id` and optionally deduplicated by `idempotency_key`.

Recordings remain owned by `recording_id`.

Browser processes, profiles, tabs, and CDP targets remain owned by the Browser Use service's existing session identifiers.

<a id="decision-register"></a>
## 5. Decision register

### 5.1 Remove or replace

| Current behavior | Required decision | Replacement |
|---|---|---|
| `GET /test` | Remove | `/health/live` and `/health/ready` |
| `POST /test-mouse` | Remove | Platform conformance test outside the production API |
| `/screenshot/convertBoundingBox` | Remove | State-owned image geometry and explicit transforms |
| Click-current-pointer behavior | Do not expose in the new service | Target-bearing `/mouse/click` and `/actions` |
| Parser-index click behavior | Do not expose in the new service | Visual state target or semantic reference |
| Bounding-box drag behavior | Do not expose in the new service | Typed start and end targets in `drag` |
| Input-producing debug routes | Do not expose in the new service | Test-only native adapter harness |
| Module-global parsed screenshot state | Do not introduce | Immutable visual observation state |
| Independent route-level input calls | Do not introduce | Shared action coordinator and scheduler |
| Single AX worker design | Do not copy | Fixed, bounded, configurable pool with eight workers by default |
| Public representation detail mode | Do not expose | Operation-specific bounded results |
| Synthetic cursor policy | Do not introduce | Preserve real-cursor image behavior |

### 5.2 Keep

- Bearer authentication tied to the sandbox environment.
- Existing service executables and their frozen startup paths, unchanged.
- Desktop environment propagation on Linux and Windows.
- Accessibility isolation in supervised subprocesses.
- Hard native accessibility deadlines.
- Existing AX, UIA, and AT-SPI provider work.
- Strict semantic actions without hidden coordinate substitution.
- HMAC-authenticated snapshot, root, and node identities.
- Retained AX TTL, global byte limits, node-count limits, depth limits, and field-size limits.
- OSWorld XML as an explicit interoperability representation.
- Recording writer subprocess separation.
- Real system cursor inclusion in screenshots by default.
- Current Browser Use sessions and their lifecycle.
- Capability ledgers and evidence-oriented tests.

### 5.3 Add

- Roots and root generations.
- Lane-specific immutable observations.
- Progressive semantic disclosure.
- State-bound target resolution.
- Resource epochs and worker generations.
- A common action transaction coordinator.
- Triple-click through `click.count=3`.
- `click.button="left"` as the default.
- Explicit lane-specific execution path.
- Per-action or one batch-level expectation.
- Action confidence and a configurable automatic-verification threshold.
- Asynchronous verification joined before the relevant action boundary completes.
- Successor observations and reference stabilization.
- Structured uncertainty and no automatic replay of ambiguous mutations.
- Fixed AX worker count configured at service startup.
- Clipboard scopes and content redaction.
- Recording/action correlation.
- A separately built and explicitly started `computer_controller`
  executable on port `8003` by default.

<a id="service-boundaries"></a>
## 6. Service boundaries

NeMoCUA exposes the three existing services unchanged and adds one separately
owned, opt-in service:

```text
NeMoCUA service suite
├─ existing Computer Use service (unchanged)
├─ new Computer Interaction service
│  ├─ desktop and native-window observation
│  ├─ native and coordinate action coordination
│  ├─ application/window lifecycle
│  ├─ AX worker-pool supervision
│  ├─ screenshot/input platform adapters
│  └─ recording coordination
├─ Browser Use service
│  ├─ existing browser-session lifecycle
│  ├─ browser process and profile ownership
│  ├─ CDP target and tab ownership
│  ├─ DOM/page observations
│  └─ navigation, downloads, and browser actions
└─ Terminal Use service
   ├─ command execution
   ├─ file operations
   └─ asynchronous process lifecycle
```

When selected for a desktop, the new Computer Interaction service is
authoritative for its own desktop state, native windows, screenshots,
accessibility state, global input, and recording correlation. It does not
share authority, state, or locks with the existing Computer Use service.

The Browser Use service remains authoritative for browser sessions and CDP targets.

The Computer Interaction service may accept an existing Browser Use
`browser_session_id` and `target_id` when the caller explicitly addresses a
browser page.

It does not create, replace, wrap, extend, or expire that browser session.

The Terminal Use service remains outside Computer Interaction authorization
and transactions.

The existing Computer Use and new Computer Interaction executables must not
control the same interactive desktop concurrently. Separate-process in-memory
locks cannot provide cross-executable input arbitration. Evaluation alongside
the existing service therefore uses a distinct desktop or VM unless a future
external arbiter is introduced.

<a id="target-process-topology"></a>
## 7. Target process topology

### 7.1 Required topology

```text
interactive desktop or VM desktop
└─ computer_controller/launcher.py
   └─ one Uvicorn/FastAPI service process
      ├─ bearer-auth middleware
      ├─ canonical Computer Interaction routers
      ├─ action coordinator
      │  ├─ reconciler
      │  ├─ resource scheduler
      │  ├─ physical-input lock
      │  └─ verifier supervisor
      ├─ observation stores
      │  ├─ semantic-state store
      │  ├─ visual-state store
      │  └─ root registry
      ├─ AX worker-pool supervisor
      │  ├─ worker slot 0: serial native request loop
      │  ├─ worker slot 1: serial native request loop
      │  ├─ ...
      │  └─ worker slot N-1: serial native request loop
      ├─ screenshot/input adapters
      ├─ optional Browser Use adapter
      └─ zero or more existing recording managers
         ├─ manager threads
         └─ stream-specific writer subprocesses
```

The FastAPI listener may admit many requests concurrently.

Admission concurrency does not grant permission to execute native operations concurrently.

The scheduler, state owner, lane adapter, and resource locks determine execution order.

### 7.2 Uvicorn process count

Run one Uvicorn service process while the scheduler, root registry, state stores, worker ownership map, and idempotency records are in memory.

Multiple Uvicorn processes would create independent physical-input locks and independent worker ownership tables.

That would allow two processes to move or click the same real pointer concurrently.

Horizontal service-process scaling is deferred until those authorities are externalized into one coordinator.

This restriction is about Computer Interaction service-process authority, not
AX worker count. It does not authorize changing the process model of any
existing service.

### 7.3 HTTP thread-pool work

Synchronous FastAPI route functions may execute in Starlette's thread pool.

Thread-pool capacity must not be treated as desktop execution capacity.

Every route that can reach screenshot capture, semantic mutation, pointer input, keyboard input, clipboard mutation, window activation, or browser mutation must enter the common coordinator first.

<a id="ax-worker-pool"></a>
## 8. AX worker pool

### 8.1 Fixed worker count

The AX pool starts eight supervised worker processes by default.

`AX_WORKER_COUNT` configures the exact number of worker processes.

The configuration contract is:

```text
environment variable: AX_WORKER_COUNT
default:              8
minimum:              1
maximum:              32
resize behavior:      startup only
```

When `AX_WORKER_COUNT` is absent, the service starts exactly eight workers.

When it is present, the value must be a base-10 integer from 1 through 32 inclusive.

Zero, negative values, non-integers, and values above 32 are configuration errors.

An invalid value prevents the accessibility subsystem from becoming ready; it is never silently clamped or replaced by the default.

The worker count is independent of physical-core count, logical-CPU count, VM-visible vCPU count, process affinity, and container CPU quota.

The service does not detect CPU topology to select the pool size.

The service does not add or remove worker slots while running.

The supervisor maintains the configured slot table for the process lifetime.

If a worker crashes, the supervisor replaces the process in the same slot and increments that slot's generation; this is failure recovery, not pool resizing.

Changing `AX_WORKER_COUNT` requires a service restart.

Deployments with constrained VM or container resources must set an appropriate fixed value explicitly.

The service may emit an oversubscription warning when the configured count is high relative to the observed runtime allocation, but it must not change the configured count.

Worker count is execution capacity, not worker identity, client identity, root identity, or action ordering.

Accessibility diagnostics report the configured count, live count, ready count, and state of every slot.

### 8.2 Worker semantics

Each worker is a supervised subprocess.

Each worker owns one serial request loop.

The worker performs at most one native accessibility operation at a time.

The pool provides parallel capacity across independent reads and roots.

It does not permit unsafe parallel operations against the same root or resource.

A worker slot has:

```text
slot_id
process_id
worker_generation
provider
ready
in_flight_request_id
queue_depth
last_heartbeat_at
last_completed_at
restart_count
```

`worker_generation` increments whenever that slot's subprocess is replaced.

Generation is scoped to the slot.

Restarting slot 3 does not invalidate looks owned by slot 1.

### 8.3 Worker IPC

The current accessibility subprocess boundary uses `multiprocessing.Pipe`.

The pool retains that boundary with one private pipe pair per worker slot.

A pipe here is local interprocess communication between the FastAPI parent process and one accessibility child process.

It is not an HTTP connection, named public endpoint, shell pipeline, or durable queue.

The parent owns one connection endpoint.

The child owns the other endpoint.

Only the supervisor may send requests on the parent endpoint.

A per-slot transport lock prevents two listener tasks from interleaving `send` and `recv` operations on one connection.

The internal request envelope is:

```text
request_id
command
absolute_deadline_monotonic
worker_generation
payload
```

The internal response envelope is:

```text
request_id
ok
worker_generation
data or structured error
native_call_started
native_call_completed
```

Python multiprocessing serialization is trusted only because both pipe endpoints are created and owned by the service.

No client-supplied byte stream is passed directly to the deserializer.

The parent validates public input before constructing the internal message.

Native accessibility objects and raw pointers remain inside the child.

The child returns normalized data and worker-local look identifiers rather than serializing native handles across the pipe.

If the pipe reaches EOF, returns a generation mismatch, or becomes unreadable, the supervisor marks the slot failed and follows the restart procedure.

### 8.4 Request-to-worker mapping

The listener does not permanently map one client or one HTTP connection to one worker.

Requests are mapped according to native ownership:

| Request class | Mapping rule |
|---|---|
| Stateless capability probe | Any ready, least-loaded worker for the provider |
| Root enumeration | Any ready worker, with scheduler serialization when the provider requires it |
| New retained semantic observation | Ready worker selected by resource affinity, then load |
| Search over normalized cached state | In-process store; no worker call |
| Expand from retained cached descendants | In-process store; no worker call |
| Live expand requiring native traversal | Worker that owns the native look |
| Inspect cached fields | In-process store; no worker call |
| Inspect live/native-only fields | Worker that owns the native look |
| Semantic action by retained reference | Worker that owns the native look or a safe re-resolution path |
| Successor semantic observation | Prefer the owner worker while healthy; otherwise create a new observation on another worker |

Mapping occurs after HTTP authentication and schema validation and after the resource scheduler admits the native operation.

Cached search, expand, and inspect operations never consume a worker merely because the original state was created by one.

Only operations that must enter native accessibility code are assigned to a slot.

The assignment is per native operation, not per HTTP connection, bearer principal, `run_id`, or listener thread.

### 8.5 Native look ownership

Each retained semantic state records:

```text
look_id
owner_slot_id
owner_worker_generation
provider_generation
root_id
root_generation
resource_epoch
```

The combination of owner slot and worker generation is mandatory.

A `look_id` alone is not globally meaningful because different workers may generate identical local identifiers.

A continuation request requiring native context is routed to the recorded owner.

If the worker generation changed, the service returns `native_look_stale` unless the operation can be satisfied from normalized cached state.

The service must not silently send a native handle to another worker.

### 8.6 New-observation selection

The pool uses these selection steps:

1. Exclude workers that are unhealthy, restarting, or over their queue bound.
2. Prefer a healthy worker already associated with the same root resource when that improves provider locality.
3. Otherwise choose the least-loaded eligible worker.
4. Break equal-load ties by slot number for deterministic behavior.
5. Record ownership only after the worker successfully creates the retained look.

Root affinity is a performance preference.

It is not a correctness identity.

The scheduler remains the authority for root ordering.

### 8.7 Deadlines and worker restart

Every native request has an absolute deadline.

The supervisor sends the request with a request ID and deadline.

If the worker does not return before the hard deadline plus a small transport grace period, the supervisor:

1. marks the slot unhealthy;
2. stops routing new work to the slot;
3. terminates the stuck worker;
4. starts a replacement process;
5. increments the slot generation;
6. invalidates only native looks owned by the previous slot generation;
7. resolves the request as `worker_timeout` or `worker_restarted`.

The service never retries a mutating semantic action automatically after killing its worker.

The dispatch status of that action is `unknown` unless the provider returned execution evidence before failure.

### 8.8 Pool queue bounds

Each worker queue is bounded.

The supervisor also has a bounded global pending queue.

Requests that cannot be admitted before their deadline return `worker_busy`.

Adding workers does not justify an unbounded queue.

An expired queued request is removed without reaching native code.

<a id="execution-ownership-without-a-public-computer-session"></a>
## 9. Execution ownership without a public computer session

### 9.1 Why no public session is required

The service controls one sandbox or VM desktop per deployed service instance.

Bearer authentication already identifies the authorized caller boundary.

Observation state, actions, recordings, and browser work already have narrower identifiers.

A second public lifecycle object would duplicate ownership and require clients to create, refresh, and delete an object that does not identify a separate desktop.

The new service therefore does not add `/sessions` routes or a
`computer_session_id` field.

### 9.2 Internal execution owner

The service may create a lightweight internal execution-owner record when it must track state across requests.

Its key is:

```text
bearer_principal + optional run_id
```

`run_id` is optional correlation metadata supplied by the agent runtime.

When present, it is 1–128 characters and treated as an opaque value.

It is not authorization.

It is not a lease by itself.

It cannot grant a capability absent from the bearer principal.

The internal record may contain:

- active action transaction IDs;
- queue accounting and fairness counters;
- recording IDs started by the owner;
- cleanup timestamp;
- audit correlation metadata.

The record is created lazily and removed after it owns no retained input or active work.

There is no public create, refresh, heartbeat, read, or delete operation for this record.

For ordinary paired actions, the record can disappear as soon as the transaction and its cleanup finish.

The stable principal comes from authenticated bearer claims or sandbox identity, not from logging or storing the raw bearer token.

### 9.3 Identifier ownership

| Object | Authoritative identifier | Authorization binding |
|---|---|---|
| Root | `root_id` | service instance, bearer principal, native generation |
| Semantic observation | `state_id` | principal, semantic lane, root, resource epoch |
| Visual observation | `state_id` | principal, visual lane, root, resource epoch |
| Action transaction | `transaction_id` | principal and optional `run_id` |
| Deduplicated request | `idempotency_key` | principal, route, canonical request hash |
| Recording | existing `recording_id` | principal and recording authorization |
| Browser | existing `browser_session_id` | Browser Use service rules, unchanged |

### 9.4 Cleanup ownership

All held input is paired within one action transaction. Cross-request
`keyDown`, `keyUp`, `mouseDown`, and `mouseUp` APIs are not part of the new
service. Cleanup runs on transaction completion, transaction failure, service
shutdown, and adapter failure when the service can still issue a release.

Recordings use their existing stop/finalize lifecycle and recording ID.

Browser sessions continue to use Browser Use cleanup behavior.

<a id="new-service-api"></a>
## 10. New service API

### 10.1 Isolated route surface

The service has its own FastAPI application in `computer_controller/` and
listens on `0.0.0.0:8003` by default. `COMPUTER_INTERACTION_PORT` may select a
different port.

The new service may organize its canonical routes under:

- `/screenshot`;
- `/mouse`;
- `/keyboard`;
- `/accessibility`;
- `/debug`;
- `/recording`.

These are new-service routes, not modifications or adapters of routes in
`computer_controller/legacy/`. The new package must not import the existing service's
FastAPI app, routers, mutable globals, or runtime owners. Reusable low-level
code may be extracted only when doing so preserves the existing executable's
observable behavior and packaging; copying behind the new service's typed
adapter seams is preferred during initial isolation.

### 10.2 Request naming

JSON fields use `snake_case` to match the Python/FastAPI implementation.

Opaque identifiers use a readable type prefix:

```text
root_...
state_...
txn_...
rec_...
```

The prefix is diagnostic only.

Authorization and integrity come from server-side ownership and authenticated token contents, not the prefix.

### 10.3 Success envelope

Every new-service JSON route returns:

```json
{
  "ok": true,
  "request_id": "req_...",
  "data": {},
  "warnings": []
}
```

`request_id` is generated at request admission and propagated through scheduler, worker, adapter, verifier, recording, trace, and audit records.

`warnings` contains structured objects, not free-form success claims.

### 10.4 Error envelope

```json
{
  "ok": false,
  "request_id": "req_...",
  "error": {
    "code": "state_stale",
    "message": "The observation no longer matches the target resource epoch.",
    "retryable": false,
    "details": {
      "state_epoch": 17,
      "current_epoch": 19
    }
  }
}
```

`message` is safe for model display.

`details` must not include bearer values, raw native handles, protected accessibility values, clipboard contents, or typed secrets.

### 10.5 Strict validation

New-service request models reject unknown fields.

The service validates the entire action batch before dispatching its first action.

Defaults are applied by the request model and repeated in normalized audit metadata.

Numeric values reject NaN and infinity.

Strings are valid Unicode and subject to field-specific limits.

### 10.6 Deadlines

The caller may provide `deadline_ms` on operations that can block.

The deadline is relative to request admission.

The service converts it to one absolute monotonic deadline.

Queueing, worker transport, native provider time, verification, and response assembly share that deadline.

The service does not reset the timer at each layer.

### 10.7 HTTP status mapping

| HTTP status | Representative error codes |
|---:|---|
| `400` | `invalid_target`, `continuation_mismatch`, `mixed_expectation_placement` |
| `401` | `authentication_required`, `invalid_bearer` |
| `403` | `scope_required`, `policy_refused`, `protected_target` |
| `404` | `root_not_found`, `state_not_found`, `browser_target_not_found` |
| `409` | `state_stale`, `target_ambiguous`, `idempotency_conflict`, `resource_conflict` |
| `410` | `state_expired`, `native_look_stale`, `wrong_service_instance`, `root_gone` |
| `422` | strict request-model validation error |
| `429` | `rate_limited`, `resource_queue_full`, `worker_busy` |
| `503` | `desktop_unavailable`, `worker_unavailable`, `capture_unavailable` |
| `504` | `deadline_exceeded`, `worker_timeout`, `verification_timeout` when no transaction result can be formed |

A valid transaction containing an action-level `refused`, `failed`, `unknown`, or verification failure still returns HTTP 200 with the structured per-action result.

Transport status describes whether the service formed the requested result; action status describes what happened inside the transaction.

<a id="authentication-and-authorization"></a>
## 11. Authentication and authorization

### 11.1 Bearer authentication

Keep the existing bearer-auth middleware.

Every state, root, transaction, idempotency record, recording, and internal execution owner is bound to the authenticated principal.

Possession of an opaque identifier alone is insufficient authorization.

### 11.2 Independent scopes

The bearer credential should express independent scopes:

```text
computer.observe.visual
computer.observe.semantic
computer.act.semantic
computer.act.visual
computer.apps.manage
computer.clipboard.read
computer.clipboard.write
computer.record
computer.debug
computer.browser.javascript
```

Visual-action permission does not imply clipboard or browser-JavaScript permission.

Debug permission does not imply action permission.

### 11.3 Local IPC

If a local Unix socket or named pipe is added later, it must call the same request handlers after authenticating peer identity.

It must not create a second action path that bypasses resource scheduling, state validation, verification, or auditing.

<a id="health-capabilities-and-diagnostics"></a>
## 12. Health, capabilities, and diagnostics

### 12.1 Liveness

`GET /health/live` proves only that the web process can respond.

It does not claim that the desktop, screenshot backend, AX pool, input backend, Browser Use adapter, or recorder is healthy.

### 12.2 Readiness

`GET /health/ready` verifies the minimum dependencies required for configured service operation:

- the interactive desktop is addressable;
- the screenshot backend can report geometry;
- at least one configured input path is available;
- the AX pool has at least one ready worker when semantic access is enabled;
- the worker supervisor can exchange a bounded probe;
- storage required for recording is writable when recording is enabled.

Readiness returns component-specific failure codes.

### 12.3 Accessibility capabilities

`GET /accessibility/capabilities` reports:

- provider name and platform;
- semantic observation support;
- supported semantic actions;
- maximum retained nodes and depth;
- semantic-state TTL and byte constraints;
- configured worker count;
- live and ready worker counts;
- per-slot process ID, generation, and readiness;
- OSWorld XML support;
- field redaction behavior.

### 12.4 Debug input configuration

`GET /debug/inputConfig` remains a debug-scoped diagnostic route.

It describes how input would be delivered on the current runtime.

It does not send input.

It should include:

- selected visual pointer backend;
- selected visual keyboard backend;
- platform backend selection order;
- virtual-screen geometry;
- DPI-awareness mode;
- Wayland/X11/session detection;
- physical-input lock state without exposing another caller's sensitive payload;
- configured confidence-verification threshold;
- held-input counts by internal owner, without raw principal values.

`GET /debug/validKeys` reports the normalized key vocabulary accepted by keyboard routes.

### 12.5 Accessibility diagnostics

`GET /accessibility/diagnostics` reports:

- pool size and selection mode;
- worker slot health and generations;
- queue depths and oldest queued age;
- timeouts, restarts, and crash counts;
- retained semantic state count and bytes;
- retained native look count per worker;
- cache hit/miss counts for search, expand, and inspect;
- root generation and invalidation counters.

Diagnostics must never return raw AX text or native handles.

<a id="root-model"></a>
## 13. Root model

### 13.1 Root kinds

The canonical root descriptor is:

```json
{
  "root_id": "root_...",
  "pid": 1234,
  "kind": "window",
  "title": "Document",
  "app_name": "Editor",
  "bundle_id": "com.example.Editor",
  "bounds": {"x": 80, "y": 40, "width": 1200, "height": 800},
  "provider": "macos_ax",
  "root_generation": 7,
  "capabilities": ["semantic_observe", "semantic_action", "visual_observe", "visual_action"]
}
```

Allowed `kind` values are:

- `desktop`;
- `display`;
- `application`;
- `window`;
- `menu`;
- `sheet`;
- `popover`;
- `dialog`;
- `browser_page`.

### 13.2 Why `kind` matters

`kind` changes validation and routing.

| Kind | Important behavior |
|---|---|
| `desktop` | May span multiple applications and displays; expensive semantic traversal; global resource key |
| `display` | Visual coordinate origin and bounds belong to one display |
| `application` | Semantic scope may contain multiple windows; not necessarily a drawable surface |
| `window` | Normal native top-level scope; supports window lifecycle when provider allows it |
| `menu` | Transient, short-lived, often depends on current menu-open epoch |
| `sheet` | Attached to a parent window; closing or acting may require parent ordering |
| `popover` | Transient and likely to disappear after unrelated focus changes |
| `dialog` | Modal or blocking semantics may constrain parent-window action ordering |
| `browser_page` | Uses an existing Browser Use session and exact target identity |

The service uses kind to choose:

- provider and collection path;
- allowed observation lanes;
- scheduler resource key;
- expected parent identity;
- action capability matrix;
- staleness rules;
- coordinate clipping boundary;
- whether activation is meaningful;
- whether disappearance is normal after an action.

### 13.3 Root discovery

The new `GET /accessibility/windows` returns the root descriptor format for
native application surfaces.

Add `GET /accessibility/roots` when desktop, display, transient-surface, and browser-page discovery must be requested together.

Filters are optional:

```text
query
app
bundle_id
pid
kind
include_transient
browser_session_id
browser_target_id
```

`pid` is an exact process filter.

It does not imply one result.

One PID may own multiple root surfaces.

### 13.4 Root ranking

When filters produce multiple roots, order by:

1. exact native identity match;
2. exact bundle ID and title match;
3. exact PID and title match;
4. active surface;
5. exact application-name match;
6. title substring score;
7. recency of successful observation;
8. stable root ID as the final tie-breaker.

The response includes `rank_reason` so the agent can distinguish an exact result from a heuristic match.

### 13.5 Root reconciliation

Discovery obtains current native descriptors and reconciles them against the root registry.

The registry distinguishes a complete provider snapshot from filtered
discovery. Only a complete snapshot may treat an omitted root as disappeared.
PID-filtered, partial, or transient-excluding enumeration may create and
refresh mappings but never retires unrelated roots.

For each descriptor:

1. compute a provider-specific stable native identity;
2. find an existing mapping for the same provider identity and generation;
3. refresh mutable metadata such as title, bounds, focus, and capability flags;
4. preserve `root_id` and `root_generation` when identity is unchanged;
5. allocate a new `root_id` with `root_generation=1` when the native identity
   is new, replaced, or ambiguous;
6. mark missing transient roots retired immediately;
7. mark missing durable windows retired after the provider's reconciliation grace period.

PID reuse must not resurrect an old root.

`root_generation` is scoped to its `root_id`; it is not a lineage counter
across different root IDs. Phase 1 never reuses a retired `root_id`.

### 13.6 Root retention

Root mappings are bounded by registry TTL and count.

They are not counted as observation states or native looks.

Retiring a root invalidates new actions against its observations.

Existing observation content may remain readable until its own TTL, but live continuation returns `root_gone`.

Root, state, transaction, look, recording, application, artifact, and other
service-owned opaque IDs use the process-local service HMAC key. The token
authenticates its ID class, service instance, opaque nonce, and principal hash
where ownership is principal-bound. Request IDs are service-bound before
authentication. Verification uses constant-time tag comparison, and a service
restart changes both the service instance and HMAC key.

<a id="application-and-window-lifecycle"></a>
## 14. Application and window lifecycle

### 14.1 List applications

`GET /accessibility/applications` returns running, policy-visible applications.

Each result includes application ID, PID, display name, bundle/application identifier, active status, and lifecycle capabilities.

Enumeration does not activate applications.

### 14.2 Launch

`POST /accessibility/applications/launch` accepts exactly one launch identity:

```json
{
  "bundle_id": "com.example.Editor",
  "arguments": [],
  "activate": false,
  "deadline_ms": 10000
}
```

`activate` defaults to `false`.

Launching and activation are separate facts.

The result reports process creation, discovered PID, root discovery, and activation independently.

### 14.3 Terminate

`POST /accessibility/applications/{application_id}/terminate` defaults to graceful termination.

Force termination requires a separate authorization scope or service policy.

The service reports whether the termination request was dispatched and whether process exit was observed.

### 14.4 Window state

`POST /accessibility/windows/{root_id}/state` supports provider-confirmed operations such as:

- activate;
- minimize;
- restore;
- close;
- move;
- resize.

Z-order changes require a future explicit operation and are not part of version 1.

Every operation declares whether it requests activation or may change keyboard focus.

Activation is performed only by an explicit application or window lifecycle action.

### 14.5 Resource effects

Launching, terminating, activating, closing, moving, or resizing advances the relevant resource epoch after dispatch.

An action that changes window geometry invalidates coordinate assumptions in earlier visual states.

<a id="separate-observation-lanes"></a>
## 15. Separate observation lanes

### 15.1 Semantic lane

The semantic lane collects structured UI data from AX, UIA, AT-SPI, or an explicitly addressed browser tree.

It returns:

- one semantic `state_id`;
- root and generation;
- resource epoch;
- retained normalized tree identity;
- folded initial outline;
- authenticated element references;
- semantic capture timestamps;
- provider and worker ownership metadata.

Semantic state does not contain a screenshot.

Semantic actions require a semantic state and semantic reference unless the action is root-scoped.

### 15.2 Visual lane

The visual lane captures pixels and geometry.

It returns:

- one visual `state_id`;
- root and generation;
- resource epoch;
- image bytes or image result reference;
- pixel width and height;
- desktop/display origin;
- scale and coordinate transforms;
- capture timestamp;
- real system cursor inclusion metadata.

Visual state does not contain an accessibility tree.

Coordinate actions require a visual state.

### 15.3 No service-created fusion

The service does not create a state containing both lanes.

It does not label nodes as semantic, visual-only, or fused.

It does not claim that separately requested semantic and visual observations are atomic.

If the agent wants both forms of evidence, it requests both and reasons across the two returned states.

Each state keeps its own timestamp, resource epoch, geometry, retention, and successor chain.

### 15.4 Lane selection is an agent decision

The agent selects semantic observation when it needs roles, labels, values, states, references, or provider-native actions.

The agent selects visual observation when it needs pixels, layout, canvas content, imagery, or coordinate action.

The service may report that a requested lane is unavailable.

It must not silently switch lanes.

<a id="semantic-observation"></a>
## 16. Semantic observation

### 16.1 Create semantic state

The new `POST /accessibility/snapshot` creates a semantic state.

Representative request:

```json
{
  "scope": {
    "type": "root",
    "root_id": "root_..."
  },
  "view": "actionable",
  "query": null,
  "roles": [],
  "states": [],
  "retain": true,
  "max_nodes": 5000,
  "max_depth": 100,
  "deadline_ms": 10000
}
```

The retained collection limits remain explicit:

| Field | Default | Allowed range |
|---|---:|---:|
| `max_nodes` | 1,000 | 1–5,000 |
| `max_depth` | 25 | 1–100 |
| `deadline_ms` | 10,000 ms | 100–30,000 ms |
| `name_limit` | 512 characters | 0–4,096 |
| `description_limit` | 2,048 characters | 0–65,536 |
| `value_limit` | 2,048 characters | 0–65,536 |
| `context_name_limit` | 256 characters | 0–4,096 |

The fixed text defaults keep the initial outline bounded without exposing a representation-size mode.

`inspect` and `read-text` are the explicit operations for retrieving additional retained fields or longer values.

Supported scopes are:

- `active_window`;
- explicit `root`;
- `desktop`.

Supported views are:

- `actionable` for normalized agent-oriented structure;
- `tree` for hierarchical semantic structure;
- `osworld_xml` for explicit interoperability output.

There is no public representation-detail switch.

### 16.2 Semantic collection pipeline

The service performs these steps:

1. Authenticate and authorize semantic observation.
2. Validate scope and filters.
3. Resolve or discover the root.
4. Acquire a scheduler read lease for the root resource.
5. Select an AX worker for a new retained observation.
6. Send a deadline-bearing native request.
7. Resolve the provider root in the worker.
8. Traverse descendants subject to node, depth, field, and deadline limits.
9. Normalize provider-specific roles, states, actions, names, values, and bounds.
10. Remove forbidden native handles and sensitive fields.
11. Apply query, role, and state filters without destroying required ancestor context.
12. Assign authenticated state-scoped references.
13. Stabilize references against a comparable prior semantic observation when safe.
14. Save the normalized retained tree and native-look ownership.
15. Build the deterministic folded initial outline.
16. Return the semantic state and outline.

### 16.3 Desktop scope

Desktop scope may include descendants from multiple applications and windows.

It remains subject to the same maximum of 5,000 retained nodes and depth 100.

The traversal does not promise to include every desktop descendant.

When the limit is reached, the state records:

```text
truncated = true
truncation_reason = node_limit | depth_limit | deadline | field_limit
frontier_refs = expandable retained frontier where available
```

The initial outline prioritizes active-window ancestry, actionable controls, named containers, dialogs, alerts, and matched query context.

The agent uses root discovery and window-scoped observation when the desktop result is too broad.

### 16.4 Initial outline

The initial outline is a stable projection of retained state.

It includes enough ancestry to explain where each returned node belongs.

It favors:

- focused and selected nodes;
- actionable nodes;
- nodes with meaningful names or values;
- alerts, dialogs, sheets, and menus;
- nodes matching the request query;
- ancestors needed to preserve hierarchy.

It does not imply that omitted descendants were absent from retained state.

The response reports counts for retained nodes, returned outline nodes, filtered nodes, and truncated nodes.

### 16.5 References

Model-facing references use a short form such as `@e4` inside the state response.

The server stores or authenticates the mapping:

```text
state_id
node_identity
root_id
root_generation
resource_epoch
provider
owner_worker_generation where native context is required
```

A reference is valid only with its `state_id`.

The same text `@e4` in another state is a different reference.

### 16.6 Reference stabilization

The service may preserve a reference label across successor semantic states only when:

- lane is semantic in both states;
- root identity and generation match;
- provider identity is comparable;
- node identity evidence exceeds the stabilization threshold;
- role and structural ancestry remain compatible;
- the match is unambiguous.

Reference stabilization improves model continuity.

It does not make an old state current.

Actions still name the state from which the reference came.

### 16.7 Non-retained semantic observation

`retain=false` is allowed for diagnostics or one-shot export.

The response contains no actionable reference that promises later resolution.

Search, expand, inspect, read-text, and state-bound action require retained state.

<a id="visual-observation"></a>
## 17. Visual observation

### 17.1 Capture route

The new `GET /screenshot/` returns a visual state with the screenshot result.

Optional query fields select a root or display when the current implementation supports scoped capture.

The default is an aggregate desktop capture.

### 17.2 Capture pipeline

The service performs these steps:

1. Authenticate and authorize visual observation.
2. Resolve the desktop, display, or window root.
3. Acquire a scheduler read lease compatible with visual capture.
4. read virtual-screen and display geometry;
5. capture pixels through the selected backend;
6. include the real system cursor using the current cursor-aware path;
7. record the exact capture origin, dimensions, scale, and timestamp;
8. encode the image result;
9. create an immutable visual `state_id`;
10. store the image and transform metadata according to visual-state retention;
11. return the state and image.

### 17.3 Cursor behavior

The real system cursor is included in the captured image by default.

This preserves current NeMoCUA behavior.

There is no new cursor-selection request field.

There is no synthetic or agent cursor.

The response reports whether the backend confirmed cursor composition:

```json
{
  "system_cursor_included": true,
  "cursor_position_desktop_px": {"x": 812, "y": 446}
}
```

A later screenshot shows the real pointer at its current system position.

### 17.4 Image geometry

Every visual state records:

```text
image_width_px
image_height_px
capture_origin_desktop_px
capture_bounds_desktop_px
display_scale
model_image_width_px when image is resized before model presentation
model_image_height_px when image is resized before model presentation
model_to_capture_transform
capture_to_desktop_transform
```

Coordinates supplied by the model must declare their coordinate space or use a target type whose space is unambiguous.

### 17.5 Screenshot result handling

Small images may be returned inline as base64 according to the current client contract.

Larger or recorded artifacts may use a service-owned result reference.

The state stores the authoritative geometry regardless of transport representation.

Temporary capture files must use unique names and must be deleted through one cleanup path.

The fixed shared temporary screenshot filename must be removed.

### 17.6 Multi-display coordinates

Desktop pixel coordinates may be negative when a display is left of or above the primary display.

The visual state records the virtual-desktop origin.

Windows visual absolute input converts desktop coordinates through the complete virtual-screen rectangle.

macOS and Linux adapters must document whether provider bounds use logical points or physical pixels and must store the conversion used for the observation.

<a id="observation-state-and-retention"></a>
## 18. Observation state and retention

The [architecture identity model](./services-architecture.md#identity-and-state-model)
summarizes ownership and invalidation. Concrete state headers, retention
records, and store interfaces are defined by the
[observation and saved-state contracts](./contract.md#observation-and-saved-state-contracts).

### 18.1 Common state header

Both lanes use a common immutable header:

```json
{
  "state_id": "state_...",
  "lane": "semantic",
  "root_id": "root_...",
  "root_generation": 7,
  "resource_key": "window:provider:native-id",
  "resource_epoch": 19,
  "created_at": "2026-07-16T12:00:00Z",
  "expires_at": "2026-07-16T12:00:30Z",
  "service_instance_id": "svc_..."
}
```

Lane-specific payload follows the common header.

### 18.2 Semantic state payload

Semantic state retains:

- normalized nodes and hierarchy;
- returned outline projection;
- reference table;
- provider and native-look ownership;
- collection filters;
- traversal frontier and truncation metadata;
- optional OSWorld XML representation metadata;
- stabilization mapping from its predecessor;
- successor and diff links when available.

### 18.3 Visual state payload

Visual state retains:

- encoded image or artifact reference;
- exact image geometry and transforms;
- root/display capture geometry;
- capture backend;
- real-cursor composition metadata;
- optional derived zoom children;
- successor link when available.

### 18.4 Retention invariants

Retention is bounded independently for semantic state, visual state, native looks, roots, derived images, and idempotency records.

The semantic-state store retains the current safety limits:

- 30-second default TTL;
- at most eight retained semantic states per native window/root identity;
- at most 128 retained semantic states globally;
- 64 MiB total normalized semantic-state bytes;
- at most 5,000 retained nodes per state;
- at most depth 100;
- at most 200 nodes returned by one progressive page.

The 64 MiB limit accounts for normalized retained semantic data, reference tables, and store bookkeeping included by the cache's size estimator.

It is not an HTTP response-size option.

The ninth retained state for one window evicts that window's oldest eligible retained state.

The 129th global state evicts the globally oldest eligible state after expired states are removed.

A registration that cannot fit under the semantic byte ceiling fails with `state_too_large` rather than evicting every unrelated state pointlessly.

Every retained semantic state that owns a native look consumes one globally accounted native-look entry.

The helper-side retained-look table may not exceed the coordinator's live ownership table.

State eviction sends an idempotent release message to the recorded owner slot and generation.

A stale release aimed at an old worker generation is discarded because process replacement already released that generation's native objects.

Visual-state TTL, count, and byte limits are configured separately because compressed images have a different memory profile.

The visual limits are returned by screenshot capabilities and are not coupled to the semantic 128-state count.

Eviction of one object type must not corrupt another store.

Every eviction path releases native resources and media buffers exactly once.

The service may evict an observation before its nominal TTL under global memory pressure.

The returned `expires_at` is therefore an upper bound, not a lease.

### 18.5 Invalidation

An observation becomes invalid for new actions when any required identity changes:

- service instance;
- root generation;
- provider generation;
- owner worker generation when native context is required;
- resource epoch beyond the permitted staleness policy;
- browser target identity for a browser-page state.

An invalid state may remain readable from cache.

Readability and actionability are separate properties.

### 18.6 Resource epochs

Each resource key has a monotonic in-memory epoch.

An epoch exists only while that key has at least one authoritative lifecycle
binding or still has admitted work draining from a retired binding. Canonical
key syntax alone never creates scheduler state. Root-backed bindings come from
the root registry; service, Browser Use, and Recording bindings come from their
respective lifecycle owners.

The epoch advances after a mutating request is dispatched, even when final effect is uncertain.

This conservative rule prevents later actions from assuming that pre-action state is still current.

External user or application changes may occur without an epoch update.

Epoch equality is necessary but not sufficient proof of freshness.

`retiring` suspends new and queued live work for the affected principal but
keeps the binding and epoch through the reconciliation grace period. Recovery
of the same root reactivates that binding without resetting its epoch. Work
already admitted may record a mutation that started and complete mandatory
cleanup. Final retirement removes the binding; when the final binding and
admitted work are gone, the scheduler removes the epoch entry. Cached
observations may remain readable, but their retired root or external lifecycle
is checked before any new epoch comparison can make them actionable.

### 18.7 Service generation

`service_instance_id` changes on process restart.

States from an older instance return `wrong_service_instance`.

The service does not try to reconstruct native state ownership after restart.

<a id="progressive-semantic-disclosure"></a>
## 19. Progressive semantic disclosure

### 19.1 Design rule

The public semantic API exposes operations with fixed meanings.

It does not ask the model to choose a representation size category.

Each operation has its own bounded result shape.

### 19.2 Search

`POST /accessibility/search`

```json
{
  "state_id": "state_...",
  "query": "Save",
  "roles": ["button", "menu_item"],
  "states": ["enabled"],
  "limit": 20,
  "cursor": null
}
```

Search operates on retained normalized state.

It does not re-read the operating system.

Default `limit` is 20.

Maximum `limit` is 200.

Results include reference, matched fields, role, relevant state, bounds when safe, ancestor context, and ranking reason.

The continuation cursor is bound to:

- `state_id`;
- normalized query;
- roles and states;
- ranking version;
- next result position.

Changing query semantics while reusing a cursor returns `continuation_mismatch`.

### 19.3 Expand

`POST /accessibility/expand`

```json
{
  "state_id": "state_...",
  "ref": "@e12",
  "depth": 2,
  "max_nodes": 100,
  "cursor": null,
  "refresh": false
}
```

Default `depth` is 1.

Maximum requested depth is bounded by retained state and the global depth limit.

Default `max_nodes` is 100.

Maximum returned nodes per call is 200.

With `refresh=false`, expand returns descendants already retained in the immutable state.

With `refresh=true`, the operation explicitly creates a new semantic state rooted at the referenced native element when the provider and look still support it.

It never mutates the original state.

### 19.4 Inspect

`POST /accessibility/inspect`

```json
{
  "state_id": "state_...",
  "ref": "@e12",
  "fields": ["name", "role", "value", "states", "actions", "bounds"]
}
```

Inspect returns safe retained fields for exactly one node.

If a requested field was not collected, the response marks it `not_collected`.

It does not silently perform a live native read.

A separate `refresh=true` option may create a successor state when a live read is explicitly desired.

Protected values are redacted regardless of requested fields.

### 19.5 Read text

`POST /accessibility/read-text`

```json
{
  "state_id": "state_...",
  "ref": "@e21",
  "offset": 0,
  "length": 4096,
  "source": "snapshot"
}
```

`source="snapshot"` reads immutable retained text.

`source="live"` requires an actionable native look and creates evidence associated with a new semantic state.

Long text is paged by Unicode scalar or UTF-8-safe character boundary, never in the middle of an encoded character.

The response includes `next_offset` and `complete`.

### 19.6 Wait

`POST /accessibility/wait`

```json
{
  "state_id": "state_...",
  "condition": {
    "type": "exists",
    "query": "Saved"
  },
  "timeout_ms": 10000,
  "poll_interval_ms": 250
}
```

Wait repeatedly creates or queries successor semantic observations for the same root.

It does not mutate the base state.

It stops on satisfied condition, root loss, provider invalidation, cancellation, or deadline.

The response includes the final successor `state_id` and condition evidence.

The agent skill or client owns wait policy: it selects the condition, timeout,
and recovery behavior and decides whether to retry, fail, or change evidence
lanes. The service owns only the bounded observation mechanism because it can
use provider events, route live reads to the owning worker, enforce polling
and authorization limits, and produce immutable evidence without an agent
round trip for every poll.

The service evaluates the base state before starting live observation. If the
condition is already satisfied, it returns immediately with the base as the
final state. Otherwise it pins the accepted base state for the request and
uses provider events where reliable or bounded polling as fallback. It does
not hold a read lease for the entire timeout: each live observation acquires a
short read lease and releases it before the next event or polling interval.
The service may lengthen a requested polling interval to enforce capacity but
never shortens it.

Wait is read-only and never advances a resource epoch. Each successor records
the epoch observed at its own capture boundary. The root identity and
generation remain fixed; replacement is reported rather than silently
followed. Cancellation and the absolute request deadline bound every native
call and no polling task survives the response.

Semantic wait and semantic verification share one predicate foundation so
their overlapping text, node-existence, and state predicates cannot acquire
different meanings. Phase 4 extends that foundation with verification-only
predicates and baseline semantics. Protected values remain redacted in both
evaluation paths and returned evidence. The wait endpoint never retries a
timed-out workflow, changes evidence lane, or dispatches an action.

### 19.7 Continuation constraints

A continuation request may change only pagination fields such as cursor position or requested page length.

It may not change state, target reference, query, filters, depth semantics, representation, or source.

A returned semantic page contains at most 200 nodes.

<a id="zoom-and-derived-visual-evidence"></a>
## 20. Zoom and derived visual evidence

### 20.1 Zoom request

`POST /screenshot/zoom`

```json
{
  "state_id": "state_...",
  "region": {
    "space": "capture_px",
    "x": 400,
    "y": 220,
    "width": 360,
    "height": 240
  },
  "output_width": 1080
}
```

The base state must use the visual lane.

The region must intersect the captured image.

The service clips only when `allow_clip=true`; otherwise an out-of-bounds region is rejected.

### 20.2 Derived state

Zoom creates a new visual state that references its base visual state.

It records:

```text
base_state_id
base_region_capture_px
derived_image_dimensions
derived_to_base_transform
base_to_desktop_transform
```

The pixels are derived from the immutable base image.

Zoom does not imply that the current desktop still matches those pixels.

### 20.3 Mapping a zoom point

A coordinate selected in zoom space is transformed:

```text
zoom point
-> base capture pixel
-> desktop pixel
```

The action reconciler checks both transforms and the current resource epoch.

Floating-point intermediate values are rounded once, at final desktop dispatch, using the platform adapter's declared rule.

### 20.4 Node crops

A crop around a semantic node requires the agent to supply both:

- a semantic state/reference; and
- a visual state for the same root.

The service verifies root identity and compatible geometry.

It returns a visual derived state.

It does not merge semantic and visual state identities.

<a id="action-transaction-contract"></a>
## 21. Action transaction contract

The corresponding public and internal schemas are defined in
[action transaction contracts](./contract.md#action-transaction-contracts).

### 21.1 Canonical endpoint

Add `POST /actions` as the common bounded transaction endpoint.

All new-service mouse, keyboard, and accessibility action routes are thin
one-action adapters over the same coordinator. The existing Computer Use
routes remain unchanged and are not adapters to this process.

Representative request:

```json
{
  "state_id": "state_...",
  "run_id": "workflow-step-3",
  "idempotency_key": "step-3-save-1",
  "deadline_ms": 15000,
  "actions": [
    {
      "action": "click",
      "target": {"ref": "@e4"},
      "button": "left",
      "count": 1,
      "confidence": 0.92,
      "expect": {
        "all": [
          {"type": "text", "value": "Saved", "source": "semantic"}
        ],
        "timeout_ms": 5000
      }
    }
  ]
}
```

### 21.2 Batch size

`actions` contains 1 through 20 actions.

The service rejects zero actions and more than 20 actions before dispatch.

Actions execute sequentially in list order.

The list is not a request for 20 parallel native workers.

Transaction-level validation is:

| Field | Default | Constraint |
|---|---|---|
| `run_id` | absent | 1–128 characters when present |
| `idempotency_key` | absent | 1–128 characters when present |
| `deadline_ms` | 30,000 ms | 100–120,000 ms |
| `actions` | none | 1–20 entries |

An explicit expectation timeout defaults to 10,000 ms and is clipped to the transaction's remaining deadline.

### 21.3 One base lane per transaction

`state_id` identifies one semantic or visual state.

All state-bound targets in the transaction must be valid in that lane.

A semantic-state batch may use semantic references, provider-native semantic actions, and browser-semantic actions.

A visual-state batch may use points, regions, zoom points, system pointer actions, and focused keyboard actions.

The service rejects a batch that tries to resolve a semantic reference from a visual state or a visual point from a semantic state.

The agent uses separate transactions when it changes lanes.

### 21.4 Expectation placement

The request supports either:

- an `expect` object on any individual action; or
- one top-level `expect` for the result of the complete batch.

It may not contain both per-action expectations and a top-level expectation.

Per-action expectations are optional.

There is no requirement that every action have one expectation.

When per-action expectations are used, each expectation verifies its own action boundary.

When a top-level expectation is used, it verifies the combined state after all actions are dispatched.

### 21.5 Confidence placement

Each action may include `confidence` from 0.0 through 1.0.

It represents the model's confidence in its grounding or action selection.

It is not service-measured probability.

It does not authorize a risky action.

It does not override state, policy, target, or lane validation.

When supplied confidence is below the configured threshold, default `0.7`, automatic verification is enabled for that action.

When confidence is omitted, confidence-triggered verification is not inferred.

An explicit expectation always enables verification regardless of confidence.

### 21.6 Admission atomicity

The service validates the complete transaction before the first action:

- schema and batch size;
- state ownership and lane;
- root and service generation;
- resource epoch policy;
- all targets and coordinate spaces;
- action capabilities;
- lane/action compatibility;
- expectation placement;
- confidence ranges;
- deadline feasibility;
- idempotency key consistency.

Admission is atomic.

Execution is not rolled back after a native side effect.

### 21.7 Partial commitment

The response reports the last action boundary reached.

If action 3 fails after actions 1 and 2 were dispatched, the service does not claim the batch was atomic.

It returns results for actions 1 and 2, the failure for action 3, and `not_run` for remaining actions.

<a id="target-schema"></a>
## 22. Target schema

### 22.1 Semantic reference target

```json
{
  "ref": "@e4"
}
```

Valid only with a semantic base state.

The reconciler resolves the reference against the state-owned reference table.

### 22.2 Visual point target

```json
{
  "point": {
    "space": "capture_px",
    "x": 812,
    "y": 446
  }
}
```

Valid spaces are:

- `capture_px` for base screenshot pixels;
- `model_px` when the state records a model-image resize;
- `desktop_px` for explicit virtual-desktop pixels;
- `display_px` when a display root makes the display identity unambiguous.

### 22.3 Region target

```json
{
  "region": {
    "space": "capture_px",
    "x": 700,
    "y": 400,
    "width": 180,
    "height": 60,
    "anchor": "center"
  }
}
```

Positive width and height are required.

The action uses the declared anchor or an action-specific point within the region.

Region targets provide the new service's bounded-area targeting without a
separate bounding-box conversion route.

### 22.4 Zoom target

```json
{
  "zoom_point": {
    "zoom_state_id": "state_zoom_...",
    "x": 520,
    "y": 310
  }
}
```

The zoom state must descend from the transaction's base visual state.

The reconciler applies the recorded derived-to-base transform.

### 22.5 Focus target

Keyboard actions may use:

```json
{
  "focused": true
}
```

This target means the operating-system control currently focused within the visual state's root at dispatch time.

It is valid only for visual keyboard actions.

The reconciler verifies that the root is active and that focus has not moved to another root.

The service does not activate the root implicitly.

It is not equivalent to an unscoped global target.

### 22.6 Root target

Root-scoped browser actions may use:

```json
{
  "root": true
}
```

The root comes from the base state.

<a id="action-union"></a>
## 23. Action union

### 23.1 Generic click

```json
{
  "action": "click",
  "target": {"ref": "@e4"},
  "button": "left",
  "count": 1,
  "interval_ms": 100
}
```

`button` defaults to `left`.

Allowed buttons are `left`, `right`, and `middle` where supported.

`count` defaults to 1 and accepts 1, 2, or 3.

Triple-click is `count=3`; it is not a separate route.

The action is target-bearing.

The service grounds the target and dispatches the clicks within one coordinator operation.

With a semantic state and reference, `click` invokes an advertised provider action and never uses coordinates.

With a visual state and point, region, or zoom-point target, `click` moves the real system pointer to the resolved desktop point and emits system button input.

For a semantic click, `button="left"` maps to the provider's normal press/invoke action.

Semantic right-click is accepted only when the element advertises a show-menu/context action; semantic middle-click is unsupported.

### 23.2 Move pointer

```json
{
  "action": "move_pointer",
  "target": {"point": {"space": "capture_px", "x": 812, "y": 446}},
  "duration_ms": 200
}
```

This action is valid only with a visual state and moves the real system pointer.

### 23.3 Mouse down and up

```json
{
  "action": "mouse_down",
  "target": {"point": {"space": "capture_px", "x": 812, "y": 446}},
  "button": "left"
}
```

Low-level down/up actions are advanced operations.

Prefer paired click or drag operations.

`mouse_down` is visual-only and requires a visual point, region, or zoom-point target.

`mouse_up` is visual-only and may release only a button held by the same transaction execution owner.

Button ownership cannot cross the transaction boundary.

The reconciler enforces a per-button prefix balance: every `mouse_up` requires
an earlier unmatched same-button `mouse_down`, so no action prefix can contain
an orphan release. Admission also requires every remaining `mouse_down` to have
a later same-button `mouse_up` before the batch ends. The coordinator
nevertheless owns a runtime held-button ledger and must release a button when
execution stops before the planned `mouse_up`.

### 23.4 Drag

```json
{
  "action": "drag",
  "from": {"region": {"space": "capture_px", "x": 100, "y": 100, "width": 40, "height": 40}},
  "to": {"point": {"space": "capture_px", "x": 500, "y": 500}},
  "button": "left",
  "duration_ms": 800,
  "steps": 20
}
```

`button` defaults to `left`.

Both endpoints are resolved before mouse-down.

The complete press, motion, and release sequence holds the physical-input lock.

If failure occurs after mouse-down, cleanup attempts mouse-up and reports cleanup evidence separately.

### 23.5 Scroll

Directional form:

```json
{
  "action": "scroll",
  "target": {"ref": "@e8"},
  "direction": "down",
  "amount": 3
}
```

Delta form:

```json
{
  "action": "scroll_delta",
  "target": {"point": {"space": "capture_px", "x": 700, "y": 400}},
  "delta_x": 0,
  "delta_y": -720
}
```

Directional `amount` is positive. For a semantic target, it is the number of
provider-confirmed semantic scroll steps to execute, not pixels, a percentage,
wheel detents, or a platform-independent physical distance.

Direction carries sign.

With a semantic state and reference, directional `scroll` requires a
provider-confirmed semantic scroll operation and emits no wheel event. The
provider defines and reports its concrete semantic step unit and reports both
the requested and completed step counts. If a multi-step operation fails after
some steps, its safe typed failure details report the completed count when the
provider can determine it; the operation is never replayed automatically.

With a visual state, `scroll` and `scroll_delta` require a point, region, or zoom-point target and emit system wheel events at the state-resolved desktop point.

The adapter reports whether the executed unit is semantic increments, wheel
detents, lines, or pixels. Windows UIA defines one semantic step as one
`ScrollPattern.Scroll` call using `LargeIncrement` or `LargeDecrement` on the
requested axis.

### 23.6 Type text

```json
{
  "action": "type_text",
  "target": {"ref": "@e9"},
  "text": "hello",
  "interval_ms": 0,
  "replace": false
}
```

With a semantic state, `type_text` requires a semantic reference and eventually
uses a provider-native append-text operation. The Phase 1 semantic worker
contract does not expose that operation and cannot safely reinterpret
`replace=false` as replacement, so Phase 1 returns `unsupported_capability`.
Clients that intend replacement use the explicit semantic `set_text` action.
P2-05 owns the append operation, capability-gated provider translations, and
the exact semantic `type_text` append/replace and interval rules.

With a visual state, `type_text` requires `target={"focused":true}` and uses the platform system-keyboard adapter.

The visual route rejects the action when the visual state's root is not the active root at dispatch time.

The raw text must not appear in ordinary logs, traces, or action maps.

### 23.7 Key press and hotkey

```json
{
  "action": "key_press",
  "target": {"focused": true},
  "key": "ENTER",
  "presses": 1,
  "interval_ms": 0
}
```

```json
{
  "action": "hotkey",
  "target": {"focused": true},
  "keys": ["CTRL", "SHIFT", "S"]
}
```

`key_press` and `hotkey` are visual keyboard actions and require a visual state plus `target={"focused":true}`.

Keys are normalized through the vocabulary returned by `/debug/validKeys`.

Hotkey presses modifiers in order and releases them in reverse order.

Cleanup releases any modifier still held after an exception.

### 23.8 Hold

```json
{
  "action": "hold_key",
  "target": {"focused": true},
  "key": "SHIFT",
  "duration_ms": 500
}
```

`hold_key` is a visual keyboard action with the same focus precondition.

Paired hold is preferred to separate cross-request key-down and key-up.

The action coordinator owns the complete hold interval.

### 23.9 Semantic actions

Semantic states may support:

- `press`;
- `focus`;
- `set_value`;
- `set_text`;
- `increment`;
- `decrement`;
- `select`;
- `expand`;
- `collapse`;
- `invoke`;
- provider-confirmed semantic scrolling.

The requested action must appear in the element's provider capability set or a platform adapter's safe mapping.

Semantic action never falls back to coordinates silently.

### 23.10 Fixed-duration delay is orchestration, not an action

The canonical action union contains no fixed-duration `wait` or `sleep`
action. A delay establishes no UI fact, can unnecessarily retain transaction
resources, and does not refresh targets for later actions in the batch.

Agent skills or client orchestration may delay between requests when a
workflow genuinely requires timing. Reliable UI synchronization uses
`POST /accessibility/wait`, consumes its returned successor state, and starts
the next action transaction from that state. Timing required inside one native
gesture or key sequence is an implementation detail of that adapter operation,
not a general action.

<a id="reconciler"></a>
## 24. Reconciler

See the [architectural reconciliation flow](./services-architecture.md#reconciliation-verification-and-outcomes)
and the [coordinator and reconciler internal contracts](./contract.md#coordinator-and-reconciler-internal-contracts)
for component placement and implementation schemas.

### 24.1 Responsibility

The reconciler converts a model request into a validated, state-bound execution plan.

It does not decide what the model intended beyond the explicit schema.

It does not select semantic versus visual lane.

It does not silently replace targets.

### 24.2 Reconciliation phases

For a transaction, the reconciler performs:

```text
request
-> authenticate and normalize
-> hydrate immutable state
-> validate lane and ownership
-> validate root and generations
-> read one fresh selected-lane planning snapshot
-> compare resource epoch
-> resolve targets and transforms
-> validate lane/action capability
-> build resource-lock and input-precondition plan
-> return the complete immutable plan
```

After an accepted plan, the coordinator performs the stateful work:

```text
accepted plan
-> retain the exact base state in its lane store
-> register verification jobs
-> acquire scheduler leases
-> establish verification baseline
-> dispatch actions in order
-> collect dispatch evidence
-> capture successor state
-> join verification
-> stabilize semantic references or visual lineage
-> compute diff
-> release retention/leases/input ownership
-> return outcome
```

### 24.3 State hydration

Hydration loads the immutable state header and lane payload.

It verifies:

- state exists and is not evicted;
- bearer principal owns it;
- service instance matches;
- root ID and generation still resolve;
- lane supports every target type;
- required native look is owned by a healthy matching worker generation.

P1-08 reads the selected lane's worker or adapter planning snapshot once per
reconciliation and uses it consistently for the complete batch. Production
wiring refreshes that snapshot for every reconciliation so worker restarts,
adapter capability changes, and key-vocabulary changes cannot remain hidden in
a constructor-time value.

Hydration does not pin retention. An accepted plan is therefore only an
admission snapshot. Before P1-09 requests a scheduler lease, it must establish
a retention hold for the plan's exact base state in the lane-selected store. A
hold failure stops execution before side effects. The hold prevents physical
eviction during execution, while scheduler acquisition still repeats resource
authorization and epoch equality and adapter dispatch still repeats its live
worker/preflight checks.

### 24.4 Epoch validation

Default action policy requires `state.resource_epoch == current.resource_epoch`.

If they differ, the action returns `state_stale` before dispatch.

An advanced explicitly authorized action may permit a bounded epoch gap only for operations whose target can be safely re-resolved.

Coordinate actions never use epoch-gap relaxation after known geometry mutation.

### 24.5 Semantic grounding

Semantic grounding resolves `@e` through the state reference table.

It verifies node identity, root identity, provider, enabled/visible state,
declared action support, and native-look ownership. Phase 1 action grounding
requires both `enabled` and `visible` to be explicitly true; false or unknown
values reject the complete batch as `invalid_target`.

If live re-resolution finds zero matches, return `target_gone`.

If it finds multiple indistinguishable matches, return `target_ambiguous`.

The service must not choose the first ambiguous match.

### 24.6 Visual grounding

Visual grounding:

1. identifies the declared coordinate space;
2. loads the recorded transform;
3. maps to base capture pixels;
4. checks base image bounds;
5. maps to desktop pixels;
6. checks root/display clipping policy;
7. checks current geometry and resource epoch;
8. rounds once for native dispatch;
9. records source and final coordinates.

The response reports both the model-space point and dispatched desktop point.

### 24.7 Visual input preconditions

Visual pointer actions use global system input and therefore operate on the currently rendered desktop.

Before pointer dispatch, the reconciler verifies:

- the visual state still passes the resource-epoch policy;
- the root still exists and is not minimized;
- the root's current bounds match the captured geometry within the configured tolerance;
- the resolved desktop point remains inside the intended root or display;
- when the state was captured from a window, an operating-system hit test at
  that point resolves to the intended root and no unrelated surface occludes
  the target point.

Failure returns `visual_target_stale`, `visual_target_occluded`, or `visual_geometry_changed` before input.

The service does not activate, raise, move, or resize a root to make a visual target reachable.

Visual keyboard actions require `target={"focused":true}`.

Before key dispatch, the reconciler verifies that the visual state's root is the active root and that the current focus belongs to that root.

Failure returns `visual_focus_precondition_failed` without emitting keys.

### 24.8 Reconciliation versus verification

Reconciliation answers: “Is this request valid and grounded enough to dispatch?”

Verification answers: “What evidence shows the requested or expected effect occurred?”

A reconciled action can still fail verification.

A rejected action is never passed to the verifier as though it ran.

<a id="execution-routes"></a>
## 25. Execution routes

### 25.1 Semantic route

The semantic route requires a semantic base state.

Targets are state-scoped references or the state root.

The route resolves the reference through the retained semantic state and invokes only an advertised AX, UIA, AT-SPI, or browser-semantic operation.

It does not synthesize pointer coordinates or system keyboard input.

It does not fall back to the visual route.

The result names the exact provider path, such as `ax_press`, `uia_invoke`, `atspi_action`, `uia_value`, or `browser_dom_action`.

### 25.2 Visual pointer route

The visual pointer route requires a visual base state and a point, region, or zoom-point target.

The reconciler converts the target through the visual state's stored transforms
and validates current geometry plus window hit identity and occlusion when the
root is a window.

The route then acquires the desktop physical-input lock, repeats the required
geometry and window-only hit-test checks, moves the real system pointer, emits
the requested button or wheel events, and releases the lock after paired cleanup.

The result records source coordinates, resolved capture coordinates, final desktop coordinates, platform adapter, and whether the native call began and returned.

### 25.3 Visual keyboard route

The visual keyboard route requires a visual base state and `target={"focused":true}`.

The reconciler confirms that the state root owns current focus.

The route acquires the desktop physical-input lock, repeats the focus-owner check, and emits system keyboard events through the selected platform adapter.

It never infers a semantic text field from pixels.

### 25.4 Browser semantic route

A semantic `browser_page` state dispatches through the existing Browser Use session and exact target that created the state.

Browser DOM/CDP actions remain semantic-route operations even though their provider is not an operating-system accessibility API.

### 25.5 Lane/action matrix

| Action class | Semantic state | Visual state |
|---|---:|---:|
| Provider press/invoke | yes | no |
| Provider set text/value | yes | no |
| Provider select/expand/collapse | yes | no |
| Point/region click | no | yes |
| Move real system pointer | no | yes |
| Drag by coordinates | no | yes |
| Provider semantic scroll | yes | no |
| Point/region wheel scroll | no | yes |
| Focused system typing | no | yes |
| Focused system key press/hotkey/hold | no | yes |
| Browser DOM action | semantic browser state only | no |

<a id="resource-scheduler-and-concurrency"></a>
## 26. Resource scheduler and concurrency

See [scheduling and input arbitration](./services-architecture.md#scheduling-and-input-arbitration)
for component ownership and
[resource scheduler and physical-input contracts](./contract.md#resource-scheduler-and-physical-input-contracts)
for lease, epoch, and lock schemas.

### 26.1 Resource keys

Canonical keys include:

```text
desktop:{desktop_identity}
display:{display_identity}
process:{provider}:{pid}:{process_generation}
window:{provider}:{native_window_identity}:{root_generation}
browser:{browser_session_id}:{target_id}
clipboard:{desktop_identity}
recording:{recording_id}
```

The scheduler accepts a canonical key only after an authoritative owner
registers a lifecycle binding for it. A key may have multiple principal-scoped
bindings when several principals refer to the same physical scheduling domain;
they share ordering and epoch state. Suspending or retiring one binding removes
only that principal's admission authority.

The table of resource entries and lifecycle bindings is bounded. Suspended
grace-period bindings continue to count toward that bound. Capacity
exhaustion fails closed; the scheduler never evicts a live epoch or silently
resets it. A retired entry is removed only after its last binding, queued work,
active lease, and physical-input ownership have drained.

### 26.2 Read/write classification

Semantic observation is normally a resource read.

Visual capture is normally a desktop or root read.

Input, semantic mutation, window lifecycle, clipboard write, and browser mutation are resource writes.

An operation may acquire more than one key.

Keys are acquired in deterministic lexical order to prevent deadlock.

### 26.3 Physical-input lock

All visual pointer and keyboard paths share one lock for a desktop identity.

This includes every new-service route that can emit system pointer or keyboard
input. It does not coordinate with the existing Computer Use process, so both
services cannot safely control one desktop concurrently.

A waiter for this lock shares the scheduler's bounded global, owner, and
resource pending accounting with lease waiters. Each lease may have only one
pending or active physical-input token.

A target-bearing visual click holds the lock across final hit testing, pointer movement, click dispatch, and immediate cleanup.

A drag holds it across move-to-start, down, every motion step, and up.

### 26.4 Root ordering

Actions against one root execute in admitted order unless an explicitly read-only operation can safely overlap.

Worker-pool capacity does not allow two writes against the same root to bypass this ordering.

### 26.5 Parallel work

The scheduler may allow:

- cached searches over different states;
- semantic observations of independent windows on different worker slots;
- visual encoding while an independent semantic cache query runs;
- recording writer work outside the input lock;
- Browser Use work on an independent target when Browser Use permits it.

It serializes:

- all system pointer and keyboard input on one desktop;
- writes to one native window resource;
- a window close with any action on that window;
- clipboard writes and dependent paste sequences;
- cleanup against held input owned by the same internal owner.

### 26.6 Fairness

Fairness is keyed by authenticated principal and optional `run_id`.

No owner may indefinitely monopolize the desktop write queue.

Queue admission is bounded by per-owner count, global count, and deadline.
Those bounds include physical-input waiters as live scheduler work.

### 26.7 Cancellation

A queued request can be cancelled without side effects.

After native dispatch begins, cancellation stops future batch actions but does not claim the current action was undone.

Required release cleanup still runs under a bounded cleanup deadline.

<a id="verifier"></a>
## 27. Verifier

### 27.1 Trigger rules

The verifier runs when either condition is true:

1. the model supplies an explicit `expect`; or
2. the model supplies action `confidence` below the configured threshold.

The default threshold is `0.7`.

The threshold is service configuration.

The request may report confidence but may not lower or disable the configured threshold.

Provider-required dispatch readback and safety checks run independently of this trigger.

### 27.2 Per-action and batch verification

Per-action `expect` creates a verification boundary for that action.

Top-level `expect` creates one verification boundary after the complete batch.

Mixing the two forms is rejected.

Low-confidence verification is action-scoped even when the batch has no explicit expectation.

If a top-level expectation is present and one action is below threshold, the transaction runs both:

- low-confidence action verification at that action boundary; and
- the explicit batch expectation after the last action.

These are separate result records.

### 27.3 Asynchronous but joined

Verification is asynchronous relative to native dispatch, not detached from the transaction.

A verifier job is an in-process supervised task owned by the action transaction.

It is not an arbitrary model subprocess and it cannot dispatch the requested action itself.

When it needs semantic evidence, it submits a normal scheduler-governed observation request to the AX pool.

When it needs visual evidence, it submits a normal scheduler-governed capture request to the screenshot adapter.

When it needs browser evidence, it calls the existing authorized Browser Use adapter.

The verifier owns a child cancellation scope and an absolute deadline no later than the transaction deadline.

For each triggered boundary:

1. create a verifier job before dispatch;
2. capture or identify baseline evidence;
3. arm provider events or polling before the mutation where possible;
4. dispatch the action while the verifier watches;
5. collect provider readback and successor observations;
6. evaluate the condition or automatic evidence rule;
7. join the verifier job before crossing a dependent boundary;
8. attach its evidence to the action response.

An action-scoped job is joined before the next action that depends on its result.

The service may allow clearly independent successor-observation preparation
to overlap, but it must preserve list order and deadline.

A batch-scoped job is joined after the final action.

No verifier task continues after the transaction response.

### 27.4 Explicit expectation schema

```json
{
  "all": [
    {
      "type": "text",
      "value": "Saved",
      "match": "contains",
      "source": "semantic"
    },
    {
      "type": "state",
      "ref": "@e4",
      "name": "enabled",
      "equals": false,
      "source": "semantic"
    }
  ],
  "timeout_ms": 5000,
  "poll_interval_ms": 250
}
```

The outer condition uses exactly one of `all` or `any`.

Supported semantic conditions include:

- text present or absent;
- role present;
- node exists or is gone;
- state equals value;
- value equals or contains value;
- focus or selection changed;
- window/root exists or is gone.

Supported visual conditions include:

- region changed beyond a declared metric threshold;
- pixel template present or absent when the configured verifier supports it;
- target region remained stable for a duration.

Supported browser conditions include URL, DOM existence, DOM text, attribute, and page-load state through the existing Browser Use session.

### 27.5 Lane choice during verification

An explicit condition declares `source`.

This is the agent's decision about evidence lane.

When source matches the base lane, the verifier creates successor evidence in that lane.

When the explicit expectation requests another lane, the verifier creates a separate observation in that lane and returns its distinct `state_id`.

It does not merge the observations.

Confidence-triggered automatic verification stays in the action's base lane.

The service does not select a second lane merely because another lane is available.

### 27.6 Automatic low-confidence verification

Low-confidence verification has no model-authored postcondition.

It evaluates generic evidence appropriate to the action and base lane:

- target still resolved before dispatch;
- requested native path accepted the operation;
- provider readback did not contradict dispatch;
- relevant successor state was captured;
- expected class of local change was observable when the action class defines one;
- root and target identity remained coherent.

Generic evidence cannot prove arbitrary task intent.

For example, a screenshot change after clicking proves change, not that a file was saved correctly.

The result therefore distinguishes `verified_execution` from `verified_expectation`.

### 27.7 Baseline and preexisting conditions

The verifier evaluates explicit conditions against baseline before dispatch when possible.

If the condition was already true and `allow_preexisting` is false, result is `preexisting` rather than evidence caused by the action.

If `allow_preexisting` is true, the condition may satisfy verification but the result still records that it preceded dispatch.

For `gone` expectations, baseline existence is important evidence.

### 27.8 Verification statuses

Canonical statuses are:

| Status | Meaning |
|---|---|
| `not_requested` | No explicit expectation and no below-threshold confidence |
| `running` | Internal only; never final in a completed response |
| `verified_expectation` | Explicit expected condition satisfied after dispatch |
| `verified_execution` | Generic low-confidence execution evidence satisfied |
| `preexisting` | Explicit condition was true before dispatch |
| `failed` | Evidence contradicts or times out against the requested expectation |
| `inconclusive` | Evidence could not distinguish success from failure |
| `cancelled` | Transaction cancelled before verification could complete |

### 27.9 Timeout behavior

Verification timeout is bounded by the transaction deadline.

If an expectation timeout exceeds remaining transaction time, the effective timeout is shortened and reported.

An inconclusive non-idempotent action is never replayed automatically.

<a id="outcome-and-response-model"></a>
## 28. Outcome and response model

### 28.1 Separate facts

For every action, report:

```text
admitted
grounded
dispatched
execution_path
dispatch_status
verification_status
effect_evidence
cleanup_status
successor_state_id
```

No single `success=true` may collapse those facts.

### 28.2 Dispatch statuses

| Status | Meaning |
|---|---|
| `dispatched` | Adapter/provider returned affirmative native-call acceptance evidence |
| `not_dispatched` | Adapter/provider rejected the call or definitively did not start it |
| `unknown` | Dispatch may have occurred but evidence is incomplete |
| `refused` | Policy, capability, state, or lane contract prohibited dispatch |
| `failed` | Service or adapter failed before affirmative dispatch evidence |
| `not_run` | Earlier batch boundary stopped execution |

### 28.3 Representative response

```json
{
  "ok": true,
  "request_id": "req_...",
  "data": {
    "transaction_id": "txn_...",
    "base_state_id": "state_...",
    "lane": "semantic",
    "resource_epoch_before": 19,
    "resource_epoch_after": 20,
    "results": [
      {
        "index": 0,
        "action": "click",
        "grounded": true,
        "dispatched": true,
        "execution": {
          "lane": "semantic",
          "path": "uia_invoke",
          "status": "dispatched",
          "native_call_started": true,
          "native_call_returned": true,
          "provider_accepted": true,
          "system_pointer_moved": false
        },
        "verification": {
          "trigger": "explicit_expect",
          "status": "verified_expectation",
          "baseline_state_id": "state_...",
          "evidence_state_ids": ["state_..."]
        },
        "cleanup": {"status": "not_needed"},
        "successor_state_id": "state_..."
      }
    ],
    "stopped_after": 0
  },
  "warnings": []
}
```

### 28.4 Top-level HTTP success

HTTP 200 means the service produced a valid transaction result.

It does not mean every action was dispatched or verified.

Authentication, schema, missing state, and admission errors use appropriate non-2xx statuses.

<a id="successor-observations-and-diffs"></a>
## 29. Successor observations and diffs

### 29.1 Successor creation

After a mutating action or batch, the coordinator creates a successor observation in the same lane when policy, deadline, and capability allow it.

Semantic base state produces a semantic successor.

Visual base state produces a visual successor.

The service does not automatically add the other lane.

### 29.2 Successor timing

The successor capture starts after dispatch and may overlap verifier polling.

Its timestamp is reported.

The service does not claim that the successor is the exact instant of native dispatch.

### 29.3 Semantic stabilization and diff

Semantic successor processing:

1. collect and normalize the successor tree;
2. match nodes against the base state using provider identity and structural evidence;
3. preserve reference labels only for unambiguous matches;
4. assign new references to new or ambiguous nodes;
5. record added, removed, changed, moved, focused, selected, and value-changed nodes;
6. include necessary ancestor context.

### 29.4 Visual successor metadata

Visual successor processing records:

- new screenshot state;
- compatible geometry or geometry change;
- optional changed-region summary;
- real system cursor position and inclusion;
- relation to base visual state.

A changed-region summary is evidence, not semantic interpretation.

### 29.5 Unreliable semantic diffs

When node identity confidence is insufficient, the service returns a new folded semantic outline instead of a misleading fine-grained diff.

It records `diff_status="unreliable"` and the reason.

The word “full” is not a public mode; the response shape is selected by the operation's correctness rules.

<a id="idempotency-and-retry-safety"></a>
## 30. Idempotency and retry safety

### 30.1 Key binding

`idempotency_key` is optional for reads and strongly recommended for mutations.

The server binds it to:

- authenticated principal;
- route;
- canonical request hash;
- service instance.

Reusing the key with a different request returns `idempotency_conflict`.

### 30.2 In-flight duplicates

A duplicate received while the original is running joins the original result when possible.

It does not dispatch a second transaction.

If the active owner reaches its expiry without publishing, the record is
fenced as an uncertainty result and retained as a tombstone for one further
idempotency TTL. A late owner cannot replace that result.

### 30.3 Completed duplicates

A completed duplicate returns the stored coordinator result with the same
transaction, action, cleanup, epoch, warning, and successor fields, and marks
it `replayed_result=true`.

The result replay is not a native action replay.

### 30.4 Unknown outcomes

If the original result is `unknown`, a duplicate returns the same unknown outcome.

The service must not assume the action failed and dispatch again.

An idempotent mutation is admitted only when the configured serialized-result
ceiling can retain the full 64 MiB contract result bound. A lower deployment
ceiling produces a typed failure before reconciliation or native dispatch.

### 30.5 Retry classes

| Failure | Automatic native retry |
|---|---:|
| Rejected before dispatch | safe after caller corrects request |
| Queue timeout before dispatch | safe with same idempotency key |
| Read-only cached lookup failure | safe when retryable |
| Native observation failure | safe if no mutation occurred |
| Visual click transport lost after dispatch began | no |
| Semantic invoke worker timeout after call began | no |
| Browser mutation response lost | no without Browser Use idempotency proof |

<a id="input-ownership-and-cleanup"></a>
## 31. Input ownership and cleanup

### 31.1 Paired operations

The preferred API pairs press and release inside click, drag, hotkey, and hold actions.

Paired operations minimize cross-request state.

### 31.2 No cross-request held input

The new service does not expose standalone `/keyboard/keyDown`,
`/keyboard/keyUp`, `/mouse/mouseDown`, or `/mouse/mouseUp` operations. Actions
that hold input pair press and release within one transaction and report
cleanup separately from dispatch.

### 31.3 Cleanup ordering

On cleanup:

1. stop admitting new actions for the internal owner;
2. cancel queued work;
3. release mouse buttons;
4. release non-modifier keys;
5. release modifier keys in reverse acquisition order;
6. finalize transaction records;
7. emit redacted audit events.

### 31.4 Cleanup uncertainty

If the desktop disappears or adapter cannot confirm release, return `cleanup_unknown` and expose it in readiness/diagnostics until the service can prove a clean input state or restarts.

<a id="clipboard"></a>
## 32. Clipboard

### 32.1 Read

Add `POST /clipboard/read` with dedicated read scope.

The response includes media type, length, and content only when policy permits.

Clipboard contents are sensitive and excluded from ordinary logs and traces.

### 32.2 Write

Add `POST /clipboard/write` with dedicated write scope.

The request declares content type and content.

The clipboard resource epoch advances after dispatch.

### 32.3 Paste transactions

A clipboard-write-and-paste operation acquires the clipboard and desktop/root resources in deterministic order.

It records that clipboard mutation and input dispatch are separate side effects.

The service does not automatically restore prior clipboard contents unless an explicitly designed transactional clipboard operation guarantees and verifies restoration.

### 32.4 Privacy

Action maps record content length and a salted diagnostic digest only when required.

They do not record raw clipboard contents.

<a id="browser-use-integration"></a>
## 33. Browser Use integration

### 33.1 Existing browser sessions remain unchanged

The new service does not change Browser Use session creation, session
identifiers, TTL, profile ownership, tab ownership, or cleanup.

It does not introduce a Computer Use wrapper session.

It does not require callers to relink existing browser sessions.

### 33.2 Browser-page root

When the caller wants a browser page represented as a root, it supplies the existing authorized:

```text
browser_session_id
target_id
```

The Computer Interaction service asks Browser Use to describe that exact target.

The resulting `browser_page` root records both identifiers and Browser Use target generation.

### 33.3 Ownership boundary

Browser Use owns:

- browser process and profile;
- browser session lifecycle;
- CDP connection;
- tab and target identity;
- DOM collection and browser-native actions.

Computer Interaction owns:

- root representation used in a computer transaction;
- resource scheduling with native desktop work when required;
- lane-specific computer observation state;
- common result, verification, and audit envelope.

### 33.4 Browser observation lanes

A browser semantic observation delegates DOM/ARIA collection to Browser Use and stores a semantic state.

A browser visual observation captures browser-page pixels through the existing available path and stores a distinct visual state.

The service does not merge them.

### 33.5 Browser actions

Semantic browser references resolve through the exact Browser Use session and target that created the state.

A target ID change, page replacement, or Browser Use session expiration invalidates live actionability.

Browser action results still distinguish protocol acceptance, page evidence, and expectation verification.

### 33.6 JavaScript

Browser JavaScript requires `computer.browser.javascript` and Browser Use authorization.

The request must name the existing browser session and exact target.

The operation has its own deadline and bounded serialized result.

It advances the browser resource epoch after mutation-capable evaluation.

It never runs under the general semantic-observe scope.

<a id="recording-integration"></a>
## 34. Recording integration

### 34.1 Existing recording lifecycle

Use the established recording-manager and stream-writer subprocess topology
inside the new service without modifying the existing Computer Use recording
runtime.

Expose `recording_id` lifecycle operations with the new service's authorization
and correlation contracts.

Do not require a Computer Use session.

### 34.2 Recording ownership

Each recording is bound to the authenticated principal that starts it.

Optional `run_id` correlates it with an agent workflow.

One principal cannot stop or download another principal's recording unless policy grants administrative access.

### 34.3 Cursor behavior

Recordings preserve the current real system cursor inclusion behavior configured by the recording implementation.

No synthetic cursor stream is added.

### 34.4 Action map

The recording action map may include:

- request and transaction IDs;
- action index and normalized action name;
- redacted target identity;
- base and successor state IDs;
- dispatch timestamp;
- lane and execution path;
- dispatch and verification status;
- confidence value when supplied;
- expectation type without sensitive expected text where policy requires redaction;
- media-time mapping.

### 34.5 Artifact isolation

- Every recording uses a unique directory.
- Stream writers receive only that directory and recording ID.
- Download ZIP creation uses a unique temporary output.
- Stop/finalize is idempotent.
- Partial artifacts have explicit status.
- TTL cleanup cannot delete a recording while authorized download is streaming.

### 34.6 Process cleanup

On service shutdown, the lifespan handler asks managers to finalize, waits a bounded interval, and terminates orphaned writer processes if required.

The result records whether the artifact is complete, partial, or unavailable.

<a id="platform-adapter-contract"></a>
## 35. Platform adapter contract

### 35.1 Required methods

Each platform adapter declares support for:

```text
capture_visual
get_screen_geometry
get_system_cursor_position
enumerate_roots
preflight_visual
observe_semantic
resolve_semantic_target
dispatch_semantic
dispatch_visual_pointer
dispatch_visual_keyboard
read_dispatch_evidence
release_held_input
manage_window
```

Unsupported methods return capability errors, not fabricated success.
`preflight_visual` reports bounded current-root, point hit-test/occlusion, or
focus-owner facts for interpretation by the common visual pipeline. Adapters
advertise each supported check explicitly and never activate a root to make a
precondition pass.

### 35.2 Adapter result

Every dispatch adapter returns these common fields:

```text
path_name
call_started
call_returned
provider_accepted
provider_readback
native_error_category
cleanup_status
```

Semantic results additionally record the provider operation and state-scoped target identity. They never contain synthesized coordinates.

Visual-pointer results additionally record source coordinates, transformed capture coordinates, final desktop coordinates, emitted event sequence, and `system_pointer_moved`.

Visual-keyboard results additionally record the normalized key sequence, focus-owner precheck result, number of events emitted, and release-cleanup result. Typed text is represented by length and redacted digest only where audit policy permits it.

Raw native handles and sensitive values remain internal.

### 35.3 Linux

Semantic observation and semantic actions use AT-SPI over the interactive desktop D-Bus session.

On X11, visual pointer actions use XTest motion/button events and visual keyboard actions use XTest key events.

Pointer motion updates the X server's real pointer position. The adapter flushes the display connection after each complete event sequence and reports native submission separately from verifier evidence.

The service must preserve the correct `DISPLAY`, `XAUTHORITY`, and D-Bus environment.

It must not silently assume `:1` when the interactive session is known.

Wayland visual input requires an explicitly supported compositor or portal backend; otherwise the corresponding visual action capability is absent.

### 35.4 Windows

Semantic observation and semantic actions use standard UIA properties and the
explicitly mapped UIA patterns. Phase 1 does not query or dispatch the UIA
LegacyIAccessible pattern, call its default action, expose a legacy capability,
or provide a configuration switch that enables those paths. A control that
exposes only LegacyIAccessible may contribute safe observation metadata but does
not gain semantic mutation authority.

UIA Core may internally proxy an older control into standard UIA properties or
one of the explicitly approved standard patterns; the service does not inspect
or control that operating-system implementation detail. Any future direct
LegacyIAccessible support requires a separately frozen opt-in configuration,
authorization policy, capability declaration, bounded readback rules, causal
outcome mapping, and conformance evidence. It is unsupported until all of those
are defined.

Per-monitor DPI awareness must be established before geometry collection.

Visual pointer and keyboard actions submit one ordered `INPUT[]` batch through `SendInput` when the complete action can be represented atomically at that API boundary.

Absolute pointer coordinates use the complete virtual desktop and `MOUSEEVENTF_ABSOLUTE | MOUSEEVENTF_VIRTUALDESK`; normalization uses the inclusive 0–65,535 range and guards zero-width or zero-height geometry before division.

Unicode text uses `KEYEVENTF_UNICODE` pairs where supported. Named keys use the normalized key vocabulary and explicit down/up records.

No `PostMessage`, window-message, or control-message input path is part of the
new service.

The AX pool must record COM apartment and worker ownership where native objects require it.

Native UIA objects must not cross worker-process boundaries.

### 35.5 macOS

Semantic observation uses the Accessibility API in supervised workers.

Screen Recording and Accessibility permission readiness are reported separately.

AX press, set, and explicitly requested focus actions report API acceptance and available readback.

Visual pointer actions create Quartz mouse events at the reconciled desktop point and post them to the system event stream. Motion changes the real cursor position.

Visual keyboard actions create explicit Quartz key-down and key-up events. Text insertion uses the adapter's Unicode path and reports unsupported code points instead of silently changing input methods.

The reconciler rejects visual input when the captured root does not satisfy the current visibility, geometry, hit-test, and focus preconditions; it does not activate the application implicitly.

macOS point-to-pixel conversion is stored in visual-state geometry.

### 35.6 Browser

The browser adapter delegates to the existing Browser Use service.

It never opens a second CDP connection to a target already owned by Browser Use unless that service explicitly provides a supported handoff.

<a id="security-and-privacy"></a>
## 36. Security and privacy

### 36.1 Sensitive data

Treat these as sensitive by default:

- screenshots and zooms;
- AX names, values, descriptions, and text;
- typed text;
- clipboard content;
- browser URL, DOM text, cookies, and JavaScript results;
- recording video and action maps;
- application titles and document names.

### 36.2 Logs

Ordinary logs may include:

- request, transaction, state, root, and recording IDs;
- action type;
- lane and execution path;
- duration and outcome category;
- byte and node counts;
- worker slot and generation;
- redacted error category.

Ordinary logs must not include raw image base64, AX text, typed text, clipboard text, JavaScript source/result, bearer tokens, or native handles.

### 36.3 Protected semantic values

Password and protected-text controls return role/state metadata but redact values.

Inspect and read-text cannot bypass that redaction.

Verifier evidence records only condition satisfaction unless privileged policy explicitly permits the value.

### 36.4 Network exposure

The service binds according to sandbox policy, keeps bearer authentication, enforces request size, uses deadlines, and rate-limits expensive capture, semantic traversal, recording, clipboard, and JavaScript operations.

### 36.5 Target protection

Policy may deny interaction with security prompts, credential stores, system settings, or other protected roots.

Denial occurs before dispatch and returns `protected_target`.

### 36.6 Browser JavaScript

JavaScript authorization is checked separately from browser observation and normal browser action.

Source and result are redacted from ordinary telemetry.

<a id="observability"></a>
## 37. Observability

### 37.1 Metrics

Required metrics include:

- HTTP admission, latency, and error counts by route;
- scheduler queue depth and wait time by resource class;
- physical-input lock hold time;
- semantic and visual state count, bytes, TTL eviction, and pressure eviction;
- root reconciliation counts;
- AX worker configured, live, and ready counts, plus slot health, queue, timeout, restart, and generation;
- native look creation, reuse, eviction, and stale-action count;
- action execution path and dispatch status;
- verifier trigger, latency, status, and evidence source;
- successor capture and diff reliability;
- recording writer process and artifact status;
- cleanup failure and held-input age.

### 37.2 Traces

A transaction trace follows:

```text
HTTP admission
-> state hydration
-> reconciliation
-> scheduler wait
-> verifier baseline
-> worker or input adapter dispatch
-> provider readback
-> successor observation
-> verifier join
-> diff
-> response
```

Spans contain identifiers and counts, not sensitive content.

### 37.3 Audit events

Audit events are append-only records for privileged mutations.

They identify principal, route, target class, lane, execution path, result category, state IDs, timestamps, and redaction status.

<a id="failure-and-recovery"></a>
## 38. Failure and recovery

### 38.1 AX worker crash

The supervisor restarts only the failed slot and increments that slot's generation.

Cached semantic state remains readable.

Native operations using old looks return stale.

Unrelated workers continue.

### 38.2 Web process crash

The launcher reaps worker and recorder descendants.

On restart, in-memory roots, observations, epochs, idempotency records, and internal execution-owner records are invalid.

Existing Browser Use sessions remain governed by Browser Use; the Computer
Interaction process rediscovers them only when explicitly supplied again.

### 38.3 Screenshot failure

The visual route returns `capture_unavailable` with backend category.

It does not create a state with zero geometry and claim success.

### 38.4 Visual input failure

If geometry, hit testing, occlusion, or focus preconditions fail, return the specific visual precondition error before dispatch.

If native system-input dispatch starts and its outcome becomes ambiguous, return `unknown` and do not replay the action.

### 38.5 Verifier failure

Verifier infrastructure failure does not rewrite affirmative dispatch evidence.

It returns dispatch status and `verification.status="inconclusive"` with a verifier error category.

### 38.6 Browser adapter failure

Browser actionability is invalidated when the existing Browser Use session or exact target disappears.

The service does not recreate the browser session automatically.

### 38.7 Recording failure

Recording failure does not abort an unrelated action unless the request explicitly required recording as a precondition.

The action response includes a recording warning and the recording becomes partial or failed.

<a id="performance-and-capacity"></a>
## 39. Performance and capacity

### 39.1 Principles

Correctness limits are hard.

Performance targets are measured and tuned per platform.

The worker count is a capacity setting, not an ordering guarantee.

### 39.2 Expensive operations

The primary expensive paths are:

- desktop-wide semantic traversal;
- screenshot encoding;
- live scoped semantic refresh;
- visual verification polling;
- recording compression;
- Browser Use round trips;
- large successor comparisons.

### 39.3 Backpressure

Each expensive subsystem has a bounded queue.

Admission uses remaining deadline and memory pressure.

The service returns `resource_busy` instead of accepting work that cannot begin in time.

### 39.4 Deployment sizing

The service starts the configured number of workers regardless of VM size.

The default is eight on every deployment.

A constrained deployment must set a smaller fixed value explicitly; for example, `AX_WORKER_COUNT=2` on a small VM when measurement shows that eight workers create unacceptable memory or scheduling pressure.

Recording and image encoding may need separate CPU limits so the configured AX workers do not starve media writers.

Capacity tests must cover the default count and representative explicit counts on 1, 2, 4, and 8-vCPU guests.

<a id="canonical-endpoint-inventory"></a>
## 40. Canonical endpoint inventory

### 40.1 Health and diagnostics

| Method | Route | Required role |
|---|---|---|
| `GET` | `/health/live` | Process liveness |
| `GET` | `/health/ready` | Dependency readiness |
| `GET` | `/accessibility/capabilities` | Semantic and worker capability |
| `GET` | `/accessibility/diagnostics` | Debug-scoped AX pool and state diagnostics |
| `GET` | `/debug/inputConfig` | Debug-scoped input and verifier configuration |
| `GET` | `/debug/validKeys` | Accepted normalized key vocabulary |

### 40.2 Roots and lifecycle

| Method | Route | Required role |
|---|---|---|
| `GET` | `/accessibility/windows` | Native surface discovery in root format |
| `GET` | `/accessibility/roots` | Broader root discovery |
| `GET` | `/accessibility/applications` | Application enumeration |
| `POST` | `/accessibility/applications/launch` | Policy-controlled launch |
| `POST` | `/accessibility/applications/{id}/terminate` | Policy-controlled termination |
| `POST` | `/accessibility/windows/{root_id}/state` | Window lifecycle mutation |

### 40.3 Observation

| Method | Route | Required role |
|---|---|---|
| `GET` | `/screenshot/` | Create visual state and return image |
| `GET` | `/screenshot/screen` | Return current display geometry |
| `POST` | `/screenshot/zoom` | Create derived visual state |
| `POST` | `/accessibility/snapshot` | Create semantic state or explicit XML representation |
| `POST` | `/accessibility/search` | Search retained semantic state |
| `POST` | `/accessibility/expand` | Expand retained subtree or explicitly refresh |
| `POST` | `/accessibility/inspect` | Inspect one retained semantic reference |
| `POST` | `/accessibility/read-text` | Page semantic text |
| `POST` | `/accessibility/wait` | Wait and create semantic successors |

### 40.4 Actions

| Method | Route | Required role |
|---|---|---|
| `POST` | `/actions` | Bounded state-bound action transaction |
| `POST` | `/accessibility/action` | One semantic-action adapter over coordinator |
| `POST` | `/mouse/click` | One target-bearing click adapter |
| `POST` | `/mouse/moveTo` | Visual pointer adapter |
| `POST` | `/mouse/drag` | State-bound drag adapter |
| `POST` | `/mouse/scroll` | Semantic-reference or visual-target scroll adapter |
| `POST` | `/keyboard/type` | Semantic-reference or visual-focused typing adapter |
| `POST` | `/keyboard/keyPress` | Visual-focused key-press adapter |
| `POST` | `/keyboard/hotkey` | Visual-focused hotkey adapter |
| `POST` | `/keyboard/keyDownUp` | Visual-focused paired-hold adapter |

### 40.5 Clipboard and recording

| Method | Route | Required role |
|---|---|---|
| `POST` | `/clipboard/read` | Scoped clipboard read |
| `POST` | `/clipboard/write` | Scoped clipboard write |
| `POST` | `/recording/start` | Start existing recording lifecycle with principal/run correlation |
| `POST` | `/recording/stop` | Stop/finalize by recording ID |
| `POST` | `/recording/status` | Poll by recording ID |
| `POST` | `/recording/download` | Authorized artifact download |
| `POST` | `/recording/limits` | Current recording limits |

<a id="route-isolation-and-new-surface"></a>
## 41. Route isolation and new surface

The following tables describe only the new Computer Interaction service.
They are not a disposition plan for routes in the existing Computer Use
service. Existing routes keep their current schemas and behavior.

### 41.1 Screenshot

| New route | Behavior |
|---|---|
| `GET /screenshot/` | Return visual state ID, geometry, timestamp, transforms, and confirmed real-cursor inclusion |
| `GET /screenshot/screen` | Return normalized virtual-screen/display geometry |

The new service does not expose `/screenshot/convertBoundingBox`; clients use
state-owned transforms.

### 41.2 Mouse

| New route | Behavior |
|---|---|
| `/mouse/moveTo` | Require visual state and coordinate space; use the coordinator and physical-input lock |
| `/mouse/click` | Require an explicit target; default `button=left`; express multiple clicks with `count` |
| `/mouse/drag` | Require typed `from` and `to` targets; hold the physical-input lock through release |
| `/mouse/scroll` | Require a semantic reference or visual target and return dispatch/result evidence |

The new service has no current-pointer, parser-index, or bounding-box
conversion click route.

### 41.3 Keyboard

New keyboard routes call the action coordinator.

Model-originated semantic typing names a semantic state and reference.

Model-originated system typing, key presses, hotkeys, and holds name a visual state and `target={"focused":true}`.

No cross-request held-key route is exposed.

### 41.4 Accessibility

Implement provider adapters with authenticated identities, deadlines,
retention, filters, XML export, strict no-pixel-substitution action policy,
and diagnostics. Existing providers may inform or supply isolated low-level
code, but the existing service runtime is not changed.

The new listener owns its bounded worker pool.

Add state-scoped progressive operations without representation-size choices.

### 41.5 Debug

Do not add input-producing debug routes to production. Expose only read-only
diagnostics behind debug scope.

### 41.6 Recording

Expose the contract's recording endpoints and IDs in the new service. Bind
authorization to the bearer principal and add transaction/run correlation.

Do not introduce a Computer Use session dependency.

<a id="delivery-and-adoption-plan"></a>
## 42. Delivery and adoption plan

The authoritative work breakdown is the
[phased implementation plan](./implementation-plan.md). It defines six release
phases, engineer-sized tasks, dependencies, parallel work lanes, and exit
gates.

Phase 1 combines the safety foundation, identities, roots, separate semantic
and visual states, scheduler, strict grounding, coordinator, idempotency,
canonical HTTP surface, and basic same-lane successors. It is deliberately a
complete observe/query/act loop so the service is usable after the first
phase. It does not expose later behavior without its required safety or
evidence machinery.

Later phases add, in order:

1. fixed accessibility-worker capacity and deeper live/derived observation;
2. rich live reconciliation, stabilized successors, and trustworthy diffs;
3. joined verification and evidence;
4. lifecycle, clipboard, Browser Use, and Recording integrations;
5. opt-in client adoption, platform qualification, and general-availability
   hardening of the new executable.

Adoption does not deprecate or remove an existing service route. Rollback means
stopping the new executable and continuing to use the unchanged existing
services. Existing all-service runners remain unchanged unless a future,
separately approved release explicitly changes that compatibility boundary.

The phase boundary never relaxes a requirement in this document. An operation
whose required supporting feature has not landed remains unadvertised and
fails before native dispatch with a typed capability error.

<a id="verification-and-test-plan"></a>
## 43. Verification and test plan

### 43.1 Schema tests

- Reject unknown fields.
- Reject empty and 21-action batches.
- Accept 1 and 20 actions.
- Default click button to `left`.
- Default click count to 1.
- Accept click counts 1, 2, and 3.
- Reject per-action and batch expectation together.
- Accept sparse per-action expectations.
- Validate confidence in `[0,1]`.
- Trigger automatic verification below `0.7` by default.
- Do not infer low-confidence verification when confidence is absent.

### 43.2 Worker-pool tests

- An absent `AX_WORKER_COUNT` starts exactly eight workers.
- `AX_WORKER_COUNT=1`, `2`, `8`, and `32` start exactly those counts.
- `AX_WORKER_COUNT=0`, negative values, non-integers, and values above 32 prevent readiness with a clear configuration error.
- VM vCPU count does not alter the configured worker count.
- Process affinity and container CPU quota do not alter the configured worker count.
- Changing the environment while the service is running does not resize the pool.
- Restarting with a new valid value creates the new fixed number of slots.
- Each worker processes requests serially.
- Independent roots use parallel workers when scheduler rules permit.
- Same-root writes remain ordered.
- Continuation reaches owner slot and generation.
- One slot restart invalidates only that slot's native looks.
- A timed-out mutation is never auto-retried.

### 43.3 Observation tests

- Semantic state contains no screenshot payload.
- Visual state contains no AX tree.
- Requesting both creates two distinct state IDs.
- Separate timestamps and epochs are preserved.
- Initial semantic outline omits some retained descendants in a large tree.
- Search finds retained omitted descendants.
- Expand returns no more than 200 nodes.
- Inspect returns one node.
- Read-text paginates without splitting Unicode characters.
- Continuation rejects changed query semantics.
- Desktop traversal reports truncation accurately.
- Real system cursor appears in default screenshot capture.
- Semantic actions never move the real system pointer.
- Visual pointer actions update the real system pointer.

### 43.4 State and identity tests

- State IDs are principal-bound.
- Root IDs survive metadata refresh but not ambiguous native identity replacement.
- PID reuse does not resurrect a root.
- Old service-instance state is rejected.
- Worker-generation mismatch invalidates native actionability.
- Cached state remains readable after native look eviction when policy permits.
- Epoch mismatch rejects default action.

### 43.5 Reconciler tests

- Semantic ref resolves only in its semantic state.
- Visual coordinates resolve only through recorded transforms.
- Zoom maps correctly to base and desktop coordinates.
- Geometry change invalidates stale visual action.
- Ambiguous semantic re-resolution refuses instead of choosing first.
- Semantic targets never resolve through visual coordinates.
- Visual targets never resolve through semantic providers.
- Occluded visual targets fail before dispatch.
- Visual keyboard actions fail when the captured root does not own current focus.
- Mixed-lane batch is rejected.

### 43.6 Scheduler tests

- All current pointer routes use the physical-input lock.
- Move-plus-click cannot interleave with another owner.
- Drag holds lock until release cleanup completes.
- Independent cached reads can run concurrently.
- Window close serializes against window actions.
- Queue deadlines include wait time.
- Cancellation before dispatch creates no side effect.

### 43.7 Verifier tests

- Explicit per-action expectation starts before action dispatch.
- Batch expectation starts baseline before first relevant mutation and joins after last action.
- Low-confidence verifier starts when confidence is `0.69` at default threshold.
- It does not start from confidence alone at `0.7`.
- Explicit expectation starts at any confidence.
- Automatic verification stays in the base lane.
- Explicit other-lane expectation returns a separate evidence state.
- Preexisting condition is not credited as caused effect.
- Verifier timeout returns inconclusive without replay.
- Per-action verifier joins before a dependent next action.
- No verifier job survives the transaction response.

### 43.8 Execution-route tests

- A semantic action never resolves through pixels or emits system input.
- A visual action never resolves through an accessibility provider.
- A semantic action does not move the real system pointer.
- A visual pointer action moves to the state-resolved desktop coordinate while holding the physical-input lock.
- A visual target that fails geometry, hit-test, or occlusion checks is refused before dispatch.
- Dispatch status and verification status remain independent.

### 43.9 Browser tests

- Existing Browser Use session creation and TTL behavior are unchanged.
- Computer Interaction accepts an authorized existing browser session and target.
- It rejects a target from another browser session.
- Target replacement invalidates browser action state.
- Browser semantic and visual observations remain separate.
- JavaScript requires its dedicated scope.

### 43.10 Recording tests

- Recording requires no Computer Use session.
- Principal ownership controls stop and download.
- Optional run ID appears only as correlation metadata.
- Action map redacts typed text and clipboard content.
- Real cursor behavior matches the current recording configuration.
- Writer crash produces a partial artifact state and bounded cleanup.

### 43.11 Security tests

- Opaque ID from another principal is rejected.
- Logs contain no bearer, screenshot base64, AX text, typed text, clipboard content, or JavaScript payload.
- Protected semantic values remain redacted through inspect, read-text, and verification.
- Debug routes cannot dispatch input.
- Computer-observe scope cannot execute Browser JavaScript.

### 43.12 VM matrix

Run conformance in 1, 2, 4, and 8-vCPU VMs.

For each supported OS, test:

- startup and desktop environment discovery;
- default eight-worker startup and explicitly configured worker counts;
- worker crash/restart;
- screenshot and real cursor;
- semantic observation and progressive disclosure;
- system pointer and keyboard serialization;
- semantic and visual execution-route conformance;
- verifier timing under CPU pressure;
- recording process cleanup.

<a id="acceptance-criteria"></a>
## 44. Acceptance criteria

The new service is ready when:

1. `computer_controller/` builds as `computer_controller`, listens on
   port `8003` by default, and is not started by existing all-service runners.
2. No public Computer Use session is required.
3. Existing Computer Use, Browser Use, and Terminal Use source packages,
   executables, routes, default startup behavior, and conformance tests remain
   unchanged.
4. The AX pool starts exactly eight workers by default, accepts an explicit fixed count from 1 through 32, and never derives or changes that count from CPU topology.
5. Every native look records owner slot and worker generation.
6. One worker crash invalidates only that worker generation's looks.
7. Semantic and visual observations always have separate state IDs.
8. No service-created fused observation exists.
9. The initial semantic outline is progressively expandable without a public representation-detail choice.
10. The old representation budget statement is absent from the public design and schema.
11. The real system cursor remains included in screenshots by default.
12. No fake or agent cursor is introduced.
13. Generic click defaults to the left button.
14. All model-originated clicks carry a target.
15. A batch contains 1 through 20 sequential actions.
16. Expectations may be per action or one for the batch, but not both.
17. Confidence below the configured default threshold of `0.7` starts automatic verification.
18. Verification runs alongside dispatch but joins before its relevant boundary completes.
19. Explicit expectation, dispatch evidence, and generic confidence verification are reported separately.
20. The reconciler never silently changes lane, target, or execution route.
21. A semantic action never emits system pointer or keyboard input.
22. Every new-service visual system-input route participates in the same
    physical-input lock, and deployment prevents the old and new desktop
    controllers from acting on the same desktop concurrently.
23. Uncertain non-idempotent actions are not replayed automatically.
24. Successor observations stay in the base lane unless an explicit expectation requests another evidence lane.
25. Sensitive values are absent from ordinary logs, traces, and action maps.

<a id="deferred-decisions"></a>
## 45. Deferred decisions

- Externalizing scheduler and state authority for multiple Uvicorn service processes.
- Persisting observations or idempotency records across service restart.
- Changing the supported fixed worker-count range beyond 1–32.
- MCP or local IPC adapters over the same coordinator.
- Richer visual-verification models.
- Transactional clipboard restoration.

Deferred items must not weaken current state ownership, lane separation, input arbitration, dispatch truth, or verification semantics.

<a id="final-design-summary"></a>
## 46. Final design summary

Keep the current Computer Use, Browser Use, and Terminal Use services
unchanged. Add a new `computer_controller/` FastAPI service and package it as
the opt-in `computer_controller` executable on port `8003` by
default.

Build the new routes around roots, separate immutable semantic and visual
states, resource epochs, state-bound targets, a common action coordinator, and
explicit execution results.

Replace the single AX worker with a supervised pool that starts eight workers by default, accepts a fixed `AX_WORKER_COUNT` from 1 through 32, and keeps retained native looks pinned to an owner slot and generation.

Do not add a public Computer Use session, a fused observation, a synthetic cursor, or public representation-size modes.

Let the agent choose the observation lane.

Let explicit expectations or below-threshold confidence trigger asynchronous verification.

Join that verification at the action or batch boundary and return its evidence separately from native dispatch.

The resulting service is concurrent where independence is proven, serialized where the desktop requires it, and precise about what it requested, dispatched, observed, and could not prove.
