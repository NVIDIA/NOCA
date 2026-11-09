# NeMoCUA Computer Controllers Architecture

**Status:** high-level architecture draft

**Document role:** authoritative for component boundaries, state ownership,
deployment topology, and execution flow.

**Companion documents:**

- [`services-design.md`](./services-design.md) is authoritative for behavioral
  intent, limits, failure policy, adoption, and acceptance criteria.
- [`contract.md`](./contract.md) is authoritative for serialized and
  in-process interfaces.
- [`implementation-plan.md`](./implementation-plan.md) defines delivery phases,
  task dependencies, and release gates.
- [`pi-computer-use/design.md`](./pi-computer-use/design.md) is a
  non-normative source analysis.

**Scope:** architectural boundaries, state ownership, execution flow, and
cross-service responsibilities. Endpoint schemas, field limits, adoption
steps, and conformance cases remain authoritative in `services-design.md`.

<a id="mental-model"></a>
## Mental model

NeMoCUA retains its three existing services unchanged and adds an opt-in fourth
service. The existing Computer Use service keeps its current behavior; the new
Computer Interaction service owns its state-aware desktop execution path;
Browser Use owns browser sessions and CDP targets; Terminal Use owns command
and file execution. The new service does not merge, wrap, or replace any
existing service and does not add a public computer-session lifecycle.

Within Computer Interaction, every model-originated state-bound UI interaction
follows this pattern:

```text
discover a root
-> observe it through exactly one lane
-> query the immutable state
-> submit a state-bound action transaction
-> receive dispatch facts, conditional verification evidence,
   and a successor state when capture policy, deadline, and capability allow
```

Lifecycle, clipboard, recording, health, and diagnostic operations use their
own explicit contracts. They still share coordinator ownership and resource
scheduling where they touch live computer state, but they do not invent an
observation `state_id` merely to fit this action flow.

The new service is a state-aware coordinator, not a collection of independent
mouse, keyboard, screenshot, and accessibility routes. Its own convenience
routes are canonical adapters, and all its live work passes through the same
ownership, scheduling, grounding, verification, and audit path. Existing
Computer Use routes and runtime owners are outside this process and unchanged.

```mermaid
flowchart TB
    Agent["Agent runtime / API client"] --> API["FastAPI contract<br/>auth, scopes, schemas, deadlines"]

    subgraph Suite["NeMoCUA service suite"]
        LegacyCU["Existing Computer Use service<br/>unchanged, separate process"]
        subgraph CU["Computer Interaction service — one authority process"]
            Coord["Action and observation coordinator"]
            Roots["Root registry"]
            States["Semantic and visual state stores"]
            Sched["Resource scheduler<br/>epochs + ordered leases"]
            Recon["Reconciler<br/>hydrate + ground + successor diff"]
            Verify["Verifier<br/>baseline + joined evidence"]
            Input["Desktop physical-input lock"]

            Coord <--> Roots
            Coord <--> States
            Coord --> Sched
            Coord --> Recon
            Coord --> Verify
            Sched --> Input

            AX["Supervised AX worker pool<br/>AX / UIA / AT-SPI"]
            Visual["Screenshot and system-input adapters"]
            BrowserAdapter["Authorized Browser Use adapter"]
            Recording["Recording managers and writer processes"]

            Recon --> AX
            Recon --> Visual
            Recon --> BrowserAdapter
            Input --> Visual
            Coord --> Recording
        end

        BU["Browser Use service<br/>sessions, profiles, tabs, CDP"]
        TU["Terminal Use service<br/>commands, files, async processes"]
    end

    API --> Coord
    BrowserAdapter <--> BU
    Coord -.-|"no command-execution path"| TU
    LegacyCU -.-|"no shared state or locks"| CU
```

<a id="key-designs-at-a-glance"></a>
## Key designs at a glance

| Design | Decision | Why it matters |
|---|---|---|
| One coordinator authority | Run one Uvicorn/FastAPI process while state and locks are in memory | Prevents split-brain pointer locks, epochs, and worker ownership |
| Root forest | Represent desktops, displays, applications, windows, transient surfaces, and explicit browser pages as roots | Makes target identity and lifecycle explicit |
| Separate observation lanes | A state is semantic or visual, never service-fused | Prevents hidden semantic/pixel substitution and preserves evidence provenance |
| Immutable state ownership | Every target is interpreted through the `state_id` that produced it | Eliminates global parser state and stale coordinate/ref ambiguity |
| Resource scheduling | Order live work by physical resource and advance epochs after mutation dispatch | Allows safe concurrency without racing one desktop or root |
| Worker-owned native looks | Pin native semantic context to one worker slot and generation | Native objects never cross process boundaries or survive worker replacement |
| Progressive semantics | Retain a bounded normalized tree and return focused views through observe/search/expand/inspect/read-text | Keeps responses small without pretending omitted nodes do not exist |
| Common action transactions | Validate 1–20 actions atomically, execute them sequentially, and report partial commitment | Replaces unsafe route-specific input logic with one checked path |
| Reconciliation and verification | Ground before dispatch; prove effects separately afterward | A native call is never treated as proof of task success |
| Same-lane successors | Mutations normally create a successor in the base lane | Preserves a coherent state graph without automatic fusion |
| Honest outcomes | Separate admission, grounding, dispatch, verification, cleanup, and successor facts | Keeps `unknown` and partial results actionable and auditable |
| Existing service ownership | Browser Use, Terminal Use, and Recording retain their existing lifecycles | Adds integration without creating duplicate authorities |
| Executable isolation | Build `computer_controller/` as `computer_controller` on port `8003` by default | Protects existing service users and permits opt-in rollout |

<a id="service-suite-boundaries"></a>
## 1. Service-suite boundaries

### Existing Computer Use owns

Its current API, state, input behavior, packaging, and startup lifecycle. This
project changes none of them.

### Computer Interaction owns

- desktop and native-surface root discovery;
- semantic and visual computer observation states;
- state-bound native and coordinate action coordination;
- application and window lifecycle operations;
- accessibility worker supervision and native-look ownership;
- screenshot geometry, global pointer/keyboard arbitration, and clipboard locks;
- successor reconciliation, verification coordination, and action outcomes;
- recording correlation with computer transactions.

### Browser Use owns

- browser-session creation, TTL, profiles, and cleanup;
- browser processes, tabs, targets, and CDP connections;
- DOM/ARIA collection, navigation, downloads, and browser-native actions.

Computer Interaction may represent an already-authorized Browser Use target as a
`browser_page` root. It does not create a wrapper session or open an
independent CDP connection.

### Terminal Use owns

- command execution;
- file operations;
- asynchronous process lifecycle.

A Computer Interaction credential never implies Terminal Use authorization,
and an action transaction cannot escape into arbitrary Python or shell
execution.

The existing Computer Use and new Computer Interaction processes do not share
their in-memory physical-input locks. They must not control the same desktop
concurrently; side-by-side operation requires separate desktops or VMs until
an external arbiter exists.

<a id="the-api-contract-sits-above-the-core"></a>
## 2. The API contract sits above the core

FastAPI routes provide transport, authentication, scopes, strict schemas,
request IDs, and absolute deadlines. They do not own desktop execution.

The public surface is organized around seven capabilities:

1. health, capabilities, and diagnostics;
2. root discovery and application/window lifecycle;
3. semantic or visual observation;
4. progressive reads over retained state;
5. bounded state-bound action transactions;
6. independently scoped clipboard operations;
7. recording lifecycle and authorized Browser Use integration.

`POST /actions` is the canonical mutation endpoint. New-service mouse,
keyboard, and accessibility convenience routes become one-action adapters over
the same coordinator. No new-service route may call native input, screenshots,
accessibility, clipboard mutation, or browser mutation around the coordinator.

Transport success and action success are different facts. HTTP 200 means the
service formed a valid transaction result; it does not mean every action was
dispatched or verified.

<a id="coordinator-responsibilities"></a>
## 3. Coordinator responsibilities

The coordinator composes three Pi-like core responsibilities plus a joined
verification feedback loop.

### Scheduler

The scheduler decides when live work may execute. It owns:

- deterministic multi-resource lease ordering;
- per-resource read/write queues;
- monotonic in-memory resource epochs;
- per-principal and optional `run_id` fairness;
- bounded admission and deadline-aware cancellation;
- the desktop physical-input lock used by every old and new system-input path.

The scheduler does not parse UI trees, transform coordinates, or judge action
success.

### Reconciler

The reconciler turns one validated request into a state-bound execution plan.
It owns:

- state hydration and authorization checks;
- root, service, provider, worker, and resource-generation validation;
- semantic reference resolution or visual coordinate transformation;
- lane/action capability validation;
- visual geometry, hit-test, occlusion, and focus preconditions;
- successor capture, reference stabilization, and diff selection.

The reconciler never chooses a lane for the model and never silently replaces
a target or execution route.

### Platform renderer/adapters

Platform execution remains behind capability-reporting adapters:

- Linux: AT-SPI plus supported X11 or explicit Wayland input backends;
- Windows: UIA and `SendInput` with virtual-screen/DPI correctness;
- macOS: Accessibility, Screen Recording, and Quartz system input;
- browser: delegation to the existing Browser Use service.

Unsupported operations return capability errors. Semantic adapters do not
manufacture coordinates, and visual adapters do not infer accessibility
elements.

### Verifier

The verifier answers a different question from the reconciler:

```text
reconciliation: is this request valid and grounded enough to dispatch?
verification:   what evidence shows what happened after dispatch?
```

Verification starts for an explicit expectation or a supplied confidence
below the configured threshold, default `0.7`. It may observe asynchronously
while native dispatch proceeds, but it is owned by the transaction and joins
before the relevant action or batch boundary completes. No verifier task
survives the response.

<a id="identity-and-state-model"></a>
## 4. Identity and state model

Behavioral retention and invalidation rules are specified in
[observation state and retention](./services-design.md#observation-state-and-retention);
the concrete records are defined by the
[observation and saved-state contracts](./contract.md#observation-and-saved-state-contracts).

The architecture uses related but non-interchangeable identities:

| Identity | Meaning | Invalidated by |
|---|---|---|
| `service_instance_id` | One Computer Interaction process generation | Service restart |
| `root_id` + `root_generation` | One targetable surface mapping | Native replacement, retirement, ambiguous reuse |
| `state_id` | One immutable semantic or visual observation | Eviction/expiry for reads; required generation mismatch or an epoch outside the permitted action-staleness policy |
| `resource_key` + `resource_epoch` | One physical scheduling domain and mutation generation | Mutation dispatch advances the epoch |
| `look_id` + owner slot/generation | Worker-local native semantic context | Look eviction or worker replacement |
| `transaction_id` | One admitted action execution | Transaction completion/retention cleanup |
| `idempotency_key` | One principal-, route-, request-, and service-bound result | Conflict, expiry, or service restart |
| `recording_id` | Existing recording lifecycle | Recording finalization and artifact cleanup |
| `browser_session_id` + `target_id` | Existing Browser Use ownership | Browser Use lifecycle or target replacement |

Important distinctions:

- A root mapping is not an observation.
- A saved semantic outline can remain readable after its native look becomes
  stale.
- Epoch equality is necessary but not sufficient proof of freshness because
  users and applications can change the desktop externally.
- Default action policy requires epoch equality. A narrowly authorized bounded
  epoch gap is allowed only when the operation has an explicit safe
  re-resolution path; coordinate actions never receive this exception after a
  known geometry mutation.
- `@eN` is meaningful only with its semantic `state_id`.
- A pixel coordinate is meaningful only through its visual state's recorded
  geometry and transforms.

<a id="roots-form-one-target-forest"></a>
## 5. Roots form one target forest

The root registry represents:

```text
desktop
├─ display
├─ application
│  ├─ window
│  ├─ menu
│  ├─ sheet
│  ├─ popover
│  └─ dialog
└─ browser_page (explicit Browser Use session + target)
```

A root key includes provider identity, native surface identity, process
identity where applicable, and generation. PID alone is insufficient because
one process can own multiple durable and transient roots, and a reused PID
must not resurrect a retired surface.

Discovery reconciles current provider descriptors against the bounded root
registry. Stable native identity preserves `root_id` and `root_generation`.
Ambiguous, replaced, or newly discovered identity receives a new `root_id`
with `root_generation=1`; generations do not continue across root IDs. Root
retirement blocks new live work while already-cached observation content may
remain readable until its own retention ends.

Only a complete provider snapshot is authoritative for disappearance.
Filtered discovery can safely refresh or add roots but cannot retire surfaces
that were outside its enumeration scope.

<a id="semantic-and-visual-lanes-remain-separate"></a>
## 6. Semantic and visual lanes remain separate

The lanes share headers and scheduling rules but not payloads or target types.

| | Semantic lane | Visual lane |
|---|---|---|
| Evidence | AX/UIA/AT-SPI/browser tree | Pixels and capture geometry |
| State payload | Normalized tree, refs, frontier, native-look ownership | Image/artifact, origins, dimensions, transforms, cursor metadata |
| Targets | State-scoped refs or root | Points, regions, zoom points, or verified current focus |
| Mutations | Provider-native semantic operations | Real system pointer and keyboard input |
| Progressive reads | Search, expand, inspect, read-text, conditional wait | Zoom and derived visual states |
| Successor | Semantic state and structural diff | Visual state and changed-region/geometry metadata |

```mermaid
flowchart LR
    Agent["Agent chooses evidence lane"]

    Agent --> SemObs["Semantic observe"]
    SemObs --> SemState["semantic state_id<br/>tree + @e refs"]
    SemState --> SemQuery["search / expand / inspect / read-text"]
    SemState --> SemAct["semantic action<br/>provider operation only"]

    Agent --> VisObs["Visual capture"]
    VisObs --> VisState["visual state_id<br/>pixels + transforms"]
    VisState --> Zoom["zoom / derived visual state"]
    VisState --> VisAct["visual action<br/>real pointer / keyboard only"]

    SemState -.- NoFusion["no service-created fusion"]
    VisState -.- NoFusion
```

The agent may request both lanes and reason across them, but the observations
retain distinct state IDs, timestamps, epochs, geometry, retention, and
successor chains. A crop around a semantic node therefore requires both a
semantic reference and a compatible visual state; the result is still a
derived visual state, not a fused state.

Wait policy belongs above this evidence layer. Agent skills or client
orchestration decide which condition represents progress, how timeout affects
the workflow, and whether to retry or change lanes. The service retains one
bounded conditional semantic-wait primitive because it owns provider events,
live successor observations, worker affinity, authorization, cancellation,
and evidence production. A fixed-duration sleep is not a canonical action.

<a id="observation-and-progressive-disclosure"></a>
## 7. Observation and progressive disclosure

### Semantic observation

A retained semantic observation:

1. acquires a scheduler read lease;
2. selects a healthy AX worker;
3. performs bounded native traversal;
4. normalizes provider roles, states, actions, values, and hierarchy;
5. removes native handles and protects sensitive values;
6. assigns authenticated state-scoped refs;
7. safely stabilizes refs against a comparable predecessor;
8. stores the complete bounded tree and native-look ownership;
9. returns a deterministic folded outline.

Search and ordinary expand/inspect/read-text use retained normalized state and
consume no worker capacity. Explicit live refresh creates a new semantic
state; it never mutates the base observation.

### Visual observation

A visual capture records the authoritative image geometry, virtual-desktop
origin, scaling transforms, capture time, and confirmed real-cursor behavior.
Model-space or zoom-space points are mapped through stored transforms and
rounded once at final native dispatch.

Zoom derives a new visual state from immutable base pixels. It does not claim
that the current desktop still matches those pixels.

### Independent retention

Root mappings, semantic states, visual states, native looks, derived images,
and idempotency records have independently configured applicable retention
bounds, such as count, TTL, and/or bytes. Evicting one object type must not
corrupt another.

The semantic store retains the existing safety envelope: a 30-second default
TTL, up to eight states per root, 128 globally, 64 MiB of normalized semantic
data, and bounded nodes/depth/pages. Native looks are tracked and released
through their exact owner slot and worker generation.

Readability and actionability are separate. A cached outline may still answer
search after epoch advancement or native-look loss. A live semantic action
fails closed by default; it may proceed only through an explicitly supported,
authorized safe re-resolution path. Otherwise the caller must create a new
observation.

<a id="ax-workers-provide-capacity-not-ordering"></a>
## 8. AX workers provide capacity, not ordering

The service starts a fixed supervised AX worker pool:

```text
AX_WORKER_COUNT: 1..32
default:         8
resize:          startup only
```

Each slot owns one serial native request loop and one private
`multiprocessing.Pipe`. Native objects never leave the child process. The
parent receives normalized data and worker-local look IDs.

New observations prefer root affinity and then least load. Native
continuations route to the exact owner slot and generation. If a worker hangs
or crashes, the supervisor replaces only that slot, increments its generation,
and invalidates only looks owned by the previous generation.

The pool may observe independent roots concurrently. It does not permit two
writes against the same root to bypass scheduler ordering, and it does not
parallelize actions within one transaction.

<a id="scheduling-and-input-arbitration"></a>
## 9. Scheduling and input arbitration

The behavioral rules live in
[resource scheduler and concurrency](./services-design.md#resource-scheduler-and-concurrency).
Lease, epoch, fairness, and physical-input token schemas live in the
[scheduler contract](./contract.md#resource-scheduler-and-physical-input-contracts).

Canonical resource classes include desktop, display, process, window, browser
target, clipboard, and recording. An operation may acquire multiple keys; keys
are acquired in deterministic lexical order to prevent deadlock.

Canonical serialization is not admission authority. The service instance
registers desktop and clipboard lifetimes; the root registry registers native
root lifetimes; Browser Use and Recording register their owned lifetimes. The
scheduler stores only the binding scope, epoch, and lock state, not a shadow
copy of root or integration metadata.

```text
read:   observe without mutating the resource
write:  input, semantic mutation, lifecycle, clipboard write, browser mutation
cached: query immutable state without a live resource lease
```

The resource epoch advances after a mutating request is dispatched, even when
the final effect is uncertain. This conservatively invalidates actions based
on pre-mutation assumptions.

A root entering `retiring` synchronously suspends its scheduler binding. New
and queued work is refused, while an already-admitted lease may record dispatch
evidence and finish bounded cleanup. Recovery during reconciliation grace
reactivates the same binding and epoch. Final retirement withdraws the binding,
and the quiescent epoch entry is then removed. This correctness handoff is
reliable and does not depend on the root registry's bounded diagnostic-event
buffer.

One additional physical-input lock exists per desktop identity inside the new
service. Every Computer Interaction system pointer or keyboard path uses it. A
click holds it across final hit testing, pointer motion, button events, and
cleanup; a drag holds it from move-to-start through button release.
Waiting for this lock consumes the scheduler's bounded global, owner, and
desktop-resource queue capacity, and one lease cannot hold or queue multiple
physical-input tokens.

Different resources can overlap only when independence is proven. Examples
include cached state queries, semantic reads on independent roots, media
encoding, and authorized Browser Use work on an independent target.

There is no React-style 16 ms time slice. An admitted live operation owns its
leases until it completes, fails, is cancelled before dispatch, or reaches its
bounded cleanup path.

<a id="one-action-transaction-creates-ordered-action-and-batch-boundaries"></a>
## 10. One action transaction creates ordered action and batch boundaries

`POST /actions` accepts 1–20 sequential actions from one base state and one
base lane. Complete schema, ownership, target, lane, expectation, deadline,
and idempotency validation occurs before the first action dispatch.

Execution is ordered but not rollback-atomic. If action 3 fails after actions
1 and 2 were dispatched, the response reports those completed boundaries,
action 3's status, and `not_run` for the remainder.

```mermaid
sequenceDiagram
    participant C as API client
    participant O as Coordinator
    participant R as Reconciler
    participant S as Scheduler
    participant V as Verifier
    participant P as Worker / platform adapter
    participant T as State store

    C->>O: POST /actions(state_id, actions with confidence?/expect?, top-level expect?)
    O->>R: hydrate and validate complete transaction
    R->>S: acquire ordered resource leases and compare epoch
    O->>V: establish verification baseline when triggered
    loop actions in list order
        O->>P: dispatch grounded semantic or visual action
        opt mutating request dispatched, including uncertain native outcome
            O->>S: advance epoch immediately, before waiting for readback
        end
        P-->>O: call-start and provider readback facts when available
        O->>P: capture boundary successor/evidence when applicable
        P-->>O: captured state/evidence (may overlap verifier polling)
        O->>V: join triggered action-scoped verification
        O->>R: stabilize lineage and compute action diff when present
        O->>T: save complete action state/evidence when present
    end
    opt final batch successor or expectation boundary
        O->>P: capture final successor/evidence when applicable
        P-->>O: captured state/evidence
        O->>V: join triggered batch-scoped verification
        O->>R: stabilize lineage and compute batch diff when present
        O->>T: save complete batch state/evidence when present
    end
    O-->>C: dispatch + verification + cleanup + successor facts
```

Epoch advancement is tied to affirmative or uncertain mutation dispatch, not
to the later arrival of provider readback. A worker timeout after
`native_call_started=true` therefore still advances the resource epoch.

Successor creation is conditional. Depending on expectation placement and
capture policy, the relevant checked boundary may be an individual action, the
complete batch, or both. Successor capture may overlap verifier polling, but
the verifier joins only after the evidence needed for its boundary has been
captured or exhausted.

The same-lane rule is strict:

- semantic state + semantic ref -> AX/UIA/AT-SPI/browser semantic path;
- visual state + coordinates -> transform and real system-input path;
- visual state + focused keyboard target -> focus-owner precheck and system keys;
- mixed-lane target resolution -> reject before dispatch.

An explicit expectation may request evidence from another lane, but that
evidence receives its own state ID. It does not change the transaction's base
or successor lane.

<a id="reconciliation-verification-and-outcomes"></a>
## 11. Reconciliation, verification, and outcomes

Detailed reconciler behavior is specified in the
[service design](./services-design.md#reconciler); implementation messages and
plans are defined by the
[coordinator and reconciler contract](./contract.md#coordinator-and-reconciler-internal-contracts).

### Reconciliation phases

```text
authenticate and normalize
-> hydrate immutable state
-> validate lane, ownership, generations, and epoch
-> resolve refs or coordinate transforms
-> validate capability and input preconditions
-> acquire scheduler leases
-> dispatch in order
-> collect native evidence
-> capture applicable same-lane successor/evidence
-> join the relevant triggered verifier boundary
-> stabilize semantic refs or visual lineage
-> compute trustworthy diff or return a bounded successor view
```

Semantic stabilization preserves labels only when provider identity evidence
and compatible role, ancestry, and structure exceed the configured threshold
and produce one unambiguous match. New or ambiguous nodes receive fresh refs.
If identity confidence is insufficient, the response marks the diff unreliable
and returns a folded successor outline instead of a misleading fine-grained
patch.

### Verification phases

```text
when triggered, create the job before dispatch
-> capture or identify baseline and arm events/polling before dispatch when possible
-> observe while dispatch proceeds
-> collect provider readback and applicable successor/evidence states
-> evaluate explicit expectation or generic execution evidence
-> join at the relevant action/batch boundary
-> attach evidence without rewriting dispatch facts
```

Explicit expectations can establish task-relevant evidence. Confidence-based
automatic verification can establish only generic execution evidence; a
screenshot change after a click does not prove that a file was saved.

Canonical verification results are `not_requested`, `verified_expectation`,
`verified_execution`, `preexisting`, `failed`, `inconclusive`, and
`cancelled`.

### Outcome model

Every action result keeps these facts separate:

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

An uncertain non-idempotent mutation is never replayed automatically. An
idempotency duplicate joins or replays the stored result, not the native
action. If the original status is `unknown`, the duplicate returns that same
unknown result.

<a id="browser-recording-clipboard-and-lifecycle-integration"></a>
## 12. Browser, recording, clipboard, and lifecycle integration

### Browser

A browser-page root contains an existing authorized `browser_session_id` and
exact `target_id`. Browser Use remains authoritative for target generation and
mutation. Computer Interaction supplies its root/state model, scheduling, common
outcome envelope, verifier integration, and audit correlation.

JavaScript is a separately scoped privileged mutation with a bounded result
and browser-resource epoch advancement.

### Recording

Recording retains its existing `recording_id`, manager, and writer-subprocess
lifecycle. Computer transactions add redacted request, transaction, action,
state, dispatch, and verification correlations. Recording failure is normally
a warning, not proof that an unrelated action failed.

### Clipboard

Clipboard read and write have independent scopes. Clipboard writes and
dependent paste sequences use a clipboard resource key plus the desktop input
lock where required. Raw content is redacted from ordinary logs and action
maps.

### Application and window lifecycle

Launch, activation, termination, move, resize, minimize, restore, and close are
explicit operations with platform capability checks. Launch defaults to no
activation. Geometry-changing lifecycle operations advance the relevant epoch
and invalidate earlier visual coordinate assumptions.

<a id="deployment-and-failure-model"></a>
## 13. Deployment and failure model

Run one Uvicorn service process until scheduler, state, idempotency, root, and
input-lock authority are externalized. Starlette thread-pool concurrency is
request-admission capacity, not desktop-execution capacity.

The process is launched from `computer_controller/launcher.py`, packaged as
`computer_controller`, and listens on `COMPUTER_INTERACTION_PORT` or
`8003`. Existing build and all-service runner behavior remains unchanged; the
new executable is built and started through opt-in commands.

The process supervises:

- the fixed AX worker slots;
- verifier tasks owned by transactions;
- service-owned recording managers and writer subprocesses;
- bounded queues for semantic work, capture/encoding, verification, and media.

Failure is isolated where ownership permits:

| Failure | Required behavior |
|---|---|
| AX worker crash/hang | Replace one slot, increment its generation, invalidate only its looks, never auto-retry a started mutation |
| Web process restart | Change `service_instance_id`; all in-memory roots, states, epochs, and idempotency records become invalid |
| Screenshot failure | Return `capture_unavailable`; do not create zero-geometry success state |
| Visual precondition failure | Refuse before dispatch with specific geometry, occlusion, or focus error |
| Verifier failure | Preserve dispatch facts and report verification as inconclusive |
| Browser target loss | Invalidate actionability; do not recreate Browser Use ownership |
| Recording failure | Mark artifact partial/failed and attach a warning unless recording was an explicit precondition |

Backpressure is explicit. Work that cannot enter a bounded queue before its
absolute deadline returns a busy/deadline result rather than accumulating
unbounded pending work.

<a id="security-and-observability-are-architectural-boundaries"></a>
## 14. Security and observability are architectural boundaries

Every root, state, transaction, idempotency record, recording, and internal
execution owner is bound to the authenticated principal. Opaque IDs are not
bearer capabilities by themselves.

Authorization scopes independently control semantic observation, visual
observation, semantic action, visual action, application management,
clipboard, recording, debug access, and browser JavaScript.

Ordinary telemetry may record identifiers, action type, lane, path, duration,
counts, worker slot/generation, and outcome categories. It must not record raw
screenshots, accessibility text, typed text, clipboard content, JavaScript,
bearer tokens, or native handles.

Required tracing follows the complete work loop:

```text
HTTP admission
-> state hydration
-> reconciliation
-> scheduler wait
-> verifier baseline when triggered
-> worker or adapter dispatch
-> provider readback
-> successor/evidence observation when applicable
-> verifier join when triggered
-> diff
-> response
```

<a id="relationship-to-pi-computer-use"></a>
## 15. Relationship to pi-computer-use

The target architecture adopts Pi's important invariants while preserving
NeMoCUA's service model.

| `pi-computer-use` concept | NeMoCUA adaptation |
|---|---|
| In-process agent tool contract | Authenticated FastAPI contract in a new sibling service |
| Multi-root forest | Desktop/display/application/window/transient/browser root registry |
| Immutable `stateId` observations | Principal-bound semantic or visual `state_id` states |
| One normalized outline | Semantic normalized tree only; pixels remain a separate visual state |
| Resource-key scheduler and epochs | Multi-key scheduler, fairness, deadlines, and one desktop physical-input lock |
| Native helper retained looks | Worker-slot- and worker-generation-owned look records |
| Progressive disclosure | Search, expand, inspect, read-text, conditional semantic wait, and visual zoom |
| Checked `act_ui` transaction | Canonical `/actions` transaction with 1–20 sequential actions |
| `worked` / `didnt` / `unknown` | Separate admission, dispatch, verification, cleanup, and successor facts |
| Optional semantic postcondition | Per-action or batch expectation plus confidence-triggered verification |
| Same-contract desktop and CDP roots | Browser-page roots delegate to existing Browser Use ownership |
| One helper process per platform | Fixed supervised AX pool plus screenshot/input adapters |

NeMoCUA intentionally does not copy Pi's fused desktop observation behavior,
in-process extension transport, browser-process ownership, or exact retention
implementation.

<a id="recommended-logical-module-ownership"></a>
## 16. Recommended logical module ownership

The new `computer_controller/` package uses logical modules with one-way
dependencies:

```text
api/
  health, roots, screenshot, accessibility, actions,
  mouse/keyboard canonical adapters, clipboard, recording

core/
  coordinator        request work loop and transaction ownership
  identities         typed IDs and principal/service binding
  roots              registry, ranking, reconciliation, generations
  states             semantic/visual stores and retention
  scheduler          resource leases, epochs, fairness, physical-input lock
  reconciler         hydration, grounding, successor stabilization/diff
  verifier           baselines, evidence jobs, joined boundaries
  outcomes           common dispatch/verification/cleanup envelopes
  idempotency        request binding and result replay

workers/
  ax_supervisor      fixed slots, health, queues, deadlines, restart
  ax_protocol        private pipe envelopes and normalized worker results

platform/
  common contract
  linux adapters
  windows adapters
  macOS adapters

integrations/
  browser_use        existing-session/target delegation
  recording          correlation and artifact lifecycle
```

Routers validate transport concerns and call the coordinator. Platform code
executes normalized plans. Neither layer owns state transitions independently.

<a id="architectural-rules-for-the-new-service"></a>
## 17. Architectural rules for the new service

- Keep one authoritative Computer Interaction coordinator while its state is in
  memory.
- Do not modify or import runtime ownership from `computer_controller/legacy/`,
  `browser_controller/`, or `terminal_controller/`.
- Package the service independently as `computer_controller`, listen
  on port `8003` by default, and keep existing all-service startup unchanged.
- Do not run the existing and new desktop controllers against one interactive
  desktop concurrently.
- Never dispatch native input directly from an HTTP route.
- Never interpret a semantic ref without its semantic `state_id`.
- Never interpret a coordinate without its visual state's transforms.
- Never silently cross from semantic to visual execution or vice versa.
- Never fuse semantic and visual observations inside the service.
- Keep wait policy and fixed delays in agent/client orchestration; expose only
  bounded, evidence-producing conditional semantic wait in the service.
- Treat root mappings, saved states, and native looks as different objects.
- Route native continuations to the exact owner slot and worker generation.
- Use worker count for capacity and the scheduler for ordering.
- Advance a resource epoch after mutation dispatch, including uncertain
  dispatch, before waiting for final provider readback.
- Require epoch equality by default. Allow a bounded epoch gap only for an
  explicitly authorized operation with a safe re-resolution path, never for a
  coordinate action after known geometry mutation.
- Hold the physical-input lock across final preflight, complete event delivery,
  and cleanup.
- Validate the complete action batch before its first side effect.
- Report partial commitment instead of promising rollback atomicity.
- Start verification before dispatch when possible and join it before its
  relevant boundary completes.
- Keep dispatch evidence and verification evidence separate.
- Capture successors when policy, deadline, and capability allow, in the base
  lane unless an explicit expectation requests a distinct evidence state.
- Return a bounded successor view when semantic identity is too weak for a
  trustworthy diff.
- Never automatically replay an uncertain non-idempotent action.
- Keep Browser Use, Terminal Use, and Recording lifecycle authority in their
  existing services.
- Redact sensitive payloads from logs, traces, metrics, audits, and recording
  action maps.

<a id="implementation-sequence"></a>
## 18. Implementation sequence

The authoritative sequencing and task dependency graph are in the
[phased implementation plan](./implementation-plan.md).

Architecturally, Phase 1 delivers the complete vertical backbone in the new
sibling package: physical input safety, identities, roots, separate state
stores, resource scheduling, semantic and visual adapters, strict
reconciliation, the common coordinator, idempotency, canonical HTTP adapters,
and basic successors. This produces a
usable observe/query/act loop before capacity and advanced features are added.

Subsequent phases extend that same path with worker capacity and derived
observations, richer reconciliation and diffs, joined verification,
cross-service integrations, and finally opt-in client adoption and release
hardening. No phase introduces a temporary execution architecture.

Each phase must leave all existing service source, routes, executables, tests,
and default startup behavior unchanged. The new service has one execution
architecture from Phase 1 onward.
