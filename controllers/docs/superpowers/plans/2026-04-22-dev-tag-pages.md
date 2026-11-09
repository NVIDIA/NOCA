> Historical source-repository design record. Current builds use the monorepo
> GitHub workflows; the GitLab pipeline and Pages deployment were not imported.

# Dev Tag Pages Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Support `-dev` version tags in GitLab CI and publish stable/dev executables and scripts into separate GitLab Pages sections while preserving both channels across deployments.

**Architecture:** The implementation keeps the current build jobs and Pages deployment model, but extends the shared tag regex, teaches the `pages` job to classify the current tag as stable or dev, restores the previously published site from `CI_PAGES_URL/index.html`, and overlays the current channel into stable or dev directories. `index.html` is updated to render separate stable/dev script and executable sections from CI-injected arrays.

**Tech Stack:** GitLab CI YAML, Alpine shell scripting, embedded Python 3 in the `pages` job, static HTML/JavaScript, Python `unittest` for regression coverage

---

## File Map

- Modify: `.gitlab-ci.yml`
  - Expand `.version-tag-rule` to match stable and `-dev` tags
  - Add explicit stable/dev directory handling in the `pages` job
  - Restore previous published files from `CI_PAGES_URL`
  - Inject separate stable/dev arrays into `public/index.html`
- Modify: `index.html`
  - Add stable/dev sections for scripts and each executable platform
  - Add stable/dev array placeholders and rendering logic
- Create: `tests/test_dev_tag_pages.py`
  - Regression tests for tag regex acceptance
  - Regression tests for `pages` job stable/dev directories and restore markers
  - Regression tests for stable/dev sections and array placeholders in `index.html`

### Task 1: Support `-dev` Version Tags

**Files:**
- Create: `tests/test_dev_tag_pages.py`
- Modify: `.gitlab-ci.yml`
- Test: `tests/test_dev_tag_pages.py`

- [ ] **Step 1: Write the failing regex test**

Create `tests/test_dev_tag_pages.py` with this initial content:

```python
import re
import unittest
from pathlib import Path


REPO_ROOT = Path(__file__).resolve().parents[1]


def read_ci_file() -> str:
    return (REPO_ROOT / ".gitlab-ci.yml").read_text(encoding="utf-8")


def extract_tag_regex() -> re.Pattern[str]:
    ci_text = read_ci_file()
    match = re.search(r"\$CI_COMMIT_TAG =~ /(.+?)/", ci_text)
    if not match:
        raise AssertionError("Unable to find version tag regex in .gitlab-ci.yml")
    return re.compile(match.group(1))


class VersionTagRuleTests(unittest.TestCase):
    def test_version_tag_rule_matches_stable_and_dev_tags(self):
        pattern = extract_tag_regex()

        for tag in ("0.0.57", "v0.0.57", "0.0.57-dev", "v0.0.57-dev"):
            with self.subTest(tag=tag):
                self.assertIsNotNone(pattern.fullmatch(tag))

        for tag in ("0.0.57-rc1", "main", "release-0.0.57", "v0.0"):
            with self.subTest(tag=tag):
                self.assertIsNone(pattern.fullmatch(tag))


if __name__ == "__main__":
    unittest.main()
```

- [ ] **Step 2: Run the test to verify it fails**

Run:

```bash
python3 -m unittest tests.test_dev_tag_pages.VersionTagRuleTests -v
```

Expected:

- FAIL because the current regex does not match `0.0.57-dev` or `v0.0.57-dev`

- [ ] **Step 3: Implement the minimal regex change**

Update the shared rule block in `.gitlab-ci.yml` to this:

```yaml
.version-tag-rule: &version-tag-rule
  rules:
    - if: $CI_COMMIT_TAG =~ /^v?\d+\.\d+\.\d+(-dev)?$/
      when: on_success
```

- [ ] **Step 4: Run the test to verify it passes**

Run:

```bash
python3 -m unittest tests.test_dev_tag_pages.VersionTagRuleTests -v
```

Expected:

- PASS

- [ ] **Step 5: Commit**

```bash
git add .gitlab-ci.yml tests/test_dev_tag_pages.py
git commit -m "ci: allow dev version tags"
```

### Task 2: Preserve Stable and Dev Pages Artifacts Separately

**Files:**
- Modify: `tests/test_dev_tag_pages.py`
- Modify: `.gitlab-ci.yml`
- Test: `tests/test_dev_tag_pages.py`

- [ ] **Step 1: Extend the test file with failing `pages` job coverage**

Append these tests to `tests/test_dev_tag_pages.py`:

```python

class PagesJobTests(unittest.TestCase):
    def test_pages_job_mentions_stable_and_dev_directories(self):
        ci_text = read_ci_file()

        for path in (
            "public/windows-dev",
            "public/linux-dev",
            "public/linux-arm64-dev",
            "public/scripts-dev",
        ):
            with self.subTest(path=path):
                self.assertIn(path, ci_text)

    def test_pages_job_restores_previous_site_from_pages_url(self):
        ci_text = read_ci_file()
        self.assertIn("CI_PAGES_URL", ci_text)
        self.assertIn("previous-index.html", ci_text)
        self.assertIn("urllib.request.urlretrieve", ci_text)
        self.assertIn("stableWindowsFiles", ci_text)
        self.assertIn("devWindowsFiles", ci_text)
```

- [ ] **Step 2: Run the `pages` job tests to verify they fail**

Run:

```bash
python3 -m unittest tests.test_dev_tag_pages.PagesJobTests -v
```

Expected:

- FAIL because `.gitlab-ci.yml` does not yet define `*-dev` directories or restore logic

- [ ] **Step 3: Implement stable/dev directory split and previous-site restore in `.gitlab-ci.yml`**

Make these structural changes in the `pages` job:

1. Install Python and curl in the `pages` job image:

```yaml
pages:
  stage: deploy
  image: alpine:latest
  <<: *version-tag-rule
  before_script:
    - apk add --no-cache curl python3
```

2. Replace the current `pages` `script:` block with logic that:
   - creates stable and dev directories
   - fetches the previous `index.html` from `CI_PAGES_URL`
   - parses the old stable/dev arrays and downloads referenced files back into `public/`
   - classifies the current tag as stable or dev
   - copies the current build outputs into only that channel
   - rewrites the array constants in `public/index.html`

Use this exact script body:

```yaml
  script:
    - echo "Preparing deployment artifacts..."
    - mkdir -p public/windows public/linux public/linux-arm64 public/scripts
    - mkdir -p public/windows-dev public/linux-dev public/linux-arm64-dev public/scripts-dev
    - cp index.html public/
    - |
      python3 - <<'PY'
      import ast
      import os
      import pathlib
      import re
      import urllib.request

      pages_url = os.environ.get("CI_PAGES_URL", "").rstrip("/")
      public_dir = pathlib.Path("public")
      previous_index = pathlib.Path("previous-index.html")
      mapping = {
          "stableWindowsFiles": "windows",
          "devWindowsFiles": "windows-dev",
          "stableLinuxFiles": "linux",
          "devLinuxFiles": "linux-dev",
          "stableLinuxArm64Files": "linux-arm64",
          "devLinuxArm64Files": "linux-arm64-dev",
          "stableRunScripts": "scripts",
          "devRunScripts": "scripts-dev",
      }

      if pages_url:
          try:
              urllib.request.urlretrieve(f"{pages_url}/index.html", previous_index)
          except Exception:
              pass

      if previous_index.exists() and pages_url:
          html = previous_index.read_text(encoding="utf-8")
          for array_name, subdir in mapping.items():
              match = re.search(rf"const {array_name} = (\[[^\n]*\]);", html)
              if not match:
                  continue
              try:
                  filenames = ast.literal_eval(match.group(1))
              except Exception:
                  continue
              for filename in filenames:
                  destination = public_dir / subdir / filename
                  destination.parent.mkdir(parents=True, exist_ok=True)
                  try:
                      urllib.request.urlretrieve(
                          f"{pages_url}/{subdir}/{filename}",
                          destination,
                      )
                  except Exception:
                      pass
      PY
    - |
      case "$CI_COMMIT_TAG" in
        *-dev)
          WINDOWS_TARGET="public/windows-dev"
          LINUX_TARGET="public/linux-dev"
          LINUX_ARM64_TARGET="public/linux-arm64-dev"
          SCRIPTS_TARGET="public/scripts-dev"
          ;;
        *)
          WINDOWS_TARGET="public/windows"
          LINUX_TARGET="public/linux"
          LINUX_ARM64_TARGET="public/linux-arm64"
          SCRIPTS_TARGET="public/scripts"
          ;;
      esac
      export WINDOWS_TARGET LINUX_TARGET LINUX_ARM64_TARGET SCRIPTS_TARGET
    - if [ -d "artifacts-windows" ]; then cp -r artifacts-windows/run_executables.bat "$SCRIPTS_TARGET"/ 2>/dev/null || true; fi
    - if [ -d "artifacts-linux" ]; then cp -r artifacts-linux/run_executables.sh "$SCRIPTS_TARGET"/ 2>/dev/null || true; fi
    - if [ -d "artifacts-windows" ]; then cp -r artifacts-windows/launch-persistent-chromium.bat "$SCRIPTS_TARGET"/ 2>/dev/null || true; fi
    - if [ -d "artifacts-linux" ]; then cp -r artifacts-linux/launch-persistent-chromium.sh "$SCRIPTS_TARGET"/ 2>/dev/null || true; fi
    - if [ -d "artifacts-windows" ]; then cp -r artifacts-windows/* "$WINDOWS_TARGET"/ 2>/dev/null || true; fi
    - if [ -d "artifacts-linux" ]; then cp -r artifacts-linux/* "$LINUX_TARGET"/ 2>/dev/null || true; fi
    - if [ -d "artifacts-linux-arm64" ]; then cp -r artifacts-linux-arm64/* "$LINUX_ARM64_TARGET"/ 2>/dev/null || true; fi
    - |
      python3 - <<'PY'
      import json
      from pathlib import Path

      index_path = Path("public/index.html")
      html = index_path.read_text(encoding="utf-8")
      mapping = {
          "stableWindowsFiles": Path("public/windows"),
          "devWindowsFiles": Path("public/windows-dev"),
          "stableLinuxFiles": Path("public/linux"),
          "devLinuxFiles": Path("public/linux-dev"),
          "stableLinuxArm64Files": Path("public/linux-arm64"),
          "devLinuxArm64Files": Path("public/linux-arm64-dev"),
          "stableRunScripts": Path("public/scripts"),
          "devRunScripts": Path("public/scripts-dev"),
      }

      for array_name, directory in mapping.items():
          values = sorted(path.name for path in directory.glob("*") if path.is_file())
          html = html.replace(
              f"const {array_name} = [];",
              f"const {array_name} = {json.dumps(values)};",
          )

      index_path.write_text(html, encoding="utf-8")
      PY
    - echo "Final directory structure:"
    - find public -type f | sort
```

- [ ] **Step 4: Run the `pages` job tests to verify they pass**

Run:

```bash
python3 -m unittest tests.test_dev_tag_pages.PagesJobTests -v
```

Expected:

- PASS

- [ ] **Step 5: Commit**

```bash
git add .gitlab-ci.yml tests/test_dev_tag_pages.py
git commit -m "ci: publish stable and dev pages artifacts separately"
```

### Task 3: Render Stable and Dev Sections in `index.html`

**Files:**
- Modify: `tests/test_dev_tag_pages.py`
- Modify: `index.html`
- Test: `tests/test_dev_tag_pages.py`

- [ ] **Step 1: Extend the test file with failing HTML coverage**

Append these tests to `tests/test_dev_tag_pages.py`:

```python

class IndexHtmlTests(unittest.TestCase):
    def test_index_contains_stable_and_dev_sections(self):
        html = (REPO_ROOT / "index.html").read_text(encoding="utf-8")

        for heading in (
            "Stable Run Executables Scripts",
            "Dev Run Executables Scripts",
            "Windows Stable Release Executables",
            "Windows Dev Release Executables",
            "Linux Stable Release Executables",
            "Linux Dev Release Executables",
            "Linux Arm64 Stable Release Executables",
            "Linux Arm64 Dev Release Executables",
        ):
            with self.subTest(heading=heading):
                self.assertIn(heading, html)

    def test_index_contains_stable_and_dev_array_placeholders(self):
        html = (REPO_ROOT / "index.html").read_text(encoding="utf-8")

        for const_name in (
            "stableWindowsFiles",
            "devWindowsFiles",
            "stableLinuxFiles",
            "devLinuxFiles",
            "stableLinuxArm64Files",
            "devLinuxArm64Files",
            "stableRunScripts",
            "devRunScripts",
        ):
            with self.subTest(const_name=const_name):
                self.assertRegex(html, rf"const {const_name} = \[\];")
```

- [ ] **Step 2: Run the HTML tests to verify they fail**

Run:

```bash
python3 -m unittest tests.test_dev_tag_pages.IndexHtmlTests -v
```

Expected:

- FAIL because `index.html` does not yet expose separate stable/dev sections and array placeholders

- [ ] **Step 3: Implement the stable/dev page sections and rendering logic**

Replace the body list sections and JavaScript array declarations in `index.html` with this structure:

```html
  <h2>Stable Run Executables Scripts</h2>
  <ul id="stable-run-executables-scripts"></ul>

  <h2>Dev Run Executables Scripts</h2>
  <ul id="dev-run-executables-scripts"></ul>

  <h2>Windows Stable Release Executables</h2>
  <ul id="windows-download-list"></ul>

  <h2>Windows Dev Release Executables</h2>
  <ul id="windows-dev-download-list"></ul>

  <h2>Linux Stable Release Executables</h2>
  <ul id="linux-download-list"></ul>

  <h2>Linux Dev Release Executables</h2>
  <ul id="linux-dev-download-list"></ul>

  <h2>Linux Arm64 Stable Release Executables</h2>
  <ul id="linux-arm64-download-list"></ul>

  <h2>Linux Arm64 Dev Release Executables</h2>
  <ul id="linux-arm64-dev-download-list"></ul>
```

Use this JavaScript structure:

```html
  <script>
    const stableRunExecutablesScripts = document.getElementById('stable-run-executables-scripts');
    const devRunExecutablesScripts = document.getElementById('dev-run-executables-scripts');
    const windowsDownloadList = document.getElementById('windows-download-list');
    const windowsDevDownloadList = document.getElementById('windows-dev-download-list');
    const linuxDownloadList = document.getElementById('linux-download-list');
    const linuxDevDownloadList = document.getElementById('linux-dev-download-list');
    const linuxArm64DownloadList = document.getElementById('linux-arm64-download-list');
    const linuxArm64DevDownloadList = document.getElementById('linux-arm64-dev-download-list');

    const stableWindowsFiles = [];
    const devWindowsFiles = [];
    const stableLinuxFiles = [];
    const devLinuxFiles = [];
    const stableLinuxArm64Files = [];
    const devLinuxArm64Files = [];
    const stableRunScripts = [];
    const devRunScripts = [];

    function populateList(element, files, basePath, emptyMessage) {
      if (files && files.length > 0) {
        element.innerHTML = files.map(filename =>
          `<li><a href="${basePath}/${filename}">${filename}</a></li>`
        ).join('');
      } else {
        element.innerHTML = `<li>${emptyMessage}</li>`;
      }
    }

    populateList(stableRunExecutablesScripts, stableRunScripts, 'scripts', 'No stable scripts found.');
    populateList(devRunExecutablesScripts, devRunScripts, 'scripts-dev', 'No dev scripts found.');
    populateList(windowsDownloadList, stableWindowsFiles, 'windows', 'No stable Windows executable files found.');
    populateList(windowsDevDownloadList, devWindowsFiles, 'windows-dev', 'No dev Windows executable files found.');
    populateList(linuxDownloadList, stableLinuxFiles, 'linux', 'No stable Linux executable files found.');
    populateList(linuxDevDownloadList, devLinuxFiles, 'linux-dev', 'No dev Linux executable files found.');
    populateList(linuxArm64DownloadList, stableLinuxArm64Files, 'linux-arm64', 'No stable Linux arm64 executable files found.');
    populateList(linuxArm64DevDownloadList, devLinuxArm64Files, 'linux-arm64-dev', 'No dev Linux arm64 executable files found.');
  </script>
```

- [ ] **Step 4: Run the HTML tests to verify they pass**

Run:

```bash
python3 -m unittest tests.test_dev_tag_pages.IndexHtmlTests -v
```

Expected:

- PASS

- [ ] **Step 5: Commit**

```bash
git add index.html tests/test_dev_tag_pages.py
git commit -m "feat: split download page into stable and dev channels"
```

### Task 4: Full Verification

**Files:**
- Modify: none
- Test: `tests/test_dev_tag_pages.py`

- [ ] **Step 1: Run the full regression test file**

Run:

```bash
python3 -m unittest tests.test_dev_tag_pages -v
```

Expected:

- All tests PASS

- [ ] **Step 2: Sanity-check the CI config and page placeholders**

Run:

```bash
python3 -m py_compile tests/test_dev_tag_pages.py
```

Expected:

- Exit code `0`

- [ ] **Step 3: Inspect the final diff**

Run:

```bash
git diff -- .gitlab-ci.yml index.html tests/test_dev_tag_pages.py
```

Expected:

- Diff shows only the tag rule update, `pages` stable/dev preservation logic, and stable/dev page rendering changes

- [ ] **Step 4: Commit**

```bash
git add .gitlab-ci.yml index.html tests/test_dev_tag_pages.py
git commit -m "feat: publish stable and dev download channels"
```
