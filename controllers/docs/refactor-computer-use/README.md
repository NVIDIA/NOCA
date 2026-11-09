# NeMoCUA design documentation

This directory contains the design, architecture, implementation contracts,
and phased delivery plan for the Computer Interaction service. Start
with the behavioral design, use the architecture to understand component
ownership, use the contract while implementing interfaces, and use the plan to
split work across engineers.

<a id="deployment-isolation"></a>
## Deployment isolation

This design targets a new, opt-in sibling service. Its working repository and
deployment identity is:

| Item | Working identity |
|---|---|
| Source package | `computer_controller/` |
| Executable | `computer_controller` |
| Default port | `8003`, configurable with `COMPUTER_INTERACTION_PORT` |

The existing `computer_controller/legacy/`, `browser_controller/`, and `terminal_controller/` source
packages and the `computer-use-service`, `browser_controller`, and
`terminal_controller` executables are compatibility boundaries. This project
does not change their routes, behavior, packaging, default startup, or
lifecycle. Existing all-service runners must not start the new executable
unless an operator explicitly opts in.

Because the existing and new desktop-control processes cannot share an
in-memory physical-input lock, they must not control the same interactive
desktop concurrently. Side-by-side evaluation requires distinct desktops or
VMs, or a future external arbitration mechanism.

<a id="document-map"></a>
## Document map

| Document | Role | Authority |
|---|---|---|
| [`services-design.md`](./services-design.md) | Requirements, rationale, invariants, limits, failure policy, adoption, and acceptance criteria | Behavioral intent |
| [`services-architecture.md`](./services-architecture.md) | Components, boundaries, state ownership, deployment, and execution flow | Architecture and ownership |
| [`contract.md`](./contract.md) | Wire schemas, internal messages, enums, validation, and compatibility | Interfaces and serialization |
| [`implementation-plan.md`](./implementation-plan.md) | Delivery phases, engineer-sized work packages, dependencies, and exit gates | Delivery sequencing |
| [`implementation/phase-1/`](./implementation/phase-1/README.md) | Standalone Phase 1 task briefs, owners, status, dependencies, criteria, and progress checklists | Phase 1 execution tracking |
| [`pi-computer-use/design.md`](./pi-computer-use/design.md) | Analysis of the pinned `pi-computer-use` implementation and its figures | Non-normative reference |
| [`pi-computer-use/origin_docs/`](./pi-computer-use/origin_docs/) | Upstream-oriented implementation references | Supporting reference |

<a id="reading-order"></a>
## Recommended reading order

1. Read the [overall goal](./services-design.md#overall-goal), scope, and
   behavioral decisions in `services-design.md`.
2. Read the [architecture mental model](./services-architecture.md#mental-model)
   and component ownership in `services-architecture.md`.
3. Implement against the [contract notation](./contract.md#normative-language-and-schema-notation)
   and domain contracts in `contract.md`.
4. Plan parallel delivery from the
   [phased implementation plan](./implementation-plan.md#phase-overview).
5. Assign and track Phase 1 work from the
   [Phase 1 task board](./implementation/phase-1/README.md#task-index).
6. Consult the [`pi-computer-use` guide](./pi-computer-use/design.md#mental-model)
   for source context, not as a substitute for a NeMoCUA requirement.

<a id="authority-and-conflicts"></a>
## Authority and conflict resolution

- `services-design.md` owns what the system must do and why.
- `services-architecture.md` owns where responsibilities and state live.
- `contract.md` owns the exact data exchanged across boundaries.
- `implementation-plan.md` owns delivery sequencing and task dependencies.
- `pi-computer-use/design.md` is non-normative and cannot override the three
  NeMoCUA documents.

A conflict is not resolved by silently choosing one document. Determine which
concern changed, update that concern's owning document, and update every
affected cross-reference or dependent contract in the same change.

<a id="cross-reference-convention"></a>
## Cross-reference convention

Use relative Markdown paths so links work in every clone:

```md
[Service design](./services-design.md)
[State retention](./services-design.md#observation-state-and-retention)
[`ResourceEpochTransition`](./contract.md#action-outcome-and-successor-contracts)
```

Every important top-level section has an explicit, topic-based HTML anchor
immediately before its heading:

```md
<a id="resource-scheduler-and-concurrency"></a>
## 26. Resource scheduler and concurrency
```

Link to the semantic anchor, not a line number or a generated anchor containing
the section number. Add links at the point where a reader needs the owning
definition. Do not duplicate normative text merely to avoid a cross-document
reference.

Repository documents must not use `~/...`, `/Users/...`, `file://...`, or
line-number links. External sources should use immutable revision URLs where
the claim depends on a specific implementation.

<a id="validation"></a>
## Validation

Run the local documentation check before committing:

```sh
python3 scripts/check_doc_links.py .
```

The check rejects missing local files, missing section anchors, duplicate
explicit anchors, and machine-specific absolute paths. The documentation CI
workflow runs the same command for pushes and pull requests.
