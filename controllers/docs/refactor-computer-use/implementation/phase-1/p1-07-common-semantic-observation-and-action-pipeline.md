# P1-07 — Common semantic observation and action pipeline

| Field | Value |
|---|---|
| Status | In progress |
| Owner | Joe Li |
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | P1-01 semantic worker interfaces |
| Merge dependencies | P1-03, P1-04, P1-05 |
| Last updated | 2026-08-14 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [semantic observation](../../services-design.md#semantic-observation),
[progressive disclosure](../../services-design.md#progressive-semantic-disclosure),
[progressive read contracts](../../contract.md#progressive-semantic-read-contracts),
[AX worker IPC](../../contract.md#ax-worker-ipc-contracts), and
[platform adapter contracts](../../contract.md#platform-adapter-contracts).

<a id="goal"></a>
## Goal

Build one platform-neutral semantic pipeline for supervised observation,
normalized trees, folded outlines, cached progressive reads, exact ref lookup,
and provider-native actions.

<a id="outcome"></a>
## Expected outcome

AT-SPI, UIA, and AX providers implement the same worker protocol and shared
conformance suite. The service can create one immutable semantic state, query
its retained content, and dispatch only explicitly supported native semantic
operations.

<a id="scope"></a>
## Scope

- Define supervised worker request/response envelopes and Phase 1 slot-0
  generation semantics.
- Normalize provider nodes, roles, states, attributes, relationships,
  capabilities, bounds metadata, and protected-value redaction.
- Build deterministic state-scoped refs and a bounded folded initial outline.
- Implement cached search, expand, inspect, and Unicode-safe read-text paging
  over P1-04 state without unnecessary native calls.
- Define exact look/ref resolution and normalized semantic action/readback
  commands.
- Provide shared provider fixtures and fault cases.

### Out of scope

- Multi-worker capacity, live wait/refresh, fuzzy re-resolution, ref
  stabilization, pixel fallback, or system keyboard/pointer input.
- Semantic `type_text`: Phase 1 exposes explicit provider-native `set_text`, but
  its worker union has no provider-neutral append-text operation. The version-1
  action continues to parse and is refused as an unsupported Phase 1 capability.
  P2-05 owns the append operation, provider mappings, and conformance coverage.

<a id="implementation-details"></a>
## Implementation details

Phase 1 may run one supervised worker recorded as slot 0 with a generation.
Native objects remain inside that worker. The coordinator stores only a look
ID and normalized data. Initial output is folded while the complete bounded
tree remains queryable. Each native action requires the exact state look,
provider capability, ref, owner slot, and generation; missing evidence fails
closed.

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

P1-07 owns normalization, outline/query algorithms, worker protocol, exact
semantic resolution, and shared provider tests. P1-07-LNX/WIN/MAC own native
provider translations. P1-04 owns state retention, P1-08 owns transaction
grounding, and P1-09 owns dispatch ordering/results.

<a id="dependencies"></a>
## Dependencies

- [P1-01](./p1-01-contract-models-and-core-module-seams.md): semantic models,
  worker envelopes, fakes, and result variants.
- [P1-03](./p1-03-identities-and-root-registry.md): root/provider identity.
- [P1-04](./p1-04-semantic-and-visual-state-stores.md): semantic state store.
- [P1-05](./p1-05-resource-scheduler-epochs-and-fairness.md): live resource
  ordering/epoch integration.

<a id="deliverables"></a>
## Deliverables

- Common semantic observation service and normalization library.
- Folded outline and cached search/expand/inspect/read-text implementations.
- Phase 1 worker protocol, supervisor seam, and exact look/ref resolver.
- Shared fake provider, normalized fixtures, and cross-platform conformance
  suite.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Large trees retain omitted descendants that cached search can find.
- Folded output, pagination, truncation, and counts are deterministic/bounded.
- Protected values stay redacted through all cached reads and errors.
- Native objects never leave a worker and stale slot/generation fails closed.
- A semantic action requires an advertised provider operation and never emits
  system pointer/keyboard input or resolves through pixels.
- Provider faults return typed start/return/readback facts.

<a id="test-plan"></a>
## Test plan

- Large/deep/wide tree normalization, truncation, and ref determinism tests.
- Search, expand, inspect, paging, continuation, Unicode, and protected-value
  fixtures.
- Wrong root/state/ref/look/slot/generation/capability tests.
- Worker timeout/crash and uncertain native mutation tests.
- Test proving no system-input adapter is called by semantic actions.

<a id="risks"></a>
## Risks and mitigations

- **Provider semantic mismatch:** normalize into explicit common fields while
  retaining provider/capability identity.
- **Unbounded trees/text:** enforce limits during traversal and serialization.
- **Native-object leakage:** worker IPC accepts only serialized contracts.

<a id="current-status"></a>
## Current status

The common implementation is complete on
`p1-07-common-semantic-observation-action-pipeline` and is awaiting review.
It consumes the frozen P1-01 worker contracts and the root, state-store, and
scheduler implementation seams available in this branch. Native AT-SPI, UIA,
and macOS AX translations remain owned by their platform tasks.

Integration evidence:

- `computer_controller/core/semantic.py` validates complete worker topology,
  normalizes and redacts nodes, assigns deterministic state-scoped refs, folds
  bounded initial outlines, and serves authenticated cached search, expand,
  inspect, and Unicode-scalar read-text pages.
- `computer_controller/core/semantic_worker.py` provides bounded Phase 1 slot-0
  supervision, generation rotation, typed transport-failure facts, and a
  private serialized pipe that keeps handler/native objects child-local.
- `computer_controller/services/semantic.py` joins authoritative roots,
  scheduler read leases and epochs, immutable semantic state publication,
  exact look/ref/capability resolution, and provider-native semantic dispatch.
- `computer_controller/contracts/testing/semantic.py` exports provider-neutral
  node/tree builders and a serialized synthetic provider, while
  `semantic_conformance.py` provides the reusable exact-look, token,
  generation, release, capability, and dispatch suite for Linux, Windows, and
  macOS adapters.
- `computer_controller/tests/test_semantic_pipeline.py` covers large folded
  trees, malformed topology, truncation, deterministic refs, authenticated
  continuation, progressive reads, Unicode paging, protected data, stale
  generations, capability refusal, queue bounds, private IPC, forced worker
  termination/reaping, and uncertain native-dispatch faults. The full service
  suite passes 299 tests.
- Phase 2 live reads, refresh, fuzzy re-resolution, reference stabilization,
  and multiple AX worker slots fail closed or remain deliberately unwired.
  OSWorld XML is explicitly refused until that representation is implemented.
  The semantic dispatch path acquires no physical-input token and has no pixel
  fallback.

- [x] Assign owner.
- [x] Freeze worker and normalized-node contracts.
- [x] Implement normalization/folding/cached reads.
- [x] Implement exact resolver and shared provider suite.
- [x] Hand fixtures to all three provider tasks.
- [ ] Attach acceptance evidence and mark `Done`.
