# P1-07-LNX — Linux AT-SPI provider

| Field | Value |
|---|---|
| Status | Done |
| Owner | Joe Li |
| Platform | Linux / AT-SPI |
| Start dependencies | P1-07 worker contract |
| Merge dependencies | P1-05, P1-07 |
| Last updated | 2026-08-18 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Shared task:** [P1-07 common semantic pipeline](./p1-07-common-semantic-observation-and-action-pipeline.md)

<a id="goal"></a>
## Goal

Adapt Linux AT-SPI observation and provider-native actions to the common
semantic worker protocol while keeping all native handles worker-local.

<a id="scope"></a>
## Scope

- Discover/observe the supplied root through AT-SPI under hard native
  deadlines.
- Emit bounded serialized node data, relationships, states, capabilities,
  protected-value markers, look ID, and provider identity.
- Retain immutable native look context inside the worker for exact scoped reads
  and actions.
- Implement only safe advertised AT-SPI actions/readback.
- Translate native faults into typed provider results and honor cancellation
  before dispatch.

### Out of scope

System pointer/keyboard input, pixel targeting, common outline algorithms,
multi-worker supervision, or target re-resolution outside the exact look.

<a id="implementation-details"></a>
## Implementation details

Native objects do not cross the worker process boundary. Traverse with node,
depth, time, and field bounds and report truncation honestly. A semantic
mutation records native-call start before waiting for final provider response.
Provider action capability is data, not inferred from role name alone.

<a id="dependencies"></a>
## Dependencies

- [P1-07](./p1-07-common-semantic-observation-and-action-pipeline.md): worker
  protocol, normalized schema, and fixtures.
- [P1-05](./p1-05-resource-scheduler-epochs-and-fairness.md): ordered live
  dispatch integration.

<a id="deliverables"></a>
## Deliverables

- Linux AT-SPI worker command handlers and native-look table.
- Capability/readback mapping and protected-value policy.
- Linux semantic fixtures and native timeout/crash injection.
- Environment/readiness notes for the supported Linux desktop sessions.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Shared P1-07 observation/read/action tests pass on advertised Linux sessions.
- Native objects remain worker-local and look generation is enforced.
- Unsupported actions refuse without system input or coordinate fallback.
- Timeouts and crashes return typed outcomes and do not trigger auto-retry.
- Protected semantic values remain redacted.

<a id="test-plan"></a>
## Test plan

- Applications, windows, dialogs, menus, lists, editable text, and protected
  controls.
- Large-tree limit/truncation and Unicode readback.
- Exact ref action, unsupported action, removed node, timeout, and worker crash.
- Pointer-position assertion proving semantic actions emit no system input.
- Desktop-session readiness and environment propagation.

<a id="current-status"></a>
## Current status

The worker-local Linux provider, lazy GObject-introspection backend, bounded
native-look table, conservative interface/action mapping, desktop-session
readiness seam, and deterministic platform conformance suite are implemented
on `p1-07-lnx-platform-semantic-provider`. Automated conformance and live
interactive-session evidence are complete; signed packaging and the supported
release matrix remain deferred to P1-13 qualification.

Implementation evidence:

- `computer_controller/platforms/linux/semantic.py` implements exact
  desktop/application/window resolution, deadline-bearing bounded traversal,
  normalized AT-SPI fields, immutable generation-bound looks, exact resolution,
  provider-native dispatch/readback, and typed safe failures.
- `computer_controller/tests/test_linux_atspi_semantic_provider.py` runs the
  shared provider conformance suite plus Linux readiness, topology, truncation,
  Unicode, protection, capability, lifecycle, causal-fault, and no-input
  fallback cases without requiring a graphical session on CI workers.
- `computer_controller/docs/linux-atspi-semantic-provider.md` freezes the
  capability mapping and documents environment, root identity, coordinate,
  lifecycle, failure, and operational behavior.
- Host setup installs the distro GObject and Atspi typelib packages needed by
  the production backend while preserving the interactive session environment.
- The focused 30-test Linux provider suite and the complete 383-test
  `computer_controller` suite pass, and the frozen OpenAPI fixture remains
  unchanged.
- Live verification passed in an Ubuntu 24.04 ARM64 Multipass VM with an
  XFCE/X11 VNC session and graphical AT-SPI registry. It covered exact-PID tree
  observation, bounded truncation/frontiers, retained-look resolve/forgery/
  release/staleness, provider-native button activation, exact Mousepad Unicode
  text readback, unchanged pointer coordinates, and GTK3 password-field
  redaction with protected mutation capabilities withheld.
- Ubuntu 24.04 Zenity 4 was not used as protected-field evidence because its
  GTK4/libadwaita bridge advertised the password entry as ordinary text with no
  protected AT-SPI marker. The provider intentionally does not infer security
  state from application names, window titles, or neighboring labels.

- [x] Assign Linux semantic owner.
- [x] Confirm AT-SPI capability mappings.
- [x] Implement observation/look retention.
- [x] Implement native actions/readback.
- [x] Run shared suite in Linux VMs.
- [x] Publish capability evidence and mark `Done`.
