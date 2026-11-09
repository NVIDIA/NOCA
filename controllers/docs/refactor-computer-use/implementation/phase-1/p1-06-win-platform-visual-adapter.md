# P1-06-WIN — Windows visual adapter

| Field | Value |
|---|---|
| Status | In progress |
| Owner | Samir Kumar Nayak |
| Platform | Windows |
| Branch | `p1-06-win-platform-visual-adapter` |
| Start dependencies | P1-06 adapter contract |
| Merge dependencies | P1-05, P1-06 |
| Last updated | 2026-08-18 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Shared task:** [P1-06 common visual pipeline](./p1-06-common-visual-observation-and-input-pipeline.md)

<a id="goal"></a>
## Goal

Adapt Windows screenshot, geometry, hit-test, focus, pointer, wheel, and
keyboard mechanisms to the common visual protocol without owning state or
scheduling.

<a id="scope"></a>
## Scope

- Capture the Windows virtual desktop/display/window root and report actual
  real-cursor inclusion.
- Normalize per-display scaling, virtual desktop coordinates, window bounds,
  capture bounds, and rounding evidence.
- Implement current geometry, window hit testing, occlusion, foreground-root,
  and focus-owner preflight where supported.
- Translate normalized pointer, click, drag, wheel, type, key, hotkey, hold,
  release, and cleanup commands.
- Preserve Windows desktop-session propagation and native deadlines.
- Declare unavailable behavior rather than substituting UIA semantics.

### Out of scope

UIA semantic actions, target selection, transform ownership, scheduler logic,
or bringing a window to the foreground automatically.

<a id="implementation-details"></a>
## Implementation details

Keep DPI-awareness and coordinate-space handling explicit at adapter startup
and in diagnostics. Return native call and event facts even when final outcome
is unknown. Input cleanup is owner-bound. No UIA lookup may be used to convert
a visual target into a semantic target.

<a id="dependencies"></a>
## Dependencies

- [P1-06](./p1-06-common-visual-observation-and-input-pipeline.md): protocol
  and conformance suite.
- [P1-05](./p1-05-resource-scheduler-epochs-and-fairness.md): integration
  token/epoch path.
- [P1-02](./p1-02-physical-input-safety-and-cleanup.md): cleanup primitive.

<a id="deliverables"></a>
## Deliverables

- Windows implementation of supported P1-06 commands.
- DPI/display capability and input-unit declarations.
- Windows VM fixtures and native fault-injection seam.
- Operational notes for session, desktop, scaling, and cleanup constraints.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Shared P1-06 tests pass across advertised Windows scaling/display profiles.
- Moved/resized/occluded/wrong-focus targets refuse before input.
- Real pointer coordinates and movement facts match dispatch.
- Modifier/button cleanup survives injected failures.
- No UIA or semantic fallback occurs.
- Unsupported Windows session state keeps readiness false or returns a typed
  pre-dispatch error.

<a id="test-plan"></a>
## Test plan

- 100%, mixed-DPI, multiple-display, and negative-origin cases.
- Foreground/focus, minimized, moved, resized, and occluded windows.
- Pointer, drag, scroll, type, hotkey, hold, and cleanup sequences.
- Session loss, timeout, native partial-call, and shutdown faults.
- Cursor inclusion, telemetry redaction, and no-UIA-fallback tests.

<a id="current-status"></a>
## Current status

The Win32 observation layer, common adapter translation, complete `SendInput`
executor, startup DPI policy, readiness integration, deterministic conformance
tests, fault-injection tests, packaging declarations, and operational notes are
implemented on the task branch. A redacted, non-mutating native qualification
runner covers real DPI, session, geometry, capture, cursor, root, and
`SendInput`-availability probes. Local cross-platform tests exercise mixed-DPI
and negative-origin geometry, cursor-aware capture facts, roots, preflight,
complete pointer/keyboard translations, accepted-prefix handling, session
loss, redaction, and owner-bound cleanup.

Local verification on 2026-08-18 passes all 379
`computer_controller/tests` cases and all 118 repository regression cases.

Real Windows VM qualification remains required before this task can be marked
`Done`; no Windows desktop is attached to this task's execution environment.

- [x] Assign Windows owner.
- [x] Freeze DPI/display behavior declaration.
- [x] Implement capture/geometry/preflight.
- [x] Implement input/cleanup translations.
- [ ] Run shared suite in Windows VMs.
- [x] Publish source-level capability and deterministic test evidence.
- [ ] Publish Windows VM capability evidence and mark `Done`.
