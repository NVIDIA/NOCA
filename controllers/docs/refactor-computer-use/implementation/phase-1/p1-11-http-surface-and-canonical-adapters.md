# P1-11 — HTTP surface and canonical adapters

| Field | Value |
|---|---|
| Status | In progress |
| Owner | Joe Li |
| Phase | Phase 1 — Usable state-bound core |
| Start dependencies | P1-01 API models and route interfaces |
| Merge dependencies | P1-03 through P1-10 |
| Last updated | 2026-08-28 |

**Parent:** [Phase 1 task index](./README.md#task-index)

**Normative references:** [new-service API](../../services-design.md#new-service-api),
[canonical endpoint inventory](../../services-design.md#canonical-endpoint-inventory),
[canonical adapter routes](../../contract.md#canonical-adapter-route-contracts), and
[endpoint/scope matrix](../../contract.md#endpoint-inventory-and-scope-matrix).

<a id="goal"></a>
## Goal

Expose the usable Phase 1 backbone through strict authenticated FastAPI routes
through new-service convenience routes that remain thin canonical adapters.

<a id="outcome"></a>
## Expected outcome

Clients can discover roots, capture/query semantic or visual state, retrieve a
bounded base artifact, and call `POST /actions`. Every new convenience route
calls the same coordinator; unsafe ambient-target behavior is not exposed.

<a id="scope"></a>
## Scope

- Implement transport parsing, bearer authentication, scopes, request IDs,
  absolute deadlines, size/media limits, and success/error envelopes.
- Expose liveness, readiness, semantic/visual capabilities, bounded
  diagnostics, roots/windows, screen geometry, visual capture, base artifacts,
  semantic snapshot/search/expand/inspect/read-text, and `POST /actions`.
- Translate new mouse, keyboard, and accessibility convenience routes into
  exactly one canonical action transaction.
- Require explicit Phase 1 state and compatible target for model-originated
  adapter actions.
- Reject current-pointer click, parser-index click, bounding-box conversion,
  input-producing debug routes, and unimplemented Phase 2–5 features before
  dispatch.
- Generate/snapshot OpenAPI through P1-01 models.

### Out of scope

- Native calls, state/scheduler ownership, business validation outside the
  coordinator, later-phase endpoints, or public Computer Use sessions.

<a id="implementation-details"></a>
## Implementation details

Routers create `RequestContext`, validate transport, and call an application
service. HTTP 200 means a valid transaction result was formed, not that the UI
effect succeeded. Binary base artifacts are the only Phase 1 non-JSON success
bodies. Canonical adapter routes have golden translation fixtures and cannot
import platform packages.

<a id="interfaces-and-ownership"></a>
## Interfaces and ownership

P1-11 owns HTTP/auth/scope/media translation and canonical adapter mappings.
P1-03/P1-04/P1-06/P1-07 expose observation application services; P1-10 exposes
the mutation entry point. P1-12 supplies cross-cutting audit/diagnostics.

<a id="dependencies"></a>
## Dependencies

- [P1-01](./p1-01-contract-models-and-core-module-seams.md): strict models and
  OpenAPI.
- [P1-03](./p1-03-identities-and-root-registry.md) through
  [P1-07](./p1-07-common-semantic-observation-and-action-pipeline.md): read and
  observation services.
- [P1-08](./p1-08-strict-reconciler-and-execution-plans.md),
  [P1-09](./p1-09-coordinator-outcomes-and-basic-successors.md), and
  [P1-10](./p1-10-mutation-idempotency.md): canonical mutation service.

<a id="deliverables"></a>
## Deliverables

- Phase 1 routers, middleware, auth/scope checks, and envelope mapping.
- Capability/readiness response assembly hooks.
- Base artifact download with owner/scope binding.
- Canonical adapter translation table and test fixtures.
- Excluded unsafe-operation list and OpenAPI snapshot.

<a id="acceptance-criteria"></a>
## Acceptance criteria

- No router imports/calls native adapters, input, scheduler, or state internals.
- Every convenience mutation creates exactly one canonical request.
- Unsafe/no-target routes fail before coordinator dispatch.
- Unknown fields, over-limit bodies, wrong media, wrong scope, and artifact
  owner mismatch are typed.
- Capabilities never advertise incomplete later-phase behavior.
- Liveness and readiness are distinct and OpenAPI matches runtime behavior.

<a id="test-plan"></a>
## Test plan

- Route/schema/auth/scope/status/media matrix.
- Golden canonical translations for each convenience route.
- Spy tests proving one coordinator call and no native imports.
- Artifact ownership/range/cache-header tests.
- Capability false/unsupported tests for every deferred feature.
- HTTP 200 with dispatched false/unknown/failed result cases.

<a id="risks"></a>
## Risks and mitigations

- **Route bypass introduced:** prohibit direct imports and enforce architecture
  dependency tests.
- **Transport status conflated with action status:** use universal envelopes
  and golden error/result fixtures.
- **Capability overclaim:** aggregate only registered, passing providers.

<a id="current-status"></a>
## Current status

The production FastAPI application now exposes the Phase 1 read and mutation
surface over the merged P1-03 through P1-10 service seams. Automated coverage
includes strict transport admission, scope and owner binding, canonical
one-action translations, artifact delivery, runtime OpenAPI identity, route
isolation, and completed-but-not-dispatched transaction results. The complete
service-owned unit suite passes locally; live acceptance evidence remains to be
attached before the task is marked `Done`.

- [x] Assign owner.
- [x] Freeze route/application-service interfaces.
- [x] Implement common middleware and read routes.
- [x] Implement `/actions` and canonical adapter translations.
- [x] Add capability/OpenAPI/architecture tests.
- [ ] Attach acceptance evidence and mark `Done`.
