# P1-13 — Core end-to-end qualification

| Field | Value |
|---|---|
| Status | Not started |
| Owner | Unassigned |
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | All Phase 1 interfaces and fixtures |
| Merge dependencies | P1-01 through P1-12 plus advertised platform tasks |
| Last updated | 2026-07-20 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [verification and test plan](../../services-design.md#verification-and-test-plan),
[acceptance criteria](../../services-design.md#acceptance-criteria),
[Phase 1 usable definition](../../implementation-plan.md#phase-1-usable-definition), and
[required conformance artifacts](../../contract.md#required-implementation-and-conformance-artifacts).

<a id="goal"></a>
## Goal

Prove that Phase 1 is a deployable, usable semantic and visual vertical slice
and that every supported failure remains safe, bounded, and honest.

<a id="outcome"></a>
## Expected outcome

A clean deployment on each advertised platform can complete both Phase 1 user
journeys, while concurrency, stale state, fault, cancellation, idempotency,
cleanup, successor, authorization, and redaction matrices pass with no leaked
task or native input.

<a id="scope"></a>
## Scope

- Build a hermetic Phase 1 service fixture with controllable roots, visual
  scenes, semantic trees, adapters, clock, scheduler, worker, and faults.
- Run live supported-platform smoke and conformance journeys in addition to
  fake-based deterministic tests.
- Validate direct canonical routes and every new-service canonical adapter
  reach the same coordinator.
- Exercise two-owner contention, independent-resource concurrency, queue
  bounds, stale identities/epochs, partial batches, unknown dispatch, cleanup,
  worker loss, deadlines, cancellation, and idempotency.
- Validate basic semantic/visual successors are reusable states.
- Verify deferred Phase 2–5 capabilities remain unadvertised and refuse before
  native dispatch.
- Produce the Phase 1 capability manifest, conformance report, deployment
  smoke procedure, and known-limit list.
- Build and launch `computer_controller` independently on port `8003`
  by default; prove existing service artifacts and default runners are
  unchanged.
- Verify old/new side-by-side qualification uses separate desktops or VMs and
  documents the same-desktop concurrency prohibition.

### Out of scope

- Implementing missing task-owned unit tests, accepting known safety failures,
  or certifying Phase 2–6 features.

<a id="implementation-details"></a>
## Implementation details

Qualification is evidence aggregation plus end-to-end behavior, not a place to
hide incomplete task ownership. Use stable scenario IDs mapped to normative
requirements and task acceptance criteria. Capture only redacted artifacts.
One platform may be advertised only when its relevant P1-06 and P1-07 tasks
pass; other platforms can remain explicitly unavailable.

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

P1-13 owns the integrated fixture, journey scenarios, qualification report,
and release recommendation. Each P1 task owns fixes and unit evidence for its
failures. P1-12 approves redacted evidence; operations consumes deployment
outputs.

<a id="dependencies"></a>
## Dependencies

- P1-01 through P1-12 completed for the enabled feature set.
- [P1-06 platform tasks](./README.md#task-index) and
  [P1-07 platform tasks](./README.md#task-index) completed for every platform
  advertised ready.
- GitLab CI runners/VM access for the advertised platform matrix.

<a id="deliverables"></a>
## Deliverables

- Deterministic end-to-end fixture and scenario suite.
- Per-platform semantic and visual journey evidence.
- Concurrency, stale-state, idempotency, fault, cleanup, and leak reports.
- Capability manifest and deferred-feature refusal report.
- Phase 1 deployment smoke/rollback procedure and release sign-off checklist.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Both documented usable journeys pass from a clean deployment on each
  advertised platform.
- Every model-originated mutation is state-bound and explicitly targeted.
- All new-service system-input paths use the same token/cleanup mechanism.
- Stale/wrong principal/lane/root/epoch/look/geometry/occlusion/focus failures
  refuse before native input.
- Identical idempotent duplicates produce one mutation.
- Partial/unknown outcomes preserve affirmative facts and never replay.
- Basic successors can be queried/used and remain same-lane.
- No task, lease, token, button, key, queue item, or sensitive telemetry remains
  after any scenario.
- All deferred capabilities are absent or return `unsupported_capability`.
- Existing Computer Use, Browser Use, and Terminal Use route/OpenAPI/build
  snapshots and default startup behavior are unchanged.

<a id="test-plan"></a>
## Test plan

- Visual journey: discover → screenshot state → pointer/focused-key action →
  result/successor → re-observe/continue.
- Semantic journey: discover → snapshot → cached query → native semantic action
  → result/successor → re-observe/continue.
- 1- and 20-action, action-3 failure, and unknown native mutation batches.
- Concurrent clients, same/different resources, queue saturation, cancellation,
  shutdown, worker crash, and service restart.
- Cross-principal, artifact, redaction, debug, capability, and OpenAPI checks.

<a id="risks"></a>
## Risks and mitigations

- **Flaky desktop tests:** separate deterministic fake tests from retry-free
  live conformance and retain diagnostic artifacts.
- **Qualification becomes a fix bucket:** route failures back to owning task.
- **Platform falsely advertised:** capability manifest is generated only from
  passing platform evidence.

<a id="current-status"></a>
## Current status

Implementation has not started. Scenario design can begin from contract
fixtures, but release execution waits for all enabled Phase 1 tasks.

- [ ] Assign qualification owner.
- [ ] Define scenario IDs and requirement traceability.
- [ ] Build deterministic fixture and CI orchestration.
- [ ] Run all enabled platform suites.
- [ ] Publish capability/conformance/deployment reports.
- [ ] Obtain Phase 1 release sign-off and mark `Done`.
