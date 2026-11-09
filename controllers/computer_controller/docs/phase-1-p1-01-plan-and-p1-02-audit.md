# P1-01 and P1-02 acceptance evidence

**Verified:** 2026-07-31

**Implementation state:** uncommitted working tree prepared for user review

## Scope boundary

P1-01/P1-02 production work remains under `computer_controller/`. The live
FastAPI application exposes only health routes. P1-11 still owns canonical and
convenience input HTTP handlers.

No P1-01/P1-02 runtime imports or modifies `computer_use`, `browser_controller`,
`terminal_controller`, or `http_auth`. The independent authority remains
process-local. Default runners do not start the new executable, and operators
must not use both services as input controllers for the same desktop.

## P1-01 result

The executable contract now provides:

- one strict `RuntimeConfig`, loaded once from matching uppercase environment
  variables and shared by the launcher and application lifespan;
- strict closed models, omission semantics, bounded safe JSON, canonical
  serialization, and duplicate rejection for every set-like array;
- canonical Base64, decoded-length, SHA-256, and absolute inline-payload
  bounds;
- code-indexed error detail models with normative status and retryability
  enforcement and an equivalent code-specific OpenAPI `oneOf`;
- `type`-discriminated verification conditions, structural target
  discrimination, official RE2 compilation, and exact adapter field shapes;
- strict Phase 1 refusal for unadvertised low-confidence verification;
- caller-owned absolute deadlines, cancellation propagation, composite
  cleanup evidence, and cancellation re-raise in the input runner;
- recording fakes that snapshot live controls without copying locks and
  compose with deterministic fault scripts;
- manifest-driven golden and invalid corpora, Hypothesis properties, generated
  coverage for every exported numeric/string/list bound, and deterministic
  OpenAPI fixtures;
- clean-`HEAD` SHA-256 and canonical OpenAPI baselines for all three legacy
  services, their PyInstaller specs, and default runners.

The conformance corpus round-trips every action and verification condition,
all ten AX command request/result pairings, all platform adapter result types,
all six Browser adapter results, every schema-registered public success,
semantic and visual transaction outcomes, and every catalog error envelope.

## P1-02 result

The physical-input authority now provides:

- per-desktop, non-transferable ownership for every native event path;
- caller-deadline maximum-held-age detection and cancellation;
- held-input reservation before opaque native down calls;
- owner-scoped native-dispatch lifecycle that prevents cleanup from overtaking
  an unsettled down/up outcome;
- completion-ordered, non-overlapping cleanup callbacks outside authority
  locks, with cumulative facts and in-flight retry deduplication;
- paired `hold_key` under one session and common cleanup path;
- five-second normal finalization and caller-bounded shutdown;
- partial/failed/unknown cleanup evidence and readiness degradation;
- background reconciliation of late native/release completion;
- deployment/default-runner isolation from the legacy controller and
  per-desktop serialization inside the new service.

Behavioral coverage includes click/click, click/drag, drag/hotkey, and
typing/scroll serialization; queued and in-operation cancellation; disconnect;
deadline expiry; maximum-held-age cleanup; stale and foreign ownership;
native rejection/exception/unknown outcomes; blocked cleanup callbacks;
readiness recovery; and bounded shutdown.

Windows SendInput-only paired holds, operation-level readiness, unrelated
encoding work outside the input token, legacy-port non-interference, and
owner-ID retention through uncertain cleanup are also covered.

## Verification

The following commands passed on 2026-07-31:

```text
./.venv/bin/python -m unittest discover -s computer_controller/tests -p 'test_*.py' -q
127 tests passed

./.venv/bin/python -m unittest discover -s tests -p 'test_*.py' -q
118 tests passed

./.venv/bin/python -m computer_controller.scripts.generate_openapi --check
OpenAPI snapshot current

./.venv/bin/python -m computer_controller.scripts.generate_legacy_baselines --check
Legacy file/OpenAPI baselines current

./.venv/bin/python docs/refactor-computer-use/scripts/check_doc_links.py
Documentation links valid across 98 Markdown files

git diff --check
No whitespace errors
```

The OpenAPI byte snapshot and Draft 2020-12 semantic parity checks are part of
the service suite. The independent CI definition retains Windows, Linux amd64,
and Linux arm64 PyInstaller build/smoke jobs. The working tree remains
uncommitted for user review.
