# P1-02 — Physical-input safety and cleanup

| Field | Value |
|---|---|
| Status | Done |
| Owner | Abhishek Pillai |
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | None |
| Merge dependencies | None |
| Last updated | 2026-07-31 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [input ownership and cleanup](../../services-design.md#input-ownership-and-cleanup),
[scheduler and concurrency](../../services-design.md#resource-scheduler-and-concurrency), and
[physical-input contracts](../../contract.md#resource-scheduler-and-physical-input-contracts).

<a id="goal"></a>
## Goal

Prevent unsafe interleaving inside the new service by placing every
`computer_controller/` system pointer and keyboard path behind one
per-desktop lock and one paired cleanup mechanism.

<a id="outcome"></a>
## Expected outcome

New-service clicks, drags, hotkeys, and paired holds are indivisible with
respect to another new-service owner, and exceptions cannot silently leave
buttons or modifiers held. No existing service code or route changes.

<a id="scope"></a>
## Scope

- Inventory every new-package production and debug path that emits system
  pointer or keyboard input.
- Add one non-transferable input primitive per desktop identity.
- Hold ownership across final preflight hooks, pointer motion, button/key
  events, and bounded paired cleanup.
- Track pressed buttons and keys by internal execution owner.
- Release owned input on normal completion, exception, timeout, cancellation,
  disconnect, and shutdown where the platform permits.
- Remove shared screenshot temporary filenames and other mutable artifacts
  used by an input sequence.
- Expose unresolved held-input state to readiness without sensitive values.
- Add an isolation guard and operator documentation that prohibit concurrent
  control of one desktop by `computer-use-service` and
  `computer_controller`.

### Out of scope

- Resource epochs, fairness, state grounding, or the final scheduler lease
  implementation; P1-05 composes this primitive.
- Cross-request logical key-down/key-up as a preferred public behavior.
- Modifying or attempting to retrofit a shared lock into `computer_controller/legacy/`.
- Cross-process same-desktop arbitration; that requires a future external
  authority.

<a id="implementation-details"></a>
## Implementation details

The primitive accepts a desktop resource identity, internal owner ID, and
absolute deadline and returns a non-transferable token. Cleanup records which
releases were attempted and which completed. A drag owns move-to-start, down,
every motion step, up, and exception cleanup. A hotkey presses in order and
releases in reverse order. Do not hold the primitive during screenshot
encoding or unrelated cached work.

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

This task owns the low-level per-desktop mutual exclusion and cleanup tracker.
P1-05 owns queueing/fairness and wraps it in `PhysicalInputToken`. Platform
adapters emit through this primitive but do not create their own locks.

<a id="dependencies"></a>
## Dependencies

None. This task can merge independently and should land early. P1-05 consumes
its primitive; P1-06 platform adapters consume its normalized event/cleanup
hook.

<a id="deliverables"></a>
## Deliverables

- New-service input-path inventory with each call site using the primitive.
- Per-desktop lock/token primitive and internal-owner tracker.
- Normalized release cleanup result.
- Shutdown and maximum-held-age cleanup handling.
- Concurrency and adapter-fault test harness.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- No two pointer/keyboard sequences on one desktop interleave.
- Move-plus-click and the complete drag sequence hold one token.
- Modifier and button cleanup runs after every injected failure boundary.
- An owner cannot release another owner's input or transfer its token.
- Readiness reports unresolved input and recovers after successful cleanup.
- A new-package scan and route tests find no input-producing bypass.
- Existing Computer Use route and executable snapshots are unchanged.

<a id="test-plan"></a>
## Test plan

- Concurrent click/click, click/drag, drag/hotkey, and typing/scroll tests.
- Failure injection before down, after down, during motion, before up, and
  during cleanup.
- Deadline, cancellation, shutdown, and stale-owner tests.
- Separate-desktop concurrency test where supported.
- Logging test proving key names may be diagnostic but typed content is absent.

<a id="risks"></a>
## Risks and mitigations

- **Hidden call sites:** combine static import checks with runtime adapter
  spies.
- **Lock held too broadly:** test that capture encoding and cached reads do not
  require it.
- **Cleanup itself fails:** preserve partial/unknown cleanup facts and degrade
  readiness rather than claiming success.

<a id="current-status"></a>
## Current status

Implementation and task-owned verification are complete in the working tree.
Blocked-down deadline/shutdown races, late cleanup completion, paired holds,
runner cancellation evidence, owner-scoped uncertain cleanup, and proof that a
listener on legacy port 8000 has no effect are covered.
Acceptance evidence is recorded in
[`computer_controller/docs/phase-1-p1-01-plan-and-p1-02-audit.md`](../../../../computer_controller/docs/phase-1-p1-01-plan-and-p1-02-audit.md).

- [x] Assign owner.
- [x] Complete new-package input-path inventory.
- [x] Implement token and cleanup tracker.
- [x] Route all new-service call sites through the primitive.
- [x] Add concurrency and failure tests.
- [x] Attach bypass-scan evidence and mark `Done`.
