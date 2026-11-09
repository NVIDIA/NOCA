> Historical source-repository design record. Current builds use the monorepo
> GitHub workflows; the GitLab pipeline and Pages deployment were not imported.

# Dev Tag Pages Design

Date: 2026-04-22

## Goal

Support version tags with a `-dev` suffix, such as `0.0.57-dev` or `v0.0.57-dev`, in `.gitlab-ci.yml`, and publish their executables and helper scripts separately from stable builds on the GitLab Pages download site.

The page must list both stable and dev artifacts at the same time.

## Scope

In scope:

- update the shared GitLab CI tag rule so `-dev` tags trigger the same build and deploy jobs
- classify each tag pipeline as either stable or dev
- publish stable and dev artifacts into separate directories under `public/`
- update `index.html` to render separate stable and dev download sections
- preserve the previously published site content during the `pages` job so a dev publish does not wipe stable content, and vice versa

Out of scope:

- changing artifact storage to GitLab Releases or Package Registry
- enforcing branch policy for when `-dev` tags may be created
- redesigning the site beyond the stable/dev split

## Constraints

- Stable and dev artifacts must not overwrite each other.
- Existing stable tag behavior must continue to work for tags like `v0.0.57`.
- Dev tags must work for both `0.0.57-dev` and `v0.0.57-dev`.
- The solution should stay within the current GitLab Pages deployment model.

## Current State

Today:

- `.version-tag-rule` only matches `^v?\d+\.\d+\.\d+$`
- the `pages` job always publishes into:
  - `public/windows`
  - `public/linux`
  - `public/linux-arm64`
  - `public/scripts`
- `index.html` only has stable download sections
- each pages deployment rebuilds `public/` from scratch, so only the most recently deployed content is available

This means `-dev` tags are ignored, and even if they were accepted, dev and stable outputs would collide in the published site.

## Approved Approach

Use separate stable and dev directories and make the `pages` job preserve the previously published site before overlaying the current tag’s outputs.

This is the smallest change that satisfies the requirement to show both stable and dev downloads at once.

## CI Design

### Tag Rule

Update the shared version-tag rule to match both stable and dev tags:

- stable: `v0.0.57`, `0.0.57`
- dev: `v0.0.57-dev`, `0.0.57-dev`

Planned regex:

`^v?\d+\.\d+\.\d+(-dev)?$`

### Tag Classification

Inside the `pages` job, classify the current tag as:

- `dev` if it ends with `-dev`
- `stable` otherwise

This classification drives which destination directories receive the artifacts.

### Published Layout

Stable output directories remain:

- `public/windows`
- `public/linux`
- `public/linux-arm64`
- `public/scripts`

New dev output directories:

- `public/windows-dev`
- `public/linux-dev`
- `public/linux-arm64-dev`
- `public/scripts-dev`

### Preservation of Existing Site Content

Before assembling the new `public/` tree, the `pages` job should try to download or copy the currently published site and seed `public/` from it.

Then the job overlays the current build’s artifacts into either:

- stable directories for stable tags
- dev directories for dev tags

This keeps the other channel intact.

If there is no previously published site yet, the job starts from an empty `public/` tree.

## Page Design

### Sections

`index.html` will render separate sections for:

- Stable run scripts
- Dev run scripts
- Windows stable executables
- Windows dev executables
- Linux stable executables
- Linux dev executables
- Linux arm64 stable executables
- Linux arm64 dev executables

The old “past releases” placeholders are not wired today; this change will not expand that concept. The page remains a current stable/current dev artifact listing.

### Data Injection

The `pages` job will inject separate arrays into `index.html`, for example:

- `stableWindowsFiles`
- `devWindowsFiles`
- `stableLinuxFiles`
- `devLinuxFiles`
- `stableLinuxArm64Files`
- `devLinuxArm64Files`
- `stableRunScripts`
- `devRunScripts`

Client-side rendering in `index.html` will populate each list independently and show an empty-state message when that channel has no published files yet.

## Data Flow

1. A stable or dev tag is pushed.
2. The shared tag rule allows the build jobs and `pages` job to run.
3. Build jobs create the same artifact directories they do today.
4. The `pages` job:
   - determines whether the tag is stable or dev
   - restores the previously published `public/` tree if available
   - copies the current build’s outputs into the correct stable or dev destination directories
   - regenerates the file arrays used by `index.html`
5. GitLab Pages publishes the merged result.

## Error Handling

- If prior site content cannot be restored, the job should continue and publish only the current tag’s channel.
- If one platform artifact directory is missing, the page should still publish with empty sections for that platform.
- The HTML injection step should continue to use deterministic file listing so rendering stays stable.

## Testing Plan

Manual verification is sufficient for this change:

1. Push a stable tag and confirm:
   - build and pages jobs run
   - stable files land in stable directories
   - stable sections render in the page
2. Push a dev tag and confirm:
   - build and pages jobs run
   - dev files land in dev directories
   - stable files remain present
   - dev sections render in the page
3. Re-run in the opposite order to verify preservation in both directions.

## Risks

- The only subtle part is preserving the previously published site in the `pages` job. If that step is wrong, one channel can still wipe the other.
- `index.html` currently has a simple static layout, so the data injection names in CI and the JavaScript constants must stay aligned.

## Implementation Notes

- Keep the change limited to `.gitlab-ci.yml` and `index.html`.
- Do not change the build artifact production paths unless needed for the `pages` job overlay.
- Prefer simple shell logic inside the existing `pages` job over introducing a new script unless the YAML becomes unreadable.
