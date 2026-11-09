# P1-03 — Identities and root registry

| Field | Value |
|---|---|
| Status | In progress |
| Owner | Codex |
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | P1-01 identity/root interfaces |
| Merge dependencies | P1-01 |
| Last updated | 2026-08-12 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [root model](../../services-design.md#root-model),
[roots form one target forest](../../services-architecture.md#roots-form-one-target-forest),
[root discovery contracts](../../contract.md#root-discovery-and-lifecycle-contracts), and
[root registry contracts](../../contract.md#root-registry-and-state-store-contracts).

<a id="goal"></a>
## Goal

Create stable, principal-bound public identities and a bounded registry that
maps targetable desktop/native surfaces without confusing a root with an
observation state.

<a id="outcome"></a>
## Expected outcome

Clients can discover roots with stable IDs and generations. Metadata refresh
does not churn identity, while native replacement, PID reuse, ambiguous
matching, or retirement cannot resurrect an old target.

<a id="scope"></a>
## Scope

- Generate and validate service, request, root, state, transaction, run, look,
  artifact, and other Phase 1 opaque IDs through P1-01 types.
- Normalize desktop, display, application, window, transient surface, and
  currently supported explicit root descriptors.
- Build root keys from provider identity, native surface identity, process
  identity where applicable, and generation.
- Reconcile discoveries, update metadata, create new mappings, and retire
  disappeared or replaced roots.
- Enforce principal/service binding, count bounds, retirement grace, and safe
  cached-state references to retired metadata.

### Out of scope

- Browser-page delegation, application launch/terminate, and window mutation;
  those arrive in Phase 5.
- Observation payloads, native looks, and resource epochs.

<a id="implementation-details"></a>
## Implementation details

PID is an identity input, never the complete key. Stable provider-native
identity preserves `root_id` and `root_generation` during title or bounds
refresh. New, ambiguous, or replaced identity receives a new `root_id` with
`root_generation=1`; generations do not continue across root IDs. Retirement
blocks new live work but does not delete independently retained state.
Registry reads and mutations use typed records and deterministic ranking.

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

This task owns public root identity, descriptor reconciliation, generations,
and retirement. Platform discovery adapters supply descriptors; P1-04 stores
reference root ID/generation; P1-05 derives resource keys; neither consumer may
maintain a shadow root map.

Every active and retirement transition is also delivered through a reliable
internal lifecycle sink so P1-05 can register or withdraw the corresponding
resource binding. The bounded diagnostic event queue remains observational and
must not be used for this correctness handoff.

<a id="dependencies"></a>
## Dependencies

- [P1-01](./p1-01-contract-models-and-core-module-seams.md): ID types,
  `RootDescriptor`, registry protocol, and fixtures.

P1-04 and P1-05 may start against the frozen registry fake. P1-08 requires the
real registry before live execution is enabled.

<a id="deliverables"></a>
## Deliverables

- Typed opaque-ID generation/validation helpers.
- Bounded root registry and discovery reconciliation algorithm.
- Provider descriptor normalization seam.
- Root retirement and generation invalidation events.
- Root discovery API service methods and deterministic test fixtures.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Harmless metadata refresh preserves `root_id` and generation.
- Native replacement, ambiguous reuse, and PID reuse allocate a new identity.
- Disappeared roots retire and reject new live work.
- Cached state can still name retired root metadata until its own retention
  ends without making the root actionable.
- Cross-principal and old-service-instance access is rejected.
- Registry bounds and retirement cleanup are deterministic and observable.

<a id="test-plan"></a>
## Test plan

- Descriptor add/update/remove/reappear matrices.
- PID reuse and identical-title multi-window fixtures.
- Dialog, sheet, menu, and transient-root retirement tests.
- Principal/service binding and malformed-ID tests.
- Registry capacity, grace-period, and concurrent-discovery tests.

<a id="risks"></a>
## Risks and mitigations

- **Unstable provider identity:** declare provider-specific identity evidence
  and allocate a new root when evidence is ambiguous.
- **State deletion coupled to retirement:** test separate lifetimes explicitly.
- **Identity leakage:** keep IDs opaque and telemetry hashed/redacted.

<a id="current-status"></a>
## Current status

Implementation is active on `p1-03-identities-root-registry`. The opaque-ID
authority, bounded registry, reconciliation and retirement lifecycle,
normalization/service seam, events, diagnostics, runtime wiring, and acceptance
matrix are implemented in the working tree and undergoing final review.

- [x] Assign owner.
- [x] Freeze P1-01 root interfaces.
- [x] Implement ID helpers and registry.
- [x] Add provider identity fixtures.
- [x] Add retirement and reuse tests.
- [ ] Attach acceptance evidence and mark `Done`.
