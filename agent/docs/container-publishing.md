# Agent container publishing evidence

This record applies to the current `agent/Dockerfile` on Linux AMD64 and ARM64.
It covers the agent image. Services archives and the extra layers built by the
Go CLI's sandbox provisioning have separate inventories and release reviews.

## Requirements and evidence

| Requirement | Implementation and evidence |
| --- | --- |
| Defined licenses for all added packages | [License registry](../compliance/licenses.json), 100 reviewed package/version identities. SPDX expressions are checked against defined license and exception IDs. No unknown or indeterminate expressions pass. |
| Terms for incorporated native code | [Source plan](../compliance/source-plan.json), 19 native components, wheel notices, and publisher SBOM declarations. Selected FreeType FTL and zstd BSD options are explicit. |
| GPL/LGPL use and NVIDIA connections | [Use and linking report](../compliance/COPYLEFT_USAGE.md). Source-package copyright terms retain their per-file scope. |
| Approved managed base | Ubuntu 24.04, approval reference Bug 4960044, from `nvcr.io/nvidia/base/ubuntu`. Build tag below. |
| Source delivery | Sources for additions and base-version supplements are shipped inside each final image. The NVIDIA-hosted base source archive covers the other base versions. Locations are below. |
| Attribution delivery | Repository [THIRD-PARTY.txt](../../THIRD-PARTY.txt); inside the image at `/THIRD-PARTY.txt` and `/opt/nemocua/open-source/THIRD-PARTY.txt`. Original license files are retained. |
| Source file notices | Imported NVIDIA source headers and added sidecars; upstream source archives retain their own headers and notices. `check-licenses.py` checks project headers and retained upstream hashes. |
| Public repository layout | Existing root LICENSE, NOTICE, README, CONTRIBUTING, SECURITY, SUPPORT, and third-party records were checked against the NVIDIA PLC OSS template. Existing project policy is retained. No template placeholders or new support promises are introduced. |
| Automatically accessed materials | Exact required notice in root and agent READMEs, with retrieval locations. User-selected model services and MCP servers retain their own terms. |
| Build verification | `check-publishing.py` validates defined expressions, exact package identities, source presence and hashes, base source manifest, and attribution. Native container CI also tests source readability as UID 10001. |

## Approved base

The Dockerfile uses this exact `FROM` reference:

```dockerfile
FROM nvcr.io/nvidia/base/ubuntu:24.04 AS base
```

Both packaging and runtime stages derive from that stage. The `24.04` tag can
change. The retained image inventory records the exact base digest used in the
last verified builds; refresh that evidence when the resolved base changes. The approval reference
was supplied for Ubuntu 24.04; this record does not create or close an approval.
The image's `/opt/nvidia/ubuntu-base-image/` files identify its package versions
and build. Those metadata files alone are not source delivery.

## Source delivery locations

The selected delivery method is source inside the container, with the approved
base sources on NVIDIA hosting. No written offer is used.

| Material | Recipient location |
| --- | --- |
| Agent source and build recipe | [NVIDIA/NemoCUA agent source](https://github.com/NVIDIA/NemoCUA/tree/main/agent); installed `.py` modules under `/usr/local/lib/python3.12/dist-packages/nemocua_agent/`. Use the matching release revision for a shipped image. |
| Unchanged base sources matching 86 binary versions | [NVIDIA base source archive](https://developer.download.nvidia.com/assets/dlfw/cuda_dl_base-26.10-cuda13.4-devel-ubuntu24.04.tar). Its verified package manifest is retained as `NVIDIA_BASE_SOURCE_MANIFEST.txt` inside the image. |
| Six remaining base binaries | Four exact source packages for audit, systemd, xz-utils, and zlib, under `/opt/nemocua/open-source/sources/ubuntu/`. These supplement version differences in the NVIDIA archive. |
| Added Ubuntu packages | `/opt/nemocua/open-source/sources/ubuntu/`, including exact `.dsc`, original archives, and distribution patches for 22 source identities. |
| Added Python packages | `/opt/nemocua/open-source/sources/python/`, 64 source archives verified against `uv.lock`. Vendored Python sources remain in those archives. |
| Native libraries incorporated into wheels | `/opt/nemocua/open-source/sources/native/`, including Pillow libraries, statically linked OpenSSL, and statically linked libffi. |
| Rust source and standard library | `sources/rust-crates/`, `sources/rust-git/`, `sources/rust-stdlib/`, and `sources/rust-stdlib-submodules/`, below `/opt/nemocua/open-source/`. Registry sources have Cargo.lock checksums; compiler and submodule archives use exact commits observed in installed binaries. |
| Supplemental missing license texts | `sources/notice-supplements/` and `licenses/` below the same directory; missing fastmcp/logfire notices are also in the application wheel. |

`SOURCE_INDEX.json` lists all delivered source paths, hashes, and ingestion
origins. Upstream URLs are build-input provenance, not the delivery location.
`SOURCE_LICENSES.json` identifies source-closure licenses and authors. These
records include source-only test and platform dependencies. They are not claims
that every listed source component is linked into the Linux runtime.

`licenses.json` defines 22 SPDX LicenseRefs with exact copyright texts and hashes
for Ubuntu source-package per-file terms. A LicenseRef is a defined set of terms,
not an unknown-license placeholder. Public-domain statements and custom terms
remain verbatim. A broad copyright file does not make every binary GPL licensed.
The linking report gives the runtime distinctions.

The source bundle increases image size by about 0.5 GB before compression. The
source-builder tools are not installed into the final runtime. Source files are
readable by the normal non-root container user.

## Build, export, and release checks

Authenticate to NVCR with a permitted NGC account. Do not place credentials in
the build context. From `agent/`:

```sh
docker login nvcr.io
docker build --pull --no-cache-filter build,runtime,source-bundle \
  --platform linux/arm64 -t nemocua-agent:review .
docker run --rm --read-only --tmpfs /tmp --entrypoint python nemocua-agent:review \
  /opt/nemocua/build-inputs/scripts/check-publishing.py --bundle-dir /opt/nemocua/open-source
docker build --platform linux/arm64 --target publishing-artifacts \
  --output type=local,dest=/tmp/agent-publishing .
python scripts/check-publishing.py --bundle-dir /tmp/agent-publishing
```

Run the same checks for Linux AMD64. The export target provides sources and
notices for inspection without publishing an image. The full final build also
runs the evidence validator. Keep the source index and notices associated with
the exact image digest. Regenerate the repository notices and image records
when the base, APT package versions, or lockfile changes. Builds fail if installed
package identities no longer match the reviewed registry.

Agent CI pulls the current base tag and rebuilds the `build`, `runtime`, and
`source-bundle` stages for both trusted PRs and `main`. This forces fresh APT
installs and source collection. Docker's normal layer cache does not detect APT
repository updates. The wheel export reuses the build already tested in that job.
These checks detect package changes before merge when the updates are available
at PR build time. APT repositories and the base tag can still change between PR
and `main` builds; these settings do not make those inputs reproducible.

Agent CI requires repository or organization secret `NGC_API_KEY`, with read
access to this base. The username is the literal `$oauthtoken`. Configure the
secret before running container CI. Fork PRs run unit/wheel checks but do not receive
NVCR credentials or run the authenticated container job.

## GitHub release publication

Publishing a CLI GitHub Release (`vX.Y.Z` or `vX.Y.Z-dev-vN`) starts native
AMD64 and ARM64 image builds in [Release](../../.github/workflows/release.yml).
Agent CI and release jobs share the
[native image qualification action](../../.github/actions/build-agent-image/action.yml):
fresh APT stages, wheel comparison, container tests, source/attribution checks,
and the installed runtime regression suite. The exact local image that passed
those checks is pushed under a `build-<run>-<attempt>-<arch>` staging tag.

After CLI, controller, and native image builds pass, the publisher checks both
platform digests and the source revision, creates a two-platform index, and
signs and verifies both platform manifests and the index. It uses Cosign 3.1.3,
the CLI's existing trusted public key, the legacy private-signature format,
and `ghcr.io/nvidia/nemocua/signatures`. The release tag is published only after
signature verification. No production signing key reaches a build or PR job.

The release image is `ghcr.io/nvidia/nemocua:<release-tag>`. Stable releases
update `latest` only when GitHub identifies that tag as its latest release and
the release is not marked as a prerelease. Development releases publish only
their version tag. Controller-only `services-v<version>` releases do not publish
agent images. The GitHub Release includes `agent-image.json` with the signed
index digest, both platform digests, source revision, tags, and signature
repository; its checksum is in `checksums.txt`.

Configure these repository or organization Actions secrets before releasing:

| Secret | Value |
| --- | --- |
| `NGC_API_KEY` | Read access to the approved NVIDIA Ubuntu base. |
| `COSIGN_PRIVATE_KEY` | Complete encrypted Cosign key file that matches `security/cosign.pub`. |
| `COSIGN_PASSWORD` | Password for that existing Cosign key. |

For an existing local key, set the key contents and enter the password at the prompt:

```sh
gh secret set COSIGN_PRIVATE_KEY --repo NVIDIA/NemoCUA \
  < "$HOME/.config/nemocua-signing/cosign.key"
gh secret set COSIGN_PASSWORD --repo NVIDIA/NemoCUA
```

GHCR authentication uses the workflow's `GITHUB_TOKEN` with `packages: write`.
For an existing package, grant the `NVIDIA/NemoCUA` repository write access under
the package's **Settings → Manage Actions access**. This applies to both
`nemocua` and `nemocua/signatures`. A separate GHCR PAT is not configured.

Build staging tags can remain after a failed release. Consumer references use
the signed release tag or digest. Existing source-delivery and legal review
requirements still apply; the automation and this document do not grant legal
approval or establish a SLSA provenance attestation.
