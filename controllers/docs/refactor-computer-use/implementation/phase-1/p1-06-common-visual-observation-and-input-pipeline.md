# P1-06 — Common visual observation and input pipeline

| Field | Value |
|---|---|
| Status | Done |
| Owner | Codex |
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | P1-01 visual adapter interfaces |
| Merge dependencies | P1-03, P1-04, P1-05 |
| Last updated | 2026-08-14 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [visual observation](../../services-design.md#visual-observation),
[visual execution routes](../../services-design.md#execution-routes),
[visual state contracts](../../contract.md#observation-and-saved-state-contracts),
[action contracts](../../contract.md#action-transaction-contracts), and
[platform adapter contracts](../../contract.md#platform-adapter-contracts).

<a id="goal"></a>
## Goal

Build one platform-neutral visual pipeline for screenshot states, coordinate
transforms, visual preflight, normalized system input, and typed execution
facts.

<a id="outcome"></a>
## Expected outcome

Platform adapters implement one frozen interface and pass one shared suite.
The common layer can create a visual state and prepare safe explicit pointer or
focused-keyboard commands without using semantic information.

<a id="scope"></a>
## Scope

- Normalize base screenshot capture, encoding/artifact disposition, cursor
  metadata, virtual desktop/display/root geometry, and timestamps.
- Define capture/model/display/desktop coordinate spaces and invertible
  transforms with one final rounding rule.
- Create P1-04 visual-state payloads through the store interface.
- Define platform hooks for current geometry, hit testing, occlusion, active
  root/focus ownership, pointer, wheel, typing, keys, hotkeys, and holds.
- Implement shared preflight sequencing and typed adapter request/result
  translation.
- Provide shared golden fixtures for every platform task.

### Out of scope

- Choosing targets, scheduler leases, semantic information, zoom/node crops,
  successor policy, or verification.

<a id="implementation-details"></a>
## Implementation details

The common layer preserves source coordinates and returns capture and final
desktop coordinates. It rounds once at native dispatch. Pointer actions require
current geometry, bounds, hit-test, and occlusion checks. Focused keyboard
actions require the captured root to own current focus. If an adapter cannot
provide a required preflight capability, it reports unsupported and the action
is refused; the common layer does not guess or activate the root.

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

P1-06 owns visual payload normalization, transform math, shared preflight, and
adapter contracts. P1-06-LNX/WIN/MAC own native translations. P1-08 chooses and
grounds a target; P1-05/P1-02 own input authorization; P1-09 owns dispatch
ordering and outcome composition.

<a id="dependencies"></a>
## Dependencies

- [P1-01](./p1-01-contract-models-and-core-module-seams.md): visual and adapter
  models/fakes.
- [P1-03](./p1-03-identities-and-root-registry.md): root identity/geometry.
- [P1-04](./p1-04-semantic-and-visual-state-stores.md): visual state insertion.
- [P1-05](./p1-05-resource-scheduler-epochs-and-fairness.md): epoch and input
  token integration.

<a id="deliverables"></a>
## Deliverables

- Common visual capture service and payload builder.
- Transform library with golden vectors and rounding declaration.
- Visual preflight coordinator and normalized adapter protocol.
- Shared fake adapter and cross-platform conformance suite.
- Base-capture inline/artifact handling and capability model.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Transform round trips and clipping rules match contract fixtures.
- Visual state records real cursor inclusion honestly.
- Bounds, geometry, hit test, occlusion, or focus fails before native input.
- The common pipeline never reads a semantic tree or ref.
- All adapter results preserve native-start/return, provider acceptance,
  emitted-event, pointer-movement, and cleanup facts.
- Unsupported preflight or input capabilities are advertised and refused.

Strict resource-epoch equality is intentionally outside this common visual
layer: P1-08 compares the hydrated state's epoch with P1-05's authoritative
resource binding before producing an execution plan. P1-09 repeats required
runtime preflight under the acquired input token before dispatch.

<a id="test-plan"></a>
## Test plan

- Multi-display, negative-origin, scale, resize, model-resize, and rounding
  transform goldens.
- Stale bounds, wrong root, occlusion, focus, and out-of-bounds tests.
- Inline versus artifact capture bounds.
- Fake-adapter fault injection before/during/after input.
- Test proving semantic fixtures cannot influence visual target resolution.
- GUI-free regression test composing capture, state publication, grounding,
  preflight, command normalization, dispatch facts, cleanup, and semantic
  isolation.

<a id="manual-verification"></a>
## Manual verification

From the repository root, run:

```bash
venv/bin/python -m unittest \
  computer_controller.tests.test_visual_pipeline_smoke -v
```

On macOS, manual invocation on 2026-08-14 exercised all seven composed-pipeline
checkpoints and produced:

```text
test_gui_free_common_visual_pipeline_smoke (...) ... ok
Ran 1 test
OK
```

This verification is GUI-free by design. Native screenshot, display, window,
pointer, and keyboard behavior remains acceptance scope for
P1-06-LNX/WIN/MAC; public-route verification begins with P1-11.

<a id="risks"></a>
## Risks and mitigations

- **Platform geometry disagreement:** normalize explicit spaces and preserve raw
  provider values in bounded diagnostics.
- **False-safe preflight:** unsupported checks fail closed.
- **Platform drift:** every native task consumes the same versioned suite.

<a id="current-status"></a>
## Current status

Implementation is complete on
`p1-06-common-visual-observation-and-input-pipeline`. The common layer now
normalizes validated PNG/JPEG captures into immutable P1-04 visual states,
accounts external image bytes, anchors state and artifact retention to the
service clock, uses bounded principal-bound artifacts above the inline limit,
and owns artifact cleanup through state eviction. Lifespan
wiring creates the bounded visual and base-artifact stores in a private,
per-startup directory that is removed on shutdown, without enabling a public
route ahead of P1-11.

Transform primitives cover capture, model, display, and desktop spaces,
negative origins, affine composition/inversion, half-open clipping, region
anchors that remain on included samples for single-pixel and edge cases, and
one declared final rounding step. Pointer and focus preflight are
typed, capability-gated, token-bound, and fail closed for stale roots, changed
geometry, wrong hit roots, occlusion, and focus mismatch. Command translation
covers normalized pointer, drag, scroll, typing, key, hotkey, and hold requests
and preserves dispatch uncertainty plus separate cleanup facts. Clipboard
write-and-paste and replacement typing fail closed until their coordinator-owned
multi-command plans exist.

The reusable
`computer_controller.contracts.testing.visual_conformance` mixin and fixture
builder are the shared handoff to P1-06-LNX/WIN/MAC. Contract corpus fixtures
include the visual-preflight result variant. The shared suite validates real
encoded captures through the common capture policy, exercises unsafe preflight
facts without activation, and requires native-boundary fault scenarios. The
GUI-free visual regression coverage composes the common pipeline through seven
checkpoints and is collected by the cross-platform Computer Interaction test
jobs. The complete Computer Interaction suite passes 353 tests on macOS,
including input-isolation, legacy-regression, contract/OpenAPI, scheduler,
state-store, and visual tests.

- [x] Assign owner.
- [x] Freeze common visual adapter protocol.
- [x] Implement transforms and capture payloads.
- [x] Implement shared preflight and fixtures.
- [x] Add common-pipeline regression coverage and negative acceptance matrices.
- [x] Hand fixtures to all three platform tasks.
- [x] Attach acceptance evidence and mark `Done`.
