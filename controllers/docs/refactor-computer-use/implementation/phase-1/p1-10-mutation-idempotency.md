# P1-10 — Mutation idempotency

| Field | Value |
|---|---|
| Status | In progress |
| Owner | Joe Li |
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | P1-01 idempotency interfaces |
| Merge dependencies | P1-09 |
| Last updated | 2026-08-27 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [idempotency and retry safety](../../services-design.md#idempotency-and-retry-safety),
[outcome architecture](../../services-architecture.md#reconciliation-verification-and-outcomes), and
[idempotency contracts](../../contract.md#idempotency-contracts).

<a id="goal"></a>
## Goal

Prevent client retries and concurrent duplicates from replaying a native
mutation while preserving the complete original result, including uncertainty.

<a id="outcome"></a>
## Expected outcome

One principal/route/key/canonical-request tuple has one execution owner. Other
identical callers join or replay that result; different requests using the key
receive a conflict before dispatch.

<a id="scope"></a>
## Scope

- Canonicalize and hash the normalized request through P1-01.
- Bind reservations to principal, route, key, request hash, service instance,
  creation/expiry, and result state.
- Reserve before P1-09 native execution.
- Permit one in-flight owner and allow identical concurrent duplicates to wait
  within their deadlines.
- Store/replay the complete bounded response, including `unknown`, cleanup,
  warnings, epochs, and successor summary.
- Enforce TTL/count/byte bounds, fence expired active owners as uncertainty
  tombstones, and clean up expired completed records deterministically.
- Reject conflicting reuse and old-service records.

### Out of scope

- Retrying actions, distributed idempotency across service instances, or
  reconstructing a result after the bounded record is lost.

<a id="implementation-details"></a>
## Implementation details

The idempotency wrapper surrounds the P1-09 coordinator entry point. It does
not sit inside an individual action loop. Reservation and publication are
atomic. If the execution owner crashes after possible dispatch and before a
complete response, the record resolves to an honest unknown/failure form and
duplicates do not dispatch again.

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

P1-10 owns reservation, duplicate join/replay, conflict, retention, and
canonical request binding. P1-01 owns canonical serialization. P1-09 owns the
execution result. P1-11 merely passes the key and returns the wrapper result.

<a id="dependencies"></a>
## Dependencies

- [P1-01](./p1-01-contract-models-and-core-module-seams.md): canonical JSON,
  hash, and idempotency models.
- [P1-09](./p1-09-coordinator-outcomes-and-basic-successors.md): one bounded
  coordinator invocation/result to wrap.

<a id="deliverables"></a>
## Deliverables

- Bounded in-memory idempotency store and atomic reservation API.
- Coordinator wrapper for owner/join/replay/conflict paths.
- Canonical request hash integration.
- Expiry, capacity, shutdown, and diagnostic handling.
- Concurrency and crash-window tests.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Concurrent identical requests produce exactly one coordinator/native call.
- Completed duplicates return the complete bounded owner result with only the
  required replay marker changed.
- A reused key with different principal/route/request conflicts before
  dispatch.
- Unknown original results replay as unknown and never trigger native retry.
- Expiry/capacity/service restart behavior is typed and cannot imply the action
  did not occur; expired active owners remain fenced for one tombstone TTL.
- Records respect configured count, byte, and TTL limits.

<a id="test-plan"></a>
## Test plan

- High-concurrency duplicate join with deterministic adapter call count.
- Same key with changed action/order/state/deadline/route/principal.
- Owner cancellation/crash before dispatch, after start, during cleanup, and
  before result publication.
- Unknown result replay and successor/artifact retention bounds.
- TTL, capacity, expired-first eviction, and service-restart tests.

<a id="risks"></a>
## Risks and mitigations

- **Canonical mismatch:** only P1-01 canonical bytes are hashed.
- **Owner disappears:** finalize an honest terminal record without replay.
- **Result too large:** admit keyed mutation only when the configured ceiling
  can retain the full 64 MiB contract result bound; otherwise reject before
  reconciliation or native execution.

<a id="current-status"></a>
## Current status

Implementation is in progress on `p1-10-mutation-idempotency`. The working
tree contains the bounded in-memory store, canonical request binding, one-owner
mutation entry point, duplicate join/replay/conflict handling, and runtime
composition around the merged P1-09 coordinator. Focused concurrency, unknown
outcome, owner-loss, expiry, capacity, byte-limit, shutdown, and service-binding
tests pass. Implementation qualification is complete after owner-expiry
fencing and result-bound admission were tightened; commit and review remain.

Acceptance evidence recorded on 2026-08-27:

- 23 focused P1-10 tests pass, including a 16-caller concurrent duplicate
  join that produces one coordinator/native dispatch and 15 stored-result
  replays.
- Request, action order, route, principal, active-owner fencing, completed
  expiry, count, byte, cancellation, shutdown, wrong-service, successor,
  unknown-outcome, and pre/post-dispatch owner-loss behavior is covered with
  deterministic assertions.
- The reconciler, coordinator, coordinator-fault, and P1-10 focused regression
  set passes 124 tests.
- All 763 Computer Interaction tests and all 118 legacy service tests pass.
- The deterministic OpenAPI check passes without a fixture change.

- [x] Assign owner.
- [x] Freeze reservation/store interfaces.
- [x] Implement canonical binding and bounded store.
- [x] Wrap P1-09 owner/join/replay paths.
- [x] Add concurrency/crash tests.
- [ ] Attach acceptance evidence and mark `Done`.
