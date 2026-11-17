# Agent monitoring portal

The CLI embeds this monitoring and task-control portal. Run `go run . portal` from the repository
root. See the [operator guide](../../hosted_docs/docs/docs/portal.mdx).

`Source` reads registered sandboxes through the existing `harnesscli` interface.
It limits concurrent reads to four, keeps agent failures separate, and omits
private checkpoints from task and event responses. Each HTTP request has a
25-second read timeout. The browser refreshes every 15 seconds without overlapping
refreshes of the same resource. The initial event load reads the latest 100
events; later loads use the agent's sequence cursor.

The frontend uses browser APIs and has no runtime package dependencies. HTML,
CSS, JavaScript, and the icon are embedded in the Go binary. Do not add external
scripts or interpolate agent text into HTML.

Run backend and concurrency checks:

```bash
go test -race ./internal/portal ./internal/harnesscli
```

Run browser checks with the same test-only tool version as CI:

```bash
npm install --prefix /tmp/portal-browser --ignore-scripts --no-audit --no-fund playwright@1.61.0
/tmp/portal-browser/node_modules/.bin/playwright install chromium
NEMOCUA_PORTAL_PLAYWRIGHT=/tmp/portal-browser/node_modules/playwright \
  go test ./internal/portal -run '^TestPortal.*Browser$' -count=1 -v
```

Set `NEMOCUA_PORTAL_CHROMIUM` to an existing Chromium executable to use it instead
of downloading the test browser. Set `NEMOCUA_PORTAL_SCREENSHOT` to save a fixture
screenshot. The browser test covers authentication, filtering, pagination, task
details, event rendering, untrusted text, mobile layout, connection failures,
and the empty workspace. The controls browser test exercises start, feedback,
approve/deny, pause/resume, corrections, stop confirmation, drafts, and errors.
Tests use fixtures and do not require live sandboxes.

`Controller` calls the existing CLI handlers. Mutations require the HTTP-only
session plus an action token issued at login, JSON input, a bounded body, and an
idempotency key. The HTTP handler returns a tracked operation immediately; the
agent action uses the server lifetime and a three-minute deadline, independently
of the browser request. The operation queue serializes actions per agent and
keeps results for 30 minutes (up to 4096 records). It is not durable across a
portal restart. The browser polls operations and refreshes authoritative task data.

Request IDs bind answers and decisions to their existing task requests. The host
MCP broker supplies authoritative approval details. Argument display strings are
formatted with Go `json.Number` to preserve values that JavaScript cannot
represent exactly. Task response forms retain drafts and cursor position across
background refreshes. Start/correction dialogs retain input after an error.

If action status polling fails, the browser retains the operation ID and retries
status reads, including after a page reload. A missing operation record ends
tracking with an unknown-outcome notice; inspect task state before sending
another action. The browser does not replay the action.
Sandbox linking uses the operation context for policy locks, configuration
repair and relay reconciliation, so cancellation also reaches these steps.

Monitoring reads require the session cookie and the login-issued token header.
Cookies are shared across ports; the token stays in origin-scoped sessionStorage
so a cookie received by another loopback service does not grant read access.
