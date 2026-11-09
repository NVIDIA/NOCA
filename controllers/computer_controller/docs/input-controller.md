# Computer Interaction physical-input controller

## Purpose and boundary

`computer_controller` is the independent Phase 1 service. Its physical-input
stack is not a retrofit of `computer_use`, and it does not share a runtime
lock with that service.

The production FastAPI application currently exposes only:

- `GET /health/live`
- `GET /health/ready`

No HTTP route can dispatch input before P1-11. The controller and runner are
internal production seams for P1-05, P1-06, and P1-11.

Only `computer_controller/services/input_controller.py` may submit native
pointer or keyboard events. `computer_controller/core/physical_input.py`
owns authorization, per-desktop serialization, held-input ownership, and
cleanup. Routers and future coordinators must never call PyAutoGUI, SendInput,
XTest, or Quartz directly.

## Normative references

The implementation follows the tracked `docs/refactor-computer-use/` owners:

| Source | Relevant contract |
|---|---|
| [P1-01](../../docs/refactor-computer-use/implementation/phase-1/p1-01-contract-models-and-core-module-seams.md) | Strict executable types and frozen module seams. P1-01 does not itself own native behavior. |
| [P1-02](../../docs/refactor-computer-use/implementation/phase-1/p1-02-physical-input-safety-and-cleanup.md) | Per-desktop exclusion, non-transferable ownership, cleanup, cancellation, shutdown, readiness, and bypass tests. |
| [Contract section 12.6](../../docs/refactor-computer-use/contract.md#126-cleanup-result) | `CleanupResult` and cleanup status. |
| [Contract section 14.6](../../docs/refactor-computer-use/contract.md#146-physical-input-token) | `PhysicalInputAcquire`, `PhysicalInputToken`, and `PhysicalInputRelease`. |
| [Contract sections 17.6-17.10](../../docs/refactor-computer-use/contract.md#176-pointer-dispatch-method) | Future pointer, keyboard, and held-input adapter seams. |
| [P1-05](../../docs/refactor-computer-use/implementation/phase-1/p1-05-resource-scheduler-epochs-and-fairness.md) | Future scheduler integration around this primitive. |
| [P1-06](../../docs/refactor-computer-use/implementation/phase-1/p1-06-common-visual-observation-and-input-pipeline.md) | Future grounding, transforms, preflight, and complete adapter results. |
| [P1-06-WIN](../../docs/refactor-computer-use/implementation/phase-1/p1-06-win-platform-visual-adapter.md) | Windows capture, geometry, preflight, complete `SendInput` translation, and native qualification. |
| [Windows visual adapter](./windows-visual-adapter.md) | Runtime behavior, DPI/session constraints, operation units, cleanup, and VM verification. |
| [P1-11](../../docs/refactor-computer-use/implementation/phase-1/p1-11-http-surface-and-canonical-adapters.md) | Future canonical and compatibility HTTP translation. |

## Runtime data flow

```text
future coordinator / internal test harness
        |
        v
input_runner.run_input_operation()
  - resolve desktop identity
  - accept the caller's lease, owner, and absolute deadline
  - share the caller's cancellation state
  - monitor HTTP disconnect without resetting the deadline
        |
        v
PhysicalInputAuthority.acquire()
  - serialize by desktop resource key
  - reject cancellation, expiry, shutdown, or unresolved cleanup
  - return the original non-copyable PhysicalInputSession
        |
        v
input_controller.execute_*()
  - select one backend before the first event
  - checkpoint before every event and loop iteration
  - reserve ownership before down
  - emit explicit primitive events
  - never replay through another backend after dispatch starts
        |
        v
PhysicalInputSession.release()
  - start mouse-button release attempts
  - then non-modifier key release attempts
  - then modifier release attempts in reverse acquisition order
  - wait only within the absolute cleanup deadline
  - retain any release not confirmed
```

## Desktop identity

The authority uses one resource identity for the interactive desktop:

- Linux: the actual current X11 `DISPLAY`.
- Windows: the current process's interactive Windows session ID.
- macOS: `SECURITYSESSIONID`, or the current user ID when it is absent.

The Linux path never invents `DISPLAY=:1`, changes `DISPLAY`, or modifies
`.Xauthority`. If an identity cannot be resolved, acquisition and readiness
fail before native dispatch.

The resource key is opaque. It is used only to select the correct per-desktop
state; it is not a window, target, or screen coordinate.

## Acquisition and non-transferable ownership

`PhysicalInputAcquire` contains:

- a lease identifier;
- a desktop resource key;
- an internal execution owner;
- one absolute monotonic deadline.

`PhysicalInputAuthority.acquire()` observes cancellation while queued and
never admits an expired request.

The returned `PhysicalInputSession` is the actual authority:

- it cannot be shallow- or deep-copied;
- its public token cannot reconstruct it;
- a different authority cannot validate it;
- another owner cannot release it;
- a stale or released handle cannot be reused.

P1-05 may wrap the public token, but it must retain the original-handle check
for physical dispatch.

## Backends and operation selection

The controller has four private backends:

- `_PyAutoGUIBackend`
- `_WindowsSendInputBackend`
- `_LinuxXTestBackend`
- `_MacQuartzBackend`

The operation matrix is:

| Sequence | Windows | Linux/X11 | macOS |
|---|---|---|---|
| Move | PyAutoGUI | PyAutoGUI | PyAutoGUI |
| Scroll | PyAutoGUI | PyAutoGUI | PyAutoGUI |
| Click/double-click | SendInput, then PyAutoGUI | XTest, then PyAutoGUI | PyAutoGUI |
| Drag | SendInput, then PyAutoGUI | XTest, then PyAutoGUI | Quartz, then PyAutoGUI |
| Key press/hotkey | SendInput, then PyAutoGUI | PyAutoGUI | PyAutoGUI |
| Paired hold | SendInput, then PyAutoGUI | PyAutoGUI | PyAutoGUI |
| Typing | SendInput Unicode, then PyAutoGUI | PyAutoGUI | PyAutoGUI |

That table describes the legacy-compatible generic `execute_*` functions.
The P1-06 macOS visual adapter does not use that fallback matrix. It owns a
specialized `MacQuartzInputExecutor` which plans the whole request and posts
every event through
`CGEventPost(kCGHIDEventTap, ...)`. It never selects PyAutoGUI.

“Then” means pre-dispatch probe fallback only. The controller chooses one
backend instance before the first event. After any event call begins, it does
not switch, retry, or replay through another backend.

Each backend event reports one internal state:

- `submitted`: the call returned normally and the backend reports acceptance;
- `not_submitted`: the backend definitively accepted no event;
- `unknown`: submission may have started before an exception.

These states are internal safety facts. P1-06-LNX translates them into adapter
results, but they are not proof that a real desktop observed the event.

## Explicit event sequences

The controller does not use PyAutoGUI compound operations.

- Click: move → down → up.
- Double-click: move → down → up → delay → down → up.
- Drag: move-to-start → down → motion steps → up.
- Key press: down → up.
- Hotkey: downs in caller order → ups in reverse order.
- Paired hold: down → cancellation-aware bounded wait → up.
- Typing: explicit events for each character.

Windows text uses UTF-16 `KEYEVENTF_UNICODE` down/up records. Those methods
represent a single typed text unit, not a persistent public key hold.

The specialized macOS path creates one Quartz Unicode down/up pair per Unicode
scalar. A non-BMP scalar stays one logical event with its complete UTF-16
representation. Isolated surrogates are rejected while planning, before any
native post. Control characters use named virtual-key events.

`emitted_event_count` reports every attempted native event. Evidence is
exhaustive through 10,000 attempts. Longer sequences set
`emitted_events_truncated=true` and retain ordinals `0..9998` plus the latest
attempted event. A normal Quartz return records `submitted=true`; an exception
after `CGEventPost` begins records `submitted=null`. Evidence capacity never
narrows the validated request range.

The separate P1-06 Linux branch currently uses evidence capacity as a
pre-dispatch ceiling. That policy must be reconciled with the shared bounded
evidence contract before Linux integration.

The macOS path uses the common nearest-half-away-from-zero rule for cursor
readback and interpolated move/drag samples. If a sequence fails with held
input, its result reports unknown cleanup until the owner-bound ledger is
released. Mouse-button cleanup reads the current cursor and otherwise uses the
last successfully submitted pointer point; it never replays the action.

PyAutoGUI typing explicitly acquires Shift for uppercase characters and
releases it before continuing. The controller never calls PyAutoGUI
`click`, `doubleClick`, `dragTo`, `hotkey`, `press`, `write`, or `typewrite`.
It also never changes PyAutoGUI pause/failsafe globals.

## Held-input ledger

Down processing is ordered:

1. Reserve the key or button in the session ledger.
2. Enter an owner-scoped native-dispatch context.
3. Mark the reservation confirmed after `submitted`.
4. Remove the reservation after `not_submitted`.
5. Preserve it as uncertain after `unknown`.

Up processing removes a record only after confirmed submission. A rejected,
failed, or unknown up remains a cleanup candidate.

Cleanup cannot release a pending reservation while native dispatch is active.
The native result and ledger transition settle before the dispatch context
closes; a late native completion automatically starts requested cleanup.

## Cleanup

One finalizer handles normal completion, exception, deadline, cancellation,
disconnect, and shutdown.

Cleanup order is:

1. Mouse buttons.
2. Non-modifier keys.
3. Modifiers in reverse acquisition order.

Cleanup uses the backend instance that owns the held record. It does not
replay the original action and does not cross to a different backend.
Authority locks protect only ledger transitions. Potentially blocking native
release callbacks run one at a time in isolated daemon workers outside those
locks. The coordinator waits for each completion before starting the next,
even when the original caller's cleanup deadline has elapsed. Normal
finalization receives a five-second cleanup budget; shutdown uses its original
caller-supplied absolute deadline.

`CleanupResult` records:

- status;
- whether cleanup was attempted;
- confirmed button releases;
- confirmed diagnostic key releases;
- completion timestamp;
- a bounded error category.

If every release is not confirmed, or a release callback is still running,
the held record and cleanup uncertainty remain in the desktop state. A retry
never duplicates an in-flight callback. New acquisition is blocked until the
background reaper confirms release.

## Legacy-controller deployment isolation

The process-local authority cannot arbitrate with the existing Computer Use
process. Default runners therefore never start the new executable, and
operators must not use both services as input controllers for the same
interactive desktop. Side-by-side qualification uses distinct desktops or
VMs until an external arbiter exists.

## Cancellation and shutdown

The session checks, before every native event and drag/typing iteration:

- original-handle validity;
- absolute deadline;
- request cancellation;
- service shutdown.

Shutdown:

1. Stops new acquisitions.
2. Cancels active sessions.
3. Starts paired cleanup outside the authority lock.
4. Waits only within its original absolute deadline.
5. Returns partial or unknown evidence for stalled cleanup or ownership.
6. Preserves unresolved state rather than reporting success.

The caller's operation deadline is also the maximum held-input age. The
lifecycle reaper cancels an expired owner, rejects further down/reserve calls,
and starts paired cleanup even if the operation has not returned. Health
probes only read state and never emit input.

## Readiness meaning

`GET /health/ready` requires:

- a resolvable desktop identity;
- applicable pointer and keyboard backends;
- an accepting authority;
- no unresolved cleanup;
- no shutdown in progress.

When a platform visual adapter is active, its advertised pointer, keyboard,
and release methods may satisfy the input-backend component even when the
legacy P1-02 backend matrix is incomplete. Readiness also requires every
visual method expected from the active adapter. This means “loaded and
operational.” It does not certify Accessibility/Input Monitoring permission,
X11 credential acceptance, real pointer movement, window-manager behavior,
Windows interactive event acceptance, or native VM qualification. There is no
verification environment flag.

## Platform-specific behavior

### Windows

The retained P1-02 sequence helpers continue to use their frozen backend
selection matrix. The P1-06 Windows visual adapter instead uses
`WindowsSendInputExecutor` as its complete pointer and keyboard path: move,
scroll, click, mouse down/up, drag, named keys, hotkeys, holds, and UTF-16 text.
It does not fall back to PyAutoGUI after adapter dispatch starts.

No-delay sequences use one ordered `INPUT` array. Requested intervals or
durations split only at explicit timing boundaries. Accepted-prefix accounting,
real cursor readback, virtual-desktop normalization, and same-backend cleanup
are documented in [Windows visual adapter](./windows-visual-adapter.md).

The new service has no PyWin32 dependency or imports. This does not change
the unchanged legacy service's requirements.

### Linux

The generic P1-02 controller selection matrix continues to use XTest for click
and drag, and PyAutoGUI for standalone movement, scrolling, keyboard, and
typing. P1-06-LNX takes a stricter path: its adapter explicitly requires the
same XTest backend for every normalized pointer and keyboard operation and
never falls back after selection. The adapter converts primary-relative desktop
coordinates to X11 root coordinates before dispatch and converts real-pointer
readback back to desktop coordinates. Scroll emits buttons 4/5 and 6/7;
keyboard translation uses the active X11 keymap and refuses unsupported text
before the first event. Motion/down/up and key events are individually
synchronized. A failure after `fake_input` starts is unknown and remains
subject to owner-bound cleanup.

Only native X11 sessions are advertised. Declared Wayland sessions and X11
sessions missing RandR, XFixes, XTest, or EWMH support remain unavailable.
Detailed geometry, capture, cursor, input-unit, and cleanup declarations are in
[Linux visual adapter notes](./linux-visual-adapter.md).

### macOS

Quartz is used for drag only. Move, down, drag steps, and up are explicit.
A normal `CGEventPost` return is submitted; a posting exception is unknown.

Other operations remain PyAutoGUI. Permission preflight, full Quartz input,
and display transforms belong to P1-06-MAC.

## HTTP and cross-service policy

No input route is registered in this slice. P1-11 must route canonical and
retained compatibility requests through the coordinator; routers may not
import this controller.

There is no shared old/new cross-process lock. Operators must not run
`computer-use-service` and `computer_controller` as active input
controllers for the same desktop. The independent runner starts only the new
service, and existing default runners remain unchanged.

## Sensitive-data rules

Logs, errors, cleanup records, diagnostics, audits, and test fixtures must not
contain:

- typed text or characters;
- owner or token identifiers;
- held key values;
- bearer material;
- UI content;
- native handles;
- local user paths.

Allowed logging is limited to bounded backend names, exception categories,
cleanup status, and aggregate lock/queue/held counts.

## Tests

`computer_controller/tests/test_physical_input_authority.py` covers:

- per-desktop serialization and separate-desktop overlap;
- non-copyable and foreign-session rejection;
- acquisition deadline and queued cancellation;
- cleanup ordering and unresolved-cleanup recovery;
- maximum-held-age cancellation and cleanup;
- deadline-bounded release and shutdown with blocked callbacks;
- click/click, click/drag, drag/hotkey, and typing/scroll serialization;
- request-disconnect cancellation without deadline reset;
- explicit click, drag, hotkey, and typing sequences;
- definite rejection versus unknown submission;
- same-backend cleanup and no replay;
- Windows accepted-count and Unicode behavior;
- XTest synchronization failures;
- complete XTest pointer/keyboard translation and real-pointer readback;
- Quartz drag failures;
- platform selection order;
- typed-content/owner redaction;
- AST-based native-input bypass prevention.

Passing deterministic tests does not prove real native event acceptance.
P1-06 platform qualification supplies that release evidence.

## Extension rules

Any future change must preserve:

1. Native input exists only in `input_controller.py`.
2. Every sequence owns a valid original session handle.
3. Backend selection finishes before the first event.
4. No replay occurs after dispatch starts or becomes uncertain.
5. Down ownership is reserved before the native call.
6. Unknown input remains owned until cleanup is confirmed.
7. Up removes ownership only after confirmed submission.
8. Deadlines and cancellation are checked at every event boundary.
9. Cleanup uses the owning backend and required release order.
10. Typed content and ownership identifiers remain absent from logs.
11. New canonical fields are added to `contract.md` and the contract package,
    never as local untyped dictionaries.
