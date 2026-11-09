# CLI handbook authoring record

## Source and integration

- Implementation: `NVIDIA/NemoCUA` main at `d0aa9f45d1a60f9feee3283a6e2558e4cbd03354`.
- Working branch: `docs/cli-handbook`.
- Presentation/explanation reference: PR #30 at `07328bc05bf3b30a0c380deea466ed66a8dd601e`, including its four follow-up commits after the initial reference `23c303b5d4a6cca29798a1dc5bf38740b122f645`. The PR's reviewed content and diagrams were adapted to this handbook; CLI behavior follows the implementation revision above.
- The default preview now uses Fern 5.168.0 and PR #30's layout/theme configuration. Docusaurus and its existing package versions remain for the static Pages publisher, which calls `build:static`. The added Fern dependency entries and notices match PR #30. Hosting cutover remains separate.
- CLI, agent image, and signed controller package versions are independent. Source correspondence does not establish the contents of a previously deployed image or controller package.

## Coverage

The handbook has 33 navigation pages, with PR #30's dedicated Fern overview landing page. [The coverage ledger](cli-handbook-coverage.json) maps all 119 non-root public command entries to an owning guide and the generated reference. Hidden entrypoints are excluded from the public inventory; exposed unsupported commands are marked explicitly.

The principal behavior sources are:

- `cmd/sandbox.go`, `cmd/gateway_managed.go`, and `internal/managedgateway/`: gateway and sandbox lifecycle, ownership, and removal scope.
- `cmd/vm*.go` and `internal/vm/`: target creation/registration, signed downloads, SSH trust, platform requirements, and controller lifecycle.
- `cmd/task.go`, `internal/harnesscli/`, and `agent/src/nemocua_agent/`: task/session launch, control, request validation, state, and persistence.
- `cmd/inference.go`, `cmd/router_credentials.go`, and `internal/router/`: provider/alias configuration, API behavior, credential lifetime, and router probes.
- `cmd/mcp*.go`, `internal/mcphost/`, `internal/mcpbroker/`, `internal/relay*/`, and `internal/vmtransfer/`: MCP placement, host relay authorization, and native file transfer.
- `cmd/credentials.go` and `internal/credentials/`: Linux protected credentials, references, migration, and retirement.
- `cmd/guardrail.go` and `internal/guardrail/`: optional input-check service and fail-closed behavior.
- `internal/logview/source.go`: managed log-tail reads persisted task events, separate from process stdout/stderr.
- `internal/sandboxpkg/`: image selection, signing verification, registry credentials, and packaged runtime configuration.

## Executed documentation checks

- Clean locked npm install, zero-vulnerability audit, and all six existing patched-dependency regression checks.
- CLI build, generated-reference comparison across all 119 public entries, and a negative drift probe that correctly rejected a changed command heading.
- 211 CLI shell examples checked for command-path and flag membership without executing their normal handlers.
- Updated `internal/ciconfig` tests.
- Production Docusaurus build with internal-link checks.
- Headless Chrome traversal of all 34 static routes and 33 Fern pages, internal page/fragment links, referenced images, and all 18 static / 17 Fern Mermaid diagrams.
- 390px viewport checks of the landing page, autonomous quickstart, command reference, and Fern agent overview/compaction pages; no document-wide horizontal overflow.
- Original documentation routes retained, including dedicated Codex and Lite pages.

These checks establish source correspondence, syntax, build integrity, navigation, and rendering. They do not establish successful installation on a fresh host or completion of a live VM/controller/model task.

## Next qualification

Choose an isolated supported host and intended artifact/provider versions. Follow onboarding as a fresh reader, then inspect task status, events, result payload, screenshot evidence, and resource cleanup. Keep those receipts with exact versions. Verify a separate Lite request history and controller response status. Additional platform/runtime paths need their own qualification before claiming parity.

Prepare the final framework/hosting integration with the open Fern work, preserving the working publisher and old URLs until its destination and access settings are verified. Publishing is not part of this local authoring result.

## PR #30 appearance update

The user requested matching PR #30's appearance. Fern is now the default `npm start` preview. It uses the same pinned CLI, runtime renderer, shared theme selector, header identity, Latest version, and four top-level navigation labels. The reference overview and hash-verified demo are reused. Expanded CLI guides and the generated command reference remain intact.

Private shared-theme access is unavailable in the authoring environment. Local light/dark NVIDIA-color branding provides an accessible fallback; it is not a claim that the authenticated global theme was verified. The preview and legacy static publisher use separate base paths.

## PR #30 follow-up integration

The four follow-up commits through `07328bc05bf3b30a0c380deea466ed66a8dd601e` are adapted on `docs/cli-handbook`; their Git commits are not merged or cherry-picked. They add Fern's `nvidia` organization/instance, four validation/preview/staging/publishing workflows, six native-agent internals pages, navigation, the retitled message-schema image, and the inference label correction.

The workflows retain the upstream contents. New pages use `.md` so they work in both the Fern preview and the retained static publisher; both navigation systems include them. The overview clarifies opt-in tool pre-approval and model capability requirements, and its diagram flows vertically for narrow viewports. Existing CLI guides, the 119-command reference, dependency versions, and runtime source are preserved.

The retained Pages and documentation CI checkouts also hydrate Git LFS, matching the new Fern workflows so a fresh checkout contains the demo media rather than its pointer.

PR #30's earlier history differs from the selected main revision in nine native-agent source files, including transfer and command-supervision implementations. Those runtime differences are outside this documentation sync. The imported explanations describe the selected main implementation, including host-relayed transfers, explicit overwrite approval, and command-descendant supervision.

Agent behavior is checked against the selected source under `agent/src/nemocua_agent/`: `executor.py` and `orchestrator.py` for approvals/recovery, `config.py` and `compaction.py` for compaction thresholds, and `lite.py` for response/history bounds. This source check does not qualify a deployed agent image.

All six documentation-related workflow files pass actionlint; Fern configuration/MDX/strict-link checks, the static build, `go test ./internal/ciconfig`, and the 119-command reference comparison also pass. Fern publishing, authenticated shared-theme access, published redirect history, GitHub secret configuration, and production environment protection are not exercised by local validation.

## Main synchronization on 2026-11-09

Merged main at `d0aa9f45d1a60f9feee3283a6e2558e4cbd03354`, including the controller source migration and native release builds. The merge applied without conflicts. PR #30 remained open at the previously integrated `07328bc05bf3b30a0c380deea466ed66a8dd601e`; no newer PR content was available at this sync.

Updated controller archive names, release-tag lookup and fallback, release platform coverage, the macOS executable name, and source provenance to match the merged implementation. The CLI guide stays under Using NeMoCUA and the generated command catalogue stays under Reference. Controller source/build code and release workflow changes come from main.

The reference renderer now normalizes home-relative flag defaults to `~`. Regeneration from the merged CLI covers 119 entries; a simulated CI home produces identical text, while a real default-path change still produces drift. Raw capture output remains unchanged.

Documentation builds, audit, all six dependency regressions, actionlint, CLI compilation, and the reference check pass. Targeted browser checks verify the updated controller guide and requirements in both renderers at desktop and 390px widths. `internal/ciconfig` tests pass. The local `TestManagedSSHBaselineParsesWithOpenSSH` failure reproduces on unmodified main, including outside the sandbox; no SSH runtime or test changes are made for this documentation sync.
