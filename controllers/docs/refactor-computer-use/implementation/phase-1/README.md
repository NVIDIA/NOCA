# Phase 1 task briefs

**Phase:** Phase 1 — Usable state-bound core

**Phase status:** In progress

**Phase owner:** Abhishek Pillai

**Master plan:** [Phase 1 — Usable state-bound core](../../implementation-plan.md#phase-1-usable-state-bound-core)

This directory is the working board for Phase 1. Each file is a standalone
engineer assignment and is expected to produce one focused merge request. The
master plan owns sequencing; these briefs own task execution details and
current task status.

All Phase 1 production work targets `computer_controller/` and the independent
`computer_controller` artifact. A task must not modify
`computer_controller/legacy/`, `browser_controller/`, `terminal_controller/`, their executable specs,
or existing default runners. Any shared-code proposal that would touch an
existing runtime is outside the task and requires a separate compatibility
decision before work continues.

<a id="status-model"></a>
## Status model

| Status | Meaning |
|---|---|
| `Not started` | Planning exists, but start dependencies are not yet frozen or no engineer has begun work. |
| `Ready` | Start dependencies are satisfied and the task can be assigned immediately. |
| `In progress` | An owner is actively implementing the task. |
| `Blocked` | Work started or was ready, but a named external dependency prevents progress. |
| `In review` | The merge request is open and required checks are running. |
| `Done` | Production code, task-owned tests, documentation, and merge requirements are complete. |

Status is updated in the individual task file first and then reflected in the
index below. `Owner` is a person or team, not a service module. A task is not
`Done` merely because another task's integration test covers it.

<a id="task-index"></a>
## Task index

| ID | Task | Current status | Owner | Start dependency |
|---|---|---|---|---|
| [P1-01](./p1-01-contract-models-and-core-module-seams.md) | Contract models and core module seams | Done | Abhishek Pillai | none |
| [P1-02](./p1-02-physical-input-safety-and-cleanup.md) | Physical-input safety and cleanup | Done | Abhishek Pillai | none |
| [P1-03](./p1-03-identities-and-root-registry.md) | Identities and root registry | In progress | Codex | P1-01 interfaces |
| [P1-04](./p1-04-semantic-and-visual-state-stores.md) | Semantic and visual state stores | Not started | Unassigned | P1-01 interfaces |
| [P1-05](./p1-05-resource-scheduler-epochs-and-fairness.md) | Resource scheduler, epochs, and fairness | Done | Samir Kumar Nayak | P1-01 interfaces |
| [P1-06](./p1-06-common-visual-observation-and-input-pipeline.md) | Common visual observation and input pipeline | Done | Codex | P1-01 interfaces |
| [P1-06-LNX](./p1-06-lnx-platform-visual-adapter.md) | Linux visual adapter | In progress | Samir Kumar Nayak | P1-06 adapter contract |
| [P1-06-WIN](./p1-06-win-platform-visual-adapter.md) | Windows visual adapter | In progress | Samir Kumar Nayak | P1-06 adapter contract |
| [P1-06-MAC](./p1-06-mac-platform-visual-adapter.md) | macOS visual adapter | In progress | Abhishek Pillai | P1-06 adapter contract |
| [P1-07](./p1-07-common-semantic-observation-and-action-pipeline.md) | Common semantic observation and action pipeline | In progress | Joe Li | P1-01 interfaces |
| [P1-07-LNX](./p1-07-lnx-platform-semantic-provider.md) | Linux AT-SPI provider | Done | Joe Li | P1-07 worker contract |
| [P1-07-WIN](./p1-07-win-platform-semantic-provider.md) | Windows UIA provider | In review | Joe Li | P1-07 worker contract |
| [P1-07-MAC](./p1-07-mac-platform-semantic-provider.md) | macOS AX provider | In progress | Joe Li | P1-07 worker contract |
| [P1-08](./p1-08-strict-reconciler-and-execution-plans.md) | Strict reconciler and execution plans | In progress | Abhishek Pillai | P1-03 through P1-07 interfaces |
| [P1-09](./p1-09-coordinator-outcomes-and-basic-successors.md) | Coordinator, outcomes, and basic successors | Done | Unassigned | P1-04 through P1-08 |
| [P1-10](./p1-10-mutation-idempotency.md) | Mutation idempotency | In progress | Joe Li | P1-09 coordinator boundary |
| [P1-11](./p1-11-http-surface-and-canonical-adapters.md) | HTTP surface and canonical adapters | In progress | Joe Li | P1-03 through P1-10 |
| [P1-12](./p1-12-security-observability-and-diagnostics.md) | Security, observability, and diagnostics | Not started | Unassigned | P1-01 interfaces |
| [P1-13](./p1-13-core-end-to-end-qualification.md) | Core end-to-end qualification | Not started | Unassigned | all Phase 1 interfaces |

<a id="execution-waves"></a>
## Execution waves

```text
Wave A
  P1-01 contract seams
  P1-02 input safety

Wave B after the relevant P1-01 interfaces freeze
  P1-03 roots
  P1-04 states
  P1-05 scheduler integration
  P1-06 visual common
  P1-07 semantic common
  P1-12 security/observability scaffolding

Wave C after common adapter contracts freeze
  P1-06-LNX, P1-06-WIN, P1-06-MAC
  P1-07-LNX, P1-07-WIN, P1-07-MAC

Wave D after roots, states, scheduler, and one platform pair integrate
  P1-08 reconciler
  P1-09 coordinator and successors
  P1-10 idempotency
  P1-11 HTTP and canonical adapters

Wave E
  P1-12 cross-cutting completion
  P1-13 qualification
```

Work may begin against the shared contract fakes before merge dependencies are
complete. A task cannot be enabled or advertised until its merge dependencies
and acceptance criteria are satisfied.

<a id="brief-update-rules"></a>
## Brief update rules

When work begins, the owner updates the task brief with:

1. `Status`, `Owner`, and `Last updated`;
2. the implementation branch or merge-request link;
3. checked progress items and named blockers;
4. decisions that affect another task's frozen interface;
5. evidence for every acceptance criterion before marking the task `Done`.

If a task changes behavior, ownership, or a schema, update the corresponding
authoritative document before merging:

- [service behavior](../../services-design.md);
- [architecture and ownership](../../services-architecture.md);
- [serialized and in-process contracts](../../contract.md).

<a id="phase-exit-summary"></a>
## Phase exit summary

Phase 1 closes only when P1-01 through P1-13 and every platform task for an
advertised platform are `Done`, both semantic and visual journeys pass, all
model-originated mutations are state-bound, and deferred features remain
unadvertised and fail before native dispatch.
