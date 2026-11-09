# P1-07-WIN — Windows UIA provider

| Field | Value |
|---|---|
| Status | In review |
| Owner | Joe Li |
| Platform | Windows / UI Automation |
| Start dependencies | P1-07 worker contract |
| Merge dependencies | P1-05, P1-07 |
| Last updated | 2026-08-24 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Shared task:** [P1-07 common semantic pipeline](./p1-07-common-semantic-observation-and-action-pipeline.md)

<a id="goal"></a>
## Goal

Adapt Windows UI Automation observation and provider-native actions to the
common semantic worker protocol while keeping COM/native objects worker-local.

<a id="scope"></a>
## Scope

- Observe the supplied root through UIA with bounded traversal and hard native
  deadlines.
- Enumerate desktop and exact top-level HWND roots without depending on the
  visual adapter, including exact PID filtering and transient exclusion.
- Emit normalized serialized nodes, states, relationships, supported patterns,
  protected-value markers, look ID, and provider identity.
- Retain immutable UIA lookup context inside the worker.
- Implement only advertised safe UIA pattern operations and typed readback.
- Handle COM/native timeout and worker replacement without replay.

### Out of scope

System input, pixel conversion, foreground activation, common query logic,
multi-worker capacity, or fuzzy target matching.

<a id="implementation-details"></a>
## Implementation details

UIA patterns are the source of action capability; role/control type alone does
not authorize mutation. Focus is the explicit property-based exception: it is
advertised only when `IsEnabled` and `IsKeyboardFocusable` are both known true,
and both properties are rechecked immediately before `SetFocus`. Serialize only
bounded safe values. Record call-start before blocking on a mutating UIA call. A
worker crash or generation change invalidates its look; it never exports a COM
pointer to the listener.

Windows semantic scroll interprets `amount` as an exact count of UIA
`LargeIncrement` or `LargeDecrement` calls on the requested axis. Success
readback reports the unit plus requested and completed counts. A partial native
failure reports the known completed count in safe typed details and is not
replayed.

Phase 1 does not query or dispatch `LegacyIAccessiblePattern` and provides no
setting that enables it. Legacy-only controls may expose safe metadata but no
semantic mutation. Any future direct legacy path requires a separately frozen
opt-in configuration, authorization/readback policy, causal result mapping, and
conformance suite.

The source and packaged entrypoints establish Windows per-monitor-v2 DPI
awareness before runtime construction. The worker backend verifies that context
again before COM/UIA initialization, so source-mode spawned workers cannot
collect geometry under the Python executable's inherited DPI policy.

Phase 1 Windows discovery exposes the desktop and top-level HWND roots. Window
identity combines HWND, UIA RuntimeId, PID, process creation generation, and
provider generation; resolution verifies the same evidence. PID-filtered
discovery returns all exact matches so the caller can distinguish unique,
missing, and ambiguous results. It does not synthesize an application root from
one arbitrarily selected window. Top-level discovery walks the UIA Control View
and retains at most 10,000 siblings plus one overflow probe; a candidate that
disappears during this bounded live traversal is omitted.

<a id="dependencies"></a>
## Dependencies

- [P1-07](./p1-07-common-semantic-observation-and-action-pipeline.md): worker
  protocol, normalized schema, and conformance suite.
- [P1-05](./p1-05-resource-scheduler-epochs-and-fairness.md): ordered live
  dispatch integration.

<a id="deliverables"></a>
## Deliverables

- Windows UIA worker handlers and native-look table.
- Accessibility-owned Windows root enumeration and exact identity validation.
- UIA pattern/capability/readback mapping.
- Windows semantic fixtures and COM/native fault injection.
- Readiness and diagnostics notes for supported Windows sessions.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Shared P1-07 suite passes on advertised Windows versions.
- COM/UIA objects remain worker-local and generation-bound.
- Only available UIA patterns can dispatch an action.
- Focus dispatch requires live enabled and keyboard-focusable properties.
- Semantic scroll amount maps to exact UIA large-increment calls and reports
  requested and completed units.
- No direct LegacyIAccessible capability, default action, or enablement setting
  exists in Phase 1.
- No coordinate or system-input fallback occurs.
- Timeout/crash/unknown native outcome is typed and never auto-retried.
- Protected values remain redacted.

<a id="test-plan"></a>
## Test plan

- Invoke, value, text, selection, expand/collapse, range, property-authorized
  focus, exact/partially completed scroll units, and unsupported pattern
  fixtures.
- Complex windows, transient dialogs, large trees, and protected controls.
- Desktop, PID-filtered, multi-window ambiguity, HWND reuse, and provider-
  generation replacement discovery cases.
- Node disappearance, stale look, COM timeout, worker crash, and restart.
- System-pointer invariant and telemetry redaction tests.

<a id="current-status"></a>
## Current status

The worker-local Windows provider, lazy `comtypes` UIA backend, accessibility-
owned root enumeration, bounded native look table, exact HWND/runtime/process/
provider-generation resolution, pattern-derived action mapping, protected-
value policy, and deterministic cross-platform conformance suite are
implemented on `p1-07-win-platform-semantic-provider`. Native Windows
interactive-session qualification has passed on a development host. Signed
packaging and supported-release-matrix evidence remain deferred to the Phase 1
closeout before this task can be marked `Done`.

Implementation evidence:

- `computer_controller/platforms/windows/semantic.py` owns lazy MTA COM/UIA
  setup after verified per-monitor-v2 process initialization, safe-integer
  process-generation checks, bounded control-view traversal, pattern-derived
  capabilities with property-authorized focus, protected-value suppression,
  immutable looks, exact semantic-scroll unit accounting, dispatch readback,
  and typed causal failures.
- `computer_controller/tests/test_windows_uia_semantic_provider.py` applies
  the shared provider conformance mixin and Windows-specific pattern,
  protection, topology, deadline, native-fault, look-lifecycle, PID-reuse,
  COM-apartment, and no-system-input cases.
- The focused Windows provider suite passes 38 tests. The complete
  `computer_controller` suite passes 534 tests, native-import confinement and
  service isolation remain green, and the frozen OpenAPI fixture is unchanged.

### Development-host evidence recorded 2026-08-21

Native interactive qualification passed on Windows 11 Enterprise 64-bit,
version 10.0.28000, build 28000. The production Windows UIA backend verified:

- readiness and exact discovery of two top-level windows belonging to one PID;
- a complete 51-node Control View tree with no truncation or unresolved
  frontier;
- protected PasswordBox text/value redaction and rejection of `set_text`
  before any native call;
- focus, Unicode text replacement, press, direct invoke, toggle, range
  set/increment/decrement, selection, expand, collapse, and bidirectional
  semantic scrolling;
- exact scroll accounting: two downward and one upward UIA large-increment
  units requested and completed;
- typed rejection of a forged element token and unsupported right-click;
- retained-look release followed by typed stale-look rejection; and
- no system-pointer movement during any semantic operation.

The raw transcript and smoke output are retained outside the repository as
`windows-uia-live-<timestamp>.txt` and
`windows-uia-smoke-output-<timestamp>.txt`. SHA-256 manifests are retained with
those files for merge-request evidence. They are not committed because they
contain host-specific timestamps, PID, HWND, geometry, and environment data.
Signed packaged-artifact and supported-release-matrix qualification remains
deferred to the Phase 1 closeout.

- [x] Assign Windows semantic owner.
- [x] Freeze UIA pattern mappings.
- [x] Implement accessibility-owned root discovery and exact locator identity.
- [x] Implement observation/look retention.
- [x] Implement native actions/readback.
- [x] Run the shared provider suite and interactive fixture on Windows.
- [x] Record development-host capability evidence.
- [ ] Run the signed packaged release matrix and mark `Done`.
