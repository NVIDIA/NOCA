# P1-01 — Contract models and core module seams

| Field | Value |
|---|---|
| Status | Done |
| Owner | Abhishek Pillai|
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | None |
| Merge dependencies | None |
| Last updated | 2026-07-31 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [schema notation](../../contract.md#normative-language-and-schema-notation),
[shared scalars](../../contract.md#shared-scalar-contracts),
[HTTP envelopes](../../contract.md#universal-http-envelopes), and
[required implementation artifacts](../../contract.md#required-implementation-and-conformance-artifacts).

<a id="goal"></a>
## Goal

Turn the version 1 contract into strict executable models and freeze the module
interfaces that allow the remaining Phase 1 engineers to work independently.

<a id="outcome"></a>
## Expected outcome

The repository has one importable contract package, a generated or
snapshot-tested OpenAPI document, typed protocols for every Phase 1 owner, and
shared fakes/fixtures that consumers can use without inventing local schemas.

<a id="scope"></a>
## Scope

- Implement Phase 1 public request, response, error, action, target, state,
  outcome, scheduler, adapter, and internal execution-plan models.
- Implement shared opaque identifier, timestamp, duration, coordinate, enum,
  and bounded JSON types.
- Configure strict Pydantic v2 behavior with unknown-field rejection.
- Define typed interfaces for roots, state stores, scheduler, reconciler,
  coordinator, idempotency store, visual adapter, semantic worker, audit, and
  capability aggregation.
- Provide canonical serialization, request hashing, builders, fakes, and
  golden fixtures owned by the contract package.
- Represent later-phase fields and actions without enabling their execution.
- Scaffold `computer_controller/` with import-safe module seams, a launcher
  honoring `COMPUTER_INTERACTION_PORT`, and an independent PyInstaller spec
  producing `computer_controller`.
- Add regression snapshots that protect existing service APIs, executable
  names, and default runner behavior.

### Out of scope

- Business logic, native platform calls, storage policy, scheduling, or route
  handlers.
- Changing a range, default, discriminator, or enum from `contract.md`.
- Editing existing service packages or adding the new executable to existing
  all-service runners.

<a id="implementation-details"></a>
## Implementation details

Use closed discriminated unions for `Action` and all verification conditions.
`Target` is the contract-authoritative callable structural discriminator and
requires exactly one target form without adding a wire tag. Worker and adapter
envelopes close payload/result pairing through their `command` or `operation`.
Keep absent optional fields distinct from explicit null. Centralize canonical
JSON and request hashing so idempotency callers cannot diverge. Version every
internal message with `contract_version=1`. Fakes record invocation facts and
support deterministic deadlines, cancellation, cleanup failure, and unknown
native outcomes. Regex validation compiles with the official RE2 binding.

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

This task owns model definitions and interface fixtures, not implementations.
Consumers import these definitions directly. If a consumer needs a new field,
the change is made in `contract.md` and this package first; consumers do not
wrap an untyped dictionary around the missing concept.

<a id="dependencies"></a>
## Dependencies

None. P1-03 through P1-12 may start after their required interfaces and
fixtures from this task are reviewed and frozen, without waiting for every
Phase 1 model to merge.

<a id="deliverables"></a>
## Deliverables

- Strict model package and public/internal union definitions.
- OpenAPI generation or snapshot test.
- Canonical JSON and request-hash implementation.
- Shared fake root/state/scheduler/adapter/worker/idempotency implementations.
- Serialization golden fixtures and schema-negative fixture corpus.
- A short interface stability and change-control note for parallel engineers.
- Isolated package/launcher/build-spec scaffolding and existing-service
  regression snapshots.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Unknown fields, invalid discriminators, mixed-lane targets, mixed
  expectation placement, NaN/infinity, and all documented bounds are enforced.
- Every Phase 1 success, error, action, result, worker message, and adapter
  result round-trips through JSON.
- Opaque identifiers are not parsed for business meaning.
- OpenAPI matches the executable models in CI.
- Later-phase requirements return `unsupported_capability` through a typed
  path; they cannot fall through to dispatch.
- No model field contains a native OS object or an unbounded arbitrary value.
- The new launcher defaults to port `8003`; existing packages, executable
  specs, and default runners remain byte-for-byte unchanged.

<a id="test-plan"></a>
## Test plan

- Property and table tests at every numeric/string/list boundary.
- One golden round trip per union variant.
- Unknown-field, wrong-lane, malformed-ID, invalid timestamp, and invalid-null
  tests.
- Canonical hash stability across key ordering and equivalent JSON encoding.
- OpenAPI snapshot and import-cycle tests.

<a id="risks"></a>
## Risks and mitigations

- **Schema drift:** make contract fixtures the only fixtures consumed by other
  modules.
- **Premature interface churn:** freeze Phase 1 seams in small reviewed slices
  and require contract changes for later edits.
- **Sensitive example data:** use synthetic placeholders in all goldens.

<a id="current-status"></a>
## Current status

Implementation and task-owned verification are complete in the working tree.
The generated OpenAPI schema uses a code-specific error `oneOf`, the manifest
corpus covers every declared action/target/verification/worker/browser/platform
variant, and semantic parity is checked with Draft 2020-12 `jsonschema`.
Acceptance evidence is recorded in
[`computer_controller/docs/phase-1-p1-01-plan-and-p1-02-audit.md`](../../../../computer_controller/docs/phase-1-p1-01-plan-and-p1-02-audit.md).

- [x] Assign owner.
- [x] Freeze Phase 1 interface list.
- [x] Implement models and strict validation.
- [x] Add fixtures, fakes, and canonical hashing.
- [x] Snapshot OpenAPI.
- [x] Attach acceptance evidence and mark `Done`.
