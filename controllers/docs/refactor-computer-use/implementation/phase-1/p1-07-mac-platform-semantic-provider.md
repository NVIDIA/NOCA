# P1-07-MAC — macOS AX provider

| Field | Value |
|---|---|
| Status | In progress |
| Owner | Joe Li |
| Platform | macOS / Accessibility |
| Start dependencies | P1-07 worker contract |
| Merge dependencies | P1-05, P1-07 |
| Last updated | 2026-08-17 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Shared task:** [P1-07 common semantic pipeline](./p1-07-common-semantic-observation-and-action-pipeline.md)

<a id="goal"></a>
## Goal

Adapt macOS Accessibility observation and provider-native actions to the common
semantic worker protocol while keeping AX objects worker-local.

<a id="scope"></a>
## Scope

- Observe the supplied root through macOS AX with bounded traversal and native
  deadlines.
- Emit normalized serialized attributes, roles, states, relationships,
  supported actions, protected markers, look ID, and provider identity.
- Retain immutable AX lookup context inside the worker.
- Implement only advertised safe AX actions/value operations and readback.
- Surface missing/revoked Accessibility authorization through readiness.

### Out of scope

System input, pixel targeting, application activation, common query logic,
multi-worker capacity, or fuzzy target matching.

<a id="implementation-details"></a>
## Implementation details

AX objects never cross the worker boundary. Authorization is checked before
readiness and again where native APIs require. Bound every attribute/value and
record native mutation start before waiting for a response. Unsupported or
ambiguous AX behavior refuses rather than synthesizing keyboard/pointer input.

<a id="dependencies"></a>
## Dependencies

- [P1-07](./p1-07-common-semantic-observation-and-action-pipeline.md): worker
  protocol, normalized schema, and conformance suite.
- [P1-05](./p1-05-resource-scheduler-epochs-and-fairness.md): ordered live
  dispatch integration.

<a id="deliverables"></a>
## Deliverables

- macOS AX worker handlers and native-look table.
- AX action/attribute/capability/readback mapping.
- macOS semantic fixtures and authorization/native fault injection.
- Permission/readiness and operational notes.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Shared P1-07 suite passes on advertised macOS versions.
- AX objects remain worker-local and generation-bound.
- Missing authorization prevents readiness or returns a typed safe error.
- Unsupported actions never fall back to coordinates or system input.
- Timeout/crash/unknown native outcome is typed and never auto-retried.
- Protected values remain redacted.

<a id="test-plan"></a>
## Test plan

- Buttons, text, menus, tables, lists, dialogs, sheets, and protected controls.
- Large-tree and bounded-attribute fixtures.
- Permission missing/revoked/restored, stale look, timeout, crash, and restart.
- System-pointer invariant and telemetry redaction tests.

<a id="current-status"></a>
## Current status

The worker-local macOS provider, PyObjC Accessibility backend, bounded native
look table, frozen role/action translation, permission seam, and deterministic
platform conformance suite are implemented on
`p1-07-mac-platform-semantic-provider`. The implementation is intentionally
still `In progress` while the merge request is reviewed. Shared and synthetic
platform tests pass, and live development-host observation and native-mutation
smoke evidence is attached. Signed, notarized artifact verification across the
supported macOS release matrix is deferred to P1-13 after production runtime
and packaging integration are complete.

Implementation evidence:

- `computer_controller/platforms/macos/semantic.py` implements lazy
  ApplicationServices loading, readiness, exact application/window/desktop
  root resolution, deadline-bearing bounded traversal, normalized AX fields,
  immutable generation-bound looks, exact resolution, safe native dispatch,
  and typed native failures.
- `computer_controller/tests/test_macos_semantic_provider.py` runs the shared
  P1-07 provider conformance suite and macOS permission, truncation, topology,
  role/action, protected-field, look-lifecycle, causal-fault, and readback
  cases without requiring TCC on CI workers.
- `computer_controller/docs/macos-semantic-provider.md` freezes the Phase 1
  mapping and documents permission, root identity, coordinate, lifecycle, and
  operational behavior.
- The full Computer Interaction suite passes 318 tests. On an authorized
  arm64 macOS 26.5.2 development host, the production backend reports ready
  and a read-only desktop observation returns 20 bounded normalized nodes with
  explicit `node_limit` truncation. No AX text was printed by the probe.
- On an Accessibility-authorized arm64 macOS 26.5.2 development host, live
  smoke testing verified TextEdit `set_text` with AX readback, exact
  retained-look lifecycle and typed stale-target failures, and Calculator
  buttons 7, 8, and 9 through `AXPress` without pointer, keyboard, or
  Quartz-event fallback.

- [x] Assign macOS semantic owner.
- [x] Freeze AX capability mappings.
- [x] Implement observation/look retention.
- [x] Implement native actions/readback.
- [x] Run shared suite on macOS fixtures.
- [x] Attach development-host capability evidence.
- [ ] Merge the implementation and mark `Done`.
