// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package ciconfig_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

type actionsWorkflow struct {
	On          map[string]any        `yaml:"on"`
	Permissions map[string]string     `yaml:"permissions"`
	Env         map[string]string     `yaml:"env"`
	Jobs        map[string]actionsJob `yaml:"jobs"`
}

type actionsJob struct {
	Uses        string            `yaml:"uses"`
	With        map[string]string `yaml:"with"`
	If          string            `yaml:"if"`
	RunsOn      any               `yaml:"runs-on"`
	Needs       []string          `yaml:"needs"`
	Permissions map[string]string `yaml:"permissions"`
	Steps       []actionsStep     `yaml:"steps"`
	Concurrency struct {
		Group            string `yaml:"group"`
		CancelInProgress bool   `yaml:"cancel-in-progress"`
	} `yaml:"concurrency"`
	Strategy struct {
		Matrix struct {
			Include []releaseTarget `yaml:"include"`
		} `yaml:"matrix"`
	} `yaml:"strategy"`
}

type actionsStep struct {
	Env  map[string]string `yaml:"env"`
	Name string            `yaml:"name"`
	If   string            `yaml:"if"`
	Uses string            `yaml:"uses"`
	Run  string            `yaml:"run"`
}

type releaseTarget struct {
	Arch   string `yaml:"arch"`
	GOOS   string `yaml:"goos"`
	GOARCH string `yaml:"goarch"`
	Runner string `yaml:"runner"`
}

const repositoryURL = "https://github.com/NVIDIA/NemoCUA"

func TestGitHubCIRunsGoAndDocumentationChecks(t *testing.T) {
	workflow := readActionsWorkflow(t, "ci.yml")
	if workflow.Permissions["contents"] != "read" {
		t.Fatal("CI must use read-only contents permission")
	}
	for _, event := range []string{"push", "pull_request", "workflow_dispatch"} {
		if _, ok := workflow.On[event]; !ok {
			t.Fatalf("CI trigger %q missing", event)
		}
	}
	assertWorkflowFragments(t, actionsJobScript(t, workflow, "go"), []string{
		"go test ./...", "go vet ./...", "go build ./...",
		"render_cli_reference.py", "--check",
		"golang.org/x/vuln/cmd/govulncheck@v1.8.0",
		"github.com/uudashr/gocognit/cmd/gocognit@v1.2.1",
		"-test -over 15", "git ls-files '*.go'",
	})
	assertWorkflowFragments(t, actionsJobScript(t, workflow, "docs"), []string{
		"npm ci", "npm run audit:ci", "npm run check:braces-depth",
		"npm run check:fast-uri-host", "npm run check:image-size-parsers", "npm run build",
	})
	var uses []string
	for _, step := range workflow.Jobs["go"].Steps {
		uses = append(uses, step.Uses)
	}
	assertWorkflowFragments(t, strings.Join(uses, "\n"), []string{"golangci/golangci-lint-action@v8"})
	if workflow.Env["GOLANGCI_LINT_VERSION"] != "v2.11.3" {
		t.Fatalf("lint version = %q", workflow.Env["GOLANGCI_LINT_VERSION"])
	}
}

func TestGitHubCIRunsNativeMacOSChecksForTrustedEvents(t *testing.T) {
	workflow := readActionsWorkflow(t, "ci.yml")
	job := workflow.Jobs["macos"]
	if !reflect.DeepEqual(job.RunsOn, []any{"self-hosted", "macOS", "ARM64"}) {
		t.Fatalf("macOS runner labels = %#v", job.RunsOn)
	}
	const trustedEvents = "github.event_name != 'pull_request' || github.event.pull_request.head.repo.full_name == github.repository"
	if job.If != trustedEvents {
		t.Fatal("self-hosted macOS checks must exclude fork pull requests")
	}
	assertWorkflowFragments(t, actionsJobScript(t, workflow, "macos"), []string{
		"go test ./...", "go vet ./...", "go build -trimpath",
		`"${RUNNER_TEMP}/nemocua-macos" version`, `"${RUNNER_TEMP}/nemocua-macos" --help`,
	})
}

func TestGitHubReleaseBuildsAllCLIArchitectures(t *testing.T) {
	workflow := readActionsWorkflow(t, "release.yml")
	build := workflow.Jobs["build"]
	targets := make(map[string]bool)
	for _, target := range build.Strategy.Matrix.Include {
		targets[target.GOOS+"/"+target.GOARCH] = true
		var labels []string
		if err := json.Unmarshal([]byte(target.Runner), &labels); err != nil {
			t.Fatalf("invalid runner labels for %+v: %v", target, err)
		}
		want := []string{"self-hosted", "macOS", "ARM64"}
		if target.GOOS == "linux" {
			want = []string{"self-hosted", "Linux", "ARM64"}
			if target.GOARCH == "amd64" {
				want = []string{"self-hosted", "Linux", "X64", "amd64"}
			}
		}
		if !reflect.DeepEqual(labels, want) {
			t.Fatalf("runner labels for %s/%s = %v, want %v", target.GOOS, target.GOARCH, labels, want)
		}
	}
	expected := map[string]bool{"linux/amd64": true, "linux/arm64": true, "darwin/amd64": true, "darwin/arm64": true}
	if !reflect.DeepEqual(targets, expected) || len(build.Strategy.Matrix.Include) != 4 {
		t.Fatalf("release targets = %#v, want %#v", targets, expected)
	}
	assertWorkflowFragments(t, actionsJobScript(t, workflow, "build"), []string{
		"go build -trimpath -ldflags", "CGO_ENABLED=0", "TARGET_GOOS", "TARGET_GOARCH",
		"buildinfo.Version", "buildinfo.Commit", "buildinfo.Date", "nemocua_",
		"cp LICENSE NOTICE THIRD-PARTY.txt THIRD_PARTY_NOTICES.md",
		"nemocua LICENSE NOTICE THIRD-PARTY.txt THIRD_PARTY_NOTICES.md", "THIRD_PARTY_DEPENDENCIES.csv",
		"THIRD_PARTY_NPM_DEPENDENCIES.csv", "cp -R third_party", "tar -C package -czf",
	})
}

func TestGitHubReleaseChecksOnlyNativeMacOSBinary(t *testing.T) {
	workflow := readActionsWorkflow(t, "release.yml")
	for _, step := range workflow.Jobs["build"].Steps {
		if !strings.Contains(step.Run, "./package/nemocua version") {
			continue
		}
		if step.If != "matrix.goos == 'darwin' && matrix.goarch == 'arm64'" {
			t.Fatal("macOS startup check must run only on the native ARM64 target")
		}
		if !strings.Contains(step.Run, "./package/nemocua --help") {
			t.Fatal("macOS startup check must include --help")
		}
		return
	}
	t.Fatal("release workflow must check the native macOS binary")
}

func TestGitHubReleasePublishesAssetsAfterAllBuilds(t *testing.T) {
	workflow := readActionsWorkflow(t, "release.yml")
	release, ok := workflow.On["release"].(map[string]any)
	if !ok || !reflect.DeepEqual(release["types"], []any{"published"}) {
		t.Fatalf("release trigger = %#v, want published release", workflow.On["release"])
	}
	publish := workflow.Jobs["publish"]
	if !reflect.DeepEqual(publish.Needs, []string{"build", "controllers", "agent_publish"}) {
		t.Fatalf("publish dependencies = %#v, want build, controllers and agent_publish", publish.Needs)
	}
	if workflow.Permissions["contents"] != "read" || publish.Permissions["contents"] != "write" {
		t.Fatal("only the publishing job should have contents write permission")
	}
	assertWorkflowFragments(t, actionsJobScript(t, workflow, "publish"), []string{
		"sha256sum nemocua_*.tar.gz nemocua-cli.tar.gz install.sh install-agent-skill.sh agent-image.json > checksums.txt",
		"tar -czf dist/nemocua-cli.tar.gz", "LICENSE NOTICE", "cp scripts/install.sh scripts/install-agent-skill.sh dist/",
		"gh release upload", "dist/*.manifest.json", "dist/*checksums.txt", "dist/*.sh",
	})
}

func TestGitHubReleaseQualifiesBothNativeAgentImages(t *testing.T) {
	workflow := readActionsWorkflow(t, "release.yml")
	agent := workflow.Jobs["agent"]
	if agent.If != "startsWith(github.event.release.tag_name, 'v')" {
		t.Fatal("agent image publishing must run only for CLI releases")
	}
	want := map[string]string{"amd64": "ubuntu-24.04", "arm64": "ubuntu-24.04-arm"}
	got := make(map[string]string)
	for _, target := range agent.Strategy.Matrix.Include {
		got[target.Arch] = target.Runner
	}
	if !reflect.DeepEqual(got, want) || len(agent.Strategy.Matrix.Include) != 2 {
		t.Fatalf("native agent targets = %#v", got)
	}
	assertWorkflowFragments(t, actionsJobScript(t, workflow, "agent"), []string{
		"docker tag nemocua-agent:release", "docker push", "release-image.py record", "--revision",
	})
}

func TestGitHubReleaseSignsImagesBeforePublishingAssets(t *testing.T) {
	workflow := readActionsWorkflow(t, "release.yml")
	job := workflow.Jobs["agent_publish"]
	if !reflect.DeepEqual(job.Needs, []string{"build", "controllers", "agent"}) {
		t.Fatal("image promotion must wait for CLI, controller and native image builds")
	}
	assertWorkflowFragments(t, actionsJobScript(t, workflow, "agent_publish"), []string{
		"release-image.py publish", "--directory agent-image-digests", "releases/latest", "--latest",
		`"$RELEASE_PRERELEASE" == false`, `"$RELEASE_TAG" != *-dev-*`,
	})
	assertWorkflowFragments(t, workflow.Jobs["publish"].If, []string{"needs.agent_publish.result == 'success'"})
	for name, build := range workflow.Jobs {
		for _, step := range build.Steps {
			if _, ok := step.Env["COSIGN_PRIVATE_KEY"]; ok && name != "agent_publish" {
				t.Fatal("only the image publishing job may receive the Cosign private key")
			}
		}
	}
}

func TestAgentCIAndReleasesShareContainerQualification(t *testing.T) {
	for _, tc := range []struct{ workflow, job string }{{"ci-agent.yml", "container"}, {"release.yml", "agent"}} {
		workflow := readActionsWorkflow(t, tc.workflow)
		found := false
		for _, step := range workflow.Jobs[tc.job].Steps {
			found = found || step.Uses == "./.github/actions/build-agent-image"
		}
		if !found {
			t.Fatalf("%s must reuse native image qualification", tc.workflow)
		}
	}
	content, err := os.ReadFile(filepath.Join("..", "..", ".github", "actions", "build-agent-image", "action.yml"))
	if err != nil {
		t.Fatal(err)
	}
	assertWorkflowFragments(t, string(content), []string{
		"pull: true", "no-cache-filters: build,runtime,source-bundle", "load: true", "target: wheel",
		"test_container.py", "check-publishing.py", "--bundle-dir /opt/nemocua/open-source",
		"NEMOCUA_TEST_INSTALLED=1", "test_release_image.py",
	})
}

func TestGitHubReleaseBuildsAndSignsControllerPackages(t *testing.T) {
	workflow := readActionsWorkflow(t, "release.yml")
	controllers := workflow.Jobs["controllers"]
	if controllers.Uses != "./.github/workflows/build-controllers.yml" || controllers.With["platform"] != "all" {
		t.Fatal("release must call the controller builder for all platforms")
	}
	if controllers.With["release_tag"] != "${{ github.event.release.tag_name }}" {
		t.Fatal("controllers must build the release tag")
	}
	assertWorkflowFragments(t, controllers.If, []string{"'v'", "'services-v'"})
	assertWorkflowFragments(t, workflow.Jobs["publish"].If, []string{
		"always()", "needs.controllers.result == 'success'", "needs.build.result == 'success'",
		"needs.build.result == 'skipped'", "'services-v'",
	})
	assertWorkflowFragments(t, actionsJobScript(t, workflow, "publish"), []string{
		"controller_release.py sign", "security/service-package-signing-public.pub", "--public-key",
	})
	for jobName, job := range workflow.Jobs {
		for _, step := range job.Steps {
			if _, hasKey := step.Env["SERVICE_PACKAGE_SIGNING_KEY"]; hasKey && jobName != "publish" {
				t.Fatal("only the publishing job may receive the package signing key")
			}
		}
	}
}

func TestGitHubControllerBuildOffersEveryNativePlatformOnDemand(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "build-controllers.yml"))
	if err != nil {
		t.Fatal(err)
	}
	// This workflow uses a dynamic matrix, unlike the CLI release matrix.
	var workflow struct {
		On map[string]struct {
			Inputs map[string]struct {
				Options []string `yaml:"options"`
			} `yaml:"inputs"`
		} `yaml:"on"`
		Jobs map[string]struct {
			RunsOn any           `yaml:"runs-on"`
			Steps  []actionsStep `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(content, &workflow); err != nil {
		t.Fatal(err)
	}
	want := []string{"all", "linux-amd64", "linux-arm64", "windows", "macos-arm64"}
	if !reflect.DeepEqual(workflow.On["workflow_dispatch"].Inputs["platform"].Options, want) {
		t.Fatal("manual builds must offer all four native platforms and an all option")
	}
	if _, ok := workflow.On["workflow_call"]; !ok {
		t.Fatal("controller builder must support release workflow reuse")
	}
	if !reflect.DeepEqual(workflow.Jobs["macos"].RunsOn, []any{"self-hosted", "macOS", "ARM64"}) {
		t.Fatal("macOS controllers require the native ARM64 runner")
	}
	for _, jobName := range []string{"linux", "windows", "macos"} {
		job, ok := workflow.Jobs[jobName]
		if !ok || len(job.Steps) == 0 {
			t.Fatalf("missing native build job %s", jobName)
		}
	}
	if strings.Contains(string(content), "secrets.") {
		t.Fatal("on-demand builders must not receive release signing secrets")
	}
}

func TestGitHubPRControllerBuildRequiresLabelAndTrustedBranch(t *testing.T) {
	workflow := readActionsWorkflow(t, "build-controllers-pr.yml")
	trigger, ok := workflow.On["pull_request"].(map[string]any)
	if !ok || !reflect.DeepEqual(trigger["types"], []any{"opened", "reopened", "synchronize", "labeled"}) {
		t.Fatal("PR builds must support label requests and updates to labeled PRs")
	}
	if _, ok := workflow.On["pull_request_target"]; ok {
		t.Fatal("controller PR builds must use the unprivileged pull_request event")
	}
	job := workflow.Jobs["controllers"]
	assertWorkflowFragments(t, job.If, []string{
		"github.event.pull_request.head.repo.full_name == github.repository &&",
		"contains(github.event.pull_request.labels.*.name, 'build-controllers') &&",
		"(github.event.action != 'labeled' || github.event.label.name == 'build-controllers')",
	})
	if workflow.Permissions["contents"] != "read" || len(workflow.Permissions) != 1 {
		t.Fatal("PR controller builds must use read-only repository permissions")
	}
	if job.Uses != "./.github/workflows/build-controllers.yml" || !reflect.DeepEqual(job.With, map[string]string{"platform": "all"}) {
		t.Fatal("PRs must reuse all four native builds with the PR merge ref")
	}
	if job.Concurrency.Group != "controllers-pr-${{ github.event.pull_request.number }}" || !job.Concurrency.CancelInProgress {
		t.Fatal("new labeled PR builds must cancel older builds for that PR")
	}
}

func TestGitHubCLIReleaseTagRuleAcceptsStableAndDevBuildTags(t *testing.T) {
	workflow := readActionsWorkflow(t, "release.yml")
	script := actionsJobScript(t, workflow, "build")
	_, expression, ok := strings.Cut(script, " =~ ")
	if !ok {
		t.Fatal("release build must validate tag syntax")
	}
	expression, _, ok = strings.Cut(expression, " ]]; then")
	if !ok {
		t.Fatal("release tag validation expression is incomplete")
	}
	pattern, err := regexp.Compile(expression)
	if err != nil {
		t.Fatalf("compile release tag rule: %v", err)
	}
	for _, tag := range []string{"v0.0.20", "v0.0.20-dev-v0", "v0.0.20-dev-v20", "v0.0.20-dev-v21", "v12.34.56-dev-v999"} {
		if !pattern.MatchString(tag) {
			t.Errorf("release tag rule does not match %q", tag)
		}
	}
	for _, tag := range []string{"0.0.20-dev-v0", "v0.0.20-dev", "v0.0.20-dev-v", "v0.0.20-rc1", "v0.0.20-dev-v1-extra", "services-v0.0.20"} {
		if pattern.MatchString(tag) {
			t.Errorf("release tag rule unexpectedly matches %q", tag)
		}
	}
}

func TestHostedDocsLinkToGitHubRepository(t *testing.T) {
	for _, path := range []string{
		"src/pages/index.tsx",
		"docs/docs/vm-byovm.md",
		"docs/quickstart/index.md",
		"docs/quickstart/installation.md",
	} {
		t.Run(path, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join("..", "..", "hosted_docs", filepath.FromSlash(path)))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(content), repositoryURL) {
				t.Fatal("hosted docs must link to the GitHub repository")
			}
		})
	}
}

func TestHostedDocsHomeLinksOperatorEntryPoints(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "hosted_docs", "src", "pages", "index.tsx"))
	if err != nil {
		t.Fatal(err)
	}
	index := string(content)
	for _, want := range []string{
		"NeMoCUA CLI", "OpenShell", repositoryURL,
		"/docs/overview", "/docs/quickstart/requirements", "/docs/quickstart/access",
		"/docs/quickstart/installation", "/docs/quickstart", "/docs/docs/lite",
		"/docs/docs/cli-reference", "/docs/docs/diagnostics",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("hosted documentation home missing %q", want)
		}
	}
	if strings.Contains(index, "docs-migration-pending.invalid") {
		t.Fatal("documentation home must not link to placeholder installer URLs")
	}
}

func TestGitHubMigrationDocsExplainDistribution(t *testing.T) {
	for path, fragments := range map[string][]string{
		"README.md": {
			"git clone https://github.com/NVIDIA/NemoCUA.git",
			"ghcr.io/nvidia/nemocua",
			"services-v<version>",
			"ghcr.io/nvidia/nemocua:v0.1.0-dev-codex-v1",
		},
		"hosted_docs/docs/docs/vm-byovm.md":  {"GitHub", "GH_TOKEN", "GITHUB_TOKEN", ".manifest.json"},
		"hosted_docs/docs/docs/managed.md":   {"ghcr.io/nvidia/nemocua:latest", "Cosign", "signature"},
		"hosted_docs/docs/docs/inference.md": {"--base-url https://integrate.api.nvidia.com", "https://inference-api.nvidia.com"},
	} {
		t.Run(path, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(path)))
			if err != nil {
				t.Fatal(err)
			}
			for _, fragment := range fragments {
				if !strings.Contains(string(content), fragment) {
					t.Errorf("migration docs missing %q", fragment)
				}
			}
		})
	}
}

func TestInstallerScriptUsesGitHubReleaseArtifacts(t *testing.T) {
	path := filepath.Join("..", "..", "scripts", "install.sh")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	script := string(content)
	for _, want := range []string{
		"nemocua_${tag#v}_${os}_${arch}.tar.gz",
		"/releases/latest/download",
		"/releases/download/${tag}",
		"checksums.txt",
		"sha256sum -c",
		"NEMOCUA_INSTALL_BASE_URL",
		repositoryURL,
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("install.sh missing %q", want)
		}
	}
}

func TestAgentSkillInstallerScriptDocumentsPublishedSkill(t *testing.T) {
	path := filepath.Join("..", "..", "scripts", "install-agent-skill.sh")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	script := string(content)
	for _, want := range []string{
		"$skill_name.tar.gz",
		"NEMOCUA_AGENT_SKILL_BASE_URL",
		repositoryURL,
		"NEMOCUA_AGENT_SKILL_VERSION",
		"/releases/latest/download",
		"/releases/download/${tag}",
		"checksums.txt",
		"sha256sum -c",
		"$HOME/.codex/skills/$skill_name",
		"$HOME/.claude/skills/$skill_name",
		"$HOME/.agents/skills/$skill_name",
		"--uninstall",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("install-agent-skill.sh missing %q", want)
		}
	}
}

func TestAgentSkillsConfigurationPageDocumentsInstallFlow(t *testing.T) {
	path := filepath.Join("..", "..", "hosted_docs", "docs", "docs", "agent-skills.md")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	page := string(content)
	for _, want := range []string{
		"Agent Skills",
		"nemocua agent-skill install",
		"install-agent-skill.sh",
		"~/.codex/skills/nemocua-cli",
		"nemocua agent-skill uninstall",
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("hosted_docs/docs/docs/agent-skills.md missing %q", want)
		}
	}
}

func readActionsWorkflow(t *testing.T, name string) actionsWorkflow {
	t.Helper()
	path := filepath.Join("..", "..", ".github", "workflows", name)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var workflow actionsWorkflow
	if err := yaml.Unmarshal(content, &workflow); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return workflow
}

func actionsJobScript(t *testing.T, workflow actionsWorkflow, name string) string {
	t.Helper()
	job, ok := workflow.Jobs[name]
	if !ok {
		t.Fatalf("workflow job %q missing", name)
	}
	var scripts []string
	for _, step := range job.Steps {
		scripts = append(scripts, step.Run)
	}
	return strings.Join(scripts, "\n")
}

func assertWorkflowFragments(t *testing.T, content string, fragments []string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(content, fragment) {
			t.Fatalf("workflow missing %q", fragment)
		}
	}
}
