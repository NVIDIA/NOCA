# P1-12 — Security, observability, and diagnostics

| Field | Value |
|---|---|
| Status | Not started |
| Owner | Unassigned |
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | P1-01 audit/diagnostic interfaces |
| Merge dependencies | P1-03 through P1-11 for final integration |
| Last updated | 2026-07-20 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [authentication](../../services-design.md#authentication-and-authorization),
[security and privacy](../../services-design.md#security-and-privacy),
[observability](../../services-design.md#observability),
[security architecture](../../services-architecture.md#security-and-observability-are-architectural-boundaries), and
[audit contracts](../../contract.md#audit-trace-and-metric-contracts).

<a id="goal"></a>
## Goal

Apply authorization, sensitive-data handling, audit, tracing, metrics,
diagnostics, and readiness consistently across every Phase 1 owner.

<a id="outcome"></a>
## Expected outcome

Opaque state/root/result identifiers cannot cross principals, sensitive UI or
input content never leaks into ordinary telemetry, and operators can diagnose
queues, retention, workers, input, and transaction stages with bounded safe
data.

<a id="scope"></a>
## Scope

- Define/reuse principal hashing and enforce owner/service/scope checks at
  transport and owning-module boundaries.
- Implement centralized redaction/allowlisting for errors, warnings, logs,
  traces, metrics, audits, diagnostics, and future recording events.
- Add stage spans for admission, hydrate, reconcile, scheduler wait, adapter
  dispatch/readback, successor capture, cleanup, and response.
- Add bounded low-cardinality metrics for results, lanes, providers, stages,
  queue classes, cleanup, and readiness.
- Aggregate liveness/readiness across configuration, root/state stores,
  scheduler, worker slot 0, adapters, and unresolved held input.
- Expose debug-scoped diagnostics without text, pixels, credentials, or
  high-cardinality identifiers.
- Add golden sensitive-value tests consumed by all Phase 1 tasks.

### Out of scope

- General product analytics, payload logging, high-cardinality metrics, or
  later-phase Browser/clipboard/recording payloads beyond reserved redaction
  fixtures.

<a id="implementation-details"></a>
## Implementation details

Prefer an allowlist over a blacklist. Request/state/root/transaction/run/title/
URL/principal IDs are trace attributes only where explicitly allowed and never
metric labels. Typed text, AX text, screenshots, clipboard content, bearer
tokens, future JavaScript, and protected values are never ordinary telemetry.
Audit records use digests/lengths/categories only when permitted.

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

P1-12 owns redaction primitives, audit sink contract, stage instrumentation,
metric vocabulary, diagnostic aggregation, and shared security goldens. Each
module remains responsible for invoking these interfaces and enforcing owner
checks at its trust boundary.

<a id="dependencies"></a>
## Dependencies

- [P1-01](./p1-01-contract-models-and-core-module-seams.md): audit,
  diagnostic, error, and request-context interfaces.
- All Phase 1 owners provide bounded diagnostic and stage hooks before final
  merge.
- [P1-11](./p1-11-http-surface-and-canonical-adapters.md): transport auth
  and debug scope integration.

<a id="deliverables"></a>
## Deliverables

- Redaction/allowlist library and sensitive-value golden corpus.
- Audit event publisher and bounded trace/metric vocabulary.
- Readiness/diagnostic aggregation service.
- Cross-module authorization helper/test kit.
- Operator-facing Phase 1 dashboard/alert field definitions.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Another principal's root/state/look/result/artifact/idempotency key is
  rejected at the owning boundary.
- Golden tests find no bearer, pixels/base64, AX text, typed text, protected
  value, clipboard content, or future script in telemetry/diagnostics.
- Metric labels are bounded enums/categories with no high-cardinality IDs.
- Diagnostics cannot dispatch input and require debug scope.
- Readiness reports degraded configuration/worker/input/queue state without
  exposing sensitive values.
- Every applicable coordinator stage is timed once; absent stages are omitted.

<a id="test-plan"></a>
## Test plan

- Cross-principal and cross-service ID matrix at every module boundary.
- Canary secret propagation through every success/error/fault path.
- Metric label cardinality/static vocabulary checks.
- Diagnostics auth/scope/redaction and no-side-effect tests.
- Readiness transition tests for bad config, worker loss, queue saturation,
  unresolved input, and recovery.

<a id="risks"></a>
## Risks and mitigations

- **Late instrumentation leaks data:** shared allowlist interface lands early
  and is mandatory in task DoD.
- **Duplicated auth only at router:** owning modules repeat owner/scope checks.
- **Unbounded labels:** CI validates label names and permitted values.

<a id="current-status"></a>
## Current status

Implementation has not started. The audit/redaction/diagnostic interfaces can
start after P1-01, then integrate incrementally with every task.

- [ ] Assign owner.
- [ ] Freeze allowlist/audit/metric interfaces.
- [ ] Implement redaction and ownership test kit.
- [ ] Instrument owners as they merge.
- [ ] Complete diagnostics/readiness and golden scans.
- [ ] Attach acceptance evidence and mark `Done`.
