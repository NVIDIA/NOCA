# Design guide

**Status:** non-normative implementation reference.

**Document role:** explains the design of the pinned `pi-computer-use`
implementation and the figures derived from it. It provides source material,
not NeMoCUA requirements.

**NeMoCUA documents:**

- [`services-design.md`](../services-design.md) defines the adopted behavioral
  requirements and deliberate differences.
- [`services-architecture.md`](../services-architecture.md) defines the target
  service architecture.
- [`contract.md`](../contract.md) defines implementation-ready interfaces.

This guide identifies the design decisions that shape `pi-computer-use` and
connects the supplied design figures to the current implementation. It is the
conceptual companion to the more implementation-oriented
[architecture reference](./origin_docs/architecture.md).

The figures use a three-part analogy with React's scheduler, reconciler, and
renderer. That analogy describes responsibility boundaries; the package does
not depend on React, and the layers are not three independently deployed
services.

<a id="mental-model"></a>
## Mental model

The public workflow is deliberately small:

```text
find a root -> observe it -> query its saved state -> act from that state
                                               \-> receive one successor state
```

An agent operates a forest of desktop windows, transient desktop surfaces,
and CDP browser pages. A root has an `@rN` ref. Observing it creates an
immutable state with a `stateId`; every element `@eN` belongs to that exact
state. The core then coordinates three responsibilities:

1. the **scheduler** decides when live work may touch a physical resource;
2. the **reconciler** owns observations, element identity, action preparation,
   and change calculation;
3. the **platform renderer** observes and acts through macOS, Windows, or CDP
   mechanisms.

`src/bridge.ts` is the work loop that composes those responsibilities for the
agent-facing tools.

![Three-part architecture and React analogy](./images/design/overall.jpeg)

*Figure 1. Conceptual overview. The agent contract sits above the three core
responsibilities; `bridge.ts` connects them. The platform and transport labels
are conceptual, so the exact current support is recorded below.*

<a id="key-designs-at-a-glance"></a>
## Key designs at a glance

| Design | Decision | Primary implementation |
|---|---|---|
| Narrow agent contract | Expose intent-level tools and hide native AX/UIA/CDP objects | `extensions/computer-use.ts`, `src/contract.ts` |
| Multi-root forest | Represent desktop surfaces and browser pages with one `@rN` root model | `src/bridge.ts` |
| State-scoped identity | Make `@eN` valid only with the `stateId` that issued it | `src/state.ts`, `src/runtime.ts` |
| Resource scheduling | Serialize the same physical resource, but allow independent roots to overlap | `src/runtime.ts`, `src/bridge.ts` |
| Progressive disclosure | Store a complete outline and initially render only a bounded folded view | `src/outline.ts` |
| Checked action transactions | Ground intent, preserve dependent focus, verify, and stop at a known boundary | `src/actions.ts`, `src/bridge.ts`, native helpers |
| Successor reconciliation | Stabilize confident refs and return a small diff when it is trustworthy | `src/view.ts` |
| Fail-closed platform parity | Require explicit cross-platform invariants and honest outcomes | `src/platform/*`, native helpers |

<a id="the-agent-contract-is-above-the-core"></a>
## 1. The agent contract is above the core

`extensions/computer-use.ts` registers eleven tools with Pi:

- root discovery: `find_roots`;
- observation and progressive queries: `observe_ui`, `search_ui`,
  `expand_ui`, `inspect_ui`, and `read_text`;
- mutation and synchronization: `act_ui` and `wait_for`;
- managed CDP work: `launch_browser`, `navigate_browser`, and
  `evaluate_browser`.

The contract carries intent and stable public refs, never native
`AXUIElement`, `IUIAutomationElement`, HWND, or CDP node objects. This keeps the
agent prompt platform-neutral and allows a backend to change its grounding
mechanism without changing the public tool.

The direct action surface is intentionally concentrated in `act_ui`. Separate
public tools for screenshot, click, set-value, or raw computer actions would
split the state and verification rules across multiple paths, so they are not
part of the extension surface.

<a id="scheduler-reconciler-and-platform-renderer-are-separate-concerns"></a>
## 2. Scheduler, reconciler, and platform renderer are separate concerns

The three names in Figure 1 are an ownership model:

### Scheduler

`ResourceScheduler` maintains a promise tail and monotonic epoch per resource.
It answers two questions: which live calls must wait, and whether a state is
still fresh enough to authorize a write. It does not parse UI trees or decide
how an action is delivered.

### Reconciler

The reconciler is spread across small modules rather than one class:

- `state.ts` saves and rehydrates complete observations;
- `outline.ts` normalizes, indexes, searches, folds, and locally expands UI
  trees;
- `actions.ts` validates intent, chooses semantic refs versus coordinates, and
  tracks focus-dependent input;
- `view.ts` stabilizes public refs and computes successor changes.

It decides what the agent's state means. It does not own AX, UIA, capture, or
physical input.

### Platform renderer

`ComputerUsePlatformBackend` is the desktop seam for readiness, root
discovery, observation, actions, text reads, and waits. macOS and Windows
implement the same TypeScript contract through different native mechanisms.
CDP follows a parallel backend path in `src/cdp.ts`, then rejoins the same
root/state/outline contract in `bridge.ts`.

Adding a desktop OS should therefore be primarily a renderer/backend change.
It must not create a second scheduler or a platform-specific agent contract.

<a id="observations-are-immutable-and-request-local"></a>
## 3. Observations are immutable and request-local

There is no session-wide “current tree” that concurrent tool calls may
silently overwrite. `executeTool` looks up the requested `stateId`, restores
its complete observation, and runs the call inside `AsyncLocalStorage`.
Unrelated requests therefore get separate operation state even when Pi issues
them concurrently.

Identity has three scopes:

```text
@rN       session root identity (desktop surface or CDP page)
stateId   one immutable observation and its resource epoch
@eN       element identity inside exactly that observation
```

The TypeScript state store keeps at most 128 observations in insertion order.
The native macOS and Windows helpers each retain eight immutable look records
for native ref resolution. Eviction is explicit: an unavailable state or look
fails with a re-observe instruction instead of resolving a ref against newer
UI by accident.

Saved tool details allow the latest usable desktop observations to be rebuilt
from the active Pi branch when a session starts. That reconstruction restores
state ownership; it does not claim that the external UI has stopped changing.
Epoch validation still protects later live work.

![Saved TypeScript states and native helper look records](./images/design/saved-states-and-native-looks.jpeg)

*Figure 2. The two bounded histories serve different purposes. A cached query
may still use a saved TypeScript outline after its native grounding look has
been evicted; a live native operation must re-observe instead.*

<a id="concurrency-is-per-physical-resource"></a>
## 4. Concurrency is per physical resource

Scheduling by tool name or by whole session would either permit unsafe races
or destroy useful parallelism. The resource key is instead derived from what
the call can physically affect:

```text
desktop-pid:<pid>   all windows and transient surfaces of one desktop process
cdp:<targetId>      one CDP page target
```

Desktop work is process-scoped because focus, menus, and input may cross
window boundaries inside an application. Different processes and different
CDP targets can run concurrently.

The scheduler has three live access modes:

| Mode | Epoch behavior | Typical use |
|---|---|---|
| `read` | Runs in the resource lane and returns its current epoch | New observation |
| `readAt` | Runs only if the saved epoch still matches | State-dependent live read, OCR, or scoped expansion |
| `write` | Checks the base epoch, increments it, then dispatches | Action, navigation, or evaluation |

Incrementing before dispatch is a safety decision. If delivery partially
succeeds and then times out, the base state is already invalidated, so another
mutation cannot replay from it. One concurrent writer wins; the other receives
a stale-state error before it reaches the backend.

Pure cached queries do not need a resource lane. `search_ui`, `inspect_ui`, and
ordinary `expand_ui` operate on the restored outline. OCR escalation and
expansion of a native `truncated` region are live exceptions and use `readAt`.

<a id="complete-trees-are-stored-bounded-views-are-shown"></a>
## 5. Complete trees are stored; bounded views are shown

macOS AX, Windows UIA, and CDP accessibility nodes are normalized into one
outline shape with roles, labels, values, capabilities, geometry, provenance,
and children. The complete parsed outline is saved even though the first
agent-facing rendering is folded to a default depth of two and a budget of 150
nodes.

This enables progressive disclosure without another full capture:

- `search_ui` deterministically ranks cached matches and returns at most twelve;
- `inspect_ui` returns the fields and capabilities of one exact ref;
- `expand_ui` unfolds local context and only performs a scoped native look for
  truncated or known-changed regions;
- `read_text` pages long element text separately from the outline.

Focused nodes, dialogs, sheets, and truncated boundaries are forcibly unfolded
because they are more likely to affect the next decision. If semantic search
finds no useful actionable match and OCR was deferred, the bridge may perform
one epoch-checked OCR escalation and return the resulting state.

![Reconciler input, storage, diff, and output](./images/design/reconciler.jpeg)

*Figure 2. The reconciliation feedback line: native accessibility trees become
stored outlines, and the agent is shown a bounded tree or a compact textual
change view. The figure's history and TTL values are illustrative; the actual
bounds and freshness rules are described in this guide.*

<a id="actions-create-one-checked-successor-state"></a>
## 6. Actions create one checked successor state

`act_ui` accepts one to twenty dependent actions from one base state. It is a
transaction in the agent contract: the call has one base state, owns one
resource write, and returns one final successor observation. It is not a way
to run actions in parallel within a UI resource.

The desktop lifecycle is:

```mermaid
sequenceDiagram
    participant A as Agent
    participant B as bridge.ts
    participant S as ResourceScheduler
    participant R as Reconciler modules
    participant P as Platform backend/helper

    A->>B: act_ui(stateId, actions, expect?)
    B->>R: hydrate state and validate refs
    B->>S: write(resourceKey, baseEpoch)
    S->>S: check epoch, increment before dispatch
    B->>R: prepare targets and focus dependencies
    B->>P: deliver checked action(s)
    P-->>B: worked / didnt / unknown + evidence
    opt semantic postcondition
        B->>P: wait_for condition
        P-->>B: verified / preexisting / failed
    end
    B->>P: capture final observation
    B->>R: stabilize refs and diff from base
    B->>R: save complete successor state
    B-->>A: outcome + compact diff or folded full view + new stateId
```

Each intent is grounded as late as possible. A ref uses the helper-owned native
identity when that identity is credible; otherwise an eligible action may use
coordinates from the image-bearing observation. Coordinates are validated in
that observation's screenshot space and cannot be borrowed from another
state.

Dependent keyboard input preserves focus established by an earlier click in
the same call. When foreground fallback is allowed, actions are dispatched one
at a time so a completed background prefix is never replayed. Strict-headless
desktop calls use the native `actBatch` path and prohibit foreground physical
input.

Backends report `worked`, `didnt`, or `unknown`, plus delivery evidence where
available. A checked `didnt` stops the remaining sequential steps. An optional
`expect` condition verifies a semantic result such as text appearing; failed
verification changes the outcome to `didnt`, while a condition that was already
present is recorded as preexisting rather than evidence that the action caused
it. `setText` results can also be strengthened by comparing the value in the
successor outline.

![Architecture, reconciliation pipeline, and act_ui lifecycle](./images/design/arch-workflow-lifecycle.jpeg)

*Figure 4. End-to-end conceptual lifecycle. In the current implementation the
Pi tool boundary is in-process, not a JSON-RPC WebSocket; the resource lane and
native helper transports provide the execution ordering described above.*

<a id="reconciliation-prefers-small-diffs-but-only-with-credible-identity"></a>
## 7. Reconciliation prefers small diffs, but only with credible identity

After the final observation, `stabilizeRefs` matches successor nodes in two
stages:

1. exact native `wireRef` identity;
2. a unique structural path made from role, subrole, identifier, title, and
   description.

Unmatched nodes receive fresh `@eN` refs. `changesBetween` then produces
`added`, `updated`, and `removed` element records. The agent-facing text shows
this compact diff and the next `stateId`, while the complete successor outline
remains in structured details and the state store.

A diff is an optimization, not a truth requirement. The bridge returns a
folded full view when:

- the root role or subrole changed;
- fewer than 40% of nodes can be matched in a successor larger than eight
  nodes; or
- the patch exceeds 100 changes, or exceeds 20 changes while changing more
  than 65% of the larger tree.

Root appearance, disappearance, and focus information may also arrive as
backend `rootDelta` execution evidence. They are not fabricated as outline
element changes.

![Worked example of the reconciliation process](./images/design/reconcile-worked-example.jpeg)

*Figure 5. A concrete reconciliation from `state-A` to `state-B`: the resource
epoch advances before delivery, native identities preserve existing refs, a
new status receives a fresh ref, and the agent receives a three-change diff
backed by a complete saved successor.*

<a id="platform-mechanisms-vary-behind-enforced-invariants"></a>
## 8. Platform mechanisms vary behind enforced invariants

The current execution backends are:

| Surface | Observation and action mechanism | Transport |
|---|---|---|
| macOS 14+ desktop | AX, ScreenCaptureKit, Core Graphics/AppKit input and cursor overlay | Local Unix-domain socket, helper protocol 6 |
| Windows desktop | UIA, HWND/window capture, and SendInput fallbacks | Child process JSON-lines over stdin/stdout, protocol 4 |
| Managed browser page | CDP accessibility tree, DOM resolution, and input domains | Loopback CDP HTTP discovery and WebSocket |

Linux and mobile adapters shown in the conceptual figures are extension points,
not current package support.

Both native desktop helpers must report architecture version 1 and all seven
required invariants at startup:

- `state-scoped-observations`;
- `bounded-observation-history`;
- `multi-root-forest`;
- `progressive-disclosure`;
- `atomic-physical-input`;
- `concurrent-requests`;
- `transactional-batching`.

The TypeScript process fails closed if a helper omits or changes them. This
defines parity by observable behavior instead of forcing AX and UIA code to
have the same internal structure.

Global physical input is serialized inside the native helper as a second line
of defense. The TypeScript scheduler orders logical work by application or
page; the native lock makes target validation, focus, and physical delivery
atomic against other helper requests.

<a id="reading-the-figures-against-the-code"></a>
## Reading the figures against the code

The pictures are useful architectural maps, but several labels are examples
rather than current contracts:

| Figure shorthand | Current implementation |
|---|---|
| Agent JSON-RPC over WebSocket | Pi calls registered extension tools in-process |
| Linux and mobile drivers | Only macOS, Windows, and managed CDP pages are supported |
| Five snapshots or a 500 ms TTL | 128 insertion-ordered TypeScript observations and eight native looks; epochs and eviction enforce freshness, not a fixed 500 ms TTL |
| `ADD`, `REMOVE`, `UPDATE`, `MOVE`, `FOCUS`, `MODAL`, `TRUNC` diff records | Outline diffs currently emit `added`, `updated`, and `removed`; root/focus evidence is carried separately where available |
| One uniform native batch | Strict-headless desktop calls use native batching; fallback-capable calls preserve focus and execute checked steps individually under one write lane |
| Three physical services | Scheduler/reconciler/renderer are source ownership boundaries composed by `bridge.ts` |

<a id="rules-for-future-changes"></a>
## Rules for future changes

A change preserves the design when it follows these rules:

- keep public `@eN` refs state-scoped and reject cross-state resolution;
- store a complete observation before rendering a bounded view or diff;
- schedule by the physical resource that can be affected;
- advance a write epoch before uncertain external delivery;
- keep cached outline work off live resource lanes;
- preserve focus only within an explicit dependent action transaction;
- prefer native semantics, but trust checked outcomes over advertised
  capabilities;
- fall back to a full view when identity or diff compactness is weak;
- add platform behavior behind the backend seam and required invariant set;
- fail closed when delivery, identity, occlusion, or postconditions cannot be
  established safely.
