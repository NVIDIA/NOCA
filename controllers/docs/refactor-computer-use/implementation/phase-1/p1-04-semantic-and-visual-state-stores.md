# P1-04 — Semantic and visual state stores

| Field | Value |
|---|---|
| Status | In progress |
| Owner | Codex |
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | P1-01 state/store interfaces |
| Merge dependencies | P1-01, P1-03 |
| Last updated | 2026-08-13 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [observation state and retention](../../services-design.md#observation-state-and-retention),
[identity and state model](../../services-architecture.md#identity-and-state-model),
[observation contracts](../../contract.md#observation-and-saved-state-contracts), and
[state-store contracts](../../contract.md#root-registry-and-state-store-contracts).

<a id="goal"></a>
## Goal

Provide immutable, independently bounded semantic and visual state stores that
make every later query and action explicitly state-bound.

<a id="outcome"></a>
## Expected outcome

One common state header identifies ownership, lane, root/generation, epoch,
service instance, timestamps, retention, predecessor, and native-look owner.
Lane payloads remain separate and can be read concurrently without ambient
“current state.”

<a id="scope"></a>
## Scope

- Implement common state headers and semantic/visual record variants.
- Store complete bounded normalized semantic trees, ref tables, folded-view
  metadata, native look ID, owner slot, and worker generation.
- Store visual image/artifact references, cursor metadata, geometry, coordinate
  transforms, and derived/predecessor lineage needed by Phase 1.
- Enforce principal, service, lane, root, TTL, count, byte, node, depth, and
  field-size bounds independently per store.
- Provide typed put/get/read-lease/evict/diagnostic operations and eviction
  events.
- Support basic final successor insertion without requiring rich diffs.

### Out of scope

- Capturing data, semantic search algorithms, visual transforms, or deciding
  successor policy.
- Native look ownership storage inside workers; this task only records it.

<a id="implementation-details"></a>
## Implementation details

Insertion is atomic: validate the complete record and reserve its byte budget
before publishing the ID. Reads never mutate the record. Eviction uses the
documented TTL/count/byte policy and respects active read/download leases.
Evicting a worker-native look does not erase the normalized semantic state;
it only changes actionability determined by the reconciler.

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

This task owns persisted in-memory observation records and retention. P1-06
and P1-07 create lane payloads; P1-08 authorizes/hydrates; P1-09 chooses when
to capture successors. No router or adapter maintains a parallel state cache.

<a id="dependencies"></a>
## Dependencies

- [P1-01](./p1-01-contract-models-and-core-module-seams.md): state models,
  store protocols, limits, and fixtures.
- [P1-03](./p1-03-identities-and-root-registry.md): root identity and
  generation validation for merge.

<a id="deliverables"></a>
## Deliverables

- Common state header and lane store implementations.
- Byte/count/TTL accounting and eviction scheduler.
- Read/download lease and eviction event support.
- Store diagnostics with redacted, bounded fields.
- Semantic and visual retention/fault test suites.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- State records are immutable after publication.
- Semantic records contain no screenshot payload; visual records contain no AX
  tree or semantic ref table.
- Cross-principal, old-service, wrong-lane, expired, and evicted reads fail with
  typed errors.
- Semantic cached reads may survive native-look eviction but actions cannot.
- Count, byte, TTL, node, depth, and active-lease behavior match the contract.
- Successor/predecessor lineage cannot cross roots or silently change lanes.

<a id="test-plan"></a>
## Test plan

- Boundary tests for every retention dimension.
- Concurrent put/get/evict/read-lease tests.
- Look eviction versus cached semantic readability test.
- Root retirement and service restart invalidation tests.
- Lane contamination and cross-principal tests.
- Memory-accounting and deterministic eviction-order tests.

<a id="risks"></a>
## Risks and mitigations

- **Under-counted memory:** include payloads, refs, transforms, and bookkeeping
  in accounting tests.
- **Mutable nested structures:** freeze/copy validated payloads at insertion.
- **Eviction races:** use typed leases and atomic publish/remove boundaries.

<a id="current-status"></a>
## Current status

Implementation is active on `p1-04-semantic-visual-state-stores`. The bounded
semantic and visual stores now implement immutable copy-on-publication,
independent runtime-configured limits, complete-record validation, atomic
insertion and deterministic eviction planning, retention holds, native-look
lifetime separation, successor relations, redacted diagnostics, and bounded
eviction events. The implementation consumes the frozen P1-01 contracts and
is intentionally isolated from P1-03-owned runtime and root-registry files.

P1-03 integration remains a merge gate. The store exposes root-validation and
actionability resolver seams so the real registry can validate root ownership,
generation, retirement, and later epoch/worker state without maintaining a
shadow root map.

- [x] Assign owner.
- [x] Freeze state/store protocols.
- [x] Implement common and lane records.
- [x] Implement accounting, leases, and eviction.
- [x] Add concurrency and retention tests.
- [ ] Attach acceptance evidence and mark `Done`.
