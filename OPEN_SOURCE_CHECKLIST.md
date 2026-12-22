# Open source readiness checklist

This checklist applies to the current GitHub migration branch. Completed items describe this branch, not the previous GitHub snapshot. NVIDIA's formal open-source and release reviews remain required.

## Controllers source migration

- [x] Import the latest `main-ax` tracked-file snapshot into `controllers/`, with source provenance, renamed component packages, and SPDX sidecars.
- [x] Add GitHub tests and manual native Linux/Windows build workflows; retain TLS, authentication, and signed manifest compatibility.
- [x] Include first-party notices and available dependency attribution in staged controller packages.
- [x] Complete new binary inventories, corresponding-source delivery, upstream notice corrections, applicable replacement/relinking rights, and release approval before publishing migrated controller binaries. See the [v0.0.1 controller release evidence](third_party/inventories/controllers/V0.0.1_RELEASE_REVIEW.md).

## Ownership and governance

- [x] Import community policies and GitHub issue and pull-request templates.
- [x] Confirm named maintainers and GitHub handles in `MAINTAINERS.md`.
- [x] Add `.github/CODEOWNERS` after teams and ownership paths are confirmed.
- [ ] Configure branch protection, required checks, external pull-request restrictions, and review permissions.
- [ ] Confirm the public repository URL, description, topics, and support policy.

## Licensing and dependencies

- [x] Import the Apache License 2.0 and project notice.
- [ ] Confirm outbound licensing and complete NVIDIA legal review.
- [ ] Add or review SPDX identifiers and sidecars for NVIDIA-authored files.
- [x] Refresh Go and npm dependency inventories from the current source and lock files; include missing separately installed components.
- [x] Collect upstream notices for the configured Go 1.26.12 release toolchain, declared Go modules, and vendored browser code.
- [x] Collect upstream notices and artifact evidence for the ten reported services v0.1.0 license findings; document component and license corrections in `third_party/inventories/controllers/README.md`.
- [x] Inspect all three services v0.1.0 archives; retain notices under `third_party/licenses/` and artifact coverage and Rust source-reference records under `third_party/inventories/controllers/`.
- [x] Collect defined licenses and attribution under `third_party/licenses/`, with agent image additions and source-delivery evidence under `third_party/inventories/agent-image/`.
- [x] Deliver added-software sources and base source supplements inside the agent image; document NVIDIA-hosted base sources and GPL/LGPL use in `agent/docs/container-publishing.md`.
- [ ] Configure `NGC_API_KEY` for the GitHub agent container checks and complete the separate release review and signing steps.
- [ ] Resolve missing SDK permission/copyright notices, conflicting PyMsgBox declarations, unreported package versions, and the Windows liblzma license; confirm reference notices against release builds.
- [ ] Record the nine required services OSRB bug IDs and decisions; confirm the Google SBOM correction against the scanner's exact artifact.
- [ ] Obtain matching distribution sources, patches, and notices for service libraries; verify applicable source delivery, LGPL replacement/relinking rights, and GCC Runtime Library Exception conditions.
- [ ] Complete service SBOMs, repeat license scans, and include notices and source information in service release archives; regenerate checksums and signed manifests for changed archives.
- [ ] Resolve and review distribution-specific license entries, OS image packages, and transitive Python dependencies for each shipped image.
- [x] Include legal files, dependency inventories, and the collected license tree in GitHub release packaging; validate the generated archives before publication.
- [ ] Review binary assets, video, Git LFS use, development images, and container features for redistribution.
- [ ] Run source, secret, credential, personal-data, binary, and license scans on the final tree and history.

## Internal dependencies and public usability

- [x] Use GHCR for the default native agent image and GitHub Releases for VM service packages.
- [ ] Before advertising the optional Codex runtime, verify the [separately published image](agent/docs/container-publishing.md) and its signature using the default CLI image selection.
- [ ] Replace or clearly document internal model endpoint defaults and environment-specific parser deployments.
- [ ] Publish or mirror agent images and signatures while preserving mandatory image verification.
- [x] Resolve VM service packages from GitHub Releases while preserving required archive/manifest verification.
- [ ] Publish service archives with their original signed manifests and validate a live GitHub deployment.
- [x] Update installer download paths and release packaging for GitHub assets; verify publication and live installation before release.
- [ ] Review historical docs, fixtures, help text, and logs for internal URLs and environment-specific assumptions.
- [ ] Document and test a fully public setup using available images, signed services, and model providers.

## GitHub delivery

- [x] Import GitHub Actions CI and release workflow templates.
- [x] Retain the cognitive-complexity limit of 15 and documentation dependency checks.
- [x] Import Dev Container configuration and local `act` instructions.
- [ ] Validate GitHub-hosted CI on the current codebase.
- [ ] Configure the release workflow's self-hosted runner labels and permissions.
- [x] Import and refresh the inventories and license tree required by release packaging.
- [ ] Validate the four Linux/macOS x86-64/ARM64 release archives and checksums.
- [ ] Configure release provenance and signing.
- [ ] Publish the [Fern handbook](hosted_docs/README.md) using [publish-docs.yml](.github/workflows/publish-docs.yml) after domain approval. Verify anonymous access and the quickstart at the production URL, then update the repository homepage and retire the legacy GitHub Pages site.
- [x] Remove GitLab CI configuration and CI-only Sonar jobs; retain GitHub Actions workflows.

## Validation

Run the current Go tests, vet, build, lint, complexity checks, documentation audit, dependency regression checks, and documentation build before publication. Exercise the public signed-image and service-package paths separately. Importing these templates does not establish release readiness or complete a security assessment.
