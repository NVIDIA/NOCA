# P1-09 — Coordinator, outcomes, and basic successors

| Field | Value |
|---|---|
| Status | Done |
| Owner | Unassigned |
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | P1-01 coordinator interfaces |
| Merge dependencies | P1-04 through P1-08 |
| Last updated | 2026-08-27 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [action transaction](../../services-design.md#action-transaction-contract),
[outcome model](../../services-design.md#outcome-and-response-model),
[transaction architecture](../../services-architecture.md#one-action-transaction-creates-ordered-action-and-batch-boundaries),
[outcome contracts](../../contract.md#action-outcome-and-successor-contracts), and
[coordinator contracts](../../contract.md#coordinator-and-reconciler-internal-contracts).

<a id="goal"></a>
## Goal

Implement the one authoritative transaction work loop that composes
reconciliation, scheduling, adapters, cleanup, epoch advancement, basic
successor capture, and honest results.

<a id="outcome"></a>
## Expected outcome

`POST /actions` has a reusable service method that executes 1–20 actions in
order, reports partial commitment, never confuses dispatch with verification,
and leaves no transaction-owned task or input held after response.

<a id="scope"></a>
## Scope

- Create transaction/request context and call P1-08 once for complete
  admission.
- Acquire a retention hold from the plan-selected P1-04 lane store before any
  scheduler acquisition, and release it during structured cleanup.
- Acquire/release P1-05 leases and physical-input tokens in the plan's order.
- Repeat required final preflight under the lease/token.
- Dispatch normalized P1-06/P1-07 commands sequentially.
- Advance mutation epochs immediately after affirmative/unknown native start.
- Collect execution/readback, cleanup, warning, timing, and epoch facts.
- Stop at the first failed boundary and mark remaining actions `not_run`.
- Capture one final same-lane successor when policy, capability, and deadline
  allow; save through P1-04 with predecessor lineage.
- Return verification as `not_requested` in Phase 1.

### Out of scope

- Request idempotency storage, HTTP translation, rich diff/ref stabilization,
  per-action successor policy, or verifier jobs.

<a id="implementation-details"></a>
## Implementation details

Use structured transaction ownership so release/cleanup runs even when client
cancellation occurs after dispatch. Preserve affirmative facts if provider
readback, cleanup, or successor capture later fails. A missing successor is an
explicit warning/status, not evidence that the action did not dispatch.
Mutation uncertainty never triggers retry.

An accepted P1-08 plan is an admission snapshot, not execution authority.
Immediately after acceptance, derive the store solely from
`plan.base_state.header.lane` and establish a hold for
`plan.base_state.header.state_id`, using transaction/cancellation ownership.
If that hold fails, stop before lease or adapter work. Once held, acquire all
plan claims through P1-05, which atomically repeats binding authorization and
epoch equality. Resolve the exact semantic worker generation at provider
dispatch, and run every pending visual check under the physical-input token.
Release the state hold in the outer cleanup path after successor handling and
all transaction-owned work have joined.

<a id="implementation-plan"></a>
## Implementation plan

### Repository analysis

The prerequisite implementations provide most of the coordinator's leaf
operations, but P1-09 must close several composition seams before implementing
the work loop:

- P1-08 already returns an immutable `TransactionExecutionPlan` with one
  hydrated lane record, ordered per-action plans, aggregate resource claims,
  pending under-input-lock checks, mutation flags, and a final successor
  policy. It performs no retention, lease acquisition, or adapter call.
- P1-04 already implements lane-specific retention holds, immutable successor
  records, predecessor validation, and relation insertion. The hold must be
  selected only from `plan.base_state.header.lane`; probing both stores after
  admission would reopen lane ambiguity. Its unavailable-hold exception does
  not currently retain the expired/evicted/not-found reason, so the internal
  hold failure must be made typed before P1-09 can preserve the correct
  pre-dispatch error without leaking ownership information.
- P1-05 already provides atomic aggregate lease acquisition, exact-once epoch
  advancement keyed by lease/resource/action index, and one physical-input
  token per lease. Its physical session owns the authoritative uncertain-input
  ledger and release ordering.
- P1-06 already provides visual preflight, normalized pointer/keyboard request
  builders, dispatch-fact translation, and lane capture. P1-09 must supply the
  accepted root, lease ID, physical token ID, and the preflight checks updated
  to `passed` under that token.
- P1-07 already performs exact state/ref/look resolution against the live
  semantic worker generation and returns provider dispatch facts. Its current
  dispatch method advances the epoch internally but does not return the
  transition, and its observation method acquires a new lease. Both behaviors
  need a coordinator-facing seam so P1-09 can report the transition and capture
  a successor without recursively acquiring the transaction-owned resource.
- `ActionTransactionData` carries the public facts, while `WarningObject`
  lives at the envelope boundary. The frozen `Coordinator.execute(plan)` seam
  currently carries neither a live cancellation object nor warnings. A small
  internal result/signature amendment is therefore required; warnings must not
  be reconstructed later by the HTTP layer.
- `ResourceScheduler.release_physical_token` currently returns no value even
  though the physical authority computes the definitive bounded
  `CleanupResult`. Returning that result is backward-compatible for existing
  callers that ignore it and prevents the coordinator from guessing cleanup
  status from planned keys or buttons.
- At initial planning, production lifespan wired the scheduler, root registry,
  visual store, and Linux visual adapter only. The rebased P1-09 composition
  now selects the admitted Linux or Windows visual provider/backend without
  substitution; P1-11 remains responsible for enabling the public action route
  and its HTTP cancellation bridge.

These are internal seam completions, not additions to the public action schema
and not permission to enable Phase 2–5 actions, verification, or diffs.

### Component and ownership layout

```text
future P1-11 HTTP adapter
  | authenticated transport facts + ActionTransactionRequest
  v
+-------------------------------- ActionTransactionService -------------------------------+
|  RequestContext factory                                                                  |
|      |                                                                                    |
|      +--> StrictReconciler.reconcile(context, request)  [exactly once]                    |
|                 | rejected --> typed pre-dispatch error; no hold/lease/adapter            |
|                 v accepted                                                               |
|       TransactionCoordinator + structured execution owner                                |
|                 |                                                                         |
|                 +--> lane-selected StateStore retention hold                              |
|                 +--> ResourceScheduler aggregate lease                                    |
|                 +--> physical-input token (visual plans only)                             |
|                 |                                                                         |
|                 +--> ordered action loop                                                  |
|                 |      +--> semantic dispatcher: exact live worker generation             |
|                 |      `--> visual preflight + normalized adapter dispatch                |
|                 |               |                                                         |
|                 |               +--> epoch ledger / P1-05 exact-once advancement          |
|                 |               `--> append-only boundary facts                           |
|                 |                                                                         |
|                 +--> one basic final same-lane successor                                  |
|                 |      +--> semantic observe using existing lease                         |
|                 |      `--> visual capture using existing lease                           |
|                 |              `--> state put + predecessor relation                      |
|                 |                                                                         |
|                 `--> joined cleanup: input -> token -> lease -> state hold                 |
|                                                                                           |
`------------------> coordinator data + structured warnings + stage trace ------------------+
```

P1-09 will use one aggregate scheduler lease for the complete admitted batch.
A visual batch will use one physical-input token for the complete action loop,
including a valid cross-action `mouse_down`/`mouse_up` pair. This matches the
all-or-nothing claim set in the P1-08 plan, prevents interleaving inside a
batch, and gives cleanup one authoritative input owner. Semantic batches never
acquire the physical-input token.

### Authoritative transaction sequence

```text
create context and cancellation ownership
  -> reconcile the complete request once
  -> if rejected: return the typed admission error
  -> choose semantic_store OR visual_store from plan.base_state.header.lane
  -> hold plan.base_state.header.state_id
  -> acquire plan.aggregate_resource_claims using the original absolute deadline
  -> validate the grant has exactly the claimed keys, modes, and starting epochs
  -> if visual: acquire the plan's one desktop physical-input token
  -> for action[0..N-1] in caller order
       -> cancellation/deadline checkpoint
       -> repeat every required pending check at its declared phase
       -> dispatch the already-normalized action through its selected lane
       -> if native mutation start is affirmative or uncertain:
            advance every mutation claim exactly once for this action index
       -> collect provider readback without rewriting native-start facts
       -> finalize this action boundary
       -> on any non-continuable boundary: stop and append a not_run suffix
  -> if any mutation may have started and the final policy permits:
       capture at most one same-lane successor at the final reached boundary
       persist predecessor_state_id = plan.base_state.header.state_id
       persist the matching no-diff StateRelationRecord
  -> join every transaction-owned operation
  -> release held input / physical token
  -> release aggregate lease
  -> release base-state retention hold
  -> assemble immutable transaction result and warnings from accumulated facts
```

The normal deadline bounds queueing, preflight, dispatch, readback, successor
capture, and result work. Required input cleanup gets the existing P1-02
bounded cleanup grace when the transaction deadline is already exhausted; no
new action or successor capture starts during that grace. Public timing remains
`admitted_at`/`completed_at`; the append-only stage trace records safe monotonic
stage timings without widening the Phase 1 response.

### Structured owner and cleanup stack

Implement a private runtime owner rather than mutating the public
`InternalExecutionOwner` model in place. It will contain immutable identity
facts plus an append-only ledger for acquired resources, action facts, epoch
transitions, cleanup fragments, warnings, and stage events. Acquisition and
release use one outer `try/finally`/exit-stack boundary:

```text
outer owner opens
  retention hold acquired     ---- release 4 (always attempted last)
    aggregate lease acquired  ---- release 3
      input token acquired    ---- release 2
        action/native work    ---- join before any release
        successor work        ---- join before any release
      held-input cleanup      ---- release 1
outer owner closes            ---- assert no owned task/resource remains
```

Cleanup rules:

1. Stop admitting later actions and signal the P1-05 cancellation identity.
2. Join the active dispatch/readback or bound it to the cleanup deadline; never
   abandon a native worker thread and return as if it stopped.
3. Let the physical authority release buttons, non-modifier keys, then
   modifiers in reverse acquisition order. Use its returned `CleanupResult` as
   the authoritative token cleanup fact.
4. Explicitly release the physical token before the lease. Lease release is a
   second idempotent safety net if token release raised.
5. Release the lane-store hold after successor handling, task joins, token
   cleanup, and lease release. Hold release is attempted even when every prior
   cleanup operation failed.
6. Combine cleanup fragments monotonically: a later successful retry may add
   released inputs, but cannot erase an earlier `partial`, `failed`, or
   `unknown` fact. Attach final transaction cleanup to the last reached action
   and emit a structured warning when it is not `completed`/`not_needed`.

P1-11 must run this blocking service in a joined worker and pass a live
`Cancellation`; it must not use an abandon-on-cancel mode that could let the
HTTP response finish while the coordinator still owns native work.

### Per-action state machine and honest outcomes

```text
planned
  -> preflight_passed
       -> native_not_started -----------------------> boundary_failed
       -> native_started -------> epoch_advanced ---> readback_collected
       -> native_start_unknown -> epoch_advanced ---> readback_inconclusive
                                                        |
                                                        v
                                             boundary_finalized
                                                        |
                                      +-----------------+-----------------+
                                      | continuable                       | stop
                                      v                                   v
                                next action                     append not_run suffix
```

The stage ledger is append-only. In particular, provider-readback,
successor-capture, or cleanup failures never replace a previously recorded
`native_call_started`, `provider_accepted`, emitted-event count, or epoch
transition.

| Native/provider evidence | `DispatchStatus` | Epoch action | Continue? |
|---|---|---|---|
| Required preflight fails | `refused` | Record `before == after`; do not call advance | No |
| Adapter proves the native call did not start | `not_dispatched` | Record `before == after`; do not call advance | No |
| Native call started and provider accepted | `dispatched` | Advance all mutation claims once | Yes, if readback/cleanup/deadline remain safe |
| Native call started but provider rejected | `not_dispatched` | Advance conservatively because the native boundary was entered | No |
| Start is affirmative but return/acceptance is unknown | `unknown` | Advance once with `outcome_uncertain` | No |
| Unexpected failure with proof of no native start | `failed` | Record `before == after`; do not call advance | No |
| Unexpected failure without proof of no start | `unknown` | Advance once with `outcome_uncertain` | No |
| Readback fails after affirmative acceptance | Preserve `dispatched` | Preserve the completed advance | No; attach error/warning without erasing dispatch |

`ActionResult.dispatched` is true only for `DispatchStatus.DISPATCHED`;
`unknown` remains represented by the status and nullable native facts rather
than being collapsed into a boolean. Every result uses a constant Phase 1
`VerificationResult(trigger="not_requested", status="not_requested")`.

For a boundary that does not advance, the coordinator synthesizes a
non-dispatch transition from its lease-local epoch ledger. For a boundary that
does advance, it records P1-05's returned transition. The transaction-level
`resource_epochs` contains one aggregate transition per claimed resource from
the lease-grant epoch to the final ledger epoch; action-level lists retain each
boundary transition. This stays within the existing result bounds and avoids
duplicating 20 actions' transitions at the transaction level.

`not_run` results are created only after the stopping boundary. They retain the
planned action name/lane/path/provider for diagnostics, but set
`grounded=false`, `dispatched=false`, use `execution.status="not_run"`, have no
successor, no error, no epoch transition, cleanup `not_needed`, and
verification `not_requested`. `stopped_after` names the last reached boundary;
`stop_reason` is present exactly when a non-empty `not_run` suffix exists.

Cancellation is classified by where facts exist:

- queued, retain-failed, or lease/token acquisition cancellation before the
  first action boundary returns a typed pre-dispatch failure after cleanup;
- cancellation between completed actions preserves the prefix and marks the
  remaining suffix `not_run`;
- cancellation after possible native start finalizes the current action as
  `dispatched` or `unknown` from available facts, advances the epoch, then
  stops later actions;
- cancellation during successor capture omits the successor with a warning and
  proceeds directly to joined cleanup;
- cancellation never suppresses release cleanup.

### Lane dispatch plan

Semantic execution will:

1. Derive the action's root resource epoch from the lease-local ledger.
2. Ask P1-07 to resolve the exact state/ref/look again against the current
   worker slot and generation at provider dispatch.
3. Dispatch only the operation already selected in `execution_path`; never
   derive coordinates or substitute another semantic operation.
4. Return a coordinator-facing result containing the validated
   `AxDispatchResult`, native-start classification, and exact-once epoch
   transitions. Transport/protocol failures must carry their last known native
   facts instead of raising an unclassified exception.
5. Convert those facts into semantic `ExecutionFacts` with
   `system_pointer_moved=false` and the provider's semantic scroll unit where
   applicable.

Visual execution will:

1. Build one `AdapterContext` from the original request/transaction/action,
   absolute deadline, lease ID, selected platform/provider, and physical token.
2. Convert the pending checks in the plan to the exact P1-06 pointer or focus
   preflight request. A drag supplies both preserved endpoints; `mouse_up`
   performs no geometry/hit-test preflight.
3. Merge returned passed checks with the already-passed reconcile checks and
   pass that complete list to `build_pointer_request` or
   `build_keyboard_request`. If P1-06 rejects a check, the matching P1-08
   plan check's typed `failure_code` is authoritative; the coordinator does
   not recreate error policy from the check kind.
4. Dispatch only the normalized desktop coordinates/keys from the plan and
   translate the typed adapter result with the P1-06 helpers.
5. Advance both the root and desktop mutation claims when start is affirmative
   or uncertain, before optional `read_dispatch_evidence` work.

The configured visual adapter resolver returns exactly one platform/provider
binding. Its provider must equal the plan and root provider; absence or change
is a typed pre-dispatch/action-boundary failure, never permission to switch
platforms or execution paths.

Every visual adapter used by the coordinator must satisfy the existing rule
that a post-start native failure is returned as a typed dispatch result. A raw
post-start exception without a stage fact is conservatively `unknown`, never
safe to replay.

### Basic final successor

P1-09 implements only one final same-lane successor and a relation with no
diff. It does not stabilize semantic refs or compute changed regions.

```text
last reached mutation boundary
  -> transaction's final successor policy says create?
  -> at least one action native-started or may have started?
  -> remaining deadline and lane observation capability available?
       no  -> omit successor + bounded structured warning
       yes -> capture using the existing aggregate lease and final root epoch
               -> create new state_id
               -> predecessor_state_id = base state_id
               -> lane store put
               -> lane store put_relation(diff omitted)
               -> SuccessorSummary(diff.status = not_requested)
```

Semantic capture reuses the base record's bounded `collection_request`, clips
`max_nodes` to the final plan policy, creates a fresh native look, and publishes
through P1-04 without trying to acquire a nested scheduler lease. Visual
capture reuses the base media type and model presentation width, captures the
same root, and publishes artifact/inline data with the final root epoch. Both
paths use the plan's principal, root, service, lane, and original absolute
deadline.

On success, populate `final_successor_state_id` and `final_successor`. Mirror
the same summary into an action result only when it is genuinely the reached
final action-policy boundary. If execution stopped after earlier mutations but
before the planned final action dispatched, keep the successor transaction-
level rather than pretending the failed action produced it.

Capture, normalization, state insertion, or relation failure never changes an
action's dispatch status. Emit one of a bounded warning catalog such as
`successor_deadline_exhausted`, `successor_capability_unavailable`,
`successor_capture_failed`, `successor_store_failed`, or
`successor_relation_failed`. Warning details contain only safe identifiers and
categories. If state insertion succeeded but relation insertion failed, retain
the immutable state's declared `predecessor_state_id`, report the missing
relation explicitly, and return the valid state summary without claiming that
the relation index was complete.

### Internal seam changes

Freeze these amendments before writing the main loop:

1. Add an internal coordinator execution result carrying either the typed
   pre-dispatch error or `ActionTransactionData` plus `WarningObject` values.
   Pass a live `Cancellation` to execution. Keep HTTP envelopes and status
   mapping in P1-11.
2. Add a request-context factory that captures wall/monotonic admission time
   once, derives the one absolute monotonic deadline, and accepts transport-
   supplied request/auth/trace/cancellation identities. The service calls the
   reconciler exactly once with that context.
3. Preserve the lane store's unavailable-hold reason in a typed internal
   failure. Map an absent/expired/evicted state through the existing
   ownership-safe state errors, capacity pressure to a retryable resource
   error, and hold-ID conflict to an internal invariant error.
4. Change the scheduler protocol and implementation so physical-token release
   returns the actual bounded `CleanupResult`; retain the request's cleanup as
   a fallback when the underlying session was already released.
5. Add a coordinator-facing semantic dispatch result/failure that exposes
   native-start facts and the exact P1-05 transition without duplicating an
   epoch advance or losing it behind an exception.
6. Add semantic and visual `capture_successor` entry points that accept the
   existing lease context, final epoch, predecessor ID, and absolute deadline.
   Ordinary observation APIs keep their current acquire/release behavior.
7. Keep stage trace/fault-control objects internal dataclasses or protocols;
   do not add them to the public response or serialize sensitive action data.

### Planned code changes

| Area | Planned change |
|---|---|
| `computer_controller/services/coordinator.py` | New context/admission facade, structured execution owner, aggregate acquisition, sequential lane executors, epoch ledger, partial-result builder, warning catalog, and joined cleanup. |
| `computer_controller/services/successors.py` | New lane-neutral eligibility/persistence/summary orchestration with semantic and visual capture delegates. |
| `computer_controller/contracts/execution.py` and `protocols.py` | Freeze the cancellation-aware coordinator result seam and any narrowly required successor-dispatch protocols. |
| `computer_controller/contracts/testing/fakes.py` and `faults.py` | Record coordinator-facing semantic/successor calls and inject deterministic faults at acquisition, native-start, epoch, readback, successor, and cleanup boundaries. |
| `computer_controller/services/semantic.py` | Expose classified dispatch facts/transitions and observation under an existing lease; preserve exact live worker-generation resolution. |
| `computer_controller/services/visual_capture.py` | Add existing-lease successor capture, predecessor lineage, and no-diff relation publication while preserving artifact rollback on failed insertion. |
| `computer_controller/services/visual_commands.py` | Add only missing fact translators/cleanup combiners; keep action-to-native mapping in P1-06. |
| `computer_controller/core/scheduler.py` | Return authoritative physical-token cleanup and retain idempotent lease-release fallback behavior. |
| `computer_controller/core/states.py` | Preserve a typed unavailable-hold reason while retaining ownership-safe external mapping. |
| `computer_controller/core/lifespan.py` | Compose the reusable coordinator and lane dependencies where a supported platform pair exists, without adding a route. |
| `computer_controller/tests/test_coordinator.py` | Main 1/20-action, lane, partial commitment, epoch, successor, cancellation, and leak matrix. |
| `computer_controller/tests/test_coordinator_faults.py` | Deterministic stage-fault ordering, fact-preservation, bounded join, and no-owned-work assertions used later by P1-13. |
| Contract/docs/fixtures | Update the normative internal seam text and protocol conformance tests; regenerate OpenAPI/golden files only if a public executable model changes. |

### Implementation order

1. Freeze the coordinator result/cancellation, semantic dispatch, successor
   capture, and cleanup-return seams with protocol/fake tests.
2. Implement the context factory, lane-store selector, owner ledger, retention
   hold, aggregate lease, and physical-token acquisition/rollback path.
3. Implement semantic and visual single-action executors and their typed
   preflight/error mappings.
4. Implement the exact-once epoch ledger, action boundary builder,
   `not_run` suffix, aggregate epoch summaries, and verification constants.
5. Implement semantic/visual existing-lease successor capture, state relation,
   summary creation, and bounded warnings.
6. Complete cleanup joining, cancellation propagation, cleanup-result
   aggregation, and leak assertions.
7. Add stage traces and the complete fault-injection matrix, then wire the
   transport-independent service into lifespan.
8. Run focused tests, the complete Computer Interaction and legacy suites,
   OpenAPI/fixture checks, documentation-link validation, and `git diff
   --check`; attach evidence before marking the task done.

### Verification matrix

The focused suite must cover all of the following, with call-order assertions
and zero-leak snapshots after every case:

- Admission: invalid action at every position, reconciler exception, and proof
  of no hold/lease/token/adapter call after rejection.
- Retention: semantic/visual lane selection; expired, evicted, and capacity
  races; cancellation after hold; release failure; and no hold surviving any
  exit.
- Scheduling: exact aggregate claims/order, authorization/epoch change during
  the reconcile-to-acquire window, queue full, deadline, cancellation, and no
  partial lease.
- Sequential boundaries: 1- and 20-action success, each stopping index,
  refused/failed/not-dispatched/unknown outcomes, correct committed prefix,
  and a contiguous `not_run` suffix.
- Visual safety: pointer/focus preflight under the token, two-endpoint drag,
  preflight refusal with zero emitted input, `mouse_down` early-stop cleanup,
  and no physical token on semantic plans.
- Semantic safety: exact ref/look/provider operation, worker generation change
  between plan and dispatch, worker refusal, timeout/crash before and after
  native start, and proof of no pixel/system-input fallback.
- Epochs: no-start equality, definite start, uncertain start, provider
  rejection after native entry, multi-resource visual transitions, one advance
  per action marker, aggregate before/after values, and no replay after unknown.
- Readback/fact preservation: readback failure after accepted dispatch,
  contradictory provider facts, and later cleanup/successor failures that do
  not erase native or epoch evidence.
- Cleanup: `not_needed`, `completed`, `partial`, `failed`, and `unknown`;
  button/non-modifier/reverse-modifier ordering; token-release exception;
  lease-release exception; hold-release exception; bounded joins; and no task,
  lease, token, key, or button surviving the response.
- Cancellation: queued, before first native start, between actions, after
  native start, during readback, during cleanup, and during successor capture.
- Successors: semantic/visual success with a new same-lane ID, final epoch,
  base predecessor, relation, and `diff.status=not_requested`; capability,
  deadline, capture, normalization, store, relation, and artifact failures;
  base expiry while held; and no cross-lane or second successor.
- Results/warnings: timestamps, `stopped_after`/`stop_reason`, per-action and
  aggregate epoch bounds, constant Phase 1 verification, action/transaction
  successor consistency, bounded warning catalog, and sensitive-value
  redaction.
- Integration: real P1-04 stores and P1-05 scheduler with provider-neutral
  semantic/visual fakes, followed by the existing P1-04 through P1-08 suites to
  detect ownership regressions.

### Acceptance traceability

| Acceptance boundary | Planned focused evidence |
|---|---|
| Invalid request has no live side effect | Reconciler rejection call-order test with zero hold, scheduler, and adapter calls |
| Retain-before-lease and release-on-every-exit | Both-lane expiry/eviction/capacity race matrix plus owner leak snapshot |
| Ordered partial commitment | Parameterized 20-action failure-index matrix and contiguous `not_run` assertions |
| Exact-once definite/uncertain epochs | Native fact table across both lanes and P1-05 action-marker assertions |
| Independent joined cleanup | Cleanup-status matrix, held-input ordering, bounded cancellation joins, and zero token/input inventory |
| Honest final successor | Both-lane capture/store/relation/deadline matrix with dispatch-fact preservation |
| No surviving owned work | Scheduler/store/physical-authority/task snapshots after every injected stage failure |
| No uncertain replay | One adapter call and one epoch advance for every unknown-outcome case |

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

P1-09 owns the work loop, action boundaries, lease lifetime, dispatch calls,
cleanup join, basic successor timing, and response assembly. P1-08 owns plan
meaning; P1-05 owns scheduling; P1-10 wraps this method with idempotency; P1-11
owns HTTP only.

<a id="dependencies"></a>
## Dependencies

- [P1-04](./p1-04-semantic-and-visual-state-stores.md): base/successor states.
- [P1-05](./p1-05-resource-scheduler-epochs-and-fairness.md): leases, epochs,
  and input token.
- [P1-06](./p1-06-common-visual-observation-and-input-pipeline.md) and
  [P1-07](./p1-07-common-semantic-observation-and-action-pipeline.md): adapter
  dispatch/capture.
- [P1-08](./p1-08-strict-reconciler-and-execution-plans.md): execution plan.

<a id="deliverables"></a>
## Deliverables

- Coordinator transaction service and structured execution owner.
- Sequential action executor and partial-commitment response builder.
- Epoch advancement and cleanup orchestration.
- Basic final semantic/visual successor capture.
- Stage traces and fault-injection harness used by P1-13.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- A fully invalid request produces no lease or adapter call.
- Failure to retain an accepted plan's base state produces no lease or adapter
  call, and every exit releases an established hold.
- Action 3 failure preserves actions 1–2 and marks later actions `not_run`.
- Definite/uncertain mutation start advances the proper epoch before readback.
- Cleanup is attempted/joined and reported independently on every path.
- Final successor is a valid same-lane state with predecessor lineage, or its
  absence is explicit without erasing dispatch facts.
- No transaction task, lease, input token, key, or button survives response.
- No uncertain mutation is automatically replayed.

<a id="test-plan"></a>
## Test plan

- 1- and 20-action success; failure/refusal/unknown at each boundary.
- Cancellation queued, before native start, after native start, during
  readback, during cleanup, and during successor capture.
- Epoch exact-once and cleanup partial/failed/unknown matrices.
- Semantic and visual final successor success/failure/deadline cases.
- Task/lease/token leak detection after every injected failure.
- Reconcile-to-retain expiry/eviction/capacity races and retention-hold leak
  checks for both lanes.

<a id="risks"></a>
## Risks and mitigations

- **Facts overwritten by later failure:** build append-only stage results and
  compose at the end.
- **Detached task leak:** transaction-owned task group with bounded joins.
- **Coordinator becomes business-policy dump:** keep grounding in P1-08 and
  native behavior in adapters.

<a id="current-status"></a>
## Current status

Implementation is complete on
`p1-09-coordinator-outcomes-and-basic-successors`. The transport-independent
coordinator now owns one accepted plan through retention, aggregate scheduling,
sequential semantic or visual dispatch, exact-once epoch accounting, one final
same-lane successor attempt, and bounded reverse-order cleanup. P1-11 still
owns the public route and HTTP cancellation bridge.

Acceptance evidence recorded on 2026-08-27:

- 60 coordinator and coordinator-fault tests pass, including real two-action
  semantic execution, 1/20-action
  execution, partial commitment, preflight refusal, definite/uncertain epochs,
  substituted epoch-response recovery, cancellation, cleanup retry/failure,
  same-lane successors, stage ordering, and no-replay assertions.
- Real P1-04 semantic and visual stores plus the real P1-05 scheduler finish
  with zero active leases, physical-input tokens, and retention holds.
- Physical-token and lease release concurrency joins one in-flight cleanup
  without invoking the native release twice or dropping lease ownership early.
- All 740 Computer Interaction tests and all 118 legacy service tests pass.
- The deterministic OpenAPI snapshot was regenerated for the nullable
  `system_pointer_moved` readback fact and its generation/check plus the
  contract-corpus checks pass.
- `git diff --check` and documentation-link validation across the scoped
  refactor documentation tree (33 Markdown files) pass.

- [x] Record owner as unassigned.
- [x] Freeze coordinator/outcome interfaces.
- [x] Implement work loop and action boundaries.
- [x] Implement cleanup/epoch/successor orchestration.
- [x] Add fault and leak matrices.
- [x] Attach acceptance evidence and mark `Done`.
