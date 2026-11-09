# P1-06-LNX — Linux visual adapter

| Field | Value |
|---|---|
| Status | In progress |
| Owner | Samir Kumar Nayak |
| Platform | Linux |
| Start dependencies | P1-06 adapter contract |
| Merge dependencies | P1-05, P1-06 |
| Last updated | 2026-08-19 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Shared task:** [P1-06 common visual pipeline](./p1-06-common-visual-observation-and-input-pipeline.md)

**Implementation branch:** `p1-06-lnx-platform-visual-adapter`

<a id="goal"></a>
## Goal

Adapt Linux screenshot, geometry, hit-test, focus, pointer, wheel, and keyboard
mechanisms to the common visual protocol without owning state or scheduling.

<a id="scope"></a>
## Scope

- Capture the configured Linux desktop/display/window root with real-cursor
  metadata matching actual behavior.
- Report virtual desktop, display, root, capture, and scale geometry.
- Implement required current-bounds, hit-test, occlusion, active-root, and
  focus-owner checks using supported desktop-environment mechanisms.
- Translate normalized pointer, click, drag, wheel, type, key, hotkey, hold,
  release, and cleanup commands.
- Consume the established `DISPLAY`/`XAUTHORITY` environment conventions and
  supervised native deadlines without changing existing launchers.
- Declare unavailable operations per environment instead of approximating.

### Out of scope

Transform math, scheduler/input-token ownership, target choice, semantic
AT-SPI actions, or desktop activation to make a target reachable.

<a id="implementation-details"></a>
## Implementation details

Keep environment-specific capture and input code behind one adapter. Return
typed call-start, return, emitted-event, pointer-movement, and error-category
facts. Do not log captured pixels or typed text. Cleanup must use the same
internal owner and adapter instance as the sequence that pressed input.

<a id="dependencies"></a>
## Dependencies

- [P1-06](./p1-06-common-visual-observation-and-input-pipeline.md): protocol,
  fakes, transforms, and conformance suite.
- [P1-05](./p1-05-resource-scheduler-epochs-and-fairness.md): physical-input
  token at integration time.
- [P1-02](./p1-02-physical-input-safety-and-cleanup.md): paired cleanup.

<a id="deliverables"></a>
## Deliverables

- Linux implementation of every supported P1-06 adapter command.
- Capability map by supported desktop environment/backend.
- Linux VM fixtures and native fault-injection seam.
- Platform notes for display geometry, cursor inclusion, input units, and
  cleanup limitations.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- The shared P1-06 suite passes on each advertised Linux environment.
- Required preflight failure emits no input.
- Visual pointer actions move the real pointer and report the final coordinate.
- Focused keyboard input is refused when the root does not own focus.
- Semantic actions never enter this adapter.
- Unsupported environments keep visual readiness false with a typed reason.

<a id="test-plan"></a>
## Test plan

- Single/multi-display and negative-origin capture tests.
- Window move/resize, occlusion, focus change, and stale-state tests.
- Click, drag, scroll-unit, typing, hotkey, hold, and cleanup tests.
- Adapter crash/timeout and desktop-session loss tests.
- Redaction and environment-propagation tests.

<a id="current-status"></a>
## Current status

Implementation is active on `p1-06-lnx-platform-visual-adapter`. The adapter
advertises one environment: a native X11 session with `DISPLAY`, RandR,
XFixes, XTest, Pillow XCB capture support, and an EWMH-compliant window
manager. Wayland, XWayland entered from a declared Wayland session, missing
capture transport or extensions, and EWMH-free sessions fail closed with a
bounded `unavailable_reason` and keep visual readiness false. Runtime Pillow
grab failures are normalized to `X11Unavailable` instead of escaping as raw
backend exceptions.

`computer_controller/platforms/linux/x11.py` owns observation-only X11 calls:
RandR geometry, Pillow capture, XFixes real-cursor composition, EWMH root
enumeration, stacking hit tests, occlusion, active-root, and focus ownership.
`computer_controller/platforms/linux/visual.py` maps those facts to the frozen
P1-06 adapter contract and resolves P1-05's original physical-input session.
One primary-relative transform converts raw X11 root coordinates for geometry,
full-root Pillow cropping, cursor metadata, window preflight, XTest dispatch,
and native pointer readback.
All input remains in `controllers/input_controller.py`; the Linux adapter pins one
XTest backend instance for move, click, explicit down/up, drag, wheel, typing,
key, hotkey, hold, and paired cleanup. Semantic and window-management methods
remain unadvertised and fail before native work.

Provider generation now follows the live X11 connection epoch and remains
stable across repeated enumeration. Capability reads probe the connection,
invalidate readiness after server loss, and rebuild owned X11/XTest connections
when the session becomes reachable again. Scroll press/release boundaries are
individually checkpointed and recorded. The 10,000-event limit bounds returned
evidence rather than execution: larger native sequences continue executing,
`emitted_event_count` reports every attempt, `emitted_events_truncated` reports
the bounded representation, and retained evidence contains the prefix plus the
terminal attempt. Non-zero pointer duration uses bounded interpolation, and
cleanup inventory disagreement is reported without weakening
authoritative-ledger release.

Deterministic coverage consumes the shared conformance mixin and adds Linux
capability, connection-epoch, negative-origin geometry, precondition,
normalized-command, cleanup-inventory, XTest event/checkpoint/evidence,
duration, readback, and environment-isolation cases. The complete Computer
Interaction suite passes 491 tests. Single-display native qualification passed
in an X11/VNC Multipass VM with real capture, cursor composition,
window occlusion/focus changes, pointer and keyboard input, pointer readback,
cleanup, provider reconnection, and stale-root rejection. Negative-origin and
multi-display native qualification is still required before the task can be
marked `Done`.

- [x] Assign Linux owner.
- [x] Confirm the supported Linux environment and fail-closed capability map.
- [x] Implement capture/geometry/preflight.
- [x] Implement input/cleanup translations.
- [x] Add shared-suite fixtures and deterministic native fault seams.
- [x] Publish platform behavior and limitation notes.
- [x] Run the shared suite and single-display native X11/VNC qualification.
- [ ] Run negative-origin and multi-display native X11 qualification.
- [ ] Attach native capability evidence and mark `Done`.

<a id="manual-native-verification"></a>
## Manual native verification procedure

The following procedure was executed on 2026-08-19 using Multipass VM
`vm-1785958121504224000`.

The procedure uses delayed execution for UI-sensitive checks. After starting a
delayed command, use the VNC client to establish the requested focus and
occlusion state before the ten-second delay expires.

Generated screenshots and JSON evidence are written under `/tmp`; they must
not be committed because they contain environment-specific native identities
and desktop content.

### 1. Mount the implementation worktree

Run on the host:

```bash
export P1_06_LNX_VM=vm-1785958121504224000
export P1_06_LNX_HOST=/path/to/NemoCUA/controllers
export P1_06_LNX_GUEST=/path/to/services

multipass info "$P1_06_LNX_VM"
```

If `P1_06_LNX_GUEST` is already mounted from the correct host worktree, do not
mount it again. Otherwise:

```bash
multipass mount "$P1_06_LNX_HOST" "$P1_06_LNX_VM:$P1_06_LNX_GUEST"
```

Enter the VM:

```bash
multipass shell "$P1_06_LNX_VM"
```

### 2. Prepare the Python environment

Run inside the VM:

```bash
cd ~/lumina-services-p1-06-lnx

python3 -m venv ~/p1-06-lnx-venv
source ~/p1-06-lnx-venv/bin/activate

python -m pip install --upgrade pip
python -m pip install -r computer_controller/requirements.txt -r computer_controller/requirements-test.txt
```

Confirm that the expected interpreter and repository are active:

```bash
pwd
python --version
python -c 'import computer_controller; print(computer_controller.__file__)'
```

The repository path should be
`/path/to/services`.

### 3. Bind the shell to the VNC X11 session

Prefer running the commands through SSH or `multipass shell` while controlling
the desktop through VNC. This avoids the command terminal taking X11 focus from
Mousepad.

If the shell does not already have the X11 variables:

```bash
export DISPLAY="${DISPLAY:-:1}"
export XAUTHORITY="${XAUTHORITY:-$HOME/.Xauthority}"
export XDG_SESSION_TYPE=x11
```

Verify the session:

```bash
test "${XDG_SESSION_TYPE,,}" = x11
test -n "$DISPLAY"
test -r "$XAUTHORITY"
xdpyinfo >/dev/null
```

Verify Pillow XCB capture support:

```bash
python -c 'from PIL import Image; assert getattr(Image.core,"HAVE_XCB",False); print({"pillow_xcb":True})'
```

Expected:

```text
{'pillow_xcb': True}
```

Verify the required X11 extensions:

```bash
python -c 'from Xlib import display; d=display.Display(); extensions={name:d.has_extension(name) for name in ("RANDR","XFIXES","XTEST")}; print(extensions); assert all(extensions.values()); d.close()'
```

Expected:

```text
{'RANDR': True, 'XFIXES': True, 'XTEST': True}
```

Verify the required EWMH properties:

```bash
xprop -root _NET_SUPPORTING_WM_CHECK _NET_CLIENT_LIST_STACKING _NET_ACTIVE_WINDOW
```

Each property must be present. Record the RandR configuration:

```bash
mkdir -p /tmp/p1-06-lnx-environment
xrandr --query | tee /tmp/p1-06-lnx-environment/xrandr.txt
```

The qualification VM used `VNC-0` at `1920x1080+0+0`.

### 4. Create a disposable Mousepad target

Close existing Mousepad windows manually so the PID lookup is unambiguous.
Create and open a writable test document:

```bash
printf 'P1-06 Linux smoke target\n' > /tmp/p1-06-lnx-mousepad.txt
mousepad /tmp/p1-06-lnx-mousepad.txt >/tmp/p1-06-lnx-mousepad.log 2>&1 &
sleep 2
```

Resolve and verify the Mousepad PID:

```bash
export P1_06_LNX_MOUSEPAD_PID="$(pgrep -n -x mousepad)"
test -n "$P1_06_LNX_MOUSEPAD_PID"
ps -p "$P1_06_LNX_MOUSEPAD_PID" -o pid,cmd
```

Confirm through VNC that Mousepad is visible.

### 5. Run focused and unobscured observation-only preflight

Create a unique evidence directory outside the repository:

```bash
export P1_06_LNX_PREFLIGHT_DIR="/tmp/p1-06-lnx-preflight-$(date +%Y%m%d-%H%M%S)"
export P1_06_LNX_PREFLIGHT_LOG=/tmp/p1-06-lnx-preflight.log

case "$P1_06_LNX_PREFLIGHT_DIR" in
  /tmp/*) ;;
  *) echo "Unsafe evidence directory"; false ;;
esac
```

The following command waits ten seconds before observing the desktop. After
starting it, switch to VNC, bring Mousepad to the front, ensure no other window
covers its center, click inside the text area, and leave Mousepad focused until
the command finishes.

```bash
echo "Click the unobscured Mousepad text area within 10 seconds."

(
  sleep 10
  python -m computer_controller.scripts.smoke_linux_visual_adapter \
    --pid "$P1_06_LNX_MOUSEPAD_PID" \
    --mode preflight \
    --output-dir "$P1_06_LNX_PREFLIGHT_DIR"
) >"$P1_06_LNX_PREFLIGHT_LOG" 2>&1 &

P1_06_LNX_JOB=$!
wait "$P1_06_LNX_JOB"
P1_06_LNX_RUN_STATUS=$?

cat "$P1_06_LNX_PREFLIGHT_LOG"
test "$P1_06_LNX_RUN_STATUS" -eq 0
```

Expected final output includes `"input_emitted": false` and
`"mode": "preflight"`.

Validate capabilities, hit testing, occlusion, and focus:

```bash
python -c 'import json,os; d=os.environ["P1_06_LNX_PREFLIGHT_DIR"]; c=json.load(open(d+"/capabilities.json")); p=json.load(open(d+"/pointer-preflight.json")); f=json.load(open(d+"/focus-preflight.json")); required={"capture_visual","get_screen_geometry","get_system_cursor_position","enumerate_roots","preflight_visual","dispatch_visual_pointer","dispatch_visual_keyboard","release_held_input"}; assert required <= set(c["methods"]),c["methods"]; point=p["facts"]["points"][0]; assert point["inside_root"] is True,point; assert point["occluded"] is False,point; assert point.get("hit_root_id"),point; assert f["facts"].get("focus_root_id"),f; print({"capabilities":"complete","inside_root":True,"occluded":False,"focused":True,"input_emitted":False})'
```

Expected:

```text
{'capabilities': 'complete', 'inside_root': True, 'occluded': False, 'focused': True, 'input_emitted': False}
```

List and inspect the generated evidence:

```bash
find "$P1_06_LNX_PREFLIGHT_DIR" -maxdepth 1 -type f -printf '%f\n' | sort
file "$P1_06_LNX_PREFLIGHT_DIR"/*.png "$P1_06_LNX_PREFLIGHT_DIR"/*.jpg
xdg-open "$P1_06_LNX_PREFLIGHT_DIR/mousepad-window.png"
```

Manually confirm that the Mousepad capture is non-blank, correctly cropped,
and contains the system cursor at the expected position.

### 6. Run occluded and unfocused observation-only preflight

Position another normal application window over the center of Mousepad. The
overlapping window must cover the sampled center point.

```bash
export P1_06_LNX_BLOCKED_DIR="/tmp/p1-06-lnx-blocked-$(date +%Y%m%d-%H%M%S)"
export P1_06_LNX_BLOCKED_LOG=/tmp/p1-06-lnx-blocked.log

case "$P1_06_LNX_BLOCKED_DIR" in
  /tmp/*) ;;
  *) echo "Unsafe evidence directory"; false ;;
esac
```

After starting the delayed command, switch to VNC, cover the center of
Mousepad with another window, focus the overlapping window, and leave it
focused until the command finishes.

```bash
echo "Cover Mousepad's center and focus the overlapping window within 10 seconds."

(
  sleep 10
  python -m computer_controller.scripts.smoke_linux_visual_adapter \
    --pid "$P1_06_LNX_MOUSEPAD_PID" \
    --mode preflight \
    --output-dir "$P1_06_LNX_BLOCKED_DIR"
) >"$P1_06_LNX_BLOCKED_LOG" 2>&1 &

P1_06_LNX_JOB=$!
wait "$P1_06_LNX_JOB"
P1_06_LNX_RUN_STATUS=$?

cat "$P1_06_LNX_BLOCKED_LOG"
test "$P1_06_LNX_RUN_STATUS" -ne 0
```

The nonzero exit is expected: the smoke harness now treats an unsafe preflight
as a failed qualification. It writes the observation evidence before applying
the safety assertions, so validate that it observed the unsafe state without
emitting input:

```bash
python -c 'import json,os; d=os.environ["P1_06_LNX_BLOCKED_DIR"]; p=json.load(open(d+"/pointer-preflight.json")); f=json.load(open(d+"/focus-preflight.json")); point=p["facts"]["points"][0]; assert point["occluded"] is True,point; assert "focus_root_id" not in f["facts"],f; print({"occluded":True,"focus_mismatch":True,"input_emitted":False})'
```

Expected:

```text
{'occluded': True, 'focus_mismatch': True, 'input_emitted': False}
```

### 7. Run the complete interactive input smoke test

This test emits real pointer and keyboard input. Use only the disposable
Mousepad document. Remove the overlapping window, make Mousepad completely
visible, and be ready to click inside its text area.

```bash
export P1_06_LNX_FULL_DIR="/tmp/p1-06-lnx-full-$(date +%Y%m%d-%H%M%S)"
export P1_06_LNX_FULL_LOG=/tmp/p1-06-lnx-full.log

case "$P1_06_LNX_FULL_DIR" in
  /tmp/*) ;;
  *) echo "Unsafe evidence directory"; false ;;
esac
```

After starting the delayed command, switch to VNC, bring Mousepad to the
front, click inside its text area, and do not interact with the desktop until
the harness finishes.

```bash
echo "Click the unobscured Mousepad text area within 10 seconds."

(
  sleep 10
  python -m computer_controller.scripts.smoke_linux_visual_adapter \
    --pid "$P1_06_LNX_MOUSEPAD_PID" \
    --mode full \
    --output-dir "$P1_06_LNX_FULL_DIR" \
    --text "P1-06 Linux visual adapter live smoke"
) >"$P1_06_LNX_FULL_LOG" 2>&1 &

P1_06_LNX_JOB=$!
wait "$P1_06_LNX_JOB"
P1_06_LNX_RUN_STATUS=$?

cat "$P1_06_LNX_FULL_LOG"
test "$P1_06_LNX_RUN_STATUS" -eq 0
```

Do not pass `--skip-generation-check`. Provider-generation replacement and
stale-root rejection are required parts of this verification.

The log must report successful move, click, vertical/horizontal scroll, drag,
Ctrl+End, text typing, Enter, held Shift, Ctrl+S, explicit mouse down,
authoritative held-input cleanup, and provider-generation replacement.

Expected final output:

```json
{
  "generation_check": true,
  "mode": "full",
  "semantic_isolation": true,
  "status": "passed"
}
```

### 8. Validate cleanup and provider-generation evidence

Validate cleanup:

```bash
python -c 'import json,os; d=os.environ["P1_06_LNX_FULL_DIR"]; value=json.load(open(d+"/cleanup.json")); cleanup=value["cleanup"]; assert cleanup["status"]=="completed",cleanup; assert cleanup["error_category"]=="held_input_inventory_mismatch",cleanup; print({"cleanup":"completed","inventory_mismatch_reported":True})'
```

The mismatch is intentional: the harness submits an empty claimed inventory
while the authoritative owner ledger contains a held mouse button. The adapter
must report the mismatch while still releasing the held input.

Validate provider-generation replacement:

```bash
python -c 'import json,os; d=os.environ["P1_06_LNX_FULL_DIR"]; generation=json.load(open(d+"/generation.json")); assert generation["generation_after"]==generation["generation_before"]+1,generation; assert generation["stale_root_rejected"] is True,generation; print(generation)'
```

The exact starting generation may differ, but `generation_after` must equal
`generation_before + 1`.

Verify that Mousepad received and saved the typed marker:

```bash
grep -F "P1-06 Linux visual adapter live smoke" /tmp/p1-06-lnx-mousepad.txt
```

List and optionally inspect the full evidence set:

```bash
find "$P1_06_LNX_FULL_DIR" -maxdepth 1 -type f -printf '%f\n' | sort
xdg-open "$P1_06_LNX_FULL_DIR/mousepad-window.png"
```

### 9. Verify the bounded 10,000-record evidence contract

A real 5,000-unit scroll would unnecessarily flood the interactive desktop.
The exact expansion behavior is therefore verified using the recording XTest
backend in the Linux VM:

```bash
python -m unittest -v \
  computer_controller.tests.test_linux_visual_adapter.LinuxXTestBackendTests.test_scroll_executes_beyond_bounded_evidence_capacity \
  computer_controller.tests.test_physical_input_authority.InputSequenceTests.test_over_limit_sequences_execute_with_bounded_event_evidence \
  computer_controller.tests.test_physical_input_authority.InputSequenceTests.test_unicode_attempt_count_includes_each_utf16_native_event
```

Expected:

```text
Ran 3 tests
OK
```

These tests prove that execution continues past 10,000 native attempts while
the result reports the complete attempt count, retains exactly 10,000 evidence
records, marks truncation, preserves the bounded prefix, and retains the
terminal attempt.

### 10. Run the complete automated suite inside the VM

```bash
python -m unittest discover -s computer_controller/tests
```

Expected:

```text
Ran 491 tests
OK
```

The suite intentionally submits invalid regular expressions to RE2. RE2 may
print invalid-expression diagnostics; they are expected when the suite still
finishes with `OK`.

### 11. Verify OpenAPI consistency

```bash
python -m computer_controller.scripts.generate_openapi --check
```

Expected: exit status zero with no fixture difference.

### 12. Confirm that evidence was not written into Git

```bash
git status --short
```

The smoke run should not create untracked files because every output directory
is under `/tmp`. If evidence was accidentally written into the repository,
move it outside the worktree rather than committing it. Screenshots may contain
desktop content, and JSON evidence contains environment-specific timestamps,
PIDs, XIDs, root identities, and geometry.

### 13. Qualification result

The completed run verified:

- native X11 capability detection;
- fail-closed environment requirements;
- single-display geometry;
- desktop, display, and window capture;
- XFixes cursor composition;
- EWMH enumeration and hit testing;
- focused/unobscured preflight;
- occlusion and focus-mismatch detection;
- no input during observation-only preflight;
- all supported pointer and keyboard input families;
- pointer readback;
- authoritative held-input cleanup;
- cleanup-inventory mismatch reporting;
- connection-generation advancement;
- stale-root rejection;
- bounded event evidence;
- semantic/window-operation isolation;
- the complete automated suite; and
- OpenAPI fixture consistency.

The VM exposed one `1920x1080` display. Negative-origin and multi-display native
X11 qualification remains outstanding, so P1-06-LNX remains `In progress`.
