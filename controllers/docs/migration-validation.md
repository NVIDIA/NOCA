# Controllers migration validation

## Native build and release automation — 2026-11-05

The controller build workflow now supports manual platform selection and reuse
from CLI and controller-only release jobs. Each release requires native Linux
AMD64, Linux ARM64, Windows AMD64, and macOS ARM64 packages. Only the publishing
job receives the existing signing key; it verifies all four signed manifests
before uploading assets.

| Check | Result |
| --- | --- |
| Controller suite | 195 tests; 6 skipped; no failures. Three later signing/artifact rejection tests also pass in targeted runs. |
| Release package tests | Five tests pass, covering all target selections, archive layout and attribution, signed manifests, archive tampering, missing archives/key, and rejection of a key outside the existing trust anchor. Test signing uses disposable keys. |
| macOS library security tests | Four tests pass, covering code changes, malformed Mach-O inputs, unapproved libraries, missing evidence, and unused Node rejection. |
| Actual ARM64 dylib metadata check | A temporary copy of Homebrew liblzma retains its code/data fingerprint after `install_name_tool` and ad hoc signing; `codesign --verify --strict` passes. The installed library is not changed. |
| Go compatibility and CI checks | `go test ./internal/ciconfig ./internal/vm ./cmd`, `go vet ./internal/vm ./internal/ciconfig`, and the cognitive-complexity limit pass. Tests cover CLI-tag fallback on HTTP 404 and refusal to fall back on authorization errors or invalid release metadata. |
| Workflow and source checks | All three controller/release workflows pass actionlint. New build shell scripts pass `bash -n`. License/provenance, protected-source, and OpenAPI checks pass. |

Full patched native executable builds were not run locally. The macOS native
recipe and its release package still need a complete run on the self-hosted
ARM64 runner. The production signing path was not run. At validation time,
the repository had no `SERVICE_PACKAGE_SIGNING_KEY` Actions secret; configure
the existing private PEM key before publishing a release. Manual builds do not
need this secret. No release or workflow was started during local validation.

## Controller naming refactor — 2026-11-05

The current source root is `controllers/`, with `computer_controller`,
`browser_controller`, and `terminal_controller` packages and executables.
The prior computer implementation is retained under `computer_controller/legacy/`
and excluded from the current computer executable.

| Check | Result |
| --- | --- |
| macOS deployment and API suite | 189 tests; 6 skipped; no failures. |
| macOS computer controller suite | 842 tests; 1 skipped; no failures. |
| Current computer OpenAPI | Matches the stored contract snapshot. |
| Legacy computer, browser, and terminal OpenAPI | Generated from each renamed application; byte-identical to the original snapshots. |
| Local terminal HTTPS check | HTTP 401 without authorization and HTTP 200 with a test token; three Postman assertions passed with reporting disabled. |
| CLI compatibility | VM, command, and CI configuration tests pass. Shell tests resolve both published service executable names and new controller names, including stages with spaces. `go vet ./internal/vm` passes. |
| Source licenses and provenance | All 549 original source paths map to current files. The original import hashes are retained. The 1,115 first-party source/sidecar checks pass. |
| Protected source baseline | 69 reviewed source files; hashes refreshed for the naming refactor. Subsequent content changes remain checked. |
| Build configuration | Both controller workflows pass actionlint. All Python/specification files parse, and shell scripts pass `bash -n`. Windows batch-file CRLF checks pass. Package tests stage the new executable names and retain attribution. |

These results cover source and synthetic package tests on macOS. Native Linux
reruns are blocked by Docker Desktop's required NVIDIA organization sign-in.
The earlier Linux results below apply to the pre-refactor layout. Patched native
binary builds, Windows execution, real desktop input, and release signing still
require platform qualification.

## Original import qualification — 2026-11-04

Validated on 2026-11-04 in the `migrate-services` worktree, based on the imported
`main-ax` revision `207603560390a17e18597ca8d32ab836ab57c7d2`.

| Check | Result |
| --- | --- |
| macOS services suite | 188 tests; 6 skipped; no failures. |
| macOS Computer Interaction suite | 842 tests; 1 skipped; no failures. |
| Native Linux ARM64 services suite | 188 tests; 7 skipped; no failures. |
| Native Linux ARM64 Computer Interaction suite | 842 tests; no failures. |
| Additional macOS archive fixture suite | 3 tests passed on macOS and Linux after adding notice collection to the archive helper. |
| Generated OpenAPI snapshot | Matches the stored snapshot on macOS and Linux. |
| Legacy source and API baselines | Pass on macOS and Linux after removing the `.DS_Store` entry and excluding license sidecars. |
| Go consumer and CI configuration | `go test ./internal/vm ./internal/ciconfig -count=1` passed. Includes exact legacy/monorepo signing ref checks and signature enforcement. |
| Source licenses and provenance | `scripts/check-licenses.py` passes; all 549 imported source paths are present. |
| GitHub workflows and shell syntax | actionlint and bash syntax checks pass. |
| Local live HTTPS API check | Terminal health: HTTP 401 without authorization; HTTP 200 and `status=healthy` with a temporary test bearer token. Three Postman assertions passed. |

The full source suites ran before the additional Mac archive fixture case was
added; that three-test file was then run separately on both platforms. Archive
tests use synthetic binaries and mocked architecture/signature commands. They
check archive contents and notice delivery, not real Mach-O code signing.

Linux checks ran as UID 1000 in a disposable native ARM64 test container, with
the same uv version and hash-checked dependency lock used by CI. A writable home
and executable temporary filesystem were needed by the existing test fixtures.
The container was a test environment, not a distributed product image.

Postman used the actual terminal service on an ephemeral loopback HTTPS port,
with a temporary local certificate and test token. Event reporting was disabled.
The expected HTTP 401 request returned CLI exit code 1 with its assertion passing;
the authorized request returned exit code 0 with both assertions passing. The
server and its process group were stopped after the check. No shared workspace
or API catalog was changed.

Full patched native Linux/Windows executable builds, native macOS release
qualification, and real desktop accessibility/input tests were not run locally.
The build workflow retains the native security checks. Release signing and
publication now run in the separate publishing job described above. The original services checkout
and its local `.DS_Store` changes were left intact.
