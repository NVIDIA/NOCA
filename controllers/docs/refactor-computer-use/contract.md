# NeMoCUA Computer Controllers Contract

**Status:** implementation-ready draft, contract version 1

**Document role:** authoritative for serialized wire schemas, internal message
schemas, enums, validation rules, and interface compatibility.

**Companion documents:**

- [`services-design.md`](./services-design.md) defines behavioral intent,
  limits, failure policy, and adoption requirements.
- [`services-architecture.md`](./services-architecture.md) defines component
  boundaries and ownership.
- [`implementation-plan.md`](./implementation-plan.md) defines delivery phases,
  work-package dependencies, and phase gates without changing these schemas.
- [`pi-computer-use/design.md`](./pi-computer-use/design.md) is a
  non-normative source analysis.

This document defines the concrete serialized and in-process contracts needed
to implement those designs. It closes schema gaps in the companion documents;
it does not weaken their safety rules. If a future change creates a conflict,
the three documents must be updated together before that change is released.

<a id="normative-language-and-schema-notation"></a>
## 1. Normative language and schema notation

`MUST`, `MUST NOT`, `SHOULD`, `SHOULD NOT`, and `MAY` are normative.

Schema blocks use this notation:

```text
field: Type                 required field
field?: Type                optional field; omission differs from null
field: Type | null          required nullable field
field?: Type | null         optional nullable field
Literal("value")            exact string value
Enum("a", "b")             closed string enum
List<T>[min..max]           bounded JSON array
Map<String,T>               JSON object with dynamic keys
oneof A | B                 exactly one union member
int[min..max]               inclusive signed integer range
float[min..max]             finite JSON number range
String[min..max]            Unicode scalar-count range
Bytes[min..max]             decoded byte-count range
```

Unless a schema explicitly says otherwise:

- objects are closed and reject unknown fields;
- fields are required unless marked `?`;
- JSON is UTF-8 and uses `snake_case` keys;
- strings are valid Unicode and are normalized only where a field explicitly
  requires normalization;
- numeric values reject NaN and infinity;
- lists preserve order and reject duplicate entries when described as sets;
- timestamps are RFC 3339 UTC with a `Z` suffix and at least millisecond
  precision;
- durations and relative deadlines use integer milliseconds;
- opaque identifiers are case-sensitive and must not be parsed by clients;
- absent optional fields are not serialized as `null` unless the schema
  explicitly permits null;
- response examples do not relax a schema's required fields.

The Python implementation SHOULD use strict Pydantic v2 models with
`extra="forbid"`. Generated OpenAPI 3.1 must match this contract in CI.

<a id="contract-decisions-that-close-design-gaps"></a>
## 2. Contract decisions that close design gaps

The following decisions are normative additions needed for independent
implementation:

1. HTTP responses use one generic success envelope and one generic error
   envelope. Binary artifact and recording downloads are the only non-JSON
   success bodies.
2. Public action unions use `action` as their discriminator. Targets are a
   structural union containing exactly one target key.
3. Multi-resource transaction results use `resource_epochs`, a list of
   before/after transitions. The singular epoch fields in earlier examples
   are superseded.
4. A successor is represented by `SuccessorSummary`, not only an untyped state
   ID. Large state payloads remain in the bounded state store.
5. Browser JavaScript is the `browser_javascript` action in `POST /actions`.
   There is no second Computer Interaction JavaScript route.
6. Clipboard write-and-paste is the `clipboard_write_and_paste` visual action,
   so clipboard mutation and dependent input share one scheduler transaction.
7. A semantic-node visual crop is `POST /screenshot/node-crop` and returns a
   derived visual state. It does not fuse lanes.
8. `/screenshot/capabilities` is the authoritative visual retention and
   backend-capability endpoint required by the state-retention design.
9. Cross-platform launch accepts exactly one of `bundle_id` or a
   policy-approved direct `executable`; no shell command is accepted.
10. Service-owned screenshot, zoom, XML, and other bounded artifacts are read
    through `GET /artifacts/{artifact_id}` under their original principal and
    scope binding.
11. Internal messages carry `contract_version=1`. Public URL versioning is not
   added in version 1 because the new executable ships one closed initial
   contract; future breaking versions require an explicit versioning decision.
12. Error `details` objects are typed per error category but remain safe for
   model display and never include sensitive values.
13. Conditional semantic wait remains a bounded, evidence-producing service
    read. Wait policy and fixed-duration delays belong to agent/client
    orchestration, and fixed delay is not a member of the action union.

### 2.1 Non-negotiable invariants

- NeMoCUA retains Computer Use, Browser Use, and Terminal Use unchanged and
  adds a separately owned Computer Interaction service.
- There is no public Computer Use session or `computer_session_id`.
- One Computer Interaction process owns in-memory scheduler, root, state, worker,
  idempotency, and physical-input authority.
- Browser Use owns browser sessions, processes, tabs, CDP targets, and browser
  lifecycle. Computer Interaction only delegates through an existing authorized
  session and exact target.
- Terminal Use remains outside Computer Interaction credentials and transactions.
- Semantic and visual observations always have distinct state IDs. The service
  never creates a fused observation.
- Semantic actions use only advertised provider-native operations and never
  synthesize pointer coordinates or system keyboard input.
- Visual actions use recorded transforms and real system input and never infer
  semantic elements from pixels.
- The reconciler never silently changes lane, target, or execution path.
- Every Computer Interaction system pointer and keyboard path on one desktop
  uses the same physical-input lock.
- The existing and new desktop-control executables do not control the same
  interactive desktop concurrently because their locks are process-local.
- `computer_controller/`, `computer_controller`, and its opt-in
  startup path do not modify the source, routes, packaging, or default startup
  of any existing service.
- The real system cursor remains included in screenshots by default; no
  synthetic agent cursor exists.
- A mutation whose effect is uncertain is never automatically replayed.
- Successors remain in the base lane; an explicit other-lane expectation
  creates a separate evidence state rather than changing the successor lane.
- Dispatch, verification, cleanup, and successor facts remain separate.

<a id="global-limits-and-configuration"></a>
## 3. Global limits and configuration

The following defaults are normative. Configurable values MUST be reported by
the relevant capability endpoint and validated before readiness.

| Setting | Default | Valid range / rule |
|---|---:|---|
| `COMPUTER_INTERACTION_PORT` | 8003 | integer 1–65535; startup only |
| `PUBLIC_JSON_REQUEST_MAX_BYTES` | 16 MiB | 1 MiB–128 MiB; must accommodate configured clipboard base64 overhead |
| `AX_WORKER_COUNT` | 8 | integer 1–32; startup only |
| Semantic state TTL | 30,000 ms | configured positive duration |
| Semantic states per root | 8 | hard default safety limit |
| Semantic states globally | 128 | hard default safety limit |
| Semantic normalized bytes | 64 MiB | includes reference tables and cache bookkeeping |
| Semantic nodes per state | 5,000 | request default 1,000 |
| Semantic depth | 100 | request default 25 |
| Progressive page nodes | 200 | operation-specific defaults may be lower |
| Visual state TTL | 30,000 ms | independently configurable positive duration |
| Visual states globally | 64 | independently configurable positive count |
| Visual encoded bytes | 256 MiB | includes encoded images and store bookkeeping |
| Inline image bytes | 4 MiB | larger payloads use `ArtifactPayload` |
| Derived visual width/height | 8,192 px | each dimension; base capture may be larger |
| Action transaction deadline | 30,000 ms | 100–120,000 ms |
| Actions per transaction | — | 1–20 |
| Explicit expectation timeout | 10,000 ms | 100 ms to remaining transaction deadline |
| Verification confidence threshold | 0.7 | configuration in `[0,1]`; caller cannot override |
| Typed text | — | 0–65,536 Unicode scalars |
| Query text | — | 1–1,024 Unicode scalars |
| Browser JavaScript source | — | 1–262,144 UTF-8 bytes |
| Browser JavaScript result | 1 MiB | caller may request 1 KiB–1 MiB |
| Clipboard decoded content | 8 MiB | configurable 1 KiB–64 MiB |
| Idempotency serialized result | 64 MiB | must retain the complete bounded mutation response |
| Root registry entries | 10,000 | configured positive count |
| Retired root metadata TTL | 300,000 ms | transient roots retire immediately; cached states retain independent TTL |
| Native looks globally | 128 | coordinator live ownership count; worker-table sum may not exceed it |
| Native-look TTL | 30,000 ms | never extends observation actionability |
| Idempotency TTL | 600,000 ms | resets only by a new service instance, never by duplicate access |
| Idempotency records | 10,000 | globally bounded, expired records removed first |
| Scheduler pending globally | 1,024 | includes queued live operations, not cached reads |
| Scheduler pending per owner | 64 | owner is principal plus optional `run_id` |
| Scheduler pending per resource | 128 | bounded FIFO within fairness policy |
| AX pending per worker | 32 | one in flight plus bounded queue |
| AX supervisor pending globally | 256 | expired requests removed before dispatch |
| Verifier jobs | 128 | transaction-owned; no detached jobs |
| Capture/encoding queue | 32 | bounded independently from AX work |
| Recording/media queue | 32 | writer subprocess limits remain separately configurable |
| AX heartbeat interval | 1,000 ms | three missed heartbeats mark a non-busy worker unhealthy |
| AX hard-deadline transport grace | 250 ms | after native deadline, before forced replacement |
| Durable-root reconciliation grace | 2,000 ms | transient roots retire immediately |
| Authorized semantic epoch gap | 1 | operation-specific value may be lower, never higher than 10 |
| Semantic stabilization threshold | 0.85 | configurable `[0.5,1]` |
| Semantic stabilization uniqueness margin | 0.10 | configurable `[0,0.5]` |
| Visual geometry tolerance | 2 desktop pixels | configurable integer 0–32 |
| Cursor token | — | 1–4,096 ASCII characters |

Visual state TTL, count, encoded-byte, inline-image, and derived-image limits
are independent configuration. `/screenshot/capabilities` MUST report them.

The implementation exposes one strict `RuntimeConfig` populated from matching
uppercase environment variables:

```text
RuntimeConfig:
  computer_interaction_port: int[1..65535] = 8003
  public_json_request_max_bytes: int[1048576..134217728] = 16777216
  ax_worker_count: int[1..32] = 8
  semantic_state_ttl_ms: int[1..] = 30000
  semantic_states_per_root: int[1..8] = 8
  semantic_states_global: int[1..128] = 128
  semantic_bytes_max: int[1..67108864] = 67108864
  semantic_nodes_max: int[1..5000] = 5000
  semantic_depth_max: int[1..100] = 100
  progressive_page_nodes_max: int[1..200] = 200
  visual_state_ttl_ms: int[1..] = 30000
  visual_states_global: int[1..] = 64
  visual_bytes_max: int[1..] = 268435456
  inline_image_bytes_max: int[1..100663296] = 4194304
  visual_capture_pixels_max: int[1..1000000000000] = 67108864
  derived_visual_dimension_max: int[1..1000000] = 8192
  verification_confidence_threshold: float[0..1] = 0.7
  clipboard_bytes_max: int[1024..67108864] = 8388608
  idempotency_result_bytes_max: int[1..67108864] = 67108864
  root_registry_entries_max: int[1..] = 10000
  retired_root_ttl_ms: int[1..] = 300000
  native_looks_global_max: int[1..128] = 128
  native_look_ttl_ms: int[1..] = 30000
  idempotency_ttl_ms: int[1..] = 600000
  idempotency_records_max: int[1..] = 10000
  scheduler_pending_global_max: int[1..] = 1024
  scheduler_pending_owner_max: int[1..] = 64
  scheduler_pending_resource_max: int[1..] = 128
  scheduler_resource_entries_max: int[1..] = 20000
  ax_pending_per_worker_max: int[1..] = 32
  ax_pending_global_max: int[1..] = 256
  verifier_jobs_max: int[1..] = 128
  capture_queue_max: int[1..] = 32
  media_queue_max: int[1..] = 32
  ax_heartbeat_interval_ms: int[100..10000] = 1000
  ax_heartbeat_misses: int[1..10] = 3
  ax_deadline_transport_grace_ms: int[0..5000] = 250
  durable_root_reconciliation_grace_ms: int[0..60000] = 2000
  authorized_semantic_epoch_gap_max: int[0..10] = 1
  semantic_stabilization_threshold: float[0.5..1] = 0.85
  semantic_stabilization_uniqueness_margin: float[0..0.5] = 0.10
  visual_geometry_tolerance_px: int[0..32] = 2
```

`scheduler_resource_entries_max` must be at least two greater than
`root_registry_entries_max` so the process-scoped desktop and clipboard
bindings cannot consume capacity reserved for roots.

Invalid configuration prevents the affected subsystem from becoming ready; no
value is silently clamped. `AX_WORKER_COUNT` changes only on service restart.

<a id="shared-scalar-contracts"></a>
## 4. Shared scalar contracts

### 4.1 Opaque identifiers

All public IDs use `[A-Za-z0-9_-]`, are 8–128 characters, and include these
diagnostic prefixes:

```text
RequestId       = String matching ^req_[A-Za-z0-9_-]{4,124}$
ServiceId       = String matching ^svc_[A-Za-z0-9_-]{4,124}$
RootId          = String matching ^root_[A-Za-z0-9_-]{4,123}$
StateId         = String matching ^state_[A-Za-z0-9_-]{4,122}$
TransactionId   = String matching ^txn_[A-Za-z0-9_-]{4,124}$
RecordingId     = String matching ^rec_[A-Za-z0-9_-]{4,124}$
ApplicationId   = String matching ^app_[A-Za-z0-9_-]{4,124}$
ArtifactId      = String matching ^artifact_[A-Za-z0-9_-]{4,119}$
BrowserSessionId = String[1..256]
BrowserTargetId  = String[1..256]
RunId             = String[1..128]
IdempotencyKey    = String[1..128]
ElementRef        = String matching ^@e[1-9][0-9]*$
LookId            = String[1..128]     # internal only
```

Prefixes provide diagnostics only. Authorization comes from authenticated
ownership and integrity checks.

Root, state, cursor, continuation, and node-reference ownership MUST be backed
by server-side records and authenticated token contents using the service's
HMAC key. Verification is constant-time. Keys are scoped to the service
instance; restart invalidates earlier in-memory identities. `principal_hash`
is a keyed diagnostic digest, not a raw principal identifier.

### 4.2 Core enums

```text
Lane = Enum("semantic", "visual")

RootKind = Enum(
  "desktop", "display", "application", "window", "menu",
  "sheet", "popover", "dialog", "browser_page"
)

CoordinateSpace = Enum("capture_px", "model_px", "desktop_px", "display_px")
MouseButton = Enum("left", "right", "middle")
RegionAnchor = Enum(
  "center", "top_left", "top", "top_right", "left", "right",
  "bottom_left", "bottom", "bottom_right"
)
LeaseMode = Enum("read", "write")
```

Provider names are capability values rather than one global enum. Standard
values are `macos_ax`, `windows_uia`, `linux_atspi`, and `browser_dom`.

### 4.3 Time and deadline

```text
Timestamp = RFC3339 UTC string

Deadline:
  deadline_ms: int[100..120000]
```

At admission, `deadline_ms` is converted exactly once to an absolute monotonic
deadline. Internal messages use `absolute_deadline_monotonic_ns: int[1..]`.
Queueing, native execution, verification, successor creation, and response
assembly share the same deadline.

### 4.4 Geometry

All geometry numbers are finite. Width and height are positive unless a
capability response is reporting an unavailable geometry error.

```text
Point:
  x: float[-1000000000..1000000000]
  y: float[-1000000000..1000000000]

IntPoint:
  x: int[-1000000000..1000000000]
  y: int[-1000000000..1000000000]

Size:
  width: int[1..1000000]
  height: int[1..1000000]

Rect:
  x: float[-1000000000..1000000000]
  y: float[-1000000000..1000000000]
  width: float(0..1000000000]
  height: float(0..1000000000]

IntRect:
  x: int[-1000000000..1000000000]
  y: int[-1000000000..1000000000]
  width: int[1..1000000]
  height: int[1..1000000]

AffineTransform:
  a: float
  b: float
  c: float
  d: float
  tx: float
  ty: float
```

`AffineTransform` maps `[x,y,1]` using the standard 2D affine matrix. A
non-invertible required transform is a capture error. Intermediate mapping
uses double precision and rounds once at final native dispatch according to
the adapter's declared `rounding_rule`.

### 4.5 Safe generic JSON

Generic JSON fields are permitted only where provider-specific bounded data is
required.

```text
JsonSafeScalar = null | bool | int | finite float | String[0..65536]
JsonSafeValue = JsonSafeScalar | List<JsonSafeValue>[0..1000] | JsonSafeObject
JsonSafeObject = Map<String[1..128],JsonSafeValue> with at most 1000 keys
JsonSafeScalarOrContainer = JsonSafeValue
```

The recursively encoded value is limited to 1 MiB and depth 20 unless a
stricter surrounding limit applies. Generic JSON MUST NOT be used to bypass a
defined union or carry sensitive values into telemetry.

### 4.6 Principal and authorization

```text
AuthContext:                          # internal only; never serialized publicly
  principal_id: String[1..256]
  principal_hash: String[16..128]
  scopes: List<String>[1..64]
  sandbox_id?: String[1..256]
  token_fingerprint: String[16..128]
```

The raw bearer token MUST NOT be retained or forwarded. Required scopes are:

```text
computer.observe.visual
computer.observe.semantic
computer.act.semantic
computer.act.visual
computer.apps.manage
computer.clipboard.read
computer.clipboard.write
computer.record
computer.debug
computer.browser.javascript
```

<a id="universal-http-envelopes"></a>
## 5. Universal HTTP envelopes

All endpoints require `Authorization: Bearer <token>` under the existing
sandbox authentication policy. Tokens never appear in URLs or JSON bodies.
JSON requests use `Content-Type: application/json`; JSON responses use
`application/json; charset=utf-8`. The service generates `request_id` at
admission and also returns it as `X-Request-Id`. Caller-supplied correlation
headers never replace the service request ID.

### 5.1 Warning

```text
WarningObject:
  code: String[1..64]
  message: String[1..1024]
  details?: Map<String, JsonSafeScalarOrContainer>
```

Warnings are structured and must not contain raw screenshots, accessibility
text, typed text, clipboard content, JavaScript, bearer values, or native
handles.

### 5.2 Success

```text
SuccessEnvelope<T>:
  ok: Literal(true)
  request_id: RequestId
  data: T
  warnings: List<WarningObject>[0..100]
```

`GET /artifacts/{artifact_id}` and successful recording downloads return
binary bodies with the headers defined by their endpoint contracts. Their
errors still use `ErrorEnvelope`.

### 5.3 Error

```text
ErrorCode = closed string enum containing exactly the code column in section 5.4

ErrorObject:
  code: ErrorCode
  message: String[1..2048]
  retryable: bool
  details: closed object selected by `code` from section 5.4

ErrorEnvelope:
  ok: Literal(false)
  request_id: RequestId
  error: ErrorObject
```

Each details object contains exactly the bounded fields named by its error
catalog row. Fields qualified by "when known" or "when authorized" are
omitted when unavailable; undeclared fields are rejected. The message and
details are safe for model display. Authentication failures MAY use a newly
generated request ID but MUST NOT reveal token validity detail.

OpenAPI publishes `ErrorObject` as one closed `oneOf` branch per `ErrorCode`.
Each branch fixes `code`, selects exactly that code's detail object, and fixes
`retryable` except for catalog entries whose retryability is conditional.

### 5.4 Error catalog

The HTTP status and default retryability are normative. An action-level error
inside a successfully formed transaction remains HTTP 200.

| Code | HTTP | Retryable | Required safe details |
|---|---:|---:|---|
| `invalid_request` | 400 | no | `reason` |
| `invalid_target` | 400 | no | `target_kind`, `reason` |
| `continuation_mismatch` | 400 | no | `changed_fields` |
| `mixed_expectation_placement` | 400 | no | none |
| `authentication_required` | 401 | no | none |
| `invalid_bearer` | 401 | no | none |
| `scope_required` | 403 | no | `required_scope` |
| `policy_refused` | 403 | no | `policy_category` |
| `protected_target` | 403 | no | `target_class` |
| `root_not_found` | 404 | conditional | `root_id` |
| `state_not_found` | 404 | no | `state_id` |
| `browser_target_not_found` | 404 | conditional | redacted session/target IDs |
| `recording_not_found` | 404 | no | `recording_id` |
| `artifact_not_found` | 404 | no | `artifact_id` |
| `state_stale` | 409 | no | `resource_key`, `state_epoch`, `current_epoch` |
| `target_ambiguous` | 409 | no | `candidate_count`, `reason` |
| `idempotency_conflict` | 409 | no | `route`, `stored_request_hash`, `new_request_hash` as truncated digests |
| `resource_conflict` | 409 | conditional | `resource_keys` |
| `visual_target_stale` | 409 | no | `reason` |
| `visual_target_occluded` | 409 | no | `root_id`, redacted occluder class |
| `visual_geometry_changed` | 409 | no | captured/current bounds |
| `visual_focus_precondition_failed` | 409 | no | intended and current root IDs when authorized |
| `target_gone` | 410 | no | `root_id`, `ref` |
| `state_expired` | 410 | no | `state_id`, `expired_at` when known |
| `native_look_stale` | 410 | no | `owner_slot_id`, expected/current generation |
| `wrong_service_instance` | 410 | no | expected/current service IDs |
| `root_gone` | 410 | conditional | `root_id`, `root_generation` |
| `browser_target_replaced` | 410 | no | target generation values |
| `validation_error` | 422 | no | bounded `fields` list |
| `state_too_large` | 422 | no | estimated bytes and configured ceiling |
| `unsupported_capability` | 422 | no | `capability`, `provider` |
| `rate_limited` | 429 | yes | `retry_after_ms` |
| `resource_queue_full` | 429 | yes | resource classes, `retry_after_ms` |
| `worker_busy` | 429 | yes | provider, queue category |
| `resource_busy` | 429 | yes | resource classes |
| `desktop_unavailable` | 503 | yes | backend category |
| `worker_unavailable` | 503 | yes | provider, ready/configured counts |
| `capture_unavailable` | 503 | yes | backend category |
| `browser_adapter_unavailable` | 503 | yes | category |
| `recording_unavailable` | 503 | conditional | category |
| `deadline_exceeded` | 504 | conditional | elapsed and deadline milliseconds |
| `worker_timeout` | 504 | conditional | slot, generation, native-call-started state |
| `verification_timeout` | 504 | no | effective timeout when no transaction result can be formed |
| `internal_error` | 500 | conditional | redacted category and correlation ID |
| `request_too_large` | 413 | no | configured maximum bytes |
| `unsupported_media_type` | 415 | no | received and accepted media types |
| `worker_restarted` | 503 | conditional | slot and old/new generation |

`retryable=true` never authorizes automatic replay of a mutation whose native
dispatch may have begun.

Before converting an unexpected reconciler fault to `internal_error`, the
service emits an error-level record keyed by the request correlation ID and
exception category. Its bounded redacted traceback contains file basenames,
line numbers, and function names only; exception messages, source lines,
locals, request payloads, and absolute paths are forbidden.

<a id="service-health-capabilities-and-diagnostics"></a>
## 6. Service health, capabilities, and diagnostics

### 6.1 Shared component health

```text
ComponentStatus = Enum("ready", "degraded", "unavailable", "disabled")

HealthComponent:
  name: String[1..64]
  status: ComponentStatus
  code?: String[1..64]
  message?: String[1..512]
  checked_at: Timestamp
```

### 6.2 Liveness

`GET /health/live` requires successful HTTP admission but no action scope.

```text
LiveData:
  status: Literal("live")
  service_instance_id: ServiceId
  started_at: Timestamp
  process_uptime_ms: int[0..]

response = SuccessEnvelope<LiveData>
```

This endpoint proves only that the web process responds.

### 6.3 Readiness

`GET /health/ready` returns HTTP 200 when `ready=true`, otherwise HTTP 503.

```text
ReadyData:
  ready: bool
  service_instance_id: ServiceId
  checked_at: Timestamp
  components: List<HealthComponent>[1..64]
  cleanup_unknown: bool

response = SuccessEnvelope<ReadyData> | ErrorEnvelope
```

Components MUST cover desktop addressing, screenshot geometry, at least one
configured input backend, AX supervisor/probe when enabled, and recording
storage when enabled.

### 6.4 Worker slot capability

```text
WorkerSlotStatus:
  slot_id: int[0..31]
  process_id?: int[1..]
  worker_generation: int[1..]
  provider: String[1..64]
  ready: bool
  state: Enum("starting", "ready", "busy", "unhealthy", "restarting", "stopped")
  queue_depth: int[0..]
  in_flight_request_id?: RequestId
  last_heartbeat_at?: Timestamp
  last_completed_at?: Timestamp
  restart_count: int[0..]
```

### 6.5 Accessibility capabilities

`GET /accessibility/capabilities` requires
`computer.observe.semantic`.

```text
AccessibilityCapabilitiesData:
  platform: String[1..64]
  providers: List<String>[0..32]
  semantic_observe: bool
  semantic_actions: List<SemanticActionName>[0..64]
  max_retained_nodes: int[1..5000]
  max_depth: int[1..100]
  max_progressive_page_nodes: int[1..200]
  semantic_state_ttl_ms: int[1..]
  semantic_state_byte_limit: int[1..]
  configured_worker_count: int[1..32]
  live_worker_count: int[0..32]
  ready_worker_count: int[0..32]
  worker_slots: List<WorkerSlotStatus>[1..32]
  osworld_xml_supported: bool
  protected_field_policy: Enum("redact", "omit", "deny")
```

### 6.6 Visual capabilities

`GET /screenshot/capabilities` requires `computer.observe.visual`.

```text
VisualCapabilitiesData:
  capture_backends: List<String>[0..16]
  input_pointer_backends: List<String>[0..16]
  input_keyboard_backends: List<String>[0..16]
  supported_capture_roots: List<RootKind>[0..9]
  system_cursor_included_by_default: Literal(true)
  visual_state_ttl_ms: int[1..]
  max_visual_states: int[1..]
  max_visual_bytes: int[1..]
  max_inline_image_bytes: int[1..]
  max_derived_width: int[1..1000000]
  max_derived_height: int[1..1000000]
  supported_image_media_types: List<String>[1..16]
  coordinate_spaces: List<CoordinateSpace>[1..4]
  rounding_rule: Enum("nearest_half_away_from_zero", "floor", "ceil")
```

### 6.7 Debug input configuration

`GET /debug/inputConfig` requires `computer.debug` and emits no input.

```text
InputConfigData:
  pointer_backend?: String[1..64]
  keyboard_backend?: String[1..64]
  backend_selection_order: List<String>[0..32]
  virtual_screen: IntRect
  dpi_awareness?: String[1..64]
  session_type?: Enum("x11", "wayland", "windows_interactive", "macos_aqua", "unknown")
  physical_input_lock:
    locked: bool
    queue_depth: int[0..]
    owner_present: bool
  confidence_verification_threshold: float[0..1]
  held_input_owner_count: int[0..]
  held_key_count: int[0..]
  held_button_count: int[0..]
```

### 6.8 Valid keys

`GET /debug/validKeys` requires `computer.debug`.

```text
KeyDescriptor:
  canonical: String[1..64]
  aliases: List<String>[0..32]
  modifier: bool
  platforms: List<String>[1..8]

ValidKeysData:
  keys: List<KeyDescriptor>[1..2048]
```

### 6.9 Accessibility diagnostics

`GET /accessibility/diagnostics` requires `computer.debug`.

```text
AccessibilityDiagnosticsData:
  configured_worker_count: int[1..32]
  selection_mode: Literal("resource_affinity_then_least_load")
  slots: List<WorkerSlotStatus>[1..32]
  global_pending_queue_depth: int[0..]
  oldest_queued_age_ms: int[0..]
  timeout_count: int[0..]
  restart_count: int[0..]
  crash_count: int[0..]
  semantic_state_count: int[0..128]
  semantic_state_bytes: int[0..]
  native_look_count_by_slot: Map<String,int[0..]>
  cache_hits: Map<String,int[0..]>
  cache_misses: Map<String,int[0..]>
  root_generation_changes: int[0..]
  invalidation_counts: Map<String,int[0..]>
```

Diagnostics MUST NOT contain raw UI text, native handles, raw principal IDs,
or another caller's target details.

<a id="root-discovery-and-lifecycle-contracts"></a>
## 7. Root discovery and lifecycle contracts

### 7.1 Root descriptor

```text
RootCapability = Enum(
  "semantic_observe", "semantic_action", "visual_observe", "visual_action",
  "activate", "minimize", "restore", "close", "move", "resize"
)

RootDescriptor:
  root_id: RootId
  root_generation: int[1..]
  kind: RootKind
  provider: String[1..64]
  title?: String[0..4096]
  app_name?: String[0..1024]
  application_id?: ApplicationId
  bundle_id?: String[1..1024]
  pid?: int[1..]
  bounds?: Rect
  active: bool
  focused: bool
  transient: bool
  parent_root_id?: RootId
  capabilities: List<RootCapability>[0..32]
  discovered_at: Timestamp
  last_seen_at: Timestamp
  rank_reason?: String[1..256]
  browser_session_id?: BrowserSessionId
  target_id?: BrowserTargetId
  browser_target_generation?: int[1..]
```

Browser fields are required exactly when `kind="browser_page"`. A browser
root never exposes cookies, authorization headers, CDP handles, or profile
paths. PID is never sufficient root identity.

### 7.2 Root discovery

`GET /accessibility/windows` and `GET /accessibility/roots` require
`computer.observe.semantic` or `computer.observe.visual`. A caller with only
one scope sees only roots observable through that lane.

```text
RootQuery:                              # URL query parameters
  query?: String[1..1024]
  app?: String[1..1024]
  bundle_id?: String[1..1024]
  pid?: int[1..]
  kind?: RootKind
  include_transient?: bool = false
  browser_session_id?: BrowserSessionId
  browser_target_id?: BrowserTargetId
  limit?: int[1..500] = 100

RootListData:
  roots: List<RootDescriptor>[0..500]
  truncated: bool
```

When both browser identifiers are supplied, both are required and must resolve
to the same authorized Browser Use target. Ranking order and reconciliation
follow `services-design.md`; `rank_reason` is returned for non-exact selection.

### 7.3 Application descriptor

```text
ApplicationDescriptor:
  application_id: ApplicationId
  pid: int[1..]
  display_name: String[1..1024]
  bundle_id?: String[1..1024]
  executable_name?: String[1..1024]
  active: bool
  lifecycle_capabilities: List<Enum("activate", "terminate", "force_terminate")>[0..3]
  root_ids: List<RootId>[0..500]

ApplicationListData:
  applications: List<ApplicationDescriptor>[0..10000]
```

`GET /accessibility/applications` requires `computer.apps.manage` and does not
activate applications.

### 7.4 Launch

`POST /accessibility/applications/launch` requires `computer.apps.manage`.

```text
ApplicationLaunchRequest:
  bundle_id?: String[1..1024]
  executable?: String[1..4096]
  arguments?: List<String[0..4096]>[0..256] = []
  activate?: bool = false
  deadline_ms?: int[100..120000] = 10000
```

Exactly one of `bundle_id` or `executable` is required. Executable paths are
subject to sandbox policy and cannot invoke a shell.

```text
ApplicationLaunchData:
  application_id?: ApplicationId
  process_created: bool
  pid?: int[1..]
  root_ids: List<RootId>[0..500]
  activation_requested: bool
  activation_dispatched: bool
  activation_observed: bool
  dispatch_status: DispatchStatus
  resource_epochs: List<ResourceEpochTransition>[1..32]
```

### 7.5 Termination

`POST /accessibility/applications/{application_id}/terminate` requires
`computer.apps.manage`. Force termination additionally requires policy
authorization.

```text
ApplicationTerminateRequest:
  force?: bool = false
  deadline_ms?: int[100..120000] = 10000

ApplicationTerminateData:
  application_id: ApplicationId
  termination_dispatched: bool
  process_exit_observed: bool
  exit_code?: int[-2147483648..2147483647]
  dispatch_status: DispatchStatus
  resource_epochs: List<ResourceEpochTransition>[1..32]
```

### 7.6 Window state

`POST /accessibility/windows/{root_id}/state` requires
`computer.apps.manage`.

```text
WindowOperation = Enum(
  "activate", "minimize", "restore", "close", "move", "resize"
)

WindowStateRequest:
  operation: WindowOperation
  x?: float
  y?: float
  width?: float(0..1000000]
  height?: float(0..1000000]
  may_change_focus?: bool = false
  deadline_ms?: int[100..120000] = 10000
```

Validation by operation:

- `move` requires `x` and `y` only;
- `resize` requires `width` and `height` only;
- other operations reject geometry;
- `activate` requires `may_change_focus=true`;
- no operation implicitly activates unless `operation="activate"`.

```text
WindowStateData:
  root_id: RootId
  operation: WindowOperation
  dispatch_status: DispatchStatus
  observed: bool
  current_bounds?: Rect
  active?: bool
  minimized?: bool
  closed?: bool
  resource_epochs: List<ResourceEpochTransition>[1..32]
```

<a id="observation-and-saved-state-contracts"></a>
## 8. Observation and saved-state contracts

These schemas implement the behavioral rules in
[observation state and retention](./services-design.md#observation-state-and-retention)
and the ownership model in
[identity and state](./services-architecture.md#identity-and-state-model).

### 8.1 Common state header

```text
StateHeader:
  state_id: StateId
  lane: Lane
  root_id: RootId
  root_generation: int[1..]
  resource_key: String[1..512]
  resource_epoch: int[0..]
  created_at: Timestamp
  expires_at: Timestamp
  service_instance_id: ServiceId
```

`expires_at` is an upper bound, not a lease. Memory pressure may evict a state
earlier. Public states are immutable after registration.

### 8.2 Semantic node

```text
SemanticRole = String[1..128]
SemanticStateName = String[1..128]
SemanticActionName = Enum(
  "press", "focus", "set_value", "set_text", "increment", "decrement",
  "select", "expand", "collapse", "invoke", "scroll_up", "scroll_down",
  "scroll_left", "scroll_right", "show_menu"
)

ProtectedFieldState = Enum("present", "redacted", "not_collected", "not_supported")

SemanticField<T>:
  status: ProtectedFieldState
  value?: T
  truncated?: bool
  original_length?: int[0..]
```

`value` is present only when `status="present"`.

```text
SemanticNode:
  ref: ElementRef
  parent_ref?: ElementRef
  depth: int[0..100]
  role: SemanticRole
  name: SemanticField<String[0..4096]>
  description: SemanticField<String[0..65536]>
  value: SemanticField<JsonSafeScalar>
  text: SemanticField<String[0..65536]>
  states: List<SemanticStateName>[0..256]
  actions: List<SemanticActionName>[0..64]
  bounds?: Rect
  child_count: int[0..]
  returned_child_refs: List<ElementRef>[0..200]
  has_retained_children: bool
  selected?: bool
  focused?: bool
  enabled?: bool
  visible?: bool
  protected: bool
```

The public node contains no raw native object, pointer, provider handle, DOM
node handle, cookie, or secret value.

### 8.3 Semantic state

```text
SemanticView = Enum("actionable", "tree", "osworld_xml")

SemanticCounts:
  retained_nodes: int[0..5000]
  returned_nodes: int[0..5000]
  filtered_nodes: int[0..5000]
  truncated_nodes: int[0..]

SemanticTruncation:
  truncated: bool
  reason?: Enum("node_limit", "depth_limit", "deadline", "field_limit")
  frontier_refs: List<ElementRef>[0..200]

SemanticStateSummary:
  header: StateHeader                         # lane must be semantic
  view: SemanticView
  outline: List<SemanticNode>[0..5000]
  counts: SemanticCounts
  truncation: SemanticTruncation
  retained: Literal(true)
  osworld_xml?: ImageOrArtifactPayload        # media_type must be application/xml
  predecessor_state_id?: StateId

SemanticExportNode:
  node_index: int[0..4999]
  parent_index?: int[0..4999]
  depth: int[0..100]
  role: SemanticRole
  name: SemanticField<String[0..4096]>
  description: SemanticField<String[0..65536]>
  value: SemanticField<JsonSafeScalar>
  text: SemanticField<String[0..65536]>
  states: List<SemanticStateName>[0..256]
  actions: List<SemanticActionName>[0..64]
  bounds?: Rect
  child_count: int[0..]
  returned_child_indices: List<int[0..4999]>[0..200]
  protected: bool

SemanticExportSummary:
  observation_id: StateId
  lane: Literal("semantic")
  root_id: RootId
  root_generation: int[1..]
  created_at: Timestamp
  view: SemanticView
  outline: List<SemanticExportNode>[0..5000]
  counts: SemanticCounts
  truncation: SemanticTruncation
  retained: Literal(false)
  osworld_xml?: ImageOrArtifactPayload
```

`truncated_nodes` counts retained frontier nodes where traversal stopped; it
does not estimate descendants that the provider never visited. A non-retained
export reports the same count but leaves `frontier_refs` empty because it has no
state-scoped references.

When `retained=false`, `SemanticExportSummary` is returned. It contains no
`state_id` usable by later reads/actions and no `ElementRef`. `observation_id`
is correlation only and is not accepted by state-bound endpoints.

### 8.4 Semantic observation request

`POST /accessibility/snapshot` requires `computer.observe.semantic`.

```text
SemanticScope = oneof
  ActiveWindowScope:
    type: Literal("active_window")
  RootScope:
    type: Literal("root")
    root_id: RootId
  DesktopScope:
    type: Literal("desktop")

SemanticObserveRequest:
  scope: SemanticScope
  view?: SemanticView = "actionable"
  query?: String[1..1024]
  roles?: List<SemanticRole>[0..128] = []
  states?: List<SemanticStateName>[0..128] = []
  retain?: bool = true
  max_nodes?: int[1..5000] = 1000
  max_depth?: int[1..100] = 25
  name_limit?: int[0..4096] = 512
  description_limit?: int[0..65536] = 2048
  value_limit?: int[0..65536] = 2048
  context_name_limit?: int[0..4096] = 256
  deadline_ms?: int[100..30000] = 10000

SemanticObserveData = oneof
  RetainedSemanticObserveData:
    retained: Literal(true)
    state: SemanticStateSummary
  ExportSemanticObserveData:
    retained: Literal(false)
    export: SemanticExportSummary
```

### 8.5 Image and visual geometry

```text
InlinePayload:
  disposition: Literal("inline")
  media_type: Enum("image/png", "image/jpeg", "application/xml")
  base64: canonical standard Base64 String[1..134217728]
  decoded_bytes: int[1..100663296]
  sha256: String matching ^[a-f0-9]{64}$

ArtifactPayload:
  disposition: Literal("artifact")
  artifact_id: ArtifactId
  kind: Enum("screenshot", "zoom", "node_crop", "osworld_xml", "recording", "other")
  media_type: String[1..128]
  decoded_bytes: int[1..]
  sha256: String matching ^[a-f0-9]{64}$
  expires_at: Timestamp

ImageOrArtifactPayload = oneof InlinePayload | ArtifactPayload

VisualGeometry:
  image_width_px: int[1..1000000]
  image_height_px: int[1..1000000]
  capture_origin_desktop_px: IntPoint
  capture_bounds_desktop_px: IntRect
  display_scale: float(0..1000]
  model_image_width_px?: int[1..1000000]
  model_image_height_px?: int[1..1000000]
  model_to_capture_transform?: AffineTransform
  capture_to_desktop_transform: AffineTransform
  display_id?: String[1..256]
  rounding_rule: Enum("nearest_half_away_from_zero", "floor", "ceil")

CursorMetadata:
  system_cursor_included: bool
  cursor_position_desktop_px?: IntPoint
  composition_confirmed: bool
```

Inline payload validation strictly decodes the Base64 value and requires both
`decoded_bytes` and `sha256` to match the decoded bytes. Runtime media limits
may be lower than these absolute model-safety ceilings.

### 8.6 Visual state

```text
VisualStateSummary:
  header: StateHeader                         # lane must be visual
  image: ImageOrArtifactPayload
  geometry: VisualGeometry
  capture_backend: String[1..64]
  cursor: CursorMetadata
  base_state_id?: StateId
  base_region_capture_px?: IntRect
  derived_to_base_transform?: AffineTransform
  predecessor_state_id?: StateId
```

### 8.7 Visual capture

`GET /screenshot/` requires `computer.observe.visual`.

```text
VisualCaptureQuery:                          # URL query parameters
  root_id?: RootId
  display_id?: String[1..256]
  media_type?: Enum("image/png", "image/jpeg") = "image/png"
  model_width?: int[1..1000000]
  deadline_ms?: int[100..30000] = 10000

VisualCaptureData:
  state: VisualStateSummary
```

`root_id` and `display_id` are mutually exclusive. Omission captures the
aggregate desktop. The real system cursor is included by default; there is no
request field for a synthetic or agent cursor.

### 8.8 Screen geometry

`GET /screenshot/screen` requires `computer.observe.visual`.

```text
DisplayGeometry:
  display_id: String[1..256]
  bounds_desktop_px: IntRect
  scale: float(0..1000]
  primary: bool

ScreenGeometryData:
  virtual_screen_bounds_desktop_px: IntRect
  displays: List<DisplayGeometry>[1..64]
  coordinate_unit: Literal("desktop_px")
```

### 8.9 Zoom

`POST /screenshot/zoom` requires `computer.observe.visual`.

```text
CoordinateRect:
  space: CoordinateSpace
  x: float
  y: float
  width: float(0..1000000000]
  height: float(0..1000000000]

ZoomRequest:
  state_id: StateId
  region: CoordinateRect
  output_width: int[1..1000000]
  allow_clip?: bool = false
  media_type?: Enum("image/png", "image/jpeg") = "image/png"

ZoomData:
  state: VisualStateSummary
```

The base must be visual. `model_px` is valid only when the base records a model
transform. `display_px` is valid only for an unambiguous display root.

### 8.10 Semantic-node crop

`POST /screenshot/node-crop` requires both observation scopes.

```text
NodeCropRequest:
  semantic_state_id: StateId
  ref: ElementRef
  visual_state_id: StateId
  padding_px?: int[0..4096] = 0
  output_width?: int[1..1000000]
  allow_clip?: bool = false
  media_type?: Enum("image/png", "image/jpeg") = "image/png"

NodeCropData:
  state: VisualStateSummary
  semantic_state_id: StateId
  ref: ElementRef
  source_bounds_desktop_px: Rect
```

The states must have the same root identity/generation and compatible
geometry. The result is visual only.

### 8.11 Artifact retrieval

`GET /artifacts/{artifact_id}` returns the exact artifact bytes with its stored
media type, `Content-Length`, strong `ETag`, `X-Request-Id`, and
`Cache-Control: private, no-store`. It requires the artifact's original
principal and `required_scope`. It supports no path, filename, or arbitrary
range supplied by the caller. Optional standard HTTP `Range` is allowed only
when the artifact backend implements bounded single-range reads safely.

Errors use `ErrorEnvelope`. Successful binary responses do not use the JSON
success envelope.

<a id="progressive-semantic-read-contracts"></a>
## 9. Progressive semantic read contracts

### 9.1 Cursor

```text
PageCursor = ASCII String[1..4096]

PageInfo:
  next_cursor?: PageCursor
  complete: bool
```

Cursors are authenticated and bind all non-pagination request semantics. They
are not bearer capabilities and cannot cross principals or service instances.

### 9.2 Search

`POST /accessibility/search` requires `computer.observe.semantic`.

```text
SemanticSearchRequest:
  state_id: StateId
  query: String[1..1024]
  roles?: List<SemanticRole>[0..128] = []
  states?: List<SemanticStateName>[0..128] = []
  limit?: int[1..200] = 20
  cursor?: PageCursor

SemanticSearchMatch:
  node: SemanticNode
  matched_fields: List<Enum("name", "description", "value", "text", "role")>[1..5]
  ancestor_refs: List<ElementRef>[0..100]
  rank: int[1..]
  rank_reason: String[1..256]

SemanticSearchData:
  state_id: StateId
  matches: List<SemanticSearchMatch>[0..200]
  page: PageInfo
```

Search reads only retained normalized state and consumes no AX worker.

### 9.3 Expand

`POST /accessibility/expand` requires `computer.observe.semantic`.

```text
SemanticExpandRequest:
  state_id: StateId
  ref: ElementRef
  depth?: int[1..100] = 1
  max_nodes?: int[1..200] = 100
  cursor?: PageCursor
  refresh?: bool = false

SemanticExpandData:
  base_state_id: StateId
  result_state_id: StateId
  root_ref: ElementRef
  nodes: List<SemanticNode>[0..200]
  page: PageInfo
  refreshed: bool
```

With `refresh=false`, `result_state_id == base_state_id`. With `refresh=true`,
a new semantic state is created and the base is never modified.

### 9.4 Inspect

`POST /accessibility/inspect` requires `computer.observe.semantic`.

```text
InspectField = Enum(
  "name", "description", "role", "value", "text", "states", "actions",
  "bounds", "children", "selection", "focus"
)

SemanticInspectRequest:
  state_id: StateId
  ref: ElementRef
  fields: List<InspectField>[1..32]
  refresh?: bool = false

SemanticInspectData:
  base_state_id: StateId
  result_state_id: StateId
  node: SemanticNode
  field_status: Map<String,ProtectedFieldState>
  refreshed: bool
```

### 9.5 Read text

`POST /accessibility/read-text` requires `computer.observe.semantic`.

```text
SemanticReadTextRequest:
  state_id: StateId
  ref: ElementRef
  offset?: int[0..] = 0
  length?: int[1..65536] = 4096
  source?: Enum("snapshot", "live") = "snapshot"

SemanticReadTextData:
  base_state_id: StateId
  result_state_id: StateId
  ref: ElementRef
  text: SemanticField<String[0..65536]>
  offset: int[0..]
  next_offset: int[0..]
  complete: bool
  source: Enum("snapshot", "live")
```

Offsets count Unicode scalar values. `source="live"` requires an actionable
native look and creates a new semantic evidence state.

### 9.6 Wait

`POST /accessibility/wait` requires `computer.observe.semantic`.

```text
SemanticWaitCondition = oneof
  ExistsCondition:
    type: Literal("exists")
    query: String[1..1024]
    role?: SemanticRole
  GoneCondition:
    type: Literal("gone")
    ref?: ElementRef
    query?: String[1..1024]
  StateCondition:
    type: Literal("state")
    ref: ElementRef
    name: SemanticStateName
    equals: bool | String | int | float
  TextCondition:
    type: Literal("text")
    value: String[1..65536]
    match?: Enum("equals", "contains", "prefix", "suffix") = "contains"

SemanticWaitRequest:
  state_id: StateId
  condition: SemanticWaitCondition
  timeout_ms?: int[100..120000] = 10000
  poll_interval_ms?: int[25..10000] = 250

SemanticWaitData:
  base_state_id: StateId
  final_state_id: StateId
  satisfied: bool
  stopped_reason: Enum("satisfied", "timeout", "root_gone", "provider_invalid", "cancelled", "deadline")
  observation_mode: Enum("base", "provider_events", "polling", "hybrid")
  effective_poll_interval_ms?: int[25..10000]
  evidence: List<EvidenceItem>[0..100]
```

`GoneCondition` requires exactly one of `ref` or `query`. An unscoped
`TextCondition` evaluates readable normalized semantic text fields within the
base state's root. It never evaluates protected or redacted values.

The service evaluates the condition against the retained base state before
starting live observation. If it is already satisfied, it returns immediately
with `final_state_id == base_state_id`, `satisfied=true`, and
`stopped_reason="satisfied"` and `observation_mode="base"`. Otherwise the
accepted request pins the base state until the response completes, even when
ordinary retention pressure would have evicted it.

Wait creates or queries immutable semantic successors and never mutates the
base state. It is a read-only operation and never advances a resource epoch.
Every newly captured successor records the epoch current at that observation
boundary. The service keeps the base root identity and generation fixed and
returns `root_gone` or `provider_invalid` rather than silently following a
replacement root or worker generation.

The service prefers provider events where they are reliable and otherwise
uses bounded polling. It does not hold a read lease while idle: each live
observation obtains a short-lived read lease and releases it before waiting
for the next event or polling interval. The service may increase the requested
`poll_interval_ms` under configured capacity policy but never decreases it.
The request deadline and cancellation scope bound every native call, and no
polling task survives the response. `effective_poll_interval_ms` is present
exactly when `observation_mode` is `polling` or `hybrid` and reports the actual
interval after capacity enforcement.

Semantic wait conditions and overlapping semantic verification conditions use
the same predicate foundation and matching rules for text, node existence,
and state values. Agent skills or clients own the policy that selects
conditions, timeouts, retries, fallbacks, and subsequent actions; the endpoint
owns only bounded observation, state production, and evidence. The endpoint
never retries a timed-out workflow, changes evidence lane, or dispatches an
action.

<a id="action-transaction-contracts"></a>
## 10. Action transaction contracts

These schemas implement the behavioral
[action transaction contract](./services-design.md#action-transaction-contract)
within the [common transaction boundary](./services-architecture.md#one-action-transaction-creates-ordered-action-and-batch-boundaries).

### 10.1 Action request

`POST /actions` is the canonical mutation endpoint.

```text
ActionTransactionRequest:
  state_id: StateId
  run_id?: RunId
  idempotency_key?: IdempotencyKey
  deadline_ms?: int[100..120000] = 30000
  actions: List<Action>[1..20]
  expect?: Expectation
```

Every action may contain optional `confidence` and `expect` fields through
`ActionMetadata`:

```text
ActionMetadata:
  confidence?: float[0..1]
  expect?: Expectation
```

The transaction may use per-action expectations or one top-level expectation,
never both. Confidence is action-scoped. Omitted confidence does not trigger
automatic verification. Admission validates the complete transaction before
the first side effect.

### 10.2 Target union

Targets contain exactly one of `ref`, `point`, `region`, `zoom_point`,
`focused`, or `root`. This is a structural discriminator: the wire object adds
no discriminator field beyond its one target key.

```text
SemanticRefTarget:
  ref: ElementRef

CoordinatePoint:
  space: CoordinateSpace
  x: float
  y: float

VisualPointTarget:
  point: CoordinatePoint

CoordinateRegion:
  space: CoordinateSpace
  x: float
  y: float
  width: float(0..1000000000]
  height: float(0..1000000000]
  anchor?: RegionAnchor = "center"

VisualRegionTarget:
  region: CoordinateRegion

ZoomPointTarget:
  zoom_point:
    zoom_state_id: StateId
    x: float
    y: float

FocusedTarget:
  focused: Literal(true)

RootTarget:
  root: Literal(true)

Target = oneof
  SemanticRefTarget | VisualPointTarget | VisualRegionTarget |
  ZoomPointTarget | FocusedTarget | RootTarget

VisualPointerTarget = oneof VisualPointTarget | VisualRegionTarget | ZoomPointTarget
SemanticTarget = oneof SemanticRefTarget | RootTarget
```

The zoom state must descend from the transaction base visual state. A region
resolves to its declared anchor unless the action defines another point.

### 10.3 Click and pointer actions

```text
ClickAction extends ActionMetadata:
  action: Literal("click")
  target: SemanticRefTarget | VisualPointerTarget
  button?: MouseButton = "left"
  count?: int[1..3] = 1
  interval_ms?: int[0..10000] = 100

MovePointerAction extends ActionMetadata:
  action: Literal("move_pointer")
  target: VisualPointerTarget
  duration_ms?: int[0..120000] = 0

MouseDownAction extends ActionMetadata:
  action: Literal("mouse_down")
  target: VisualPointerTarget
  button?: MouseButton = "left"

MouseUpAction extends ActionMetadata:
  action: Literal("mouse_up")
  button?: MouseButton = "left"

DragAction extends ActionMetadata:
  action: Literal("drag")
  from: VisualPointerTarget
  to: VisualPointerTarget
  button?: MouseButton = "left"
  duration_ms?: int[0..120000] = 800
  steps?: int[1..10000] = 20
```

`mouse_up` is valid only after an earlier same-button `mouse_down` in the same
accepted batch. At runtime the current transaction execution owner releases
that button; the action cannot target a button held before the batch began.
Drag resolves both endpoints before mouse-down and holds the desktop
physical-input lock through release cleanup.

Every accepted action batch statically balances each `mouse_down` with a later
same-button `mouse_up`. Pointer movement and scrolling may occur while the
button is held, but click and drag operations cannot reuse that button because
they own their own down/up sequence. The coordinator still tracks actual held
input and attempts cleanup when cancellation, failure, or uncertain native
dispatch stops execution before the planned `mouse_up`.

For semantic `click`, `button="left"` maps only to an advertised normal
press/invoke operation. `button="right"` requires an advertised context-menu
operation. Semantic middle-click is rejected.

### 10.4 Scrolling

```text
ScrollDirection = Enum("up", "down", "left", "right")

ScrollAction extends ActionMetadata:
  action: Literal("scroll")
  target: SemanticRefTarget | VisualPointerTarget
  direction: ScrollDirection
  amount: int[1..10000]

ScrollDeltaAction extends ActionMetadata:
  action: Literal("scroll_delta")
  target: VisualPointerTarget
  delta_x: int[-1000000..1000000]
  delta_y: int[-1000000..1000000]
```

At least one delta must be non-zero. Semantic directional scrolling requires
an advertised provider operation and emits no wheel event. For a semantic
target, `amount` is a count of provider-confirmed semantic scroll steps; it is
not a pixel distance, percentage, wheel-detent count, or platform-independent
physical distance. The provider reports the concrete semantic unit it executed
and the requested and completed step counts. Visual scrolling reports whether
native units are detents, lines, pixels, or another declared adapter unit.

### 10.5 Text and keyboard actions

```text
TypeTextAction extends ActionMetadata:
  action: Literal("type_text")
  target: SemanticRefTarget | FocusedTarget
  text: String[0..65536]
  interval_ms?: int[0..10000] = 0
  replace?: bool = false

KeyPressAction extends ActionMetadata:
  action: Literal("key_press")
  target: FocusedTarget
  key: String[1..64]
  presses?: int[1..1000] = 1
  interval_ms?: int[0..10000] = 0

HotkeyAction extends ActionMetadata:
  action: Literal("hotkey")
  target: FocusedTarget
  keys: List<String[1..64]>[1..32]

HoldKeyAction extends ActionMetadata:
  action: Literal("hold_key")
  target: FocusedTarget
  key: String[1..64]
  duration_ms: int[1..120000]

ClipboardWriteAndPasteAction extends ActionMetadata:
  action: Literal("clipboard_write_and_paste")
  target: FocusedTarget
  content: ClipboardContent
```

Keys must normalize through the exact enabled-platform vocabulary advertised by
`/debug/validKeys`; no implicit single-character vocabulary is added by the
reconciler. Aliases resolve into that vocabulary, and a hotkey containing
duplicate canonical keys is rejected. Visual keyboard actions require the base
visual root to own current focus. `clipboard_write_and_paste` acquires
clipboard and desktop/root resources in deterministic order, uses the
platform-default paste shortcut, and does not restore prior clipboard content.
It requires `computer.clipboard.write` and `computer.act.visual`. Raw typed or
clipboard text never enters ordinary logs, traces, metrics, audits, or
recording action maps.

### 10.6 Semantic actions

```text
PressAction extends ActionMetadata:
  action: Literal("press")
  target: SemanticRefTarget

FocusAction extends ActionMetadata:
  action: Literal("focus")
  target: SemanticRefTarget

SetValueAction extends ActionMetadata:
  action: Literal("set_value")
  target: SemanticRefTarget
  value: JsonSafeScalar

SetTextAction extends ActionMetadata:
  action: Literal("set_text")
  target: SemanticRefTarget
  text: String[0..65536]

IncrementAction extends ActionMetadata:
  action: Literal("increment")
  target: SemanticRefTarget
  amount?: int[1..10000] = 1

DecrementAction extends ActionMetadata:
  action: Literal("decrement")
  target: SemanticRefTarget
  amount?: int[1..10000] = 1

SelectAction extends ActionMetadata:
  action: Literal("select")
  target: SemanticRefTarget

ExpandAction extends ActionMetadata:
  action: Literal("expand")
  target: SemanticRefTarget

CollapseAction extends ActionMetadata:
  action: Literal("collapse")
  target: SemanticRefTarget

InvokeAction extends ActionMetadata:
  action: Literal("invoke")
  target: SemanticRefTarget
```

The exact requested operation must exist in the node's advertised capability
set or a documented safe provider mapping. None of these actions may synthesize
coordinates or system keyboard input.

### 10.7 Browser JavaScript

```text
BrowserJavascriptAction extends ActionMetadata:
  action: Literal("browser_javascript")
  target: RootTarget
  browser_session_id: BrowserSessionId
  target_id: BrowserTargetId
  script: String with UTF-8 length 1..262144 bytes
  await_promise?: bool = true
  result_limit_bytes?: int[1024..1048576] = 1048576
  timeout_ms?: int[100..120000] = 10000
```

This action is valid only for a semantic `browser_page` state whose stored
session and target exactly equal the supplied identifiers. It requires both
`computer.act.semantic`, `computer.browser.javascript`, and Browser Use
authorization. The result is bounded serialized JSON or a typed unsupported
value result. Source and result are sensitive and redacted from telemetry.

### 10.8 No fixed-duration wait action

The canonical action union contains no `wait` or `sleep` action. Fixed delays
belong to agent skills or client orchestration between service requests and do
not establish a UI postcondition. Timing required to implement one native
gesture or key sequence remains private to that adapter operation.

Clients that need UI synchronization call `POST /accessibility/wait`, use its
`final_state_id`, and begin the next action transaction from that state. A
service implementation MUST NOT translate a requested delay into an action or
hold action-transaction leases merely to sleep.

### 10.9 Complete action union

```text
Action = oneof discriminated by action:
  ClickAction | MovePointerAction | MouseDownAction | MouseUpAction |
  DragAction | ScrollAction | ScrollDeltaAction | TypeTextAction |
  KeyPressAction | HotkeyAction | HoldKeyAction | ClipboardWriteAndPasteAction |
  PressAction |
  FocusAction | SetValueAction | SetTextAction | IncrementAction |
  DecrementAction | SelectAction | ExpandAction | CollapseAction |
  InvokeAction | BrowserJavascriptAction
```

### 10.10 Lane/action compatibility

| Action | Semantic state | Visual state |
|---|---:|---:|
| `click` with semantic ref | yes | no |
| `click`, `move_pointer`, `mouse_down`, `drag` with visual target | no | yes |
| `mouse_up` after an earlier same-button `mouse_down` in the batch | no | yes |
| semantic `scroll` | yes | no |
| visual `scroll`, `scroll_delta` | no | yes |
| semantic `type_text`, `set_text`, `set_value` | yes | no |
| focused `type_text`, `key_press`, `hotkey`, `hold_key` | no | yes |
| `clipboard_write_and_paste` | no | yes |
| `press`, `focus`, `increment`, `decrement`, `select`, `expand`, `collapse`, `invoke` | yes | no |
| `browser_javascript` | semantic browser state only | no |

A transaction has one base state and one lane. Any incompatible action or
target rejects the complete transaction before dispatch.

The table describes version-1 lane compatibility, including capabilities
introduced after Phase 1. Phase 1 does not map semantic `type_text` into a
provider command because the Phase 1 semantic worker union has no append-text
operation and `replace=false` cannot be represented safely as `set_text`.
Semantic `type_text` therefore parses but returns `unsupported_capability` in
Phase 1; callers that intend replacement use the explicit `set_text` action.
P2-05 adds the provider-neutral append operation and platform capability
mappings needed to support semantic `type_text` without read-concatenate-replace
or system-keyboard fallback.
Focused visual `type_text` remains a Phase 1 keyboard action.

<a id="verification-condition-contracts"></a>
## 11. Verification condition contracts

### 11.1 Expectation container

```text
Expectation:
  all?: List<VerificationCondition>[1..20]
  any?: List<VerificationCondition>[1..20]
  timeout_ms?: int[100..120000] = 10000
  poll_interval_ms?: int[25..10000] = 250
  allow_preexisting?: bool = false
```

Exactly one of `all` or `any` is required. Effective timeout is clipped to the
remaining transaction deadline and the clipping is reported.

### 11.2 Semantic conditions

```text
TextVerificationCondition:
  type: Literal("text")
  source: Literal("semantic")
  value: String[1..65536]
  match?: Enum("equals", "contains", "prefix", "suffix", "regex") = "contains"
  present?: bool = true
  ref?: ElementRef

RoleVerificationCondition:
  type: Literal("role")
  source: Literal("semantic")
  role: SemanticRole
  present?: bool = true

NodeVerificationCondition:
  type: Literal("node")
  source: Literal("semantic")
  ref?: ElementRef
  query?: String[1..1024]
  exists: bool

StateVerificationCondition:
  type: Literal("state")
  source: Literal("semantic")
  ref: ElementRef
  name: SemanticStateName
  equals: JsonSafeScalar

ValueVerificationCondition:
  type: Literal("value")
  source: Literal("semantic")
  ref: ElementRef
  value: JsonSafeScalar
  match?: Enum("equals", "contains") = "equals"

FocusVerificationCondition:
  type: Literal("focus")
  source: Literal("semantic")
  ref?: ElementRef
  changed?: bool = true
  focused?: bool

SelectionVerificationCondition:
  type: Literal("selection")
  source: Literal("semantic")
  ref: ElementRef
  selected: bool

RootVerificationCondition:
  type: Literal("root")
  source: Literal("semantic")
  root_id?: RootId
  exists: bool
```

`NodeVerificationCondition` requires exactly one of `ref` or `query`.
`FocusVerificationCondition` requires at least one of `changed` or `focused`.

### 11.3 Visual conditions

```text
RegionChangedCondition:
  type: Literal("region_changed")
  source: Literal("visual")
  region: CoordinateRegion
  metric?: Enum("pixel_ratio", "mean_absolute_error", "structural_similarity") = "pixel_ratio"
  threshold: float[0..1]

TemplateCondition:
  type: Literal("template")
  source: Literal("visual")
  template_state_id: StateId
  region?: CoordinateRegion
  present: bool
  threshold: float[0..1]

RegionStableCondition:
  type: Literal("region_stable")
  source: Literal("visual")
  region: CoordinateRegion
  duration_ms: int[25..120000]
  metric?: Enum("pixel_ratio", "mean_absolute_error", "structural_similarity") = "pixel_ratio"
  threshold: float[0..1]
```

Template verification is valid only when the configured visual verifier
reports support. Visual conditions never claim semantic task success.

### 11.4 Browser conditions

```text
BrowserUrlCondition:
  type: Literal("url")
  source: Literal("browser")
  value: String[1..8192]
  match?: Enum("equals", "contains", "prefix", "regex") = "equals"

BrowserDomExistsCondition:
  type: Literal("dom_exists")
  source: Literal("browser")
  selector: String[1..4096]
  exists: bool

BrowserDomTextCondition:
  type: Literal("dom_text")
  source: Literal("browser")
  selector?: String[1..4096]
  value: String[1..65536]
  match?: Enum("equals", "contains", "prefix", "regex") = "contains"

BrowserAttributeCondition:
  type: Literal("attribute")
  source: Literal("browser")
  selector: String[1..4096]
  name: String[1..256]
  value?: String[0..65536]
  exists?: bool = true

BrowserLoadCondition:
  type: Literal("page_load")
  source: Literal("browser")
  state: Enum("dom_content_loaded", "load", "network_idle")
```

### 11.5 Complete verification union

```text
VerificationCondition = oneof:
  TextVerificationCondition | RoleVerificationCondition |
  NodeVerificationCondition | StateVerificationCondition |
  ValueVerificationCondition | FocusVerificationCondition |
  SelectionVerificationCondition | RootVerificationCondition |
  RegionChangedCondition | TemplateCondition | RegionStableCondition |
  BrowserUrlCondition | BrowserDomExistsCondition |
  BrowserDomTextCondition | BrowserAttributeCondition |
  BrowserLoadCondition
```

The union discriminator is `type`. The `source` literal remains required as
secondary lane validation and cannot select a different condition branch.

An explicit other-lane condition creates a separate evidence state. Automatic
low-confidence verification always stays in the action's base lane.

Before the Phase 4 verifier is available, Phase 1 does not advertise
`verification.low_confidence`. Admission reports that unsupported capability
at `actions[i].confidence` when a supplied value is strictly below the
configured threshold; an omitted value or a value equal to the threshold is
not refused for this reason.

Regex matching compiles with the official RE2 binding, permits no
backreferences or look-around, and limits the pattern to 1,024 Unicode
scalars before compilation. For visual
conditions, change scores are normalized to `[0,1]`: changed conditions pass
when score is greater than or equal to the threshold; stable conditions pass
when score is less than or equal to it; template conditions pass when
similarity is greater than or equal to the threshold.

<a id="action-outcome-and-successor-contracts"></a>
## 12. Action outcome and successor contracts

### 12.1 Status enums

```text
DispatchStatus = Enum(
  "dispatched", "not_dispatched", "unknown", "refused", "failed", "not_run"
)

VerificationStatus = Enum(
  "not_requested", "verified_expectation", "verified_execution",
  "preexisting", "failed", "inconclusive", "cancelled"
)

CleanupStatus = Enum(
  "not_needed", "completed", "partial", "failed", "unknown"
)

DiffStatus = Enum("not_requested", "complete", "unreliable", "unavailable")
```

`running` is an internal verifier status and is never final in an HTTP
response.

### 12.2 Resource epoch transition

```text
ResourceEpochTransition:
  resource_key: String[1..512]
  mode: LeaseMode
  before: int[0..]
  after: int[0..]
  mutation_dispatched: bool
```

For a read or a mutation that definitively did not dispatch, `before == after`.
For each dispatched mutation, `after > before`, including uncertain outcomes.

### 12.3 Dispatch execution facts

```text
ExecutionFacts:
  lane: Lane
  path: String[1..128]
  provider: String[1..64]
  status: DispatchStatus
  native_call_started: bool | null
  native_call_returned: bool | null
  provider_accepted: bool | null
  provider_readback?: JsonSafeObject
  native_error_category?: String[1..128]
  source_coordinates?: CoordinatePoint
  capture_coordinates?: Point
  desktop_coordinates?: IntPoint
  emitted_event_count?: int[0..]
  system_pointer_moved: bool | null
  scroll_unit?: Enum("semantic_increment", "detent", "line", "pixel", "provider_defined")
```

Nullable booleans mean the fact is unknown, not false.
When adapter dispatch evidence is present, `emitted_event_count` is copied from
`AdapterDispatchResult.emitted_event_count`; it is the total number of native
event attempts, not the length of the bounded `emitted_events` evidence list.

### 12.4 Evidence

```text
EvidenceItem:
  evidence_id: String[1..128]
  source: Enum("semantic", "visual", "browser", "provider_readback", "system")
  kind: String[1..128]
  observed_at: Timestamp
  state_id?: StateId
  condition_index?: int[0..19]
  satisfied?: bool
  summary: String[0..1024]
  details?: JsonSafeObject
  redacted: bool
```

Evidence details are bounded and redacted. Sensitive expected or observed
values are represented only by lengths, categories, or permitted digests.

### 12.5 Verification result

```text
VerificationResult:
  trigger: Enum("not_requested", "explicit_expect", "low_confidence")
  status: VerificationStatus
  source_lane?: Enum("semantic", "visual", "browser")
  baseline_state_ids: List<StateId>[0..8]
  evidence_state_ids: List<StateId>[0..32]
  evidence: List<EvidenceItem>[0..100]
  started_at?: Timestamp
  completed_at?: Timestamp
  effective_timeout_ms?: int[0..120000]
  preexisting: bool
  error_category?: String[1..128]
```

### 12.6 Cleanup result

```text
CleanupResult:
  status: CleanupStatus
  released_buttons: List<MouseButton>[0..3]
  released_keys: List<String[1..64]>[0..128]
  attempted: bool
  completed_at?: Timestamp
  error_category?: String[1..128]
```

Cleanup callbacks start in the order mouse buttons, non-modifier keys, then
modifiers in reverse acquisition order, and no two callbacks overlap. A
bounded caller may receive `unknown` with redacted categories such as
`native_call_in_flight`, `release_in_flight`, `release_failed`,
`release_unknown`, or `owner_did_not_quiesce`; the coordinator continues and
readiness remains unavailable until ownership and cleanup are resolved.

### 12.7 Diffs and successors

```text
SemanticNodeChange:
  ref: ElementRef
  change: Enum("added", "removed", "changed", "moved", "focused", "selected", "value_changed")
  changed_fields: List<String[0..128]>[0..32]
  ancestor_refs: List<ElementRef>[0..100]

SemanticDiff:
  status: DiffStatus
  reason?: String[1..256]
  changes: List<SemanticNodeChange>[0..5000]
  folded_outline?: List<SemanticNode>[0..5000]

VisualDiff:
  status: DiffStatus
  geometry_changed: bool
  changed_regions: List<IntRect>[0..256]
  change_metric?: String[1..64]
  change_score?: float[0..1]

SuccessorSummary:
  state_id: StateId
  lane: Lane
  created_at: Timestamp
  predecessor_state_id: StateId
  semantic?:
    counts: SemanticCounts
    diff: SemanticDiff
  visual?:
    image: ImageOrArtifactPayload
    geometry: VisualGeometry
    cursor: CursorMetadata
    diff: VisualDiff
```

Exactly one lane payload is present. When semantic identity is unreliable,
`diff.status="unreliable"` and `folded_outline` is returned instead of a
misleading fine-grained diff.

### 12.8 Per-action result

```text
ActionResult:
  index: int[0..19]
  action: String[1..64]
  admitted: bool
  grounded: bool
  dispatched: bool
  execution: ExecutionFacts
  verification: VerificationResult
  cleanup: CleanupResult
  successor_state_id?: StateId
  successor?: SuccessorSummary
  resource_epochs: List<ResourceEpochTransition>[0..32]
  error?:
    code: ErrorCode
    message: String[1..2048]
    retryable: bool
    details: JsonSafeObject
```

`successor_state_id` and `successor` are both present or both absent.
`not_run` results have `grounded=false`, `dispatched=false`, no successor, and
an execution status of `not_run`.

### 12.9 Transaction result

```text
ActionTransactionData:
  transaction_id: TransactionId
  base_state_id: StateId
  lane: Lane
  run_id?: RunId
  idempotency_key?: IdempotencyKey
  replayed_result: bool
  admitted_at: Timestamp
  completed_at: Timestamp
  results: List<ActionResult>[1..20]
  batch_verification?: VerificationResult
  final_successor_state_id?: StateId
  final_successor?: SuccessorSummary
  resource_epochs: List<ResourceEpochTransition>[1..64]
  stopped_after: int[0..19]
  stop_reason?: String[1..128]

response = SuccessEnvelope<ActionTransactionData>
```

`stopped_after` is the last action boundary reached, including the final action
when all actions complete. `stop_reason` is present only when a later action is
`not_run`. Execution is sequential and not rollback-atomic.

<a id="coordinator-and-reconciler-internal-contracts"></a>
## 13. Coordinator and reconciler internal contracts

These messages implement the design's
[reconciler rules](./services-design.md#reconciler) and the architecture's
[reconciliation flow](./services-architecture.md#reconciliation-verification-and-outcomes).

Internal objects are in-process typed models unless explicitly identified as
IPC. They still use closed schemas and `contract_version=1` so tests can assert
the same boundary semantics.

### 13.1 Request context

```text
RequestContext:
  contract_version: Literal(1)
  request_id: RequestId
  route: String[1..256]
  admitted_at_wall: Timestamp
  admitted_at_monotonic_ns: int[1..]
  absolute_deadline_monotonic_ns: int[1..]
  auth: AuthContext
  run_id?: RunId
  idempotency_key?: IdempotencyKey
  trace_id: String[16..128]
  cancellation_id: String[1..128]
```

### 13.2 Internal execution owner

```text
InternalExecutionOwner:
  owner_id: String[1..128]
  principal_hash: String[16..128]
  run_id?: RunId
  active_transaction_ids: List<TransactionId>[0..100]
  held_keys: List<HeldKey>[0..128]
  held_buttons: List<HeldButton>[0..3]
  queue_count: int[0..]
  recording_ids: List<RecordingId>[0..100]
  created_at: Timestamp
  last_activity_at: Timestamp
  cleanup_deadline_monotonic_ns?: int[1..]

HeldKey:
  key: String[1..64]
  backend: String[1..64]
  desktop_resource_key: String[1..512]
  acquired_at: Timestamp

HeldButton:
  button: MouseButton
  backend: String[1..64]
  desktop_resource_key: String[1..512]
  acquired_at: Timestamp
```

This record is lazy, private, and never exposed as a public session.

### 13.3 Hydrated state

```text
HydratedState:
  header: StateHeader
  principal_hash: String[16..128]
  root: RootRecord
  semantic?: SemanticStateRecord
  visual?: VisualStateRecord
  readable: bool
  actionable: bool
  invalidation_reasons: List<String[1..128]>[0..32]
```

Exactly one lane record is present. Hydration verifies principal, service,
root generation, provider generation, worker generation when required,
browser target generation, and epoch policy.

### 13.4 Grounded targets

```text
GroundedSemanticTarget:
  kind: Literal("semantic")
  state_id: StateId
  ref: ElementRef
  root_id: RootId
  provider: String[1..64]
  provider_node_identity: String[1..512]
  native_element_token?: String[1..256]
  look_owner?: NativeLookOwner
  advertised_actions: List<SemanticActionName>[0..64]

GroundedVisualTarget:
  kind: Literal("visual")
  state_id: StateId
  source_target: VisualPointerTarget
  model_point?: Point
  capture_point: Point
  desktop_point: IntPoint
  root_id: RootId
  captured_root_bounds: Rect
  expected_hit_root_id?: RootId

GroundedFocusTarget:
  kind: Literal("focus")
  state_id: StateId
  root_id: RootId
  expected_active_root_id: RootId

GroundedRootTarget:
  kind: Literal("root")
  state_id: StateId
  root_id: RootId

GroundedDragTarget:
  kind: Literal("drag")
  state_id: StateId
  root_id: RootId
  start: GroundedVisualTarget
  end: GroundedVisualTarget

GroundedTarget = oneof
  GroundedSemanticTarget | GroundedVisualTarget |
  GroundedFocusTarget | GroundedRootTarget | GroundedDragTarget
```

A grounded drag preserves both endpoints, including each endpoint's original
source target, capture point, and final desktop point. The coordinator uses
both ordered endpoints for under-input-lock preflight and dispatch; it does not
reconstruct the start point from the normalized action.

`native_element_token` is opaque and meaningful only to the owning worker
look. It is never returned publicly.

### 13.5 Preconditions

```text
PreconditionKind = Enum(
  "epoch", "root_exists", "root_visible", "root_not_minimized",
  "geometry", "inside_root", "hit_test", "not_occluded", "focus_owner",
  "capability", "policy"
)

PreconditionCheck:
  kind: PreconditionKind
  phase: Enum("reconcile", "under_input_lock", "provider")
  required: bool
  status: Enum("pending", "passed", "failed")
  failure_code?: String[1..64]
  safe_details?: JsonSafeObject
```

Visual pointer and keyboard plans MUST include under-input-lock geometry or
focus checks. The coordinator must not rely only on earlier reconciliation.
Every required pending check carries the typed `failure_code` that the
coordinator returns when the check fails; execution does not recreate this
mapping from the check kind.
When registry bounds are unavailable, a pointer plan does not claim that
reconcile-time geometry passed; its under-input-lock geometry check remains
authoritative. Focused keyboard plans do not depend on recorded pixel geometry.
An explicit `mouse_up` is a release operation and is not gated by geometry,
hit-test, or occlusion preconditions.

### 13.6 Normalized action plan

```text
ActionExecutionPlan:
  contract_version: Literal(1)
  transaction_id: TransactionId
  action_index: int[0..19]
  normalized_action: Action
  lane: Lane
  grounded_target?: GroundedTarget
  execution_path: String[1..128]
  provider: String[1..64]
  resource_claims: List<ResourceClaim>[1..32]
  physical_input_required: bool
  preconditions: List<PreconditionCheck>[0..32]
  verifier_job?: VerifierJob
  mutation: bool
  successor_policy: SuccessorPolicy
```

Phase 1 semantic action grounding requires the retained target node's
`enabled` and `visible` fields to both be exactly `true`. An explicit `false`
or omitted/unknown value rejects the complete batch as `invalid_target` before
lease or dispatch.

```text
SuccessorPolicy:
  create: bool
  lane: Lane
  reason: Enum("mutation", "explicit_expectation", "low_confidence", "none")
  max_nodes?: int[1..5000]
  include_diff: bool
```

### 13.7 Transaction plan

```text
TransactionExecutionPlan:
  contract_version: Literal(1)
  context: RequestContext
  transaction_id: TransactionId
  base_state: HydratedState
  actions: List<ActionExecutionPlan>[1..20]
  batch_verifier_job?: VerifierJob
  aggregate_resource_claims: List<ResourceClaim>[1..64]
  admission_hash: String matching ^[a-f0-9]{64}$
```

The reconciler returns either this complete plan or an admission `ErrorObject`.
It never returns a partially valid plan.

`admission_hash` is a per-admission plan-integrity digest, not a reproducible
request fingerprint. It canonicalizes the bounded integrity projection:
request context, transaction identity, base-state header, normalized and
grounded action plans, preconditions, and aggregate resource claims. It does
not canonicalize the hydrated lane record; grounded targets and the base-state
header already bind the plan to the retained state and selected native target.
Because request context and transaction identity are admission-specific, two
otherwise equivalent admissions normally have different `admission_hash`
values. P1-10 idempotency must instead use the canonical normalized-request
hash defined in section 22.1, which excludes explicitly transient fields.

The plan is an immutable admission snapshot, not a lease or continued-live-state
authority. P1-08 reads the lane-specific worker/adapter planning snapshot once,
after state hydration and root validation, and uses that same snapshot for the
whole batch. Production composition supplies a fresh snapshot source rather
than pinning one at reconciler construction. A visual planning snapshot must
name a canonical `desktop` resource key, and its current adapter
`rounding_rule` controls final integer grounding even when the retained
capture's rule differs.

After acceptance, P1-09 must acquire a retention hold from the lane store for
`plan.base_state.header.state_id` before requesting a scheduler lease. If the
hold cannot be established because the state expired, was evicted, or retention
capacity is unavailable, the coordinator returns a typed pre-dispatch failure
without acquiring a lease or calling an adapter. The hold closes the
reconcile-to-execute eviction window; it does not replace scheduler epoch
comparison, worker-generation resolution, or under-input-lock visual
preflight. P1-09 releases the hold in the same structured cleanup path as its
leases and input token.

### 13.8 Reconciler result

```text
ReconcileResult = oneof
  ReconcileAccepted:
    accepted: Literal(true)
    plan: TransactionExecutionPlan
  ReconcileRejected:
    accepted: Literal(false)
    error: ErrorObject
```

### 13.9 Coordinator execution result

```text
CoordinatorExecutionResult = oneof
  CoordinatorCompleted:
    completed: Literal(true)
    data: ActionTransactionData
    warnings: List<WarningObject>[0..100]
  CoordinatorRejected:
    completed: Literal(false)
    error: ErrorObject
    cleanup: CleanupResult
    warnings: List<WarningObject>[0..100]

Coordinator.execute(
  plan: TransactionExecutionPlan,
  cancellation: live Cancellation
) -> CoordinatorExecutionResult
```

`completed=true` means the coordinator assembled an honest transaction result;
it does not imply that every planned action dispatched. A stopping boundary is
represented by its action result and a contiguous `not_run` suffix. Rejection
from `Coordinator.execute` is reserved for failures before the first action
boundary. The P1-10 supervisor may also publish `CoordinatorRejected` after an
execution-owner failure only when its message explicitly preserves possible
native dispatch and its cleanup status is `unknown`; this is a terminal
idempotency uncertainty tombstone, not a coordinator claim that dispatch did
not occur. The live cancellation identity must equal
`plan.context.cancellation_id`, and warning facts remain attached to this
internal result until P1-11 translates it to the
public envelope. Rejected results preserve the original execution error while
reporting cleanup independently.

<a id="resource-scheduler-and-physical-input-contracts"></a>
## 14. Resource scheduler and physical-input contracts

These interfaces implement the behavioral
[scheduler and concurrency rules](./services-design.md#resource-scheduler-and-concurrency)
and the architecture's
[scheduling and input arbitration boundary](./services-architecture.md#scheduling-and-input-arbitration).

### 14.1 Resource keys

Canonical serialized forms are:

```text
desktop:{desktop_identity}
display:{display_identity}
process:{provider}:{pid}:{process_generation}
window:{provider}:{native_window_identity}:{root_generation}
browser:{browser_session_id}:{target_id}
clipboard:{desktop_identity}
recording:{recording_id}
```

Components are percent-encoded UTF-8 and may not contain an unescaped colon.
The complete key is at most 512 characters.

Before a key can appear in an admitted claim, its authoritative lifecycle owner
registers an internal binding containing the key, an owner-unique lifecycle ID,
and either a principal scope or service-wide scope. Registration is idempotent
for the same binding and scope. Root retirement, Browser target replacement,
recording finalization, and service shutdown withdraw their corresponding
bindings. A recoverable root `retiring` transition suspends rather than removes
its binding; returning to `active` reactivates it with the same epoch.

The scheduler bounds both resource entries and lifecycle bindings. It rejects
unknown, unauthorized, retired, or over-capacity resources without creating an
epoch. Withdrawal rejects queued and future work but retains an entry until
already-admitted leases and physical-input cleanup drain. No active epoch is
evicted to make room.

The reconciler inspects admission authority without acquiring a lease or
creating scheduler state:

```text
ResourceAdmissionSnapshot:
  contract_version: Literal(1)
  resource_key: String[1..512]
  current_epoch: int[0..]
```

`inspect_resource_binding(resource_key, principal_hash)` returns this snapshot
only when a currently active principal-scoped or service-wide binding
authorizes the key. Unknown, unauthorized, suspended, and retired bindings
return no snapshot. Lease acquisition repeats binding authorization and epoch
comparison at the execution boundary.

### 14.2 Resource claims

```text
ResourceClaim:
  resource_key: String[1..512]
  mode: LeaseMode
  expected_epoch?: int[0..]
  epoch_policy: Enum("ignore_for_read", "equal", "authorized_bounded_gap")
  max_epoch_gap?: int[0..100]
  mutation: bool
```

`max_epoch_gap` is present only for an explicitly authorized bounded gap.
Coordinate actions after known geometry mutation require `equal`.

### 14.3 Lease request and grant

```text
LeaseRequest:
  contract_version: Literal(1)
  request_id: RequestId
  transaction_id?: TransactionId
  principal_hash: String[16..128]
  run_id?: RunId
  claims: List<ResourceClaim>[1..64]
  absolute_deadline_monotonic_ns: int[1..]
  cancellation_id: String[1..128]

LeaseEpoch:
  resource_key: String[1..512]
  mode: LeaseMode
  epoch: int[0..]

LeaseGrant:
  contract_version: Literal(1)
  lease_id: String[1..128]
  granted_at_monotonic_ns: int[1..]
  epochs: List<LeaseEpoch>[1..64]
```

The scheduler sorts claims by lexical `resource_key` and rejects duplicate
keys with conflicting modes. A write dominates a read for the same key.

Fairness is deterministic: each owner preserves FIFO admission order;
resources rotate among eligible owners; a queued writer forms a barrier so
later reads cannot starve it; and a multi-resource request is granted only
when all claims can be granted together. It holds no partial lease while
waiting. Cached state reads bypass the live scheduler but still enforce state
authorization and retention.

### 14.4 Epoch advancement

```text
EpochAdvanceRequest:
  contract_version: Literal(1)
  lease_id: String[1..128]
  request_id: RequestId
  transaction_id?: TransactionId
  action_index?: int[0..19]
  resource_keys: List<String[1..512]>[1..64]
  dispatch_state: Enum("started", "outcome_uncertain")
  occurred_at_monotonic_ns: int[1..]

EpochAdvanceResult:
  transitions: List<ResourceEpochTransition>[1..64]
```

The caller sends this immediately after mutating dispatch begins and before it
waits for final readback. `advance_epoch(request)` and
`ensure_epoch_advance(request)` use the same lease/action/resource marker and
return the same authoritative transition. The latter is the bounded recovery
operation after a caller loses the original response; it never performs a
second advancement for an already-recorded marker.

### 14.5 Lease release and cancellation

```text
LeaseRelease:
  contract_version: Literal(1)
  lease_id: String[1..128]
  cleanup_status: CleanupStatus
  released_at_monotonic_ns: int[1..]

SchedulerCancellation:
  contract_version: Literal(1)
  cancellation_id: String[1..128]
  reason: Enum("client", "deadline", "shutdown", "owner_cleanup", "dependency_failure")
```

A queued cancellation has no side effect. Cancellation after dispatch stops
future actions but cannot claim the current action was undone.

### 14.6 Physical-input token

```text
PhysicalInputAcquire:
  contract_version: Literal(1)
  lease_id: String[1..128]
  desktop_resource_key: String[1..512]
  owner_id: String[1..128]
  absolute_deadline_monotonic_ns: int[1..]

PhysicalInputToken:
  token_id: String[1..128]
  desktop_resource_key: String[1..512]
  acquired_at_monotonic_ns: int[1..]

PhysicalInputRelease:
  token_id: String[1..128]
  cleanup: CleanupResult
```

`release_physical_token(PhysicalInputRelease) -> CleanupResult` returns the
physical-input authority's definitive bounded cleanup result. If that authority
already released the underlying session and has no recorded result, the
request's cleanup value is the fallback. A caller may therefore preserve
earlier cleanup evidence without guessing from planned inputs.

The token is non-transferable. It is held across final preflight, every event
in the physical sequence, and paired cleanup. All Computer Interaction
pointer/keyboard routes use this same lock per desktop identity. The lock is
not shared with the existing Computer Use process, so deployment must prevent
both executables from controlling the same interactive desktop concurrently.
An acquisition waiting for that lock counts toward the scheduler's global,
owner, and desktop-resource pending limits. A lease may have at most one
pending or active physical-input token.

<a id="root-registry-and-state-store-contracts"></a>
## 15. Root registry and state-store contracts

### 15.1 Root record

```text
RootRecord:
  contract_version: Literal(1)
  descriptor: RootDescriptor
  principal_hash: String[16..128]
  service_instance_id: ServiceId
  provider_identity: String[1..512]
  native_surface_identity: String[1..512]
  process_generation?: int[1..]
  provider_generation: int[1..]
  lifecycle: Enum("active", "retiring", "retired")
  retire_after_monotonic_ns?: int[1..]

RootDiscoveryBatch:
  contract_version: Literal(1)
  principal_hash: String[16..128]
  service_instance_id: ServiceId
  provider: String[1..64]
  provider_generation: int[1..]
  authoritative: bool
  discovered_at: Timestamp
  descriptors: List<NativeRootDescriptor>[0..10000]

RootObservationUpdate:
  root_id: RootId
  principal_hash: String[16..128]
  observed_at: Timestamp
```

`RootRegistry.reconcile` accepts `RootDiscoveryBatch`, not caller-constructed
`RootRecord` values. The registry validates the binding context and exclusively
assigns public root IDs, root generations, lifecycle state, and retirement
metadata.

Only `authoritative=true` means the batch is a complete snapshot for that
principal and provider and may retire roots omitted from `descriptors`.
Filtered, PID-scoped, or transient-excluding discovery sets it to `false` and
may add or refresh mappings without retiring unrelated roots.

`provider_generation` identifies an identity-bearing provider or native
connection epoch. It remains stable across repeated discovery and advances
only after provider restart, replacement, or reconnection establishes a new
identity domain.

When `RootRecord.descriptor.pid` is present, `process_generation` is required;
when PID is omitted, process generation is omitted too.

`RootRegistry.lookup`, `retire`, and `note_observed` verify principal binding at
the owning boundary. `retire` accepts the caller's `principal_hash` explicitly.
`note_observed` records ranking metadata only for an active root and never
changes the immutable identity or lifecycle generation.

```text
RootInvalidationReason = Enum(
  "disappeared", "explicit", "ambiguous_identity", "native_replaced",
  "process_generation_changed", "provider_generation_changed",
  "retirement_grace_expired"
)

RootLifecycleEvent:
  root_id: RootId
  root_generation: int[1..]
  principal_hash: String[16..128]
  service_instance_id: ServiceId
  provider: String[1..64]
  previous_lifecycle: RootLifecycle
  lifecycle: RootLifecycle
  reason: RootInvalidationReason
  occurred_at: Timestamp

RootRegistryDiagnostics:
  entries: int[0..]
  active: int[0..]
  retiring: int[0..]
  retired: int[0..]
  capacity: int[1..]
  cleanup_count: int[0..]
  dropped_event_count: int[0..]
  invalidation_counts: Map<RootInvalidationReason,int[0..]>
```

### 15.2 Native-look ownership

```text
NativeLookOwner:
  look_id: LookId
  owner_slot_id: int[0..31]
  owner_worker_generation: int[1..]
  provider_generation: int[1..]
  root_id: RootId
  root_generation: int[1..]
  resource_epoch: int[0..]
```

The full tuple is mandatory. `look_id` alone is never globally meaningful.

### 15.3 Internal semantic node and state

```text
InternalSemanticNode:
  public: SemanticNode
  retained_name: SemanticField<String[0..4096]>
  retained_description: SemanticField<String[0..65536]>
  retained_value: SemanticField<JsonSafeScalar>
  retained_text: SemanticField<String[0..65536]>
  provider_node_identity: String[1..512]
  native_element_token?: String[1..256]
  structural_fingerprint: String matching ^[a-f0-9]{64}$
  retained_child_indices: List<int[0..4999]>[0..5000]

ReferenceRecord:
  ref: ElementRef
  node_index: int[0..4999]
  root_id: RootId
  root_generation: int[1..]
  resource_epoch: int[0..]
  provider: String[1..64]
  owner_worker_generation?: int[1..]

SemanticStateRecord:
  contract_version: Literal(1)
  header: StateHeader
  principal_hash: String[16..128]
  provider: String[1..64]
  provider_generation: int[1..]
  nodes: List<InternalSemanticNode>[0..5000]
  root_node_indices: List<int[0..4999]>[0..5000]
  outline_node_indices: List<int[0..4999]>[0..5000]
  references: Map<ElementRef,ReferenceRecord>
  native_look?: NativeLookOwner
  collection_request: SemanticObserveRequest
  counts: SemanticCounts
  truncation: SemanticTruncation
  stabilization_from_predecessor: Map<ElementRef,ElementRef>
  predecessor_state_id?: StateId
  estimated_bytes: int[0..]
```

The retained fields preserve complete safe snapshot values for cached search,
inspect, and read-text while `public` remains bounded for the initial outline.
Protected retained value and text fields are always redacted.

### 15.4 Internal visual state

```text
VisualStateRecord:
  contract_version: Literal(1)
  header: StateHeader
  principal_hash: String[16..128]
  image: ImageOrArtifactPayload
  geometry: VisualGeometry
  capture_backend: String[1..64]
  cursor: CursorMetadata
  base_state_id?: StateId
  base_region_capture_px?: IntRect
  derived_to_base_transform?: AffineTransform
  predecessor_state_id?: StateId
  estimated_bytes: int[0..]
```

Successor links and diffs live in a separate immutable relation index so a
saved observation never changes after registration:

```text
StateRelationRecord:
  contract_version: Literal(1)
  predecessor_state_id: StateId
  successor_state_id: StateId
  lane: Lane
  created_at: Timestamp
  semantic_diff?: SemanticDiff
  visual_diff?: VisualDiff
```

Exactly one matching-lane diff is present when a diff was requested.

Semantic stabilization is deterministic and conservative. Candidates require
the same semantic lane, root identity/generation, provider, exact role, and
compatible ancestor-role path. Score is `0.60` for exact stable provider node
identity, `0.20` for equal ancestor-role path, `0.10` for equal normalized
name digest, and `0.10` for bounds intersection-over-union at least `0.80`.
Missing evidence contributes zero. A reference is preserved only when one
candidate reaches the configured threshold and exceeds the next candidate by
the uniqueness margin. Otherwise it receives a fresh ref. The diff then
classifies added, removed, changed, moved, focused, selected, and value-changed
nodes with necessary ancestor context.

```text
ArtifactRecord:
  contract_version: Literal(1)
  artifact_id: ArtifactId
  principal_hash: String[16..128]
  kind: Enum("screenshot", "zoom", "node_crop", "osworld_xml", "recording", "other")
  required_scope: String[1..128]
  media_type: String[1..128]
  storage_path: String[1..4096]
  decoded_bytes: int[1..]
  sha256: String matching ^[a-f0-9]{64}$
  created_at: Timestamp
  expires_at: Timestamp
  state_id?: StateId
  recording_id?: RecordingId
  active_downloads: int[0..]
```

Storage paths are private and never serialized publicly. Cleanup cannot remove
an artifact while `active_downloads > 0`.

### 15.5 Store operations

```text
StateStoreGet:
  state_id: StateId
  principal_hash: String[16..128]
  purpose: Enum("read", "action", "continuation", "wait", "verification")
  retention_hold_id?: String[1..128]

StateStorePut:
  record: SemanticStateRecord | VisualStateRecord
  native_release_on_eviction?: NativeLookOwner

StateRelationPut:
  relation: StateRelationRecord
  predecessor_retention_hold_id?: String[1..128]

StateRetentionHold:
  hold_id: String[1..128]
  state_id: StateId
  cancellation_id: String[1..128]

StateRetentionRelease:
  hold_id: String[1..128]

StateStoreGetResult = oneof
  StateFound:
    found: Literal(true)
    record: SemanticStateRecord | VisualStateRecord
    readable: bool
    actionable: bool
    invalidation_reasons: List<String[1..128]>[0..32]
  StateMissing:
    found: Literal(false)
    reason: Enum("not_found", "expired", "evicted", "wrong_principal", "wrong_service")

StateEvictionEvent:
  state_id: StateId
  lane: Lane
  reason: Enum("expired", "per_root_count", "global_count", "byte_pressure", "explicit_cleanup", "shutdown")
  native_release?: NativeLookOwner
  media_artifact_ids: List<ArtifactId>[0..100]
```

Retention acquisition preserves an internal ownership-safe missing reason of
`not_found`, `expired`, or `evicted`. Capacity pressure and a conflicting
`hold_id` remain distinct failures. External translation still applies the
normal state-ownership hiding rules.

`retention_hold_id` is valid only for an internal `purpose="action"` lookup
and authorizes access only to the hold's state and owning transaction.
`predecessor_retention_hold_id` gives relation insertion the same narrow
authority for its predecessor. Neither field extends public readability,
actionability for another transaction, or the state's TTL.

A successful `purpose="wait"` lookup establishes a request-scoped retention
hold on the returned immutable base record. The hold prevents physical
eviction until the wait completes but does not extend the state's public TTL,
actionability, native-look lifetime, or epoch validity for any new request.
The coordinator releases the hold in its final cleanup path on success,
timeout, cancellation, deadline, or provider failure.

Eviction release is idempotent and routes to the recorded slot and generation.
One object store's eviction must not corrupt another store.

Semantic insertion performs this exact order: remove expired states; evict the
oldest eligible state for the same root until below eight; evict globally
oldest eligible states until below 128; then enforce the 64 MiB byte ceiling.
A single registration that cannot fit fails `state_too_large` without evicting
all unrelated states. Visual, root, native-look, relation, media, and
idempotency stores enforce their own configured limits.

Wrong-principal lookup is externally reported as `state_not_found` unless an
administrative policy explicitly permits ownership diagnostics. A readable
cached state may be non-actionable. Default actionability requires matching
service, root, provider, required worker generation, browser target generation,
and resource epoch; an explicitly authorized safe semantic re-resolution may
apply the bounded-gap exception.

<a id="ax-worker-ipc-contracts"></a>
## 16. AX worker IPC contracts

AX IPC uses one private `multiprocessing.Pipe` pair per worker slot. Only the
parent supervisor writes client-side messages. Python serialization is trusted
only between service-owned endpoints; public bytes are never deserialized
directly.

### 16.1 IPC envelope

```text
AxCommand = Enum(
  "probe", "enumerate_roots", "observe_semantic", "expand_live",
  "inspect_live", "read_text_live", "resolve_target",
  "dispatch_semantic", "release_look", "shutdown"
)

AxRequestEnvelope:
  contract_version: Literal(1)
  request_id: RequestId
  command: AxCommand
  absolute_deadline_monotonic_ns: int[1..]
  worker_generation: int[1..]
  payload: AxCommandPayload

AxResponseEnvelope:
  contract_version: Literal(1)
  request_id: RequestId
  command: AxCommand
  ok: bool
  worker_generation: int[1..]
  data?: AxCommandResult
  error?: AxWorkerError
  native_call_started: bool
  native_call_completed: bool
```

Exactly one of `data` or `error` is present according to `ok`.

```text
AxWorkerError:
  code: Enum(
    "invalid_payload", "generation_mismatch", "provider_unavailable",
    "root_not_found", "look_not_found", "element_not_found",
    "target_ambiguous", "operation_unsupported", "protected_value",
    "deadline_exceeded", "native_error", "cancelled"
  )
  category: String[1..128]
  message: String[1..1024]
  retryable: bool
  safe_details: JsonSafeObject
```

### 16.2 Native locators

```text
NativeRootLocator:
  provider: String[1..64]
  provider_generation: int[1..]
  provider_identity: String[1..512]
  native_surface_identity: String[1..512]
  pid?: int[1..]
  process_generation?: int[1..]

NativeElementLocator:
  look_id: LookId
  native_element_token: String[1..256]
  provider_node_identity: String[1..512]
```

`NativeRootLocator.pid` and `process_generation` are supplied together or both
omitted.

These are service-private opaque values, never public native handles.

### 16.3 Command payloads

```text
AxProbePayload:
  provider?: String[1..64]

AxEnumerateRootsPayload:
  provider: String[1..64]
  include_transient: bool
  pid?: int[1..]

AxObserveSemanticPayload:
  root: NativeRootLocator
  view: SemanticView
  query?: String[1..1024]
  roles: List<SemanticRole>[0..128]
  states: List<SemanticStateName>[0..128]
  retain_look: bool
  max_nodes: int[1..5000]
  max_depth: int[1..100]
  name_limit: int[0..4096]
  description_limit: int[0..65536]
  value_limit: int[0..65536]
  context_name_limit: int[0..4096]

AxExpandLivePayload:
  owner: NativeLookOwner
  element: NativeElementLocator
  depth: int[1..100]
  max_nodes: int[1..200]

AxInspectLivePayload:
  owner: NativeLookOwner
  element: NativeElementLocator
  fields: List<InspectField>[1..32]

AxReadTextLivePayload:
  owner: NativeLookOwner
  element: NativeElementLocator
  offset: int[0..]
  length: int[1..65536]

AxResolveTargetPayload:
  owner: NativeLookOwner
  element: NativeElementLocator
  required_action: SemanticActionName
  allow_safe_reresolution: bool

AxDispatchSemanticPayload:
  transaction_id: TransactionId
  action_index: int[0..19]
  owner: NativeLookOwner
  element: NativeElementLocator
  action: PressAction | FocusAction | SetValueAction | SetTextAction |
    IncrementAction | DecrementAction | SelectAction | ExpandAction |
    CollapseAction | InvokeAction | ScrollAction | ClickAction

AxReleaseLookPayload:
  owner: NativeLookOwner

AxShutdownPayload:
  reason: Enum("service_shutdown", "restart", "configuration_error")

AxCommandPayload = oneof
  AxProbePayload | AxEnumerateRootsPayload | AxObserveSemanticPayload |
  AxExpandLivePayload | AxInspectLivePayload | AxReadTextLivePayload |
  AxResolveTargetPayload | AxDispatchSemanticPayload |
  AxReleaseLookPayload | AxShutdownPayload
```

`AxCommandPayload` is discriminated by the envelope command and accepts only
the matching payload.

### 16.4 Command results

```text
AxProbeResult:
  provider: String[1..64]
  ready: bool
  capabilities: List<String>[0..256]

NativeRootDescriptor:
  provider: String[1..64]
  provider_identity: String[1..512]
  native_surface_identity: String[1..512]
  pid?: int[1..]
  process_generation?: int[1..]
  kind: RootKind
  title?: String[0..4096]
  app_name?: String[0..1024]
  bundle_id?: String[1..1024]
  bounds?: Rect
  active: bool
  focused: bool
  transient: bool
  parent_provider_identity?: String[1..512]
  capabilities: List<RootCapability>[0..32]

AxEnumerateRootsResult:
  provider_generation: int[1..]
  roots: List<NativeRootDescriptor>[0..10000]

`pid` and `process_generation` are supplied together or both omitted. Provider
generation applies to the complete enumeration result; process generation is
descriptor-specific identity evidence.

AxNormalizedNode:
  provider_node_identity: String[1..512]
  native_element_token?: String[1..256]
  parent_index?: int[0..4999]
  role: SemanticRole
  name: SemanticField<String[0..4096]>
  description: SemanticField<String[0..65536]>
  value: SemanticField<JsonSafeScalar>
  text: SemanticField<String[0..65536]>
  states: List<SemanticStateName>[0..256]
  actions: List<SemanticActionName>[0..64]
  bounds?: Rect
  child_indices: List<int[0..4999]>[0..5000]
  protected: bool

AxSemanticTreeResult:
  nodes: List<AxNormalizedNode>[0..5000]
  root_indices: List<int[0..4999]>[0..5000]
  truncated: bool
  truncation_reason?: Enum("node_limit", "depth_limit", "deadline", "field_limit")
  frontier_indices: List<int[0..4999]>[0..200]
  look_id?: LookId

AxInspectResult:
  node: AxNormalizedNode
  field_status: Map<String,ProtectedFieldState>

AxReadTextResult:
  text: SemanticField<String[0..65536]>
  offset: int[0..]
  next_offset: int[0..]
  complete: bool

AxResolveTargetResult:
  resolved: bool
  element: NativeElementLocator
  advertised_actions: List<SemanticActionName>[0..64]
  reresolved: bool

AxDispatchResult:
  path_name: String[1..128]
  provider_operation: SemanticActionName
  call_started: bool
  call_returned: bool
  provider_accepted: bool | null
  provider_readback?: JsonSafeObject
  native_error_category?: String[1..128]
  cleanup_status: CleanupStatus

AxReleaseLookResult:
  released: bool
  already_absent: bool

AxShutdownResult:
  acknowledged: bool

AxCommandResult = oneof
  AxProbeResult | AxEnumerateRootsResult | AxSemanticTreeResult |
  AxInspectResult | AxReadTextResult | AxResolveTargetResult |
  AxDispatchResult | AxReleaseLookResult | AxShutdownResult
```

Native dispatch facts are causal: `call_returned=true` requires
`call_started=true`, and provider acceptance or readback requires the native
call to have returned. The result facts must match the worker envelope facts.

`AxCommandResult` is discriminated by the request command. Native objects and
raw pointers never leave the child process.

### 16.5 Slot selection and restart protocol

The supervisor creates exactly `AX_WORKER_COUNT` slots at startup. It does not
derive the count from CPU topology and does not resize at runtime.

For new retained observations it excludes unhealthy, restarting, or full
slots; prefers healthy same-root affinity; otherwise selects least load; and
breaks ties by slot number. It records look ownership only after successful
look creation. Native continuations route to the exact owner slot and
generation. Cached reads use no worker.

On hard deadline plus transport grace, EOF, or unreadable pipe, the supervisor
stops new routing to that slot, terminates the child, starts a replacement in
the same slot, increments the slot generation, and invalidates only looks from
the old generation. A stale release for the old generation is discarded as an
idempotent no-op. A mutation whose native call may have started returns unknown
unless affirmative evidence exists and is never automatically retried.

<a id="platform-adapter-contracts"></a>
## 17. Platform adapter contracts

Adapters execute normalized plans; they do not own HTTP schemas, state
transitions, scheduling, verification policy, or lane selection.

### 17.1 Adapter context

```text
AdapterContext:
  contract_version: Literal(1)
  request_id: RequestId
  transaction_id?: TransactionId
  action_index?: int[0..19]
  absolute_deadline_monotonic_ns: int[1..]
  platform: Enum("linux", "windows", "macos", "browser")
  provider: String[1..64]
  lease_id: String[1..128]
  physical_input_token_id?: String[1..128]
```

Physical-input methods require the token. Adapters reject a missing or
mismatched token before native dispatch.

### 17.2 Capability contract

```text
AdapterCapabilities:
  methods: List<Enum(
    "capture_visual", "get_screen_geometry", "get_system_cursor_position",
    "enumerate_roots", "preflight_visual", "observe_semantic",
    "resolve_semantic_target",
    "dispatch_semantic", "dispatch_visual_pointer",
    "dispatch_visual_keyboard", "read_dispatch_evidence",
    "release_held_input", "manage_window"
  )>[0..13]
  pointer_backend?: String[1..64]
  keyboard_backend?: String[1..64]
  capture_backend?: String[1..64]
  visual_preflight_checks: List<Enum(
    "root_exists", "root_visible", "root_not_minimized", "current_bounds",
    "inside_root", "hit_test", "not_occluded", "focus_owner"
  )>[0..8]
  rounding_rule: Enum("nearest_half_away_from_zero", "floor", "ceil")
  platform_details: JsonSafeObject
```

Unsupported methods return `unsupported_capability`, never fabricated success.

### 17.3 Visual capture method

```text
AdapterCaptureRequest:
  context: AdapterContext
  root?: RootRecord
  display_id?: String[1..256]
  media_type: Enum("image/png", "image/jpeg")
  include_system_cursor: Literal(true)

AdapterCaptureResult:
  backend: String[1..64]
  image_bytes: Bytes[1..]
  media_type: Enum("image/png", "image/jpeg")
  geometry: VisualGeometry
  cursor: CursorMetadata
  captured_at: Timestamp
```

Zero-sized geometry is an error. Image bytes are transferred to the state/media
owner and released by one cleanup path.

### 17.4 Geometry, cursor, root, and semantic methods

```text
AdapterGeometryRequest:
  context: AdapterContext

AdapterGeometryResult:
  screen: ScreenGeometryData

AdapterCursorRequest:
  context: AdapterContext

AdapterCursorResult:
  position_desktop_px: IntPoint
  observed_at: Timestamp

AdapterEnumerateRootsRequest:
  context: AdapterContext
  include_transient: bool
  pid?: int[1..]

AdapterEnumerateRootsResult:
  provider_generation: int[1..]
  roots: List<NativeRootDescriptor>[0..10000]

AdapterSemanticObserveRequest:
  context: AdapterContext
  payload: AxObserveSemanticPayload

AdapterSemanticObserveResult:
  tree: AxSemanticTreeResult

AdapterSemanticResolveRequest:
  context: AdapterContext
  payload: AxResolveTargetPayload

AdapterSemanticResolveResult:
  target: AxResolveTargetResult

AdapterSemanticDispatchRequest:
  context: AdapterContext
  payload: AxDispatchSemanticPayload

AdapterSemanticDispatchResult:
  dispatch: AxDispatchResult
```

Native semantic implementations route these contracts through the owning AX
worker slot. Browser semantic implementations translate them through the
Browser Use adapter. Neither may return raw native objects.

### 17.5 Visual preflight method

```text
AdapterPointerPreflightTarget:
  kind: Literal("pointer")
  root: RootRecord
  captured_root_bounds: Rect
  desktop_points: List<IntPoint>[1..2]
  geometry_tolerance_px: int[0..32]
  checks: List<VisualPreflightCheck>[1..7]

AdapterFocusPreflightTarget:
  kind: Literal("focus")
  root: RootRecord
  checks: List<VisualPreflightCheck>[1..2]

AdapterVisualPreflightRequest:
  context: AdapterContext
  target: AdapterPointerPreflightTarget | AdapterFocusPreflightTarget

AdapterPointPreflightFacts:
  desktop_point: IntPoint
  inside_root: bool
  hit_root_id?: RootId
  occluded: bool
  occluder_class?: String[1..64]

AdapterPointerPreflightFacts:
  kind: Literal("pointer")
  root_exists: bool
  root_visible: bool
  root_minimized: bool
  current_bounds?: Rect
  points: List<AdapterPointPreflightFacts>[1..2]
  observed_at: Timestamp

AdapterFocusPreflightFacts:
  kind: Literal("focus")
  root_exists: bool
  active_root_id?: RootId
  focus_root_id?: RootId
  observed_at: Timestamp

AdapterVisualPreflightResult:
  facts: AdapterPointerPreflightFacts | AdapterFocusPreflightFacts
```

The common layer chooses the required checks and interprets these provider
facts. Adapters do not activate, move, resize, or reinterpret the target.
`preflight_visual` and the granular `visual_preflight_checks` capability list
are advertised together. A missing required check is refused as
`unsupported_capability` before native input.

### 17.6 Pointer dispatch method

```text
PointerOperation = Enum("move", "click", "mouse_down", "mouse_up", "drag", "scroll")

AdapterPointerRequest:
  context: AdapterContext
  operation: PointerOperation
  start_desktop_px?: IntPoint
  end_desktop_px?: IntPoint
  button?: MouseButton
  click_count?: int[1..3]
  interval_ms?: int[0..10000]
  duration_ms?: int[0..120000]
  steps?: int[1..10000]
  scroll_delta_x?: int[-1000000..1000000]
  scroll_delta_y?: int[-1000000..1000000]
  preconditions: List<PreconditionCheck>[1..32]

NativeEventRecord:
  kind: String[1..64]
  ordinal: int[0..]
  submitted: bool | null
  timestamp_monotonic_ns: int[1..]

AdapterDispatchResult:
  path_name: String[1..128]
  call_started: bool
  call_returned: bool
  provider_accepted: bool | null
  provider_readback?: JsonSafeObject
  native_error_category?: String[1..128]
  cleanup_status: CleanupStatus
  emitted_event_count: int[0..]
  emitted_events: List<NativeEventRecord>[0..10000]
  emitted_events_truncated: bool
  system_pointer_moved: bool | null
  final_cursor_position?: IntPoint
```

For visual dispatch, `path_name` is canonical
`<provider>:<advertised-backend>:<operation>`. All three values are exact
colon-delimited segments. A returned path that does not match the admitted
provider/backend and requested operation is a protocol failure; if native start
is possible, the outcome is `unknown` and mutation epochs still advance.

`emitted_event_count` counts native event attempts made by this dispatch. Each
attempt receives its full-sequence zero-based `ordinal` before evidence
retention is applied. The 10,000-record `emitted_events` bound limits retained
evidence only; it does not narrow the validated request bounds or authorize
rejecting an otherwise supported request before native dispatch.

Evidence retention is deterministic:

- when `emitted_event_count <= 10000`, `emitted_events_truncated=false`, every
  attempted event is retained, and record ordinals are exactly
  `0..emitted_event_count-1`;
- when `emitted_event_count > 10000`, `emitted_events_truncated=true`, exactly
  10,000 records are retained: ordinals `0..9998` plus the terminal attempted
  event at ordinal `emitted_event_count-1`;
- `emitted_event_count=0` requires an empty list and
  `emitted_events_truncated=false`.

The terminal retained record is the last event actually attempted, including a
rejected or uncertain terminal attempt; it is not the last event originally
planned. Adapters update that terminal slot as execution progresses and need
not materialize an unbounded native-event plan. Public `ExecutionFacts` reports
the total `emitted_event_count`, never `len(emitted_events)`.

For `NativeEventRecord.submitted`, `true` means affirmative submission,
`false` means affirmative rejection before submission, and `null` means the
native call began but its submission outcome is unknown. The dispatch-level
`call_returned` and `provider_accepted` fields remain authoritative for the
overall operation.

The contract does not prescribe native-event cardinality for a logical action.
For example, an adapter may implement one click as a move plus button-down and
button-up attempts, while another provider may expose one atomic click call.
Capacity calculations such as `1 + 2 * click_count` describe a particular
backend translation; they are not request-validation rules and must not use the
bounded evidence-list length as a native-dispatch ceiling.

Pointer validation is closed by operation: `move` requires
`end_desktop_px` and duration; `click` requires `end_desktop_px`, button, and click count;
`mouse_down` requires `end_desktop_px` and button; `mouse_up` requires button;
`drag` requires both points, button, duration, and steps; `scroll` requires an
end point and at least one non-zero delta. Fields for other operations are
rejected.

Linux X11 uses XTest; Windows uses ordered `SendInput` records and complete
virtual-screen normalization; macOS posts Quartz events to the system stream.
Unsupported Wayland input is absent from capabilities.

### 17.7 Keyboard dispatch method

```text
KeyboardOperation = Enum("type_text", "key_press", "hotkey", "hold_key", "paste")

AdapterKeyboardRequest:
  context: AdapterContext
  operation: KeyboardOperation
  expected_focus_root_id: RootId
  text?: String[0..65536]
  key?: String[1..64]
  keys?: List<String[1..64]>[1..32]
  presses?: int[1..1000]
  interval_ms?: int[0..10000]
  duration_ms?: int[1..120000]
  preconditions: List<PreconditionCheck>[1..32]

AdapterKeyboardResult extends AdapterDispatchResult:
  normalized_keys: List<String[1..64]>[0..10000]
  focus_owner_precheck_passed: bool
  released_keys: List<String[1..64]>[0..128]
```

Keyboard validation is closed by operation: `type_text` requires `text` and interval;
`key_press` requires `key`, presses, and interval; `hotkey` requires `keys`;
`hold_key` requires `key` and duration; `paste` accepts none of those payload
fields and uses the platform-default paste sequence. All require the expected
focus root and under-lock focus precondition.

Typed text is never copied into result telemetry. Results report length and a
salted diagnostic digest only when audit policy permits.

### 17.8 Dispatch-evidence readback

```text
AdapterReadEvidenceRequest:
  context: AdapterContext
  path_name: String[1..128]
  provider_dispatch_token?: String[1..256]
  expected_target?: GroundedTarget

AdapterReadEvidenceResult:
  provider_accepted: bool | null
  readback: JsonSafeObject
  evidence: List<EvidenceItem>[0..100]
  observed_at: Timestamp
```

Readback reports provider facts only and cannot set verification status.

### 17.9 Window-management method

```text
AdapterWindowRequest:
  context: AdapterContext
  root: RootRecord
  request: WindowStateRequest

AdapterWindowResult:
  dispatch: AdapterDispatchResult
  observed: bool
  current_bounds?: Rect
  active?: bool
  minimized?: bool
  closed?: bool
```

### 17.10 Held-input release

```text
AdapterReleaseInputRequest:
  context: AdapterContext
  buttons: List<MouseButton>[0..3]
  non_modifier_keys: List<String[1..64]>[0..128]
  modifier_keys_reverse_order: List<String[1..64]>[0..32]

AdapterReleaseInputResult:
  cleanup: CleanupResult
```

Cleanup releases mouse buttons, non-modifier keys, then modifiers in reverse
acquisition order. The request inventory is an assertion against the
owner-bound held-input ledger, not a release filter. An adapter reports an
inventory mismatch but still attempts every release required by its
authoritative ledger.

<a id="verifier-internal-contracts"></a>
## 18. Verifier internal contracts

### 18.1 Verifier job

```text
VerifierTrigger = Enum("explicit_expect", "low_confidence")
VerifierBoundary = Enum("action", "batch")

VerifierJob:
  contract_version: Literal(1)
  job_id: String[1..128]
  request_id: RequestId
  transaction_id: TransactionId
  action_index?: int[0..19]
  boundary: VerifierBoundary
  trigger: VerifierTrigger
  base_state_id: StateId
  base_lane: Lane
  expectation?: Expectation
  confidence?: float[0..1]
  absolute_deadline_monotonic_ns: int[1..]
  cancellation_id: String[1..128]
  status: Enum("created", "baseline", "watching", "evaluating", "completed", "cancelled")
```

An action job has `action_index`; a batch job does not. An explicit job has
`expectation`; a low-confidence job has `confidence` below configuration.

### 18.2 Baseline

```text
VerifierBaseline:
  job_id: String[1..128]
  captured_at: Timestamp
  state_ids: List<StateId>[0..8]
  condition_preexisting: List<bool>[0..20]
  provider_event_tokens: List<String[1..256]>[0..64]
  unavailable_sources: List<String[1..128]>[0..8]
```

Baseline capture and event arming occur before dispatch when possible. A
preexisting condition is never credited as caused effect.

### 18.3 Observation requests

```text
VerifierObservationRequest:
  contract_version: Literal(1)
  job_id: String[1..128]
  source: Enum("semantic", "visual", "browser")
  root_id: RootId
  base_state_id: StateId
  browser_session_id?: BrowserSessionId
  target_id?: BrowserTargetId
  absolute_deadline_monotonic_ns: int[1..]
```

These requests use the normal scheduler and state stores. Verifiers never call
native providers around the scheduler and never dispatch the requested action.

### 18.4 Verifier completion

```text
VerifierCompletion:
  contract_version: Literal(1)
  job_id: String[1..128]
  result: VerificationResult
```

An action job joins before the next dependent action. A batch job joins after
the final action. No verifier job survives the HTTP transaction response.

<a id="browser-use-adapter-contracts"></a>
## 19. Browser Use adapter contracts

Computer Interaction delegates to the existing Browser Use owner; it never opens a
second CDP connection or changes Browser Use session lifecycle.

### 19.1 Target binding

```text
BrowserTargetBinding:
  browser_session_id: BrowserSessionId
  target_id: BrowserTargetId
  target_generation: int[1..]
  principal_hash: String[16..128]
```

### 19.2 Adapter request envelope

```text
BrowserAdapterOperation = Enum(
  "describe_target", "observe_semantic", "capture_visual",
  "dispatch_dom_action", "evaluate_javascript", "verify_condition"
)

BrowserAdapterRequest:
  contract_version: Literal(1)
  request_id: RequestId
  operation: BrowserAdapterOperation
  binding: BrowserTargetBinding
  absolute_deadline_monotonic_ns: int[1..]
  idempotency_key?: IdempotencyKey
  payload: BrowserOperationPayload
  delegated_scopes: List<String>[1..32]
```

The delegated authorization is service-to-service proof; the raw Computer Interaction
bearer token is not forwarded unless Browser Use's existing authorization
contract explicitly requires and protects it.

### 19.3 Operation payloads

```text
BrowserDescribePayload:
  include_url: bool

BrowserObserveSemanticPayload:
  max_nodes: int[1..5000]
  max_depth: int[1..100]
  query?: String[1..1024]
  roles: List<SemanticRole>[0..128]

BrowserCaptureVisualPayload:
  media_type: Enum("image/png", "image/jpeg")

BrowserDomActionPayload:
  transaction_id: TransactionId
  action_index: int[0..19]
  provider_node_identity: String[1..512]
  action: ClickAction | TypeTextAction | PressAction | FocusAction |
    SetValueAction | SetTextAction | SelectAction | ExpandAction |
    CollapseAction | InvokeAction | ScrollAction

BrowserJavascriptPayload:
  transaction_id: TransactionId
  action_index: int[0..19]
  script: String with UTF-8 length 1..262144 bytes
  await_promise: bool
  result_limit_bytes: int[1024..1048576]
  timeout_ms: int[100..120000]

BrowserVerifyPayload:
  condition: BrowserUrlCondition | BrowserDomExistsCondition |
    BrowserDomTextCondition | BrowserAttributeCondition | BrowserLoadCondition

BrowserOperationPayload = oneof
  BrowserDescribePayload | BrowserObserveSemanticPayload |
  BrowserCaptureVisualPayload | BrowserDomActionPayload |
  BrowserJavascriptPayload | BrowserVerifyPayload
```

`BrowserOperationPayload` is discriminated by `operation`.

### 19.4 Adapter response

```text
BrowserAdapterResponse:
  contract_version: Literal(1)
  request_id: RequestId
  operation: BrowserAdapterOperation
  ok: bool
  target_generation: int[1..]
  protocol_call_started: bool
  protocol_call_returned: bool
  protocol_accepted: bool | null
  data?: BrowserOperationResult
  error?: BrowserAdapterError

BrowserAdapterError:
  code: Enum(
    "session_not_found", "target_not_found", "target_replaced",
    "authorization_denied", "operation_unsupported", "deadline_exceeded",
    "protocol_error", "result_too_large", "unknown_outcome"
  )
  message: String[1..1024]
  retryable: bool
  safe_details: JsonSafeObject
```

Exactly one of `data` or `error` is present. Mutation response loss maps to an
unknown dispatch result and is not automatically replayed.

```text
BrowserTargetDescription:
  binding: BrowserTargetBinding
  title?: String[0..4096]
  url?: SemanticField<String[0..8192]>
  bounds?: Rect
  active: bool
  capabilities: List<String>[0..256]

BrowserSemanticResult:
  tree: AxSemanticTreeResult

BrowserVisualResult:
  capture: AdapterCaptureResult

BrowserDispatchResult:
  path_name: String[1..128]
  provider_accepted: bool | null
  page_evidence: List<EvidenceItem>[0..100]

BrowserJavascriptResult:
  serialized_type: Enum("null", "boolean", "number", "string", "array", "object", "undefined", "unsupported")
  value_json_utf8?: String with UTF-8 length 1..1048576 bytes
  encoded_bytes: int[0..1048576]
  truncated: Literal(false)
  redacted_in_telemetry: Literal(true)

BrowserVerifyResult:
  satisfied: bool
  evidence: List<EvidenceItem>[0..100]

BrowserOperationResult = oneof
  BrowserTargetDescription | BrowserSemanticResult | BrowserVisualResult |
  BrowserDispatchResult | BrowserJavascriptResult | BrowserVerifyResult
```

`value_json_utf8` is present only for JSON-serializable values, contains one
complete JSON value, and must match `encoded_bytes`. Undefined or unsupported
values omit it. The adapter never emits malformed or partially truncated JSON;
if the limit would be exceeded it returns bounded `result_too_large`.

<a id="clipboard-contracts"></a>
## 20. Clipboard contracts

### 20.1 Clipboard content

```text
ClipboardContent:
  media_type: String[1..128]
  encoding: Enum("utf8", "base64")
  data: String[0..]
  decoded_bytes: int[0..67108864]
```

For `encoding="utf8"`, decoded bytes are the UTF-8 encoding of `data`. For
`base64`, data must be canonical base64 and `decoded_bytes` must match. The
server validates the digest internally and never logs content.

### 20.2 Read

`POST /clipboard/read` requires `computer.clipboard.read`.

```text
ClipboardReadRequest:
  accepted_media_types?: List<String[1..128]>[0..64] = []
  max_bytes?: int[0..67108864] = 8388608
  include_content?: bool = true
  deadline_ms?: int[100..120000] = 5000

ClipboardReadData:
  media_type?: String[1..128]
  decoded_bytes: int[0..]
  content?: ClipboardContent
  content_withheld: bool
  observed_at: Timestamp
```

### 20.3 Write

`POST /clipboard/write` requires `computer.clipboard.write`.

```text
ClipboardWriteRequest:
  content: ClipboardContent
  idempotency_key?: IdempotencyKey
  deadline_ms?: int[100..120000] = 5000

ClipboardWriteData:
  dispatched: bool
  dispatch_status: DispatchStatus
  media_type: String[1..128]
  decoded_bytes: int[0..]
  resource_epochs: List<ResourceEpochTransition>[1..8]
```

The resource epoch advances after write dispatch. Content is never returned in
the response. Dependent paste uses the `clipboard_write_and_paste` action so
clipboard and desktop/root resources are held in one ordered transaction.

<a id="recording-contracts"></a>
## 21. Recording contracts

Recording in the new process follows the established manager and
writer-subprocess lifecycle without modifying the existing service runtime.
The schemas below define the new service's authorization and correlation
layer.

### 21.1 Stream request

```text
RecordingStreamRequest:
  stream_id: String[1..64]
  type: String[1..64]
  root_id?: RootId
  display_id?: String[1..256]
  fps?: int[1..60] = 15
  codec?: String[1..64]
  width?: int[1..1000000]
  height?: int[1..1000000]
```

`root_id` and `display_id` are mutually exclusive. Omission records the
aggregate desktop. Cursor inclusion follows the existing real-cursor recording
configuration; there is no synthetic-cursor option. Stream type and codec must
appear in `RecordingLimitsData`; omitted codec uses its declared default.

### 21.2 Start

`POST /recording/start` requires `computer.record`.

```text
RecordingStartRequest:
  run_id?: RunId
  streams: List<RecordingStreamRequest>[1..16]
  idempotency_key?: IdempotencyKey
  deadline_ms?: int[100..120000] = 10000

RecordingStatus = Enum("starting", "recording", "finalizing", "complete", "partial", "failed", "expired")

RecordingData:
  recording_id: RecordingId
  run_id?: RunId
  status: RecordingStatus
  started_at: Timestamp
  stopped_at?: Timestamp
  expires_at: Timestamp
  streams: List<RecordingStreamStatus>[1..16]
  artifact?: ArtifactPayload
  warnings: List<WarningObject>[0..100]

RecordingStreamStatus:
  stream_id: String[1..64]
  status: Enum("starting", "recording", "finalizing", "complete", "partial", "failed")
  frames_written: int[0..]
  bytes_written: int[0..]
  error_category?: String[1..128]
```

### 21.3 Stop, status, limits, and download

```text
RecordingIdRequest:
  recording_id: RecordingId
  deadline_ms?: int[100..120000] = 10000

RecordingStopData:
  recording: RecordingData
  already_stopped: bool

RecordingLimitsData:
  max_recordings_per_principal: int[1..]
  max_streams_per_recording: int[1..16]
  max_duration_ms: int[1..]
  max_total_bytes: int[1..]
  ttl_ms: int[1..]
  stream_types: List<String>[1..16]
  codecs: List<String>[1..16]
  default_codec: String[1..64]
  fps_range: List<int>[2..2]
```

- `POST /recording/stop` uses `RecordingIdRequest` and returns
  `SuccessEnvelope<RecordingStopData>`.
- `POST /recording/status` uses `RecordingIdRequest` and returns
  `SuccessEnvelope<RecordingData>`.
- `POST /recording/limits` takes `{}` and returns
  `SuccessEnvelope<RecordingLimitsData>`.
- `POST /recording/download` uses `RecordingIdRequest`; on success it returns
  `application/zip`, `Content-Disposition: attachment`, `X-Request-Id`, a
  strong `ETag`, and `Content-Length` when known. Errors use `ErrorEnvelope`.

Stop/finalize is idempotent. TTL cleanup cannot delete an artifact during an
authorized download.

### 21.4 Recording action map

```text
RecordingActionEvent:
  contract_version: Literal(1)
  recording_id: RecordingId
  request_id: RequestId
  transaction_id: TransactionId
  action_index: int[0..19]
  action: String[1..64]
  target_class: String[1..64]
  target_digest?: String[16..128]
  base_state_id: StateId
  successor_state_id?: StateId
  dispatched_at?: Timestamp
  lane: Lane
  execution_path: String[1..128]
  dispatch_status: DispatchStatus
  verification_status: VerificationStatus
  confidence?: float[0..1]
  expectation_types: List<String[1..64]>[0..20]
  media_time_ms?: int[0..]
  sensitive_payload_redacted: Literal(true)
```

No raw target text, typed text, clipboard content, JavaScript, or sensitive
expected value appears in the action map.

Each recording owns a unique directory. Writer subprocesses receive only that
directory, recording ID, and stream contract. Download ZIP creation uses a
unique temporary output. A writer failure marks the stream and recording
partial or failed; it does not abort an unrelated action unless recording was
an explicit precondition, in which case the action reports that precondition
failure. On service shutdown, managers receive bounded finalization, then
orphaned writers are terminated and the final artifact status is recorded.

<a id="idempotency-contracts"></a>
## 22. Idempotency contracts

### 22.1 Canonical request hash

The canonical hash is SHA-256 over the RFC 8785 JSON Canonicalization Scheme
encoding of the normalized request after defaults are applied. Fields are
excluded only when this contract explicitly marks them transient. `request_id`,
admission timestamps, bearer values, and trace IDs are transient. Array order
is preserved; set-like arrays are normalized by their field-specific canonical
order before encoding.

### 22.2 Record

```text
IdempotencyStatus = Enum("reserved", "running", "completed")

IdempotencyRecord:
  contract_version: Literal(1)
  principal_hash: String[16..128]
  route: String[1..256]
  idempotency_key: IdempotencyKey
  canonical_request_hash: String matching ^[a-f0-9]{64}$
  service_instance_id: ServiceId
  reservation_id: String[1..128]
  status: IdempotencyStatus
  transaction_id?: TransactionId
  created_at: Timestamp
  expires_at: Timestamp
  completed_response?: StoredJsonResponse

StoredJsonResponse:
  http_status: int[200..599]
  content_type: Literal("application/json")
  body_utf8: String with UTF-8 length 1..67108864 bytes
  encoded_bytes: int[1..67108864]
  sha256: String matching ^[a-f0-9]{64}$
```

`body_utf8` preserves the exact validated serialized P1-09 coordinator result
payload produced by the execution owner, before a transport envelope is added,
up to the configured idempotency-result ceiling. `http_status` preserves the
status P1-11 must use when it wraps that payload. `encoded_bytes` and `sha256`
must match the stored owner payload. Sensitive request payloads are not added
to the response merely for idempotency storage.

### 22.3 Operations

```text
IdempotencyReserveResult = oneof
  NewReservation:
    outcome: Literal("new")
    record: IdempotencyRecord
  JoinExisting:
    outcome: Literal("join")
    reservation_id: String[1..128]
    transaction_id?: TransactionId
  ReplayCompleted:
    outcome: Literal("replay")
    response: StoredJsonResponse
  Conflict:
    outcome: Literal("conflict")
    error: ErrorObject
```

A duplicate running request joins when possible. A completed duplicate returns
the stored coordinator payload with only the replay indication changed:
action-transaction replays set `data.replayed_result=true`; other JSON replays
append a `WarningObject(code="replayed_result")`. All underlying transaction,
action, cleanup, epoch, warning, and successor fields remain identical to the
stored owner payload. An unknown mutation outcome is replayed as unknown;
native dispatch never runs again.

If a reserved or running owner reaches `expires_at` without publishing a
result, the store atomically fences it as a completed uncertainty tombstone.
The tombstone is retained for one configured idempotency TTL before removal, so
waiters receive an honest terminal result and a late owner cannot overwrite it.

<a id="audit-trace-and-metric-contracts"></a>
## 23. Audit, trace, and metric contracts

### 23.1 Sensitive-data boundary

Sensitive by default:

- screenshots, zooms, node crops, and recording media;
- accessibility and DOM names, descriptions, values, and text;
- typed text and clipboard content;
- browser URLs, cookies, DOM text, JavaScript source, and JavaScript results;
- application titles, document names, bearer tokens, service credentials,
  native handles, provider object tokens, and storage paths.

Ordinary logs, traces, metrics, audits, warnings, error details, diagnostics,
and recording action maps MUST NOT contain those values. Public API responses
may contain them only when the caller has the required scope and policy allows
the specific field. Protected semantic values remain redacted through inspect,
read-text, waits, successors, and verification.

Password managers, credential prompts, secure-input surfaces, lock screens,
system authorization dialogs, and other configured protected targets are
denied before dispatch with `protected_target`. Debug scope never implies
action scope and debug endpoints emit no input.

The listener enforces the configured body limit before JSON parsing,
rate-limits expensive capture, traversal, verification, recording, clipboard,
and JavaScript operations, and retains bearer authentication under any network
binding policy.

### 23.2 Audit event

```text
AuditEvent:
  contract_version: Literal(1)
  event_id: String[1..128]
  timestamp: Timestamp
  principal_hash: String[16..128]
  request_id: RequestId
  transaction_id?: TransactionId
  action_index?: int[0..19]
  route: String[1..256]
  target_class?: String[1..64]
  lane?: Lane
  execution_path?: String[1..128]
  result_category: String[1..128]
  state_ids: List<StateId>[0..32]
  recording_ids: List<RecordingId>[0..32]
  redaction_status: Literal("redacted")
  safe_details: JsonSafeObject
```

Privileged mutation audit events are append-only.

### 23.3 Trace attributes

Allowed attributes are identifiers, action type, lane, execution path,
duration, counts, resource-key class, worker slot/generation, and result
categories. Values from screenshots, UI text, typed text, clipboard,
JavaScript, bearer tokens, native handles, document titles, or URLs are
forbidden.

Every action trace contains spans for applicable stages:

```text
http.admission
state.hydrate
reconciler.plan
scheduler.wait
verifier.baseline
adapter.dispatch
provider.readback
successor.capture
verifier.join
successor.diff
http.response
```

Conditional stages are omitted, not emitted as fake zero-duration work.

### 23.4 Metric labels

Metric labels MUST be bounded enums or low-cardinality categories. Request,
state, root, transaction, run, recording, target, title, URL, and principal IDs
MUST NOT be metric labels.

<a id="canonical-adapter-route-contracts"></a>
## 24. Canonical adapter-route contracts

New-service convenience routes validate their transport, construct exactly
one canonical action, and call the same coordinator. They cannot call platform
adapters directly. These routes exist only in `computer_controller/`; the
same paths in the existing Computer Use service, where present, are unrelated
and unchanged.

| Route | Canonical translation |
|---|---|
| `POST /accessibility/action` | one semantic action in `/actions` |
| `POST /mouse/click` | one target-bearing `click` |
| `POST /mouse/moveTo` | one visual `move_pointer` |
| `POST /mouse/drag` | one visual `drag` |
| `POST /mouse/scroll` | one semantic or visual `scroll` |
| `POST /keyboard/type` | one semantic or focused visual `type_text` |
| `POST /keyboard/keyPress` | one `key_press` |
| `POST /keyboard/hotkey` | one `hotkey` |
| `POST /keyboard/keyDownUp` | one paired `hold_key` |

Model-originated adapters require `state_id` and an explicit compatible target.
Current-pointer click, parser-index click, bounding-box conversion, and
input-producing debug routes have no version-1 Computer Interaction contract.

`GET /test`, `POST /test-mouse`, `/screenshot/convertBoundingBox`, production
`/debug/testClick`, public representation-detail modes, and synthetic-cursor
options are not exposed by the new service. Their presence or behavior in an
existing service is outside this contract.

Cross-request key-down/up or mouse-down/up routes are not part of the new API.
`POST /keyboard/keyDownUp` is a paired transaction adapter and cannot leave
input held after the request boundary.

<a id="endpoint-inventory-and-scope-matrix"></a>
## 25. Endpoint inventory and scope matrix

All JSON responses use `SuccessEnvelope<T>` or `ErrorEnvelope`.

| Method and route | Request | Success data | Required scope |
|---|---|---|---|
| `GET /health/live` | none | `LiveData` | authenticated admission |
| `GET /health/ready` | none | `ReadyData` | authenticated admission |
| `GET /accessibility/capabilities` | none | `AccessibilityCapabilitiesData` | `computer.observe.semantic` |
| `GET /screenshot/capabilities` | none | `VisualCapabilitiesData` | `computer.observe.visual` |
| `GET /accessibility/diagnostics` | none | `AccessibilityDiagnosticsData` | `computer.debug` |
| `GET /debug/inputConfig` | none | `InputConfigData` | `computer.debug` |
| `GET /debug/validKeys` | none | `ValidKeysData` | `computer.debug` |
| `GET /accessibility/windows` | `RootQuery` | `RootListData` | observation scope for returned lane |
| `GET /accessibility/roots` | `RootQuery` | `RootListData` | observation scope for returned lane |
| `GET /accessibility/applications` | none | `ApplicationListData` | `computer.apps.manage` |
| `POST /accessibility/applications/launch` | `ApplicationLaunchRequest` | `ApplicationLaunchData` | `computer.apps.manage` |
| `POST /accessibility/applications/{id}/terminate` | `ApplicationTerminateRequest` | `ApplicationTerminateData` | `computer.apps.manage` |
| `POST /accessibility/windows/{root_id}/state` | `WindowStateRequest` | `WindowStateData` | `computer.apps.manage` |
| `GET /screenshot/` | `VisualCaptureQuery` | `VisualCaptureData` | `computer.observe.visual` |
| `GET /screenshot/screen` | none | `ScreenGeometryData` | `computer.observe.visual` |
| `POST /screenshot/zoom` | `ZoomRequest` | `ZoomData` | `computer.observe.visual` |
| `POST /screenshot/node-crop` | `NodeCropRequest` | `NodeCropData` | both observation scopes |
| `GET /artifacts/{artifact_id}` | none | artifact bytes | artifact's bound scope and owner |
| `POST /accessibility/snapshot` | `SemanticObserveRequest` | `SemanticObserveData` | `computer.observe.semantic` |
| `POST /accessibility/search` | `SemanticSearchRequest` | `SemanticSearchData` | `computer.observe.semantic` |
| `POST /accessibility/expand` | `SemanticExpandRequest` | `SemanticExpandData` | `computer.observe.semantic` |
| `POST /accessibility/inspect` | `SemanticInspectRequest` | `SemanticInspectData` | `computer.observe.semantic` |
| `POST /accessibility/read-text` | `SemanticReadTextRequest` | `SemanticReadTextData` | `computer.observe.semantic` |
| `POST /accessibility/wait` | `SemanticWaitRequest` | `SemanticWaitData` | `computer.observe.semantic` |
| `POST /actions` | `ActionTransactionRequest` | `ActionTransactionData` | lane action scope plus operation-specific scopes |
| `POST /clipboard/read` | `ClipboardReadRequest` | `ClipboardReadData` | `computer.clipboard.read` |
| `POST /clipboard/write` | `ClipboardWriteRequest` | `ClipboardWriteData` | `computer.clipboard.write` |
| `POST /recording/start` | `RecordingStartRequest` | `RecordingData` | `computer.record` |
| `POST /recording/stop` | `RecordingIdRequest` | `RecordingStopData` | `computer.record` and owner |
| `POST /recording/status` | `RecordingIdRequest` | `RecordingData` | `computer.record` and owner |
| `POST /recording/download` | `RecordingIdRequest` | ZIP bytes | `computer.record` and owner |
| `POST /recording/limits` | `{}` | `RecordingLimitsData` | `computer.record` |

<a id="data-flow-schema-ownership"></a>
## 26. Data-flow schema ownership

Every architecture arrow has one schema owner:

| Data flow | Normative schemas | Owning module |
|---|---|---|
| Client ↔ FastAPI | Sections 5–12, 20–21, 25 | `api` |
| API → coordinator | `RequestContext`, public normalized request | `core.coordinator` |
| Coordinator → reconciler | `TransactionExecutionPlan`, `ReconcileResult` | `core.reconciler` |
| Coordinator ↔ scheduler | `Lease*`, `EpochAdvance*`, `PhysicalInput*` | `core.scheduler` |
| Coordinator ↔ state stores | `StateStore*`, state records, eviction event | `core.states` |
| Coordinator ↔ verifier | `VerifierJob`, `VerifierBaseline`, `VerifierCompletion` | `core.verifier` |
| Supervisor ↔ AX worker | `AxRequestEnvelope`, `AxResponseEnvelope`, command unions | `workers.ax_protocol` |
| Coordinator ↔ platform adapters | `Adapter*Request`, `Adapter*Result` | `platform` |
| Computer Interaction ↔ Browser Use | `BrowserAdapterRequest`, `BrowserAdapterResponse` | `integrations.browser_use` |
| Coordinator ↔ Recording | `RecordingActionEvent`, recording lifecycle models | `integrations.recording` |
| Coordinator ↔ idempotency store | `IdempotencyRecord`, reserve result | `core.idempotency` |
| Components → audit/telemetry | `AuditEvent`, allowed trace/metric fields | `core.observability` |

No component may create an alternate untyped dictionary contract around its
owner.

<a id="versioning-and-compatibility"></a>
## 27. Versioning and compatibility

- Version 1 schemas are closed.
- Adding an optional response field is backward compatible but must update this
  document and generated OpenAPI snapshots.
- Adding a required request field, changing a default, narrowing a range,
  changing enum meaning, or changing a discriminator is breaking.
- Unknown request fields remain rejected even when a future server knows them;
  clients opt into future contract versions explicitly when versioning is
  introduced.
- Internal `contract_version` mismatch fails before native dispatch.
- Stored state and idempotency records are valid only for their service
  instance and contract version.

<a id="required-implementation-and-conformance-artifacts"></a>
## 28. Required implementation and conformance artifacts

Implementation is contract-ready only when the repository contains:

1. strict Pydantic models for every public JSON request and response;
2. discriminated Pydantic unions for `Action`, `Target`,
   `VerificationCondition`, and internal command/result unions;
3. generated OpenAPI 3.1 checked into or snapshot-tested by CI;
4. typed dataclasses or Pydantic models for all internal boundaries;
5. canonical request-hash tests shared by idempotency callers and store;
6. JSON serialization round-trip tests for every success, error, action,
   evidence, worker command, and adapter result variant;
7. schema tests that reject unknown fields, invalid unions, NaN/infinity,
   over-limit strings/lists, wrong-lane targets, and mixed expectation
   placement;
8. golden tests ensuring sensitive values never serialize into warnings,
   errors, traces, metrics, audits, action maps, or diagnostics;
9. canonical-adapter tests proving each route creates the expected one
   canonical action and never calls an adapter directly;
10. fault tests proving an uncertain mutation advances epochs, is not replayed,
    reports cleanup independently, and preserves affirmative dispatch facts
    when verification fails.

These artifacts, together with the behavioral and architecture documents,
form the release gate for the new Computer Interaction service.
