# P1-09 adversarial cross-layer code review

Status: remediation complete; unresolved contract questions remain below

Reviewed execution path:

```text
accepted plan
  -> state retention hold
  -> scheduler lease
  -> physical-input token
  -> under-lock preflight
  -> native dispatch
  -> epoch advancement
  -> successor capture
  -> outcome construction
  -> input / lease / hold cleanup
```

This review treats the implementation, task document, and tests as mutually
untrusted evidence. Each finding below was reproduced against the current
coordinator seams, real P1-04/P1-05 components, or an existing platform
implementation. The focused coordinator suite passed 30 tests while the
findings remained reachable.

## Finding ledger

### P1-09-R01 — Accepted plans are not integrity-checked before side effects

- Severity: Critical
- Status: Resolved in working tree
- Locations:
  - `computer_controller/contracts/execution.py:227`
  - `computer_controller/services/coordinator.py:244`
  - `computer_controller/services/coordinator.py:1193`
  - `computer_controller/core/reconciler.py:435`
- Violated invariant: an accepted plan must remain an immutable, internally
  coherent admission snapshot. Every action claim must be covered by the
  validated aggregate lease, use the correct resource class and owner, and
  match the admission hash before retention or dispatch.
- Reproduction: remove the root claim from a valid visual plan's aggregate
  claims while retaining it in the action claims and leaving `admission_hash`
  unchanged. The coordinator acquires only the desktop lease and token, performs
  native pointer dispatch, fails epoch advancement on the unleased root key,
  then returns `CoordinatorRejected(internal_error)` despite native dispatch.
- Why tests missed it: coordinator fixtures always consume reconciler-produced
  coherent plans. Hash tests prove generation, not execution-boundary
  validation. There are no negative tests for action-versus-aggregate claims,
  wrong resource classes, indices, lanes, roots, providers, physical-input
  flags, or stale hashes.
- Minimal fix: add a pre-retention execution-boundary validator that recomputes
  the admission hash and validates transaction IDs, contiguous indices,
  lane/root/state/provider consistency, grounded-target provenance, exact
  action claims, aggregate union, resource classes and ownership,
  physical-token requirements, successor policy, and unsupported reserved
  fields.
- Required regression: tamper each field independently, including a root claim
  changed to desktop/clipboard class and an action claim absent from the
  aggregate. Assert rejection before hold acquisition with zero scheduler,
  token, preflight, and adapter calls.

### P1-09-R02 — Epoch failures fabricate authoritative scheduler state

- Severity: High
- Status: Resolved in working tree; unresolved-epoch response shape remains a contract question
- Locations:
  - `computer_controller/services/coordinator.py:1001`
  - `computer_controller/services/coordinator.py:1239`
  - `computer_controller/services/coordinator.py:364`
  - `computer_controller/core/scheduler.py:465`
- Violated invariant: P1-05 is the sole epoch authority. The coordinator must
  never invent an exact `after` epoch when no scheduler result was obtained.
- Reproduction: make a real `BoundedResourceScheduler.advance_epoch` fail
  before mutation on both attempts after successful native dispatch. The action
  reports root and desktop transitions `0 -> 1`, while both scheduler epochs
  remain `0`. A successor may then be assigned an epoch the scheduler never
  reached.
- Why tests missed it: `test_coordinator_faults.py` explicitly expects the
  fabricated `after == 1`, and the main fixture's epoch fake reproduces the
  implementation logic.
- Minimal fix: remove synthetic started transitions. Obtain the idempotent
  scheduler marker result or another authoritative reconciliation before
  constructing exact transitions or capturing a successor. If reconciliation
  cannot succeed, represent the epoch as unresolved rather than fabricating it.
- Required regression: cover failure before scheduler delegation and response
  loss after successful delegation. Assert exact agreement with scheduler state,
  one marker per action, and no successor while the epoch is unresolved.

### P1-09-R03 — Cancellation/deadline during visual preflight does not stop dispatch

- Severity: High
- Status: Resolved in working tree
- Locations:
  - `computer_controller/services/coordinator.py:855`
  - `computer_controller/services/coordinator.py:876`
  - `computer_controller/services/coordinator.py:893`
- Violated invariant: once cancellation or the absolute deadline is observed,
  no new native dispatch may begin.
- Reproduction: cancel the live cancellation object inside pointer preflight and
  return valid fresh facts. The coordinator proceeds through capability lookup,
  calls `dispatch_pointer`, and returns `completed/dispatched`.
- Why tests missed it: tests cover cancellation before the first action, between
  actions, and cancellation caused by dispatch, but not cancellation during a
  successful preflight return.
- Minimal fix: checkpoint after preflight, after capability/request
  construction, and immediately before native invocation for pointer and focus
  paths.
- Required regression: cancel or expire the deadline inside pointer and focus
  preflight while returning valid facts. Assert no native call and stationary
  epochs.

### P1-09-R04 — A retention hold does not keep the admitted semantic base usable

- Severity: High
- Status: Resolved in working tree
- Locations:
  - `computer_controller/core/states.py:329`
  - `computer_controller/core/states.py:385`
  - `computer_controller/core/states.py:437`
  - `computer_controller/services/semantic.py:534`
- Violated invariant: the hold must close the reconcile-to-execute retention
  window for the already-admitted transaction without extending public
  actionability for new requests.
- Reproduction: advance the real store clock beyond the base TTL after hold
  acquisition while the transaction deadline remains live. Semantic dispatch's
  normal store lookup returns `EXPIRED`, producing `target_gone` without worker
  dispatch. An expired-but-held visual predecessor is also rejected by
  `put_relation`.
- Why tests missed it: no `base expiry while held` test exists despite the task
  matrix requiring it. Fixture clocks do not separate retained and fresh views.
- Minimal fix: add a hold-aware internal lookup bound to the transaction hold,
  or pass the immutable admitted binding through classified dispatch while
  retaining fresh worker-generation validation. Relation insertion must
  recognize the owning hold without making expired states publicly readable.
- Required regression: prove public `get` reports expired and a new request is
  rejected while the already-admitted held transaction can dispatch and publish
  its successor relation.

### P1-09-R05 — macOS readback failures are treated as safe and continuable

- Severity: High
- Status: Resolved in working tree
- Locations:
  - `computer_controller/services/input_controller.py:1393`
  - `computer_controller/platforms/macos/visual.py:274`
  - `computer_controller/platforms/macos/visual.py:385`
  - `computer_controller/services/coordinator.py:1416`
- Violated invariant: readback failure after accepted dispatch must preserve
  `dispatched` and the epoch, stop later actions, and not claim negative evidence
  as certain.
- Reproduction: macOS posts pointer events and then maps cursor-readback failure
  to `system_pointer_moved=false` plus
  `native_error_category=cursor_readback_unavailable`. A two-action coordinator
  batch treats that typed result as continuable and dispatches both actions.
- Why tests missed it: no macOS adapter result is carried through the
  coordinator. The real scheduler/store integration still uses a recording
  adapter.
- Minimal fix: represent unavailable movement/readback honestly, retain the
  successful dispatch and epoch, attach a readback warning/error, and make the
  boundary non-continuable.
- Required regression: exercise cursor mismatch and readback exception through
  the macOS adapter and a two-action batch. Assert first `dispatched`, second
  `not_run`, with preserved epoch evidence.

### P1-09-R06 — Cancellation/deadline is not rechecked during successor publication

- Severity: Medium
- Status: Resolved in working tree
- Locations:
  - `computer_controller/services/successors.py:80`
  - `computer_controller/services/successors.py:93`
  - `computer_controller/services/successors.py:107`
  - `computer_controller/services/semantic.py:384`
- Violated invariant: cancellation during successor work must omit the
  successor and proceed to cleanup; no state/relation may be published after the
  cancellation boundary.
- Reproduction: cancel during visual capture and return a valid captured state.
  The coordinator returns while cancelled with a successor present and its
  relation published. Semantic capture similarly lacks a checkpoint after the
  worker response and before normalization/store.
- Why tests missed it: the existing cancellation test cancels and then raises;
  it never returns a successful capture after cancellation.
- Minimal fix: thread cancellation through visual capture and checkpoint after
  native return, before artifact/state insertion, before relation insertion, and
  before returning. Add equivalent semantic checkpoints and define rollback for
  already-published state/artifacts.
- Required regression: for both lanes, cancel or expire during capture while the
  provider returns success. Assert no successor relation/summary and bounded
  warning behavior.

### P1-09-R07 — Desktop/display execution performs unplanned synthetic checks

- Severity: Medium
- Status: Resolved in working tree
- Locations:
  - `computer_controller/core/reconciler.py:870`
  - `computer_controller/core/reconciler.py:1277`
  - `computer_controller/services/coordinator.py:1059`
  - `computer_controller/services/visual_preflight.py:34`
  - `computer_controller/platforms/linux/visual.py:627`
  - `computer_controller/platforms/macos/visual.py:221`
- Violated invariant: under-lock checks must exactly match admitted pending
  checks, and no check may be reported passed without the corresponding native
  operation.
- Reproduction: desktop/display plans contain five checks, but the coordinator
  omits `required_checks`, causing the preflight service to request all seven.
  Linux and macOS synthesize hit-root and not-occluded facts from geometry for
  desktop/display roots rather than native hit testing.
- Why tests missed it: reconciler tests stop at plan construction; coordinator
  tests use window roots and fakes that return all seven facts.
- Minimal fix: derive `required_checks` directly and in order from pending
  under-lock plan preconditions. Reject missing, duplicate, or extra results.
- Required regression: cover desktop, display, and window roots for every
  pointer family, including both drag endpoints, and assert the exact requested
  check list.

### P1-09-R08 — The visual execution backend can change after admission

- Severity: Medium
- Status: Resolved in working tree
- Locations:
  - `computer_controller/core/reconciler.py:420`
  - `computer_controller/services/coordinator.py:876`
  - `computer_controller/services/coordinator.py:1105`
  - `computer_controller/services/visual_commands.py:72`
- Violated invariant: execution may dispatch only the provider/backend recorded
  in `execution_path`; fresh facts may invalidate that path but may not silently
  substitute another.
- Reproduction: admit `synthetic-pointer`, return it during preflight capability
  evaluation, then return `changed_backend` during the coordinator's second
  capabilities call. Provider identity still matches, so dispatch proceeds via
  the changed backend.
- Why tests missed it: every adapter fixture returns one stable capability
  object; there is no retained-versus-fresh capability differential.
- Minimal fix: validate the live action-specific backend and platform binding
  against the admitted path immediately before dispatch, and validate the
  returned native path according to the canonical path contract.
- Required regression: return original, changed, omitted, and unsupported
  backend values across successive capability calls. Mismatches must stop before
  native dispatch.

### P1-09-R09 — Pre-dispatch cleanup failures disappear from the result

- Severity: Medium
- Status: Resolved in working tree
- Locations:
  - `computer_controller/services/coordinator.py:452`
  - `computer_controller/services/coordinator.py:565`
  - `computer_controller/contracts/execution.py:278`
- Violated invariant: cleanup must be attempted and reported independently on
  every path without replacing the original execution failure.
- Reproduction: cancellation after lease acquisition but before the first
  action establishes a pre-dispatch error. If lease or hold release then fails,
  cleanup records are accumulated in `finally` but discarded when returning
  `CoordinatorRejected`.
- Why tests missed it: cleanup-failure tests primarily exercise paths with an
  existing `ActionResult`; they do not assert cleanup reporting on rejected
  execution.
- Minimal fix: extend the internal rejected result with bounded warnings and an
  aggregate cleanup result while preserving the original error.
- Required regression: cancel after acquisition, fail token/lease/hold release
  independently and together, and assert original error plus independent cleanup
  diagnostics and call order.

### P1-09-R10 — Unexpected coordinator failures lack safe server diagnostics

- Severity: Low
- Status: Resolved in working tree
- Locations:
  - `computer_controller/services/coordinator.py:431`
  - `computer_controller/services/coordinator.py:938`
  - `computer_controller/services/coordinator.py:1528`
- Violated invariant: unexpected failures require useful correlation and a
  bounded, redacted server record without messages, payloads, native identities,
  source lines, locals, or absolute paths.
- Reproduction: raw adapter, scheduler, successor, or internal exceptions are
  converted to safe public errors, but the coordinator defines no logger and
  emits no diagnostic record.
- Why tests missed it: no coordinator log-capture or redaction assertions exist.
- Minimal fix: emit an error-level record containing request/transaction
  correlation, stage, action index, exception class, and the restricted
  basename/function/line traceback format already used by the reconciler.
- Required regression: inject messages containing action text, native IDs, and
  secrets. Assert safe correlation is logged and sensitive values are absent.

### P1-09-R11 — The acceptance suite is neither complete nor independent

- Severity: Medium
- Status: Resolved in working tree within the implemented P1-09 platform scope
- Locations:
  - `computer_controller/tests/test_coordinator.py:92`
  - `computer_controller/tests/test_coordinator.py:190`
  - `computer_controller/tests/test_coordinator.py:300`
  - `computer_controller/tests/test_coordinator_faults.py:160`
  - `docs/refactor-computer-use/implementation/phase-1/p1-09-coordinator-outcomes-and-basic-successors.md:469`
- Violated invariant: acceptance oracles must be independent and cover the
  documented lane/root/action/failure matrix.
- Reproduction: all 30 focused tests pass while R01–R09 remain reachable.
  Visual coordinator tests use only click/window actions; none cover drag,
  movement, mouse down/up, scrolling, keyboard actions, desktop/display roots,
  or intentionally mismatched fresh facts. The epoch fault oracle canonizes
  fabricated state.
- Why tests missed it: the central fixture generates expectations with
  implementation-equivalent fakes. Even the real scheduler/store test uses a
  recording adapter.
- Minimal fix: replace implementation-shaped oracles with independent expected
  tables; add real scheduler/store differential tests and platform contract
  tests; narrow acceptance claims until the full matrix exists.
- Required regression: cover all supported actions, roots, lanes, wrong resource
  classes, retained-versus-fresh differences, native-start timing,
  cancellation/deadline at every boundary, readback, cleanup, successor
  publication, and explicit rejection of later-phase behavior.

## Unresolved contract questions

1. How should a response represent a possible native mutation when scheduler
   epoch authority cannot be recovered after bounded retries?
2. How does the semantic worker distinguish provider rejection after native
   entry from unknown outcome when an `ok=false` response carries no typed
   `AxDispatchResult`?
3. Is platform acceptance defined against direct adapter composition or default
   lifespan composition? Default composition now wires Linux and Windows visual
   adapters; macOS is available and independently tested but remains unwired.

## Resolved contract decisions

1. The transaction-scoped hold authorizes only
   the owning admitted action's internal semantic lookup and predecessor
   relation insertion after public TTL expiry. It does not extend public
   readability or authorize another transaction.
2. Cancellation after successor publication
   rolls the successor state, relation, native look, and visual artifact back
   with explicit cleanup; the completed action facts remain intact.
3. `system_pointer_moved` is nullable, with
   `null` representing unavailable movement readback.
4. `CoordinatorRejected` carries the original
   `error`, an aggregate `cleanup`, and bounded `warnings`.

## Scope audit

The normal `submit()` path rejects browser JavaScript, clipboard paste,
replace-text, and zoom behavior during reconciliation, before holds or native
side effects. P1-09 does not implement mutation-idempotency replay and leaves
P1-10 ownership intact. The direct `execute(plan)` boundary now enforces the
R01 admission-integrity projection before acquiring a retention hold.

## Verification record

Initial focused run:

```text
Ran 30 tests in 0.072s
OK
```

`git diff --check` passed. No code was changed during the review itself.

Final remediation verification:

```text
58 coordinator/coordinator-fault tests passed, with parameterized subtests for
all visual action families across desktop/display/window roots, all semantic
provider operations, every 20-action stopping index, native fact matrices, and
cancellation/deadline at every coordinator stage.

728 Computer Interaction tests passed after rebasing onto merged P1-08 and the
Linux/Windows composition reconciliation.
118 legacy service tests passed.
OpenAPI deterministic generation/check passed.
Documentation links valid across 33 refactor Markdown files.
git diff --check passed.
```

The injected stage/cancellation schedules remain synthetic fault controls; they
prove state-machine responses to each observed boundary, not production thread
determinism. Linux, macOS, and Windows native behavior is independently
exercised by the platform adapter suites. Default coordinator composition now
selects Linux or Windows provider/backend facts explicitly and verifies their
canonical native paths; macOS default composition remains the open part of
contract question 3.
