# P1-05 — Resource scheduler, epochs, and fairness

| Field | Value |
|---|---|
| Status | Done |
| Owner | Samir Kumar Nayak |
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | P1-01 scheduler interfaces |
| Merge dependencies | P1-01, P1-02, P1-03 |
| Last updated | 2026-08-14 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [scheduler and concurrency](../../services-design.md#resource-scheduler-and-concurrency),
[scheduling and input arbitration](../../services-architecture.md#scheduling-and-input-arbitration), and
[scheduler contracts](../../contract.md#resource-scheduler-and-physical-input-contracts).

<a id="goal"></a>
## Goal

Create the single authority for live-work ordering, resource epochs, bounded
admission, fairness, deadlines, cancellation, and physical-input tokens.

<a id="outcome"></a>
## Expected outcome

Operations that touch the same physical resource are ordered safely;
independent resources may overlap; every mutating dispatch advances the
correct epoch exactly once; no second scheduler is needed by a route, worker,
or integration.

<a id="scope"></a>
## Scope

- Implement canonical desktop, display, process, window, browser-compatible,
  clipboard-compatible, and recording-compatible resource keys.
- Acquire multi-resource read/write claims in deterministic lexical order.
- Enforce expected epoch equality for Phase 1 actions.
- Advance epochs immediately after affirmative or uncertain mutation start.
- Implement bounded global, owner, and resource queues, FIFO owner ordering,
  rotating fairness, and writer barriers.
- Include queue wait in the absolute deadline and support cancellation before
  dispatch without side effects.
- Wrap P1-02 with non-transferable physical-input acquire/release contracts.
- Admit only lifecycle bindings registered by P1-03, the service instance, or
  another authoritative integration owner.
- Bound retained resource/epoch entries and remove retired entries only after
  their bindings and admitted work drain.

### Out of scope

- Target grounding, adapter dispatch, success judgment, or authorized bounded
  epoch gaps; bounded gaps arrive in Phase 3.

<a id="implementation-details"></a>
## Implementation details

Multi-resource requests wait without holding partial leases. A write dominates
a read for a duplicate key. Cached state reads bypass live resource queues but
still enforce authorization and retention. Mutation advancement occurs before
waiting for provider readback and returns before/after transitions. Lease
release records cleanup status but never rolls an epoch backward.
Canonical key validation and unknown-key epoch reads never create scheduler
state. `retiring` suspends new and queued work while preserving the epoch for
grace-period recovery. Final retirement removes the binding, but an
already-admitted lease may record a started mutation and finish required
cleanup before its quiescent state is removed. Capacity exhaustion fails
closed rather than evicting a live epoch. Physical-input waiters participate
in the same bounded global, owner, and resource accounting as lease waiters,
with at most one pending or active token per lease.

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

This task owns resource queues, leases, epochs, fairness, cancellation, and the
P1-02 input primitive's scheduler token. P1-08 constructs claims; P1-09 owns
lease lifetime and calls advancement; workers/platform adapters never acquire
resource locks directly.

<a id="dependencies"></a>
## Dependencies

- [P1-01](./p1-01-contract-models-and-core-module-seams.md): lease, claim,
  epoch, cancellation, and input-token interfaces.
- [P1-02](./p1-02-physical-input-safety-and-cleanup.md): physical-input
  primitive and cleanup result.
- [P1-03](./p1-03-identities-and-root-registry.md): canonical root identity
  inputs for resource keys.

<a id="deliverables"></a>
## Deliverables

- Resource-key builder and claim validator.
- Ordered lease manager, fairness queues, and cancellation registry.
- Epoch store and advancement implementation.
- Authoritative resource registration/retirement seam and bounded epoch table.
- Physical-input token adapter over P1-02.
- Scheduler diagnostics and deterministic concurrency test harness.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Conflicting writes never overlap or bypass admitted order.
- Independent resources and cached reads overlap when safe.
- Multi-resource requests cannot deadlock and hold no partial lease while
  waiting.
- A writer barrier prevents indefinite writer starvation.
- Queue limits and expired deadlines return typed errors before dispatch.
- Definite or uncertain mutation start advances each claimed mutation epoch
  once; non-dispatch leaves it unchanged.
- Queued cancellation has no side effect; release always frees leases.
- Unknown or retired keys never create epochs or acquire leases.
- Resource churn cannot exceed the configured entry/binding bound; retirement
  recovers capacity without evicting active work.
- Physical-input waiters cannot bypass queue bounds or multiply within one
  lease.

<a id="test-plan"></a>
## Test plan

- Deterministic simulated concurrency for reads, writes, and multi-resource
  claims.
- Fairness and writer-starvation tests with several principals/run IDs.
- Queue bound, deadline, cancellation, and shutdown tests.
- Epoch exact-once tests for dispatched, refused, failed-before-start, unknown,
  and duplicate-idempotency paths.
- Physical-input token integration with P1-02 fault injection.
- Combined lease/physical queue-bound and one-token-per-lease tests.
- Unknown-key, principal-scope, retirement-drain, capacity, and high-churn
  lifecycle tests.

<a id="risks"></a>
## Risks and mitigations

- **Deadlock:** one canonical key format and lexical all-or-nothing grants.
- **Epoch advanced too late:** make advancement a required coordinator call
  immediately after adapter start evidence.
- **Fairness nondeterminism:** use a controllable monotonic clock and seeded
  scheduler harness.
- **Epoch reset through eviction:** never LRU-evict live entries; remove only a
  lifecycle-retired, fully drained resource.

<a id="current-status"></a>
## Current status

Implementation and merge requirements are complete on
`p1-05-resource-scheduler-epochs-and-fairness` in
the original services merge request !27.
The implementation includes canonical resource keys, bounded and fair
multi-resource scheduling, exact-once epoch advancement, lifecycle-bound epoch
retention, deadline and cancellation handling, and bounded physical-input
token arbitration over P1-02.

Integration evidence:

- `computer_controller/core/resource_keys.py` owns canonical resource-key
  construction and validation.
- `computer_controller/core/scheduler.py` implements lease admission,
  fairness, epochs, lifecycle registration and retirement, physical-input
  token binding, cancellation, shutdown, and diagnostics.
- P1-03 root lifecycle transitions are wired into scheduler registration,
  suspension, recovery, and retirement without relying on the bounded
  diagnostic-event buffer.
- `computer_controller/tests/test_resource_scheduler.py` covers conflicting
  and independent resources, multi-key atomicity, writer barriers, owner
  rotation, queue bounds, deadlines, cancellation, epoch idempotency,
  lifecycle churn, physical-input bounds, cleanup, and unknown-key epoch reads.
- `computer_controller/scripts/smoke_scheduler.py` provides a deterministic,
  GUI-free scheduler integration smoke with seven representative checks.

Smoke commands:

```text
python -m computer_controller.scripts.smoke_scheduler
python -m PyInstaller computer_controller/packaging/computer_controller.spec --clean --noconfirm
python -m computer_controller.scripts.verify_artifact dist --smoke
```

Run these commands from the repository root with the supported Python 3.11+
environment activated. Complete verification commands:

```text
python -m unittest computer_controller.tests.test_resource_scheduler computer_controller.tests.test_scheduler_smoke -v
python -m unittest discover -s computer_controller/tests -p 'test*.py' -v
python -m unittest discover -s tests -p 'test*.py' -v
python -m computer_controller.scripts.generate_openapi --check
python -m computer_controller.scripts.generate_legacy_baselines --check
python docs/refactor-computer-use/scripts/check_doc_links.py
git diff --check
```

The final validation passed 261 Computer Interaction tests, 118 legacy tests,
all seven scheduler smoke checks, the OpenAPI and legacy-baseline checks, the
documentation-link check, the independent PyInstaller build, and the packaged
artifact startup smoke.

- [x] Assign owner.
- [x] Freeze lease/epoch/input-token interfaces.
- [x] Implement resource keys and queues.
- [x] Implement epochs, deadlines, and cancellation.
- [x] Integrate P1-02 and add concurrency tests.
- [x] Attach acceptance and integration evidence.
- [x] Complete merge requirements and mark `Done`.
