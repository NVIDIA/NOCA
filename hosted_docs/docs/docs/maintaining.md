---
title: Maintain and Validate Documentation
description: Regenerate CLI syntax, verify content and rendering, and prepare the hosting handoff.
---

The operator handbook is authored from the GitHub CLI implementation. Command syntax and behavioral claims have separate sources: the built binary supplies public syntax, while handlers/runtime adapters establish support and effects.

## Preview and build

From `hosted_docs`, use the supported Node/npm environment and the locked dependency graph:

```bash
npm ci
npm run build
npm start
```

The default preview is Fern at `http://localhost:3000/nemocua`, matching PR #30's article layout, grouped navigation, search, Latest selector, and page tools. `fern/docs.yml` selects the same shared NVIDIA theme. Authorized Fern login or `FERN_TOKEN` loads it; local NVIDIA-color branding is the fallback.

`npm run build` validates Fern and builds the retained static site. Use `npm run build:static` and `npm run serve -- --host 127.0.0.1` for the existing Docusaurus/Pages output. Its base path is separate from Fern's `/nemocua` path. Check navigation, long tables, diagrams, narrow-screen layout, and media in the frontend being reviewed.

The current GitHub Pages workflow remains a static publisher. The Fern workflows validate PRs, publish previews for documentation PRs from this repository, stage default-branch documentation changes, and validate before production publication on release/docs-only tags or an eligible manual run. Publishing needs the NVIDIA organization's `FERN_TOKEN`; production runs use the `production` GitHub environment. Configure its reviewers and branch/tag rules before publishing.

Local preview and build commands do not publish or establish readiness of the reserved Fern destination, private access policy, shared theme access, or hosting cutover.

## Regenerate the command reference

Build the intended CLI revision from the repository root. From `hosted_docs`, supply that executable's absolute path:

```bash
python3 scripts/render_cli_reference.py --binary '<absolute-cli-path>'
python3 scripts/render_cli_reference.py --binary '<absolute-cli-path>' --check
```

The renderer traverses public help without running normal command handlers. It includes child commands lacking descriptions and omits hidden commands. Edit reviewed semantic notes in the renderer; avoid hand-editing generated syntax. A help entry does not establish runtime support. Keep exposed placeholders and runtime-specific restrictions explicit.

Home-relative flag defaults are displayed with `~` so generated text stays consistent between operator machines and CI. The raw captured help retains the binary's actual output.

## Review content changes

Check artifact authentication before first use; use consistent sandbox/target/task IDs; inspect controller response status as well as CLI exit status. Describe launch acknowledgement, task completion, model availability, and desktop readiness separately. Record source-traced, locally executed, and live-workflow verification in the author evidence ledger.

Do not publish sample output as an executed receipt. Verify full workflow claims using persisted task state, events, result payloads, and required artifact evidence.

## Dependency checks

Run the existing documented security/regression checks when changing the toolchain:

```bash
npm run audit:ci
npm run check:braces-depth
npm run check:fast-uri-host
npm run check:image-size-parsers
npm run check:deepmerge-prototype
npm run check:webpack-path-traversal
npm run check:serve-handler-globs
```

Update inventories/notices with dependency changes. Preserve their distribution scope; lockfile metadata does not establish the complete contents of bundled executables or separately downloaded preview runtimes.

## Routes and publishing

Existing static page routes are retained, including dedicated Codex and Lite entries. Fern exposes the same page slugs under its own base path and Latest version alias. Validate base paths and old links against the production build. A future versioned migration must cover both default-version and explicit-version routes and their fragments.

Prepare a reviewable preview/diff before publishing. Keep a working publisher until the destination, audience/access settings, update trigger, redirects, and rollback path are verified. Local preview, source validation, live task proof, and hosted deployment are separate outcomes.
