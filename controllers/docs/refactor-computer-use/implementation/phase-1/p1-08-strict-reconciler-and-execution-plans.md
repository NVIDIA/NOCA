# P1-08 — Strict reconciler and execution plans

| Field | Value |
|---|---|
| Status | In progress |
| Owner | Abhishek Pillai |
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | P1-01 reconciler interfaces |
| Merge dependencies | P1-03 through P1-07 and one enabled platform pair |
| Last updated | 2026-08-25 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [reconciler behavior](../../services-design.md#reconciler),
[reconciliation architecture](../../services-architecture.md#reconciliation-verification-and-outcomes), and
[reconciler internal contracts](../../contract.md#coordinator-and-reconciler-internal-contracts).

<a id="goal"></a>
## Goal

Convert one authenticated action request into either one fully validated,
state-bound immutable execution plan or one typed pre-dispatch rejection.

<a id="outcome"></a>
## Expected outcome

The complete action batch is admitted atomically. Lane, ownership, generation,
epoch, target, capability, preflight requirements, and resource claims are
explicit before the coordinator can acquire leases or call an adapter.

<a id="scope"></a>
## Scope

- Normalize and authorize request context, state ID, run ID, deadlines, and
  the complete 1–20 action batch.
- Hydrate immutable state and verify principal, service, lane, root/generation,
  epoch equality, native-look owner, and worker generation.
- Resolve semantic refs exactly through state/ref/look data.
- Resolve visual points/regions through recorded transforms and require P1-06
  final geometry/focus preflight, plus hit-test/occlusion checks for windows.
- Validate action capability, lane compatibility, action dependencies, and
  all targets before the first side effect.
- Build deterministic resource claims, input requirements, normalized adapter
  commands, cleanup obligations, and successor hints.
- Build claims only from the currently active authoritative resource binding;
  a syntactically canonical resource key is not sufficient admission evidence.
- Reject Phase 2–5 requirements not yet supported.
- Reject semantic `type_text` explicitly until P2-05 adds the provider-neutral
  append-text operation; Phase 1 callers use `set_text` for replacement.

### Out of scope

- Scheduler acquisition, native dispatch, idempotency reservation, successor
  capture, live fuzzy re-resolution, diffs, or verification jobs.

<a id="implementation-details"></a>
## Implementation details

Hydration and planning are side-effect free. Use strict epoch equality in
Phase 1. Do not choose a lane, target, or substitute operation for the caller.
All actions are validated before returning a plan; no partially valid plan is
returned. Runtime preflight hooks that must occur under a lease are represented
as typed plan steps and repeated by the coordinator at the required boundary.
Recorded transforms and bounds may pass during reconciliation, but live
geometry and focus facts remain pending `under_input_lock` steps. Window plans
also retain pending hit-test and occlusion steps. P1-08 does not call the
adapter; P1-09 executes those steps through P1-06 after acquiring the physical
input token.

After hydration and root validation, P1-08 obtains exactly one fresh planning
snapshot for the selected lane. A semantic snapshot pins provider, worker slot,
and worker generation; a visual snapshot pins adapter capabilities, backends,
preflight support, desktop binding, and the platform key vocabulary. The same
snapshot is used for every action in the batch. Production wiring must provide
snapshot sources so values are refreshed for every reconciliation instead of
being frozen when the reconciler is constructed.

P1-08 intentionally does not retain the hydrated state because reconciliation
is side-effect free. Its accepted plan identifies the exact lane and state that
P1-09 must retain before scheduler acquisition. A hold failure is a
pre-dispatch refusal; P1-09 must not continue using the copied plan payload.

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

P1-08 owns admission, state interpretation, grounding, preflight plan, and
resource claims. P1-09 owns execution. P1-05 owns lease/epoch decisions.
P1-06/P1-07 own platform-specific validation primitives. Routers may call the
reconciler only through the coordinator.

<a id="dependencies"></a>
## Dependencies

- [P1-03](./p1-03-identities-and-root-registry.md): root resolution.
- [P1-04](./p1-04-semantic-and-visual-state-stores.md): state hydration.
- [P1-05](./p1-05-resource-scheduler-epochs-and-fairness.md): claim formats
  and epoch reads.
- [P1-06](./p1-06-common-visual-observation-and-input-pipeline.md): visual
  transforms/preflight.
- [P1-07](./p1-07-common-semantic-observation-and-action-pipeline.md): semantic
  exact resolution/capabilities.
- At least one matching visual/semantic platform pair for live integration;
  other platforms can follow independently.

<a id="deliverables"></a>
## Deliverables

- Transaction admission pipeline and immutable execution-plan builder.
- Semantic and visual target-grounding implementations.
- Resource/input/preflight plan construction.
- Typed rejection mapping and deterministic admission fixtures.
- Tests proving planning has no native side effects.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- Any invalid action rejects the complete batch before lease or dispatch.
- Wrong principal/service/lane/root/generation/epoch/look/capability is typed.
- Semantic refs never resolve through pixels; visual targets never use
  accessibility semantics.
- Ambiguous/missing semantic identity and unsafe visual preflight fail closed.
- Disabled, hidden, or unknown-enabled/visible semantic targets fail closed as
  `invalid_target`.
- Later-phase expectations/integrations return `unsupported_capability`.
- Every accepted request produces an immutable plan with deterministic action
  and resource ordering. Transaction identity and its integrity hash are unique
  to the admission rather than reusable as an idempotency fingerprint.
- Worker restart and visual capability/key-vocabulary changes are observed by
  the next reconciliation, while one batch remains internally snapshot-consistent.
- Visual planning snapshots require a canonical desktop claim and their fresh
  adapter rounding rule controls final native integer grounding.
- Window visual plans require native hit-test and occlusion preflight; desktop
  and display plans do not record or require fabricated window-hit facts.
- The accepted plan contains the exact lane/state identity needed for P1-09's
  retention hold and confers no lease or dispatch authority by itself.
- Unexpected invariant or validation faults return a typed `internal_error`
  and emit a bounded, redacted, request-correlated traceback.

<a id="test-plan"></a>
## Test plan

- Full admission matrix for every Phase 1 action and target union.
- One invalid action at each position in a 20-action batch.
- Cross-principal, stale service/root/epoch/look/worker fixtures.
- Transform, bounds, hit-test, occlusion, focus, and semantic capability tests.
- Disabled, hidden, and unknown semantic actionability fixtures.
- Invalid desktop-claim and fresh visual-rounding snapshot fixtures.
- Spy assertions proving no scheduler lease or adapter call during planning.
- Deadline feasibility and later-phase capability rejection tests.
- Corrupt internal-store fixture proving typed `internal_error` conversion and
  redacted request-correlated traceback logging.

### Acceptance traceability

| Acceptance boundary | Focused evidence |
|---|---|
| Complete-batch atomicity | `test_invalid_action_at_each_position_rejects_twenty_action_batch`, `test_invalid_late_action_returns_no_partial_plan` |
| Typed context, ownership, state, root, generation, epoch, look, and capability failures | `test_context_authorization_and_state_boundaries_are_typed`, `test_typed_state_root_binding_and_capability_rejections`, `test_root_provider_and_authoritative_binding_changes_are_typed`, `test_stale_authoritative_epoch_is_typed`, `test_stale_worker_generation_is_typed` |
| No lane or route substitution | `test_wrong_lane_is_rejected_without_route_substitution`, semantic and visual Phase 1 action matrices |
| Exact semantic and fail-closed visual grounding | `test_semantic_action_rejects_disabled_or_hidden_target`, `test_semantic_action_rejects_unknown_enabled_or_visible_target`, `test_desktop_and_display_plans_omit_window_hit_checks`, semantic exact/ambiguous target tests, window geometry/focus/preflight tests, drag endpoint preservation |
| Later-phase refusal | `test_semantic_type_text_is_explicitly_deferred_in_phase_one`, `test_later_phase_requirements_are_rejected_before_acquisition` |
| Immutable per-admission plan and deterministic action/claim ordering | `test_repeated_admissions_have_unique_integrity_hashes_and_stable_plans`, `test_admission_integrity_hash_uses_bounded_projection`, `test_accepted_plan_is_immutable_retention_identity_without_authority` |
| Fresh but batch-consistent planning snapshots | semantic-worker and visual-planning snapshot refresh tests, `test_visual_snapshot_rejects_non_desktop_resource_key`, `test_visual_plan_uses_fresh_snapshot_rounding_rule` |
| No lease, retention, or dispatch authority | scheduler/store/root call assertions in accepted and rejected plan tests |
| Correlated unexpected-failure diagnostics | `test_unexpected_store_record_is_typed_and_logs_redacted_traceback` |

Local acceptance evidence through 2026-08-26:

```text
Python 3.11 baseline before review follow-ups:
72 focused reconciler and scheduler tests passed
560 computer_controller tests passed
118 legacy/service tests passed
OpenAPI generated-artifact check passed

Current Python 3.12 review validation:
79 focused reconciler and scheduler tests passed
567 computer_controller tests passed
118 legacy/service tests passed
OpenAPI generated-artifact check passed
```

The previous Windows failure was isolated to a cross-platform macOS-adapter
test fake calling `time.sleep(0)`, which can consume a full Windows scheduler
quantum. The test now scripts the monotonic-clock boundary instead of using
real scheduler delays, and the affected test passed 100 consecutive Python
3.11 runs. The Windows CI rerun remains the final acceptance gate.

<a id="risks"></a>
## Risks and mitigations

- **Planning performs live mutation:** only typed read/preflight protocols are
  available to this module.
- **Validation duplicated in routes:** API tests require all
  business validation through the coordinator/reconciler.
- **Preflight becomes stale before input:** represent repeat-under-token steps
  explicitly in the plan.

<a id="current-status"></a>
## Current status

The side-effect-free strict reconciler, authoritative scheduler-binding read,
semantic and visual grounding, Phase 1 capability gates, deterministic claim
construction, admission hashing, and focused acceptance matrix are implemented
in the working tree. Local acceptance is complete; the repaired Windows CI
rerun remains pending. Runtime composition remains gated on P1-09 and an
enabled matching platform pair.

- [x] Assign owner.
- [x] Freeze execution-plan/reconcile-result interfaces.
- [x] Implement hydration and batch admission.
- [x] Implement both grounding paths and resource plans.
- [x] Add no-side-effect and rejection matrices.
- [ ] Attach acceptance evidence and mark `Done`.
