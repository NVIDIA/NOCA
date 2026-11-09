# Agent repository migration

The `agent/` directory was imported from the `main` branch of `nemocua-agent`,
commit `bdde46e2e40d584b3f801f0d81a712529c1112f4`, on 2026-11-03.
The import is a tracked-file snapshot. Earlier commits remain in the original
repository. The original repository was not changed.

On 2026-11-05, the VM transfer and command supervision changes from branch
`relay-on-host`, commit `b816efd6607b42bd8e4c42f45da10cb3515d134a`, were
ported into `agent/`. The feature diff starts at source merge base
`38db11250c89db491bdca1aa943baf224829c0de`. Existing monorepo SPDX headers
were retained, and new files received Apache-2.0 headers. The branch's OAuth
timeout adjustment was omitted because this repository already has separate,
deterministic discovery-timeout and browser-status tests. The missing-relay
message uses the current `nemocua mcp relay <sandbox>` command.

The import includes the Python package, tests and fixtures, documentation,
examples, Docker build files, public signing key, security assessments, LICENSE,
and NOTICE. Local worktrees, Git metadata, build output, credentials, virtual
environments, and untracked files are excluded.

## Development

The Python package name and `nemocua-agent` entry point are unchanged. Run agent
commands from `agent/`, with Python 3.12 and uv 0.12.7:

```sh
uv sync --locked --extra test
uv run --frozen --extra test python -m unittest discover -s tests -v
uv build --wheel
```

`uv.lock` pins runtime and development dependencies. The Docker build exports
the locked runtime requirements, verifies package hashes, and builds the
application wheel separately. The NVIDIA-managed Ubuntu base uses the `24.04`
tag. This tag, build-backend ranges, and APT repositories can change, so separate
builds need not be byte-identical.
A package review check rejects runtime package/version drift.
The repository's agent image inventory records only additions and updates above
the exact Ubuntu base. Regenerate it for each released build.

Both current image stages use Ubuntu 24.04 and its Python 3.12 packages. Ubuntu's
glibc 2.39 meets the documented OpenShell requirement. The earlier Debian-based
image assessments remain historical records.

From the repository root, build a local image with:

```sh
docker build -f agent/Dockerfile -t nemocua-agent:dev agent
docker run --rm nemocua-agent:dev --help
```

The build context must be `agent/`; its `.dockerignore` limits the inputs.
The Go CLI continues to build from the repository root with `go build -o nemocua .`.

## Continuous integration and releases

[Agent CI](../../.github/workflows/ci-agent.yml) runs for agent and workflow
changes on pull requests and pushes to `main`, and supports manual dispatch.
It runs the source tests with coverage, builds and tests a clean wheel
installation, and checks native Linux AMD64 and ARM64 containers. Each native
image runs the regression suite against its installed package. Container checks
also compare the installed application files with the exported wheel.
Linux write-guard tests require Landlock ABI 3+ and libseccomp.

The GitHub agent CI workflow uses the `NGC_API_KEY` secret only to pull the approved
NVCR base. It builds and tests local images and has no image publishing permission
or signing key. Fork PR container jobs are excluded from credential access.

CLI GitHub Releases now also build and qualify native AMD64 and ARM64 agent
images through the same shared qualification action. After CLI, controller,
and native image builds pass, a separate publishing job verifies the platform
digests, signs and verifies both platform manifests and the multi-platform index,
and publishes `ghcr.io/nvidia/nemocua:<release-tag>`. Only that job receives the
Cosign key and password. The trusted public key and CLI verification remain in
place. See [publishing setup and release tags](container-publishing.md#github-release-publication).

Controller source is now under `controllers/`; its independent migration and build
boundaries are recorded in `controllers/docs/repository-migration.md` at repository root.

The [license and attestation audit](license-audit.md) records retained notices,
added SPDX sidecars, wheel license metadata, and the release-signing boundary.

The [publishing record](container-publishing.md) documents in-container source
delivery, the NVIDIA-hosted base sources, GPL/LGPL usage, and attribution.
