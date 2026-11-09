# NeMoCUA phased implementation plan

**Status:** proposed delivery plan

**Prepared:** 2026-07-17

**Updated:** 2026-07-20

**Document role:** authoritative for delivery phases, work-package boundaries,
dependencies, and phase exit gates. It does not redefine behavior or schemas.

**Companion documents:**

- [`services-design.md`](./services-design.md) is authoritative for behavioral
  requirements and safety invariants.
- [`services-architecture.md`](./services-architecture.md) is authoritative for
  component boundaries and state ownership.
- [`contract.md`](./contract.md) is authoritative for public and internal
  interfaces.

If this plan appears to conflict with a companion document, implementation
stops at that boundary until the owning document and this plan are updated in
the same change.

<a id="delivery-objectives"></a>
## 1. Delivery objectives

The implementation is divided into six phases. Phase 1 is intentionally a
vertical product slice: it installs the shared backbone and leaves a usable
Computer Interaction sibling service, rather than delivering disconnected
infrastructure.
Later phases add capacity, richer state reconciliation, verification,
integrations, and final opt-in adoption without replacing the Phase 1 execution
path.

The plan follows these rules:

1. There is one coordinator, scheduler, state model, and platform-adapter seam
   from Phase 1 onward.
2. Every phase ends with a runnable service and a documented capability set.
3. A partially implemented capability is not advertised. Requests that need a
   later-phase feature fail before dispatch with a typed capability error.
4. Every work package includes its own unit, schema, fault, and redaction tests
   where applicable. A final integration task does not inherit missing unit
   test work from other tasks.
5. Each task is intended for one engineer and one focused merge request. When
   an adapter task spans several operating systems, split it into one subtask
   per platform behind the same frozen interface.
6. Tasks integrate only through contracts owned by `contract.md`; temporary
   untyped dictionaries and direct calls around an owning module are not
   acceptable integration shortcuts.
7. All production code lands under the new `computer_controller/` package and
   independent build/startup path. Existing service source, routes,
   executables, tests, and default runners remain unchanged.
8. New convenience routes are canonical adapters to `/actions`; they never
   preserve ambient current-pointer or parser-index behavior.
9. The existing and new desktop-control executables are never qualified
   against the same concurrently controlled interactive desktop.

<a id="phase-1-usable-definition"></a>
## 2. What “usable after Phase 1” means

Phase 1 is complete only when an authenticated client can perform both of
these end-to-end loops on every platform that the service reports ready:

```text
discover root
-> capture visual state
-> submit state-bound pointer or focused-keyboard actions
-> receive dispatch, cleanup, epoch, and basic successor facts
-> explicitly observe again or continue from the returned successor
```

```text
discover root
-> capture semantic state
-> search/expand/inspect/read retained content
-> submit a provider-native semantic action
-> receive dispatch, cleanup, epoch, and basic successor facts
-> explicitly observe again or continue from the returned successor
```

### Phase 1 required capabilities

- authenticated liveness, readiness, and honest capability reporting;
- root discovery with stable root identity and generation;
- immutable, principal-bound semantic and visual states with independent
  retention;
- cached semantic search, expand, inspect, and read-text operations;
- strict state hydration, lane validation, epoch equality, semantic-ref
  resolution, coordinate transforms, geometry checks, hit testing, occlusion
  refusal, and visual focus preflight;
- one canonical `POST /actions` path for all supported non-integration actions;
- physical-input serialization and paired cleanup across every new-service
  pointer/keyboard route;
- resource leases, mutation epoch advancement, deadlines, cancellation before
  dispatch, and bounded queues;
- common outcome envelopes that keep admission, grounding, dispatch,
  verification, cleanup, and successor facts separate;
- mutation idempotency that joins or replays the stored result rather than
  replaying native input;
- a basic same-lane successor at the final transaction boundary when capture
  succeeds. Semantic refs need not yet be stabilized and fine-grained diffs
  may report `unreliable` or `unavailable`;
- canonical new-service adapters for mouse, keyboard, and accessibility routes
  that supply an explicit state and target;
- redacted logs, bounded telemetry, and end-to-end stale-state and concurrency
  tests.

### Explicit Phase 1 limits

- A new service-owned supervised accessibility worker may operate as slot 0. The
  fixed multi-worker pool and cross-slot capacity arrive in Phase 2, but Phase
  1 records slot and generation so the state format does not change later.
- Semantic wait/live refresh, visual zoom, node crops, and derived-observation
  artifact management arrive in Phase 2. Phase 1 already supports bounded
  base-capture artifacts and cached progressive semantic reads.
- Semantic `type_text` with a semantic reference remains unsupported in Phase
  1. Its default append behavior requires a provider-neutral append operation;
  explicit `set_text` remains the Phase 1 replacement operation. Phase 2 adds
  the worker contract, provider capability mappings, and conformance coverage.
- Advanced live semantic re-resolution, reference stabilization, and rich
  semantic or visual diffs arrive in Phase 3. Phase 1 fails closed when exact
  safe grounding is unavailable.
- Explicit expectations and low-confidence automatic verification arrive in
  Phase 4. Until then, an action request that would require verification is
  rejected at admission; it is never silently executed without verification.
- Application/window lifecycle, clipboard, Browser Use delegation, and
  recording correlation arrive in Phase 5.
- Opt-in client adoption and general-availability hardening arrive in Phase 6.

Phase 1 is therefore usable for controlled pilot and integration workflows,
but it is not the final feature-complete or general-availability release.

<a id="phase-overview"></a>
## 3. Phase overview

| Phase | Outcome | Main additions | Exit milestone |
|---|---|---|---|
| 1. Usable state-bound core | Safe semantic and visual observe/query/act loops | identities, roots, states, scheduler, input lock, reconciler, coordinator, idempotency, basic successors | Core usable release |
| 2. Capacity and observation depth | Core scales and exposes deeper bounded evidence | fixed AX pool, worker-owned looks, live semantic wait/refresh, semantic append text, zoom, node crops, artifacts, backpressure | Capacity release |
| 3. Rich reconciliation and successors | Actions survive safe UI evolution and return useful state changes | live re-resolution, stabilization, diffs, successor policy, uncertainty hardening | Reconciliation release |
| 4. Verification and evidence | Effects can be checked without confusing dispatch with success | verifier jobs, baselines, semantic/visual conditions, confidence triggers, joined evidence | Verified-action release |
| 5. Service integrations | Remaining service-owned capabilities use the same backbone | lifecycle, clipboard, Browser Use, recording | Feature-complete release |
| 6. Adoption and GA | The isolated executable is production-ready without changing existing services | opt-in client adoption, isolation checks, platform parity, load/security/operations | General availability |

Phases are ordered release gates. Within a phase, the tasks below may run in
parallel whenever their listed start dependencies are satisfied. A later-phase
task may be prototyped behind an unadvertised feature gate, but it cannot merge
in a form that bypasses an earlier-phase owner or changes a frozen interface
without updating the contract.

<a id="task-contract"></a>
## 4. Contract for every implementation task

Every task is considered self-contained only when its merge request contains:

- the production code owned by that task and no unrelated feature expansion;
- strict typed interfaces at every touched module boundary;
- unit and serialization tests, plus platform fixtures when native behavior is
  involved;
- negative tests for authorization, bounds, deadlines, stale identity, and
  unsupported capabilities that apply to the task;
- fault tests for any path that can begin a native mutation;
- logs, metrics, traces, and audit fields using only the permitted redacted
  schemas;
- capability/readiness updates so incomplete behavior cannot be advertised;
- documentation updates when a public behavior, configuration, schema, or
  operational procedure changes;
- no direct route-to-platform call and no second scheduler, state store,
  idempotency path, or input lock;
- all production changes contained in `computer_controller/` and its opt-in
  build/startup assets, with regression snapshots proving existing services
  and default runners are unchanged.

“Start after” identifies the minimum interface that must be frozen before an
engineer begins. Engineers may use contract fixtures and fakes while sibling
tasks are in progress. “Merge after” identifies the code that must already be
on the integration branch before the task can be enabled.

<a id="phase-1-usable-state-bound-core"></a>
## 5. Phase 1 — Usable state-bound core

### Goal

Deliver the new service's execution backbone and a useful semantic and visual
vertical slice. This phase excludes unsafe interleaving and ambient global
state from the new architecture through explicit roots, immutable
observations, state-bound actions, and honest results.

### Work packages

Standalone execution briefs and current status are maintained in the
[Phase 1 task board](./implementation/phase-1/README.md).

| ID | Work package | Start after | Merge after |
|---|---|---|---|
| [P1-01](./implementation/phase-1/p1-01-contract-models-and-core-module-seams.md) | Contract models and core module seams | none | none |
| [P1-02](./implementation/phase-1/p1-02-physical-input-safety-and-cleanup.md) | Physical-input safety and cleanup | none | none |
| [P1-03](./implementation/phase-1/p1-03-identities-and-root-registry.md) | Identities and root registry | P1-01 interfaces | P1-01 |
| [P1-04](./implementation/phase-1/p1-04-semantic-and-visual-state-stores.md) | Semantic and visual state stores | P1-01 interfaces | P1-01, P1-03 |
| [P1-05](./implementation/phase-1/p1-05-resource-scheduler-epochs-and-fairness.md) | Resource scheduler, epochs, and fairness | P1-01 interfaces | P1-01, P1-02, P1-03 |
| [P1-06](./implementation/phase-1/p1-06-common-visual-observation-and-input-pipeline.md) | Common visual observation and input pipeline | P1-01 interfaces | P1-03, P1-04, P1-05 |
| [P1-06-LNX](./implementation/phase-1/p1-06-lnx-platform-visual-adapter.md) / [P1-06-WIN](./implementation/phase-1/p1-06-win-platform-visual-adapter.md) / [P1-06-MAC](./implementation/phase-1/p1-06-mac-platform-visual-adapter.md) | Platform visual adapter conformance | P1-06 adapter contract | P1-05, P1-06 |
| [P1-07](./implementation/phase-1/p1-07-common-semantic-observation-and-action-pipeline.md) | Common semantic observation and action pipeline | P1-01 interfaces | P1-03, P1-04, P1-05 |
| [P1-07-LNX](./implementation/phase-1/p1-07-lnx-platform-semantic-provider.md) / [P1-07-WIN](./implementation/phase-1/p1-07-win-platform-semantic-provider.md) / [P1-07-MAC](./implementation/phase-1/p1-07-mac-platform-semantic-provider.md) | Platform semantic provider conformance | P1-07 worker contract | P1-05, P1-07 |
| [P1-08](./implementation/phase-1/p1-08-strict-reconciler-and-execution-plans.md) | Strict reconciler and execution plans | P1-01 interfaces | P1-03 through P1-07 and one enabled platform pair |
| [P1-09](./implementation/phase-1/p1-09-coordinator-outcomes-and-basic-successors.md) | Coordinator, outcomes, and basic successors | P1-01 interfaces | P1-04 through P1-08 |
| [P1-10](./implementation/phase-1/p1-10-mutation-idempotency.md) | Mutation idempotency | P1-01 interfaces | P1-09 |
| [P1-11](./implementation/phase-1/p1-11-http-surface-and-canonical-adapters.md) | HTTP surface and canonical adapters | P1-01 interfaces | P1-03 through P1-10 |
| [P1-12](./implementation/phase-1/p1-12-security-observability-and-diagnostics.md) | Security, observability, and diagnostics | P1-01 interfaces | P1-03 through P1-11 |
| [P1-13](./implementation/phase-1/p1-13-core-end-to-end-qualification.md) | Core end-to-end qualification | all Phase 1 interfaces | P1-01 through P1-12 |

#### P1-01 — Contract models and core module seams

**Owns:** strict Pydantic models, discriminated unions, shared scalars, runtime
configuration validation, public envelopes, internal protocols, and test
fixtures for the Phase 1 subset.

**Deliverables:** implement contract version 1 models needed by Phase 1;
generate or snapshot OpenAPI; define interfaces for roots, stores, scheduler,
reconciler, coordinator, idempotency, and adapters; provide fakes so sibling
tasks can work independently; scaffold the isolated `computer_controller/`
package, configurable-port launcher, and independent PyInstaller specification.

**Acceptance:** unknown fields and invalid unions are rejected; all models
round-trip through JSON; NaN, infinity, over-limit values, mixed-lane actions,
and mixed expectation placement fail; later-phase actions and expectation
fields parse but resolve to `unsupported_capability` rather than an untyped
error.

#### P1-02 — Physical-input safety and cleanup

**Owns:** the per-desktop physical-input primitive and the normalized paired
cleanup path used by new-service platform calls.

**Deliverables:** route every new-service pointer and system-keyboard path through
one desktop lock; hold it across move-plus-click, drag, hotkey, and paired hold;
track pressed buttons/modifiers by internal owner; add bounded cleanup on
exception, timeout, cancellation, and shutdown; eliminate shared screenshot
temporary names.

**Acceptance:** two concurrent click/drag/key sequences cannot interleave;
cleanup runs after injected adapter failures; readiness reports unresolved held
input; tests prove there is no input-producing bypass. This safety task may
merge before the rest of Phase 1.

#### P1-03 — Identities and root registry

**Owns:** typed IDs, principal/service binding, root discovery normalization,
root generations, registry retention, and retirement.

**Deliverables:** generate request, service, root, state, transaction, run,
look, and recording-compatible IDs; reconcile provider root descriptors by
native identity; preserve stable roots through metadata refresh; reject PID or
surface reuse; expose bounded root list records.

**Acceptance:** roots survive harmless title/bounds metadata refresh, receive a
new generation after ambiguous replacement, retire when the native surface
disappears, and cannot be accessed across principals or service instances.

#### P1-04 — Semantic and visual state stores

**Owns:** common state headers, lane-specific immutable payload stores,
retention, authorization, eviction events, and cached read leases.

**Deliverables:** implement independent semantic and visual limits; store
resource epoch, root generation, transforms, worker slot/generation, and
predecessor lineage; retain complete bounded semantic trees and reference
tables; retain encoded visual payloads and geometry; expose typed get/put and
eviction operations.

**Acceptance:** states are immutable, principal-bound, lane-specific, and
bounded by count/bytes/TTL; semantic state contains no image and visual state
contains no AX tree; a semantic outline can remain readable after its native
look becomes unactionable; eviction never changes another state's contents.

#### P1-05 — Resource scheduler, epochs, and fairness

**Owns:** ordered multi-resource leases, queues, strict epoch equality,
mutation advancement, deadlines, cancellation before dispatch, and the
physical-input token integration.

**Deliverables:** implement canonical resource keys; deterministic lexical
acquisition; bounded per-owner/global/resource queues; writer barriers and
owner fairness; lease release; immediate epoch advancement after affirmative
or uncertain mutation start; one input token per desktop backed by P1-02.

**Acceptance:** same-resource writes remain ordered, independent cached reads
overlap, multi-resource requests do not deadlock, queued cancellation has no
side effect, deadline includes queue time, and uncertain dispatch advances the
epoch exactly once.

#### P1-06 — Common visual observation and input pipeline

**Owns:** screenshot capture normalization, visual geometry/transforms, real
cursor metadata, strict visual grounding primitives, normalized
pointer/keyboard commands, and the shared platform conformance fixtures.

**Deliverables:** create visual states from screenshots; record capture,
display, model, and desktop transforms; implement bounds, current-root
geometry, hit-test, occlusion, and focus-owner checks; implement supported
visual pointer, scroll, typing, key, hotkey, and hold actions through the
physical-input token; return typed dispatch/readback facts.

**Acceptance:** coordinate transforms have golden tests; common fixtures cover
out-of-bounds, occluded, moved-window, and wrong-focus refusal; semantic data
is never used to choose a visual target. Native behavior is provided by the
separate platform subtasks.

#### P1-06-{LNX,WIN,MAC} — Platform visual adapter conformance

**Owns:** one operating system's screenshot, geometry, hit-test, occlusion,
focus, pointer, wheel, and keyboard translation behind the P1-06 interface.

**Deliverables:** adapt the existing Linux, Windows, or macOS implementation;
declare exact supported operations; return typed native facts and cleanup;
run the shared visual fixtures on that platform. Each suffix is an independent
engineer assignment and merge request.

**Acceptance:** the adapter passes the P1-06 suite in its VM, moves the real
system pointer only for visual pointer actions, refuses unsupported preflight
capabilities, and contains no scheduler or state-store logic.

#### P1-07 — Common semantic observation and action pipeline

**Owns:** Phase 1 supervised-worker protocol, normalized semantic trees, folded
outlines, cached progressive operations, exact ref lookup, normalized semantic
commands, and shared provider conformance fixtures.

**Deliverables:** capture a semantic state and immutable native look; record
slot 0 and worker generation; implement search, expand, inspect, and read-text
over retained state; map supported semantic actions only through advertised
AX/UIA/AT-SPI operations; return typed native start/return/readback facts.

**Acceptance:** large trees return bounded initial views while cached search
finds retained nodes; reads obey paging and redaction; stale look or worker
generation fails closed; semantic actions never move the system pointer or
fall back to coordinates. Native behavior is provided by the separate
platform subtasks.

#### P1-07-{LNX,WIN,MAC} — Platform semantic provider conformance

**Owns:** one operating system's AT-SPI, UIA, or AX observation and semantic
action translation behind the P1-07 worker protocol.

**Deliverables:** adapt the provider to emit normalized bounded trees,
capabilities, look IDs, native start/return facts, and safe readback; implement
only advertised provider-native actions; run the shared semantic fixtures.
Each suffix is an independent engineer assignment and merge request.

**Acceptance:** the provider passes the P1-07 suite in its VM, never exports
native objects, never crosses into pixels or system input, and invalidates its
look on worker-generation change.

#### P1-08 — Strict reconciler and execution plans

**Owns:** complete transaction admission, state hydration, lane/capability
validation, exact target grounding, precondition planning, and resource-claim
construction.

**Deliverables:** validate all actions before the first side effect; hydrate
and authorize state/root/look identities; require epoch equality; resolve
semantic refs or visual transforms; invoke the P1-06 preflight checks; reject
unsupported verification and integration requirements; produce one immutable
typed execution plan or one typed admission error.

**Acceptance:** mixed lanes, stale states, stale resource epochs, missing looks,
unsupported provider operations, ambiguous identity, invalid transforms,
impossible deadlines, and later-phase requirements all fail before lease
acquisition or dispatch. The reconciler never calls a platform adapter itself.

#### P1-09 — Coordinator, outcomes, and basic successors

**Owns:** the transaction work loop, ordered execution, scheduler/adapter
composition, action boundaries, cleanup ownership, basic final successor
capture, and common result envelopes.

**Deliverables:** execute 1–20 prevalidated actions sequentially; stop at a
known partial-commitment boundary; advance epochs after mutation dispatch;
always join cleanup; capture one final same-lane successor when deadline and
capability allow; populate `verification.status=not_requested`; preserve
affirmative dispatch facts even when later readback or successor capture
fails.

**Acceptance:** action 3 failure reports actions 1–2, the action 3 failure, and
remaining `not_run`; no task survives the response; successors have new state
IDs and predecessor lineage; missing successor is explicit and does not erase
dispatch facts; uncertain mutation is never auto-replayed.

#### P1-10 — Mutation idempotency

**Owns:** request canonicalization, idempotency reservation, duplicate joining,
complete result retention, conflicts, expiry, and bounded cleanup.

**Deliverables:** bind records to principal, route, canonical request hash,
service instance, and key; reserve before mutation; allow one in-flight owner;
join concurrent duplicates; replay the complete bounded result including an
unknown outcome; reject a reused key with different input.

**Acceptance:** concurrent duplicates produce one native dispatch; a duplicate
after completion returns the same bounded result with only the required replay
marker changed; active-owner expiry produces a fenced uncertainty tombstone;
conflict and expiry are typed; service restart does not pretend an old record
is safe to replay.

#### P1-11 — HTTP surface and canonical adapters

**Owns:** FastAPI transport, authentication/scopes, request context, health and
capability endpoints, canonical Phase 1 routes, and new-service adapter
translations.

**Deliverables:** expose roots, screen geometry, visual capture, semantic
snapshot/cached reads, base-capture artifacts required by inline bounds, and
`POST /actions`; translate new mouse/keyboard/accessibility convenience routes
into exactly one canonical action; do not expose current-pointer,
parser-index, or bounding-box-conversion behavior; keep HTTP success distinct
from action success.

**Acceptance:** no router imports a native adapter; OpenAPI matches P1-01;
adapter tests prove canonical translations; unavailable Phase 2–5
features are absent from capabilities and return typed pre-dispatch errors;
liveness does not claim readiness; existing service route snapshots are
unchanged.

#### P1-12 — Security, observability, and diagnostics

**Owns:** cross-cutting authorization enforcement, redaction, audit events,
bounded trace/metric fields, diagnostics, and readiness aggregation.

**Deliverables:** enforce state/root/idempotency ownership at module boundaries;
redact bearer tokens, image bytes, AX text, typed text, clipboard content, and
future JavaScript fields; add low-cardinality stage metrics; expose scheduler,
store, worker-slot-0, and held-input readiness without leaking sensitive
values.

**Acceptance:** golden tests prove sensitive payloads do not serialize into
logs, errors, traces, metrics, audit events, diagnostics, or action maps;
another principal's opaque ID is rejected; debug endpoints cannot dispatch
input.

#### P1-13 — Core end-to-end qualification

**Owns:** the Phase 1 release fixture, supported-platform journeys, concurrency
and fault matrix, deployment smoke test, and capability manifest.

**Deliverables:** run visual and semantic end-to-end loops; exercise stale
state, duplicate idempotency, two-owner input contention, worker loss,
deadline, cancellation, and partial commitment; document deployment and known
Phase 1 limits; verify canonical adapters and direct canonical routes use the
same coordinator; prove the new package, binary, port, and opt-in startup are
isolated from existing services.

**Acceptance:** all Phase 1 required capabilities pass on every platform
advertised ready; a clean deployment can complete both usable journeys; no
deferred capability is advertised; failure injection leaves no stuck input,
lease, worker task, or unbounded queue.

### Phase 1 parallel execution

```text
P1-01 contract seams ─┬─> P1-03 roots ───────────────┐
                      ├─> P1-04 stores ──────────────┤
                      ├─> P1-06 visual common ───────┤
                      │       └─> platform adapters  │
                      ├─> P1-07 semantic common ─────┤
                      │       └─> platform providers │
                      └─> P1-12 security scaffolding │
                                                    ├─> P1-08 reconciler
P1-02 input safety ─────> P1-05 scheduler ──────────┘        │
                                                              v
                                          P1-09 coordinator/outcomes
                                                   ├─> P1-10 idempotency
                                                   └─> P1-11 HTTP/adapters
                                                              │
                                                              v
                                                   P1-13 qualification
```

P1-06 and P1-07 can begin against P1-01 fakes while roots, stores, and the
scheduler are implemented. They merge only after those owners exist. P1-12
adds tests and middleware incrementally rather than waiting until the end.

### Phase 1 exit gate

- Both usable journeys pass on all advertised platforms.
- Every system-input route uses one physical-input token and cleanup path.
- Every model-originated mutation names an immutable state and explicit target.
- Stale epoch, wrong principal, wrong lane, evicted look, changed visual
  geometry, occlusion, and wrong focus refuse before dispatch.
- Duplicate idempotent requests never duplicate native mutation.
- Basic final successors are usable as states, even when rich diffs are not.
- Verification-dependent requests fail before dispatch until Phase 4.
- Phase 1 OpenAPI, serialization, redaction, fault, and deployment tests pass.

<a id="phase-2-capacity-and-observation-depth"></a>
## 6. Phase 2 — Capacity and observation depth

### Goal

Scale the Phase 1 semantic path without changing its ownership model, complete
the deferred semantic append-text path, and add bounded live/derived observation
features. All action ordering remains in the scheduler; worker count adds
capacity, not a second concurrency authority.

### Work packages

| ID | Work package | Depends on | Self-contained result |
|---|---|---|---|
| P2-01 | Fixed slot-aware AX supervisor | Phase 1 semantic adapter | configured 1–32 worker slots with health/restart |
| P2-02 | Worker-owned native looks and continuations | P2-01 | exact slot/generation routing and selective invalidation |
| P2-03 | AX queues, backpressure, fairness, and metrics | P2-01 | bounded supervisor/slot admission integrated with deadlines |
| P2-04 | Live semantic refresh and wait | P2-02, P2-03 | refreshed expand and state-producing semantic wait |
| P2-05 | Semantic append-text operation | P2-02 and Phase 1 semantic providers | capability-gated semantic `type_text` without read-concatenate-replace or system-input fallback |
| P2-06 | Visual zoom, node crop, and artifacts | Phase 1 visual/store interfaces | derived visual lineage and bounded artifact retrieval |
| P2-07 | Capacity and observation qualification | P2-01 through P2-06 | worker-count, crash, load, semantic append, and derived-observation release gate |

#### P2-01 — Fixed slot-aware AX supervisor

Implement startup-only `AX_WORKER_COUNT`, create exactly the configured number
of serial worker slots, validate configuration before readiness, supervise
heartbeats and hard deadlines, and replace failed slots without resizing the
pool. Tests cover 1, 2, 8, and 32 workers and invalid configuration.

#### P2-02 — Worker-owned native looks and continuations

Assign every native look to one slot and generation; route scoped reads and
actions to that owner; reject owner mismatch; invalidate only the failed
slot's looks on replacement; keep normalized cached semantic state readable
when policy permits. Tests prove native objects never cross process boundaries.

#### P2-03 — AX queues, backpressure, fairness, and metrics

Add bounded per-slot and supervisor queues, deadline-aware admission, owner
fairness, cancellation before dispatch, queue-depth/readiness diagnostics, and
low-cardinality metrics. Tests prove pool capacity cannot reorder same-root
writes or cause a timed-out mutation to be retried.

#### P2-04 — Live semantic refresh and wait

Add explicitly refreshed expand operations and semantic wait polling/event
handling that create immutable successor states. Continuations preserve query
semantics, deadlines bound every native call, and polling never extends state
actionability or bypasses the owning slot. Evaluate the base state first, pin
it for the accepted wait, use short-lived observation leases rather than
holding a lease while idle, keep root identity/generation fixed, and ensure no
polling task survives cancellation or response. Build the shared semantic
predicate foundation for text, node-existence, and state waits; Phase 4
verification extends and reuses it. Agent/client orchestration owns condition
choice, retry, fallback, and fixed delays; the service exposes no
fixed-duration action.

#### P2-05 — Semantic append-text operation

Freeze the semantic append/replace and `interval_ms` behavior before extending
the worker protocol. Add an explicit provider-neutral append-text operation and
advertised capability instead of implementing append as read, concatenate, and
`set_text`. Route semantic `type_text` with `replace=false` through that
operation; define the exact `replace=true` mapping without changing the
explicit Phase 1 `set_text` action. Each AT-SPI, UIA, and AX provider implements
and advertises only semantics it can guarantee. Unsupported providers fail
before native mutation, and no semantic path falls back to system keyboard
input. Tests cover append, replacement, interval handling, protected and
unreadable values, stale looks, provider refusal, native uncertainty, bounded
readback, and the absence of read-concatenate-replace races.

#### P2-06 — Visual zoom, node crop, and artifacts

Implement visual zoom with derived-to-base and base-to-desktop transforms;
implement node crops only from explicitly supplied semantic and visual states
for the same root; add bounded, owner/scope-bound artifact retrieval. Tests
prove lane identities remain separate and transform round trips stay within
declared rounding tolerance.

#### P2-07 — Capacity and observation qualification

Run pool crash/restart, owner-pinning, queue saturation, deadline, memory
retention, live wait, semantic append, zoom, crop, and artifact authorization
tests across the supported VM sizing matrix. Publish measured queue/capture
limits and confirm that capability endpoints report configured values.

### Phase 2 exit gate

- The configured worker count is exact and independent of detected CPU count.
- Independent semantic roots can use different workers while same-root writes
  remain scheduler-ordered.
- One worker failure invalidates only its native looks.
- Live semantic wait/refresh and visual derived states are bounded and
  authorized.
- Semantic `type_text` preserves its requested append or replace behavior on
  every provider that advertises the operation and never falls back to system
  input.
- Saturation returns `resource_busy` before accepting work that cannot meet its
  deadline.

<a id="phase-3-rich-reconciliation-and-successors"></a>
## 7. Phase 3 — Rich reconciliation and successors

### Goal

Make state-bound actions more resilient to safe, explainable UI evolution and
return useful successor changes without weakening Phase 1 refusal rules.

### Work packages

| ID | Work package | Depends on | Self-contained result |
|---|---|---|---|
| P3-01 | Extensible live grounding framework | Phase 1 reconciler, Phase 2 looks | typed exact/re-resolved/ambiguous grounding outcomes |
| P3-02 | Semantic re-resolution and stabilization | P3-01 | safe unique rematch and stable successor refs |
| P3-03 | Visual revalidation and lineage hardening | P3-01, P2-06 | final preflight parity and trustworthy transform lineage |
| P3-04 | Successor capture policy and boundaries | Phase 1 coordinator | per-action/batch same-lane successor scheduling |
| P3-05 | Semantic and visual diff engines | P3-02 through P3-04 | bounded reliable/unreliable diff results |
| P3-06 | Epoch-gap, cancellation, and uncertain-outcome hardening | P3-01, P3-04 | authorized bounded gaps and conservative fault semantics |
| P3-07 | Reconciliation qualification | P3-01 through P3-06 | cross-platform stale/ambiguous/diff/fault release gate |

#### P3-01 — Extensible live grounding framework

Extend the execution plan with typed grounding evidence and a controlled
re-resolution seam. Preserve exact Phase 1 grounding as the default. A live
resolver returns exactly one of exact, uniquely re-resolved, gone, ambiguous,
or unavailable and never chooses the first candidate.

#### P3-02 — Semantic re-resolution and stabilization

Match semantic nodes using provider identity plus compatible role, ancestry,
structure, and configured confidence/uniqueness thresholds. Stabilize public
refs only for one credible match; allocate new refs otherwise. Add fixtures for
reordered lists, duplicate labels, replaced controls, menus, and transient
dialogs.

#### P3-03 — Visual revalidation and lineage hardening

Extend final geometry, hit-test, occlusion, root-focus, and transform checks to
derived states and live re-resolution; preserve derived-state lineage through
zoom chains; add typed refusal evidence without exposing sensitive screen
content. This task may improve coverage and diagnostics but cannot relax Phase
1 safety checks.

#### P3-04 — Successor capture policy and boundaries

Generalize the Phase 1 final successor into explicit per-action and batch
boundaries driven by action type, remaining deadline, capability, and later
verification needs. Capture remains same-lane; failures are reported
independently from dispatch and cleanup.

#### P3-05 — Semantic and visual diff engines

Produce bounded semantic node changes from stabilized refs and bounded visual
changed regions from compatible geometry. Mark weak semantic identity
`unreliable` and return a folded outline; mark geometry-incompatible visual
diffs unavailable. Never manufacture a precise diff merely to satisfy a
response shape.

#### P3-06 — Epoch-gap, cancellation, and uncertain-outcome hardening

Add only explicitly authorized bounded epoch gaps with operation-specific safe
re-resolution; coordinate actions after geometry mutation remain equality-only.
Exercise cancellation after dispatch, worker timeouts, provider readback loss,
cleanup failure, and successor failure while preserving affirmative facts and
preventing replay.

#### P3-07 — Reconciliation qualification

Run cross-platform golden journeys for unique rematch, ambiguous refusal,
target disappearance, reordered trees, derived coordinates, unreliable diffs,
partial batches, uncertain native calls, and deadline clipping. Confirm that
the Phase 1 strict path remains behaviorally unchanged when advanced features
do not apply.

### Phase 3 exit gate

- Live re-resolution is unique, evidence-backed, and fail-closed.
- Successor refs remain stable only above the configured confidence and
  uniqueness thresholds.
- Diffs are bounded and explicitly unreliable/unavailable when appropriate.
- Authorized epoch gaps never apply to unsafe coordinate cases.
- Dispatch, cleanup, successor, and diff failures remain independent facts.

<a id="phase-4-verification-and-evidence"></a>
## 8. Phase 4 — Verification and evidence

### Goal

Add joined effect verification while keeping reconciliation, native dispatch,
and task-relevant success as separate concepts.

### Work packages

| ID | Work package | Depends on | Self-contained result |
|---|---|---|---|
| P4-01 | Verifier job lifecycle and baseline protocol | Phase 3 successor boundaries | bounded transaction-owned verifier jobs |
| P4-02 | Semantic verification conditions | P4-01, P2-04 | extended semantic predicate evaluator and evidence |
| P4-03 | Visual verification conditions | P4-01, Phase 2 visual states | region/template/stability evaluator and evidence |
| P4-04 | Evidence states and redacted evidence model | P4-01 | bounded evidence storage and serialization |
| P4-05 | Per-action/batch and confidence integration | P4-01 through P4-04 | baseline-before-dispatch and joined transaction results |
| P4-06 | Verifier observability, load, and fault handling | P4-05 | bounded jobs, deadlines, cancellation, and diagnostics |
| P4-07 | Verification qualification | P4-01 through P4-06 | condition, timing, security, and no-replay release gate |

#### P4-01 — Verifier job lifecycle and baseline protocol

Implement transaction-owned jobs, baseline creation before dispatch when
possible, polling/event arms, deadline clipping, cancellation, join, and final
status. No verifier task may outlive its action or batch boundary.

#### P4-02 — Semantic verification conditions

Extend the P2-04 semantic predicate foundation with role, value, focus,
selection, root, and expectation-only baseline semantics. Reuse its text,
node-existence, and state matching rather than creating a second evaluator.
Enforce bounded RE2-compatible matching, redaction, state ownership, and
preexisting-condition handling.

#### P4-03 — Visual verification conditions

Implement changed-region, template, and stable-region predicates using declared
metrics and normalized scores. Treat visual change only as visual evidence,
not proof of semantic task success.

#### P4-04 — Evidence states and redacted evidence model

Persist separate other-lane evidence states when explicitly requested; attach
bounded evidence items to results; retain source, timestamps, condition index,
and redacted summary without copying protected content into telemetry.

#### P4-05 — Per-action/batch and confidence integration

Allow either sparse per-action expectations or one batch expectation; reject
mixed placement; start low-confidence verification below the configured
threshold; keep automatic verification in the base lane; join before dependent
actions or the final batch boundary; never rewrite dispatch facts based on the
verification result.

#### P4-06 — Verifier observability, load, and fault handling

Add bounded verifier queues, stage timing, timeout/cancellation categories,
readiness impact, and fault injection for evidence-source loss. Metrics use
only bounded labels and never record expected or observed sensitive values.

#### P4-07 — Verification qualification

Test explicit conditions, the `0.7` default threshold boundary, missing
confidence, preexisting conditions, other-lane evidence, timeout,
inconclusive/failed/cancelled results, CPU pressure, and no surviving job.
Prove that failed or inconclusive verification never auto-replays a mutation.

### Phase 4 exit gate

- Baselines are established before relevant dispatch whenever possible.
- Per-action verification joins before a dependent next action; batch
  verification joins before response.
- Preexisting, verified, failed, inconclusive, and cancelled remain distinct.
- Automatic verification stays in the base lane.
- No verifier job or sensitive predicate value survives outside its permitted
  state/result boundary.

<a id="phase-5-service-integrations"></a>
## 9. Phase 5 — Service integrations

### Goal

Bring the remaining Computer Interaction capabilities and cross-service integrations
onto the same coordinator, scheduler, identity, outcome, verification, and
audit backbone.

### Work packages

| ID | Work package | Depends on | Self-contained result |
|---|---|---|---|
| P5-01 | Application and window lifecycle | Phase 3 reconciler/scheduler | policy-controlled launch, terminate, and window mutation |
| P5-02 | Clipboard and write-and-paste | Phase 1 input/scheduler, Phase 4 evidence | scoped clipboard routes and atomic dependent paste sequence |
| P5-03 | Browser roots, observations, and actions | Phase 3 state/reconciliation | delegation through existing authorized Browser Use targets |
| P5-04 | Browser JavaScript and verification | P5-03, Phase 4 verifier | privileged bounded JS and browser predicates |
| P5-05 | Recording correlation and artifact lifecycle | Phase 1 outcomes, Phase 4 evidence | principal-owned recording with redacted action maps |
| P5-06 | Integration scopes, audit, and failure translation | P5-01 through P5-05 | consistent auth/errors/epochs across integrations |
| P5-07 | Feature-complete qualification | P5-01 through P5-06 | lifecycle/clipboard/browser/recording release gate |

#### P5-01 — Application and window lifecycle

Implement policy-approved launch identifiers, termination, and supported
window state changes through normalized platform adapters and scheduler
resources. Never accept shell commands. Lifecycle mutations invalidate or
retire affected roots and advance the correct epochs.

#### P5-02 — Clipboard and write-and-paste

Implement separately scoped reads and writes, content bounds, redaction, and
the clipboard resource lock. `clipboard_write_and_paste` acquires clipboard
and desktop/root resources in deterministic order and holds the physical-input
token through the dependent paste and cleanup.

#### P5-03 — Browser roots, observations, and actions

Represent only an existing authorized Browser Use session and exact target as
a browser root; keep Browser Use authoritative for sessions, profiles, tabs,
and CDP; translate semantic observations/actions through typed adapter
messages; apply browser resource epochs and root generation invalidation.

#### P5-04 — Browser JavaScript and verification

Add the dedicated scope, source/result bounds, deadlines, audit metadata, and
typed result translation for `browser_javascript`; implement URL, DOM,
attribute, text, and load verification conditions; redact source and results
from ordinary telemetry.

#### P5-05 — Recording correlation and artifact lifecycle

Keep the existing `recording_id` lifecycle; bind start/stop/status/download to
the principal; add optional run/transaction/action/state correlations; redact
typed, clipboard, AX, image, and JavaScript payloads; report writer failure as
an independent warning/partial artifact state.

#### P5-06 — Integration scopes, audit, and failure translation

Apply the scope matrix at transport and owning-module boundaries; normalize
Browser Use, recording, clipboard, and lifecycle failures into typed safe
errors; verify epoch advancement and idempotency rules for each mutation;
extend audit schemas without introducing high-cardinality metric labels.

#### P5-07 — Feature-complete qualification

Run cross-service authorization, target replacement, clipboard contention,
lifecycle/root retirement, browser timeout, recording-writer crash, artifact
ownership, verification, and redaction scenarios. Confirm Browser Use,
Terminal Use, and Recording retain their existing lifecycle authority.

### Phase 5 exit gate

- All version 1 endpoint families are implemented or explicitly declared
  unsupported on a platform by capability.
- Browser Use sessions and Recording IDs retain their original owners.
- Clipboard and lifecycle mutations use scheduler resources and idempotency.
- JavaScript and sensitive integration payloads are bounded and redacted.
- Cross-service failure never fabricates local dispatch or verification facts.

<a id="phase-6-adoption-and-general-availability"></a>
## 10. Phase 6 — Adoption and general availability

### Goal

Enable clients to opt into the canonical state-bound contract, prove executable
and desktop isolation, prove platform parity, and finish operational release
gates without changing or deprecating existing services.

### Work packages

| ID | Work package | Depends on | Self-contained result |
|---|---|---|---|
| P6-01 | Agent/client opt-in adoption | Phase 5 feature completeness | selected clients use roots, lanes, progressive reads, and `/actions` |
| P6-02 | Executable and startup isolation qualification | P6-01 | existing artifacts and default runners are unchanged; new startup is opt-in |
| P6-03-LNX | Linux conformance | Phase 5 | Linux adapter and VM matrix certification |
| P6-03-WIN | Windows conformance | Phase 5 | Windows adapter and VM matrix certification |
| P6-03-MAC | macOS conformance | Phase 5 | macOS adapter and VM matrix certification |
| P6-04 | Performance and capacity qualification | Phase 5, platform tasks | measured SLOs, limits, and saturation behavior |
| P6-05 | Security and recovery qualification | Phase 5, platform tasks | threat, fault, cleanup, restart, and privacy gate |
| P6-06 | Operations and release package | P6-01 through P6-05 | deployment, rollback, dashboards, runbooks, and GA sign-off |

#### P6-01 — Agent/client opt-in adoption

Update clients to discover roots, select one lane, preserve state IDs, use
progressive semantic reads, send explicit targets through `/actions`, handle
partial/unknown results, consume successors, and avoid automatic retry of
uncertain mutations. Add adoption telemetry without sensitive payloads.

No existing client is forcibly migrated and no existing route is deprecated by
this project.

#### P6-02 — Executable and startup isolation qualification

Prove `computer_controller` is independently built, configured,
started, stopped, logged, and diagnosed. Snapshot existing service APIs and
artifacts, verify existing all-service runners do not start the new executable,
and verify opt-in startup refuses a port conflict. Qualify side-by-side testing
only on distinct desktops or VMs; never claim process-local locks arbitrate
same-desktop use with the existing Computer Use executable.

#### P6-03-LNX/WIN/MAC — Platform conformance

Each platform task independently runs the complete provider, input, geometry,
focus, occlusion, worker, lifecycle, clipboard, recovery, and privacy suite on
1, 2, 4, and 8-vCPU guests where applicable. A platform is advertised only
for the capabilities that pass; failures are not papered over by cross-lane
fallback.

#### P6-04 — Performance and capacity qualification

Measure root discovery, semantic traversal, screenshot encoding, scheduler
wait, native dispatch, successor capture, verification, artifacts, Browser Use,
and recording under representative concurrency. Tune only configuration and
implementation—not correctness limits—and document resource sizing and
`resource_busy` thresholds.

#### P6-05 — Security and recovery qualification

Run cross-principal ID abuse, scope escalation, malformed schema, decompression
and payload-bound, sensitive telemetry, worker crash, service restart, held
input, uncertain dispatch, queue exhaustion, Browser Use loss, and recording
writer failure tests. Verify recovery never replays an uncertain mutation.

#### P6-06 — Operations and release package

Publish deployment configuration, readiness semantics, dashboards, alerts,
cleanup and worker-restart runbooks, opt-in adoption/rollback instructions,
capability matrix, known limits, OpenAPI snapshot, and conformance evidence.
Require sign-off from API, platform, security, and operations owners.

### Phase 6 exit gate

- Opted-in clients use only the new state-bound contract.
- Existing service sources, route snapshots, executables, tests, and default
  runner behavior remain unchanged.
- New-service startup and same-desktop exclusion are documented and tested.
- Every advertised platform passes its complete capability matrix.
- Capacity limits and operational alerts are measured and documented.
- Security, recovery, redaction, and uncertain-outcome gates pass.
- Documentation, OpenAPI, deployment artifacts, and implementation agree.

<a id="cross-phase-dependencies"></a>
## 11. Cross-phase dependency map

```text
Phase 1: identities + roots + states + scheduler + adapters
                         │
                         v
                 reconciler + coordinator
                         │
                         v
              usable state-bound core release
                         │
             ┌───────────┴───────────┐
             v                       v
Phase 2: worker capacity       Phase 2: derived/live observation
             └───────────┬───────────┘
                         v
Phase 3: re-resolution + successor stabilization + diffs
                         │
                         v
Phase 4: baseline + verification jobs + joined evidence
                         │
                         v
Phase 5: lifecycle + clipboard + browser + recording
                         │
                         v
Phase 6: opt-in adoption + isolation + GA qualification
```

The dependency direction is architectural, not merely chronological:

- integrations consume the coordinator; they do not create special action
  loops;
- verification consumes successor/evidence capture; it does not own dispatch;
- reconciliation consumes roots, state, scheduler, and adapters; it does not
  replace them;
- the worker pool supplies capacity to semantic adapters; it does not decide
  action ordering;
- canonical adapter routes consume `/actions`; they never call native input.

<a id="parallel-engineering-guidance"></a>
## 12. Parallel engineering guidance

### Recommended ownership lanes

| Ownership lane | Primary tasks |
|---|---|
| Contract/API | P1-01, P1-11, schema portions of later integrations |
| Safety/scheduler | P1-02, P1-05, P2-03, P3-06 |
| Identity/state | P1-03, P1-04, P2-06, P3-04, P4-04 |
| Visual platform | P1-06, P2-06, P3-03, P3-05 visual, P4-03 |
| Semantic/worker | P1-07, P2-01 through P2-05, P3-02, P4-02 |
| Coordinator/reconciliation | P1-08 through P1-10, P3-01, P4-01, P4-05 |
| Integrations | P5-01 through P5-05, independently by service boundary |
| Quality/security/operations | P1-12/13, each phase qualification task, P6-04 through P6-06 |

### Merge discipline

1. Freeze a typed interface and contract fixture before parallel
   implementations start.
2. Use fakes owned by the interface package, not ad hoc mocks copied into each
   task.
3. Keep incomplete code behind an internal capability gate and default it off.
4. Require the owning module's contract tests in every consumer merge request.
5. Rebase on owner changes; do not locally fork an interface to unblock a
   merge.
6. Split platform work by adapter after the common suite exists.
7. Assign one integration owner per phase to resolve dependency order, but do
   not make that owner responsible for missing task-level tests.

<a id="release-and-change-control"></a>
## 13. Release and change control

Each phase produces:

- a capability manifest showing implemented, unavailable, and
  platform-specific capabilities;
- an OpenAPI/schema snapshot appropriate to that phase;
- a conformance report and fault-injection report;
- adoption notes from the prior phase;
- updated deployment configuration and readiness rules;
- an explicit list of deferred work mapped to a later task ID.

A phase may not close with an undocumented partial feature. A deferred feature
must remain unadvertised and return a typed pre-dispatch error. A safety,
ownership, or schema invariant cannot be deferred merely because the task is
scheduled later; the earlier phase must either satisfy the invariant for its
supported subset or refuse that operation.

Changes to phase boundaries require reviewing all three companion documents.
Changes to behavior update `services-design.md`; changes to ownership update
`services-architecture.md`; changes to interfaces update `contract.md`; this
plan then records the new delivery dependency and exit gate.
