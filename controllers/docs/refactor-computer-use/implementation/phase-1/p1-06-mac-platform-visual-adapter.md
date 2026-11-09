# P1-06-MAC — macOS visual adapter

| Field | Value |
|---|---|
| Status | In progress |
| Owner | Abhishek Pillai |
| Platform | macOS |
| Start dependencies | P1-06 adapter contract |
| Merge dependencies | P1-05, P1-06 |
| Last updated | 2026-08-18 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Shared task:** [P1-06 common visual pipeline](./p1-06-common-visual-observation-and-input-pipeline.md)

<a id="goal"></a>
## Goal

Adapt macOS capture, display/window geometry, hit-test, focus, pointer, wheel,
and keyboard mechanisms to the common visual protocol without owning state or
scheduling.

<a id="scope"></a>
## Scope

- Capture the selected macOS desktop/display/window root and report actual
  real-cursor inclusion.
- Normalize display scale, global desktop, window, capture, and screen-space
  coordinates.
- Implement current bounds, window hit-test, occlusion, active-root, and focus
  preflight using authorized native capabilities.
- Translate normalized pointer, click, drag, wheel, type, key, hotkey, hold,
  release, and cleanup commands.
- Detect missing Screen Recording/Input Monitoring/Accessibility permissions
  and expose them through readiness/capabilities.
- Declare unavailable behavior instead of using AX to select a visual target.

### Out of scope

AX semantic operations, automatic application activation, scheduler/state
ownership, or transform math outside the shared P1-06 layer.

<a id="implementation-details"></a>
## Implementation details

Permission state is a first-class readiness input. Preserve the native display
and coordinate evidence needed to diagnose scaling without logging pixels.
Return input start/return and cleanup facts. Never use an accessibility element
to reinterpret a visual coordinate.

Quartz dispatch executes the complete validated expansion independently of the
10,000-record evidence bound. Results report the total attempt count and an
explicit truncation flag; overflow retains ordinals `0..9998` plus the terminal
attempt, including an unknown terminal native outcome.

<a id="dependencies"></a>
## Dependencies

- [P1-06](./p1-06-common-visual-observation-and-input-pipeline.md): protocol
  and conformance suite.
- [P1-05](./p1-05-resource-scheduler-epochs-and-fairness.md): integration
  token/epoch path.
- [P1-02](./p1-02-physical-input-safety-and-cleanup.md): cleanup primitive.

<a id="deliverables"></a>
## Deliverables

- macOS implementation of supported P1-06 commands.
- Permission, display-scale, cursor, and input capability declarations.
- macOS fixtures and native failure/permission-injection seams.
- Operational permission and cleanup notes.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Shared P1-06 suite passes on advertised macOS versions/display profiles.
- Missing permission prevents readiness or dispatch with a typed safe error.
- Moved/resized/occluded/wrong-focus targets refuse before input.
- Visual actions report real-pointer movement and native facts honestly.
- AX semantics never provide target fallback.
- Cleanup releases owner-held input after every injected failure.

<a id="test-plan"></a>
## Test plan

- Retina/non-Retina, multi-display, origin, and scaling cases.
- Permission absent/revoked/restored tests.
- Window move/resize/minimize/occlusion/focus tests.
- Pointer, drag, wheel, typing, hotkey, hold, and cleanup tests.
- Native timeout, partial-call, shutdown, cursor, and redaction tests.

### How to run

Run commands from the repository root. The focused deterministic suite uses
injected native and Quartz backends and does not send real input:

```bash
.venv/bin/python -m unittest \
  computer_controller.tests.test_macos_visual_adapter \
  computer_controller.tests.test_visual_adapter_conformance \
  computer_controller.tests.test_physical_input_authority \
  computer_controller.tests.test_contract_verification \
  computer_controller.tests.test_service_isolation -v
```

Run the complete service test suite with:

```bash
.venv/bin/python -m unittest discover \
  -s computer_controller/tests -p "test*.py" -v
```

The default native qualification is non-mutating: it probes the Aqua session
and permissions, reads geometry and roots, captures PNG and JPEG images through
ScreenCaptureKit, confirms cursor composition, and probes Quartz availability.
It does not post pointer or keyboard events:

```bash
.venv/bin/python -m computer_controller.scripts.qualify_macos_visual_adapter
```

Real input is exercised only when explicitly requested. This mode creates and
activates a disposable AppKit qualification window, sends Quartz input only to
that harness, checks harness-owned state, releases held input, restores the
cursor where possible, and closes the window:

```bash
.venv/bin/python -m computer_controller.scripts.qualify_macos_visual_adapter \
  --exercise-input
```

Qualification output is redacted JSON. Exit status `0` means passed, `1` means
a native check failed, and `2` means the environment was correctly reported as
unavailable. Screen Recording and other TCC grants apply to the exact Python or
packaged executable running the command; restart it after changing a grant.

<a id="current-status"></a>
## Current status

Implementation is present on `p1-06-mac-platform-visual-adapter`. Deterministic
coverage and current-host qualification are in progress. The task remains open
until the complete native display/permission/input/package evidence matrix is
attached.

- [x] Assign macOS owner.
- [x] Freeze permission/capability behavior.
- [x] Implement capture/geometry/preflight.
- [x] Implement input/cleanup translations.
- [ ] Run shared suite and complete macOS native fixture matrix.
- [ ] Publish capability evidence and mark `Done`.

### Evidence recorded 2026-08-18

- Current host: macOS 26.5.2 arm64, one 1728×1117 logical display at 2×.
- ScreenCaptureKit produced 3456×2234 PNG and opaque JPEG captures entirely
  in memory; real-cursor composition was confirmed.
- Screen Recording preflight/live capture, Accessibility trust, Quartz event
  posting, and Input Monitoring were granted independently.
- The disposable AppKit harness passed window capture, CoreGraphics identity
  and occlusion preflight, move, click, double-click, drag, two-axis scroll,
  Unicode typing, named key, hotkey, hold, and owner-bound cleanup at the
  cursor's current position.
- The host's harness window did not expose `AXWindowNumber`; exact focus proof
  correctly remained absent and no title/bounds fallback occurred.
- The shared visual conformance mixin and the complete 418-test
  `computer_controller` suite passed. Deterministic coverage includes
  Screen-Recording-independent focus, exact SCK-shareable roots, null native
  window-list failures, AX timeout configuration, confirmed cursor absence and
  clipping, cleanup-ledger evidence, and half-away-from-zero rounding.
- The arm64 PyInstaller artifact built successfully and passed its isolated
  startup/OpenAPI smoke test.

Still required before `Done`: physical 1× and mixed-scale profiles, a negative
display origin, permission revoke/regrant runs, minimized/moved/occluded window
matrix, Aqua session replacement, and packaged TCC/readiness evidence under the
production signing identity.
