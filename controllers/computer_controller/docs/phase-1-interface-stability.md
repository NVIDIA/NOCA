# Phase 1 interface stability

The executable contract types in `computer_controller/contracts` are the ownership
boundary for Phase 1 module traffic. Consumers import the owned request and
result type directly; they do not add wrapper dictionaries or duplicate a
schema to compensate for a missing field.

## Change rules

- A contract change updates the normative `contract.md`, executable models,
  verification fixtures, and OpenAPI snapshot in the same change.
- Discriminator, default, range, enum, nullability, omission, and
  required-field changes are breaking changes.
- Arrays retain caller order unless their field is explicitly marked
  set-like. New implicit sorting is a breaking hash change.
- Internal live/native messages retain an absolute monotonic deadline and
  cancellation identity. A module must not create a fresh per-stage deadline.
- Later-phase actions and verification conditions may be schema-valid while
  their behavior is unavailable. Capability aggregation and reconciliation
  must return a typed pre-dispatch refusal until an implementation is
  advertised.
- Native handles, raw bearer material, UI text, typed content, clipboard
  content, JavaScript, storage paths, and media bytes never enter diagnostics,
  audits, ordinary logs, metrics, or fake fixtures.

## Stable Phase 1 seams

`computer_controller/contracts/protocols.py` freezes runtime-checkable protocols for
the root registry, semantic and visual state stores, resource scheduler,
reconciler, coordinator, idempotency store, visual adapter, semantic worker
client, audit sink, capability aggregator, clock, and cancellation source.
Blocking methods remain synchronous for the Phase 1 FastAPI thread-pool
topology.

The schema-only application at `computer_controller/schema/openapi_app.py` is
not a runtime service. It owns deterministic OpenAPI generation for the
P1-01/P1-02 core surface. P1-11 convenience paths, compatibility routes, and
later-phase routes are intentionally absent.
