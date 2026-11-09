# Computer controller

This is the Phase 1 Computer Interaction runtime. CI packages it as
`computer_controller`, and the all-service runners launch it on port
8000 in place of the legacy `computer-use-service`. The legacy source remains
available, but is not part of the default build or launch.

## Run from source

Install the service-local dependencies, then start it from the repository root:

```bash
python -m pip install -r computer_controller/requirements.txt
NEMOCUA_SERVICE_TLS_CERT_FILE=/path/to/server-cert.pem \
NEMOCUA_SERVICE_TLS_KEY_FILE=/path/to/server-key.pem \
python -m computer_controller.run_server
```

The service defaults to `https://127.0.0.1:8000` for local access through the
host binding `0.0.0.0:8000`. Override the port for standalone launches with:

```bash
COMPUTER_INTERACTION_PORT=18003 python -m computer_controller.run_server
```

Configure bearer admission with `NEMOCUA_SERVICE_AUTH_TOKEN_FILE`.
`NEMOCUA_SERVICE_TLS_CERT_FILE` and `NEMOCUA_SERVICE_TLS_KEY_FILE` are mandatory
for both source and executable launches; startup fails when either file is
missing or invalid. HTTPS clients must trust the CA that issued the configured
server certificate.

For example, query liveness with a bearer token and the issuing CA:

```bash
curl --cacert /path/to/ca.pem \
  -H 'Authorization: Bearer <token>' \
  https://127.0.0.1:8000/health/live
```

Production exposes authenticated health, diagnostics, accessibility observation,
screenshots, artifacts, `/actions`, and mouse/keyboard convenience routes.
Actions require a `state_id` obtained from an observation and an explicit target.
These request and response schemas differ from the legacy Computer Use API.
Use `/docs` or `/openapi.json` for the live contract. Generate or check its
OpenAPI snapshot with:

```bash
python -m computer_controller.scripts.generate_openapi
python -m computer_controller.scripts.generate_openapi --check
```

## Test

```bash
python -m pip install -r computer_controller/requirements-test.txt
python -m unittest discover -s computer_controller/tests -p "test*.py" -v
```

## Build

Linux builds need a C compiler, pkg-config, Cairo and GObject introspection
development headers (Debian/Ubuntu: `build-essential pkg-config libcairo2-dev
libgirepository1.0-dev python3-dev gir1.2-atspi-2.0`; Fedora/RHEL:
`gcc pkgconf-pkg-config cairo-devel gobject-introspection-devel at-spi2-core`).
The build requirements compile PyGObject for the selected Python interpreter.

```bash
python -m pip install -r computer_controller/requirements-build.txt
bash computer_controller/scripts/build.sh
```

The independent artifact is `dist/computer_controller`.

Verify the built artifact with CA-verified HTTPS:

```bash
python -m computer_controller.scripts.verify_artifact dist --smoke \
  --tls-cert-file /path/to/server-cert.pem \
  --tls-key-file /path/to/server-key.pem \
  --tls-ca-file /path/to/ca.pem
```

Windows visual-adapter runtime behavior and qualification requirements are
documented in [docs/windows-visual-adapter.md](./docs/windows-visual-adapter.md).

For a running Linux desktop service, verify HTTPS, authentication, readiness,
discovery and screenshots, then exercise mouse/keyboard and accessibility in a
disposable GTK window:

```bash
python -m computer_controller.scripts.smoke_live_service \
  --token-file /path/to/service-auth-token --ca-file /path/to/ca.pem \
  --desktop-input
```

Run this in the desktop user's X11/D-Bus session. The fixture requires GTK 3
Python bindings (`gir1.2-gtk-3.0`, `python3-gi`) and `xdotool`. Omit
`--desktop-input` for read-only checks.

## Desktop ownership warning

Do not run `computer-use-service` and `computer_controller` as active
input controllers for the same desktop. Their locks are process-local and do
not coordinate.

The all-service runners fix the port at 8000. For a standalone launch, use
`computer_controller/run_service.sh` or its Windows counterpart with the
service dependencies installed in the active Python environment.
