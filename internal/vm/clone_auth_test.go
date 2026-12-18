// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package vm

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestCreateFromExistingBaseReplacesServiceAuth(t *testing.T) {
	for _, tc := range []struct {
		name    string
		active  bool
		version string
	}{
		{"stopped", false, ""},
		{"running", true, ""},
		{"reinstall", false, "controllers-dev-1.2.3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mp := &fakeMultipass{state: MultipassStateStopped, info: MultipassInfo{IPv4: "192.0.2.8"}}
			m := NewManager(NewFileStore(filepath.Join(t.TempDir(), "vms.yaml")), mp, &fakeValidator{})
			_, _, installer, status := configureCreateServiceDeployment(t, m, linuxARM64ServicePlatform)
			status.active = tc.active
			first := createCloneAndCheckAuth(t, m, installer, "first", tc.version)
			second := createCloneAndCheckAuth(t, m, installer, "second", tc.version)
			if first == second {
				t.Fatal("sibling clones must have distinct service credentials")
			}
		})
	}
}

func createCloneAndCheckAuth(t *testing.T, m *Manager, installer *fakeServiceInstaller, id, version string) string {
	t.Helper()
	m.IDGenerator = func() string { return id }
	record, err := m.Create(t.Context(), CreateOptions{NOCAServicesVersion: version})
	if err != nil {
		t.Fatal(err)
	}
	if record.ServiceAuthToken == "" || record.ServiceAuthToken != installer.lastServiceAuthToken {
		t.Fatal("clone must register the credential installed on the guest")
	}
	replaced := installer.refreshReplaced
	if version != "" {
		replaced = installer.installReplaced
	}
	if !replaced {
		t.Fatal("cloning must replace inherited credentials")
	}
	return record.ServiceAuthToken
}

type failingAuthCleanup struct{ *fakeMultipass }

func (m failingAuthCleanup) ExecWithStdin(ctx context.Context, id, input string, args ...string) error {
	if input == clearMultipassServiceAuthScript {
		return errors.New("simulated cleanup failure")
	}
	return m.fakeMultipass.ExecWithStdin(ctx, id, input, args...)
}

func TestCreateFailsClosedWhenAuthCleanupFails(t *testing.T) {
	for _, existing := range []bool{false, true} {
		mp := &fakeMultipass{info: MultipassInfo{IPv4: "192.0.2.8"}}
		wantDeleted := defaultMultipassBaseName
		if existing {
			mp.state = MultipassStateStopped
			wantDeleted = "clone"
		}
		m := NewManager(NewFileStore(filepath.Join(t.TempDir(), "vms.yaml")), failingAuthCleanup{mp}, &fakeValidator{})
		m.IDGenerator = func() string { return "clone" }
		_, _, installer, _ := configureCreateServiceDeployment(t, m, linuxARM64ServicePlatform)
		if _, err := m.Create(t.Context(), CreateOptions{}); err == nil || !strings.Contains(err.Error(), "simulated cleanup failure") {
			t.Fatalf("expected cleanup failure, got %v", err)
		}
		if len(mp.deleteNames) != 1 || mp.deleteNames[0] != wantDeleted || installer.refreshCalls != 0 {
			t.Fatalf("incorrect rollback after cleanup failed: %v", mp.deleteNames)
		}
		if records, err := m.Store.Load(); err != nil || len(records) != 0 {
			t.Fatal("failed clone must never be registered")
		}
	}
}

func TestCloneCredentialReplacement(t *testing.T) {
	for _, secure := range []bool{false, true} {
		want := "new-clone-token"
		if secure {
			want = hashServiceToken(want)
		}
		writes := 0
		i := RemoteServiceInstaller{RunInput: func(_ context.Context, _ sshClient, script string, data []byte) error {
			writes++
			if string(data) != want+"\n" || strings.Contains(script, "new-clone-token") {
				t.Fatal("expected one credential sent over stdin in the selected format")
			}
			return nil
		}}
		if err := i.replaceServiceAuth(t.Context(), nil, "/opt/noca/services/1", "new-clone-token", secure); err != nil {
			t.Fatal(err)
		}
		if writes != 1 {
			t.Fatal("expected exactly one credential write")
		}
	}
}

func TestCloneCredentialRejectsInvalidTokensBeforeWrite(t *testing.T) {
	i := RemoteServiceInstaller{RunInput: func(context.Context, sshClient, string, []byte) error {
		t.Fatal("attempted to write an invalid credential")
		return nil
	}}
	for _, secure := range []bool{false, true} {
		for _, invalid := range []string{"", "one\ntwo", "one\rtwo", "one\x00two"} {
			if err := i.replaceServiceAuth(t.Context(), nil, "/opt/noca/services/1", invalid, secure); err == nil {
				t.Fatal("invalid credential accepted")
			}
		}
	}
}

func TestRefreshCloneDoesNotAppendOrLaunchAfterWriteFailure(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		checkCloneRefresh(t, nil, 1)
	})
	t.Run("write failure", func(t *testing.T) {
		checkCloneRefresh(t, errors.New("write failed"), 0)
	})
}

func checkCloneRefresh(t *testing.T, writeErr error, wantStarts int) {
	t.Helper()
	writes, starts := 0, 0
	i := RemoteServiceInstaller{
		LockServices: noOpServiceLock, UploadText: testRemoteTextUpload,
		Dial: func(context.Context, string, string, *ssh.ClientConfig) (sshClient, error) {
			return &fakeSSHClient{}, nil
		},
		RunInput: func(_ context.Context, _ sshClient, _ string, data []byte) error {
			writes++
			if string(data) != "fresh-clone\n" {
				t.Fatal("incorrect credential payload")
			}
			return writeErr
		},
		RunCommand: func(_ context.Context, _ sshClient, command string) (string, error) {
			if strings.Contains(command, "active-stage.json") {
				return `{"version":"1","path":"/opt/noca/services/1"}`, nil
			}
			if strings.Contains(command, "fresh-clone") || strings.Contains(command, `>> "$token_file"`) {
				t.Fatal("clone must not append credentials or put them in a command")
			}
			if strings.Contains(command, "nohup env") {
				starts++
			}
			return "", nil
		},
	}
	err := i.RefreshServiceAuth(t.Context(), ServiceAuthOptions{
		Connection: SSHConnectionInfo{Host: "192.0.2.8", Port: 22, Username: "ubuntu", Password: "secret"},
		Platform:   linuxARM64ServicePlatform, ServiceAuthToken: "fresh-clone", ReplaceServiceAuth: true, ServiceTLS: testServiceTLSMaterial(),
	})
	if !errors.Is(err, writeErr) || writes != 1 || starts != wantStarts {
		t.Fatalf("unexpected refresh result: writes=%d starts=%d err=%v", writes, starts, err)
	}
}

func TestLinuxCloneCredentialFiles(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires Linux flock and GNU coreutils")
	}
	tmp := t.TempDir()
	root := filepath.Join(tmp, "noca", "services")
	script := strings.ReplaceAll(clearMultipassServiceAuthScript, "/opt", shellQuote(tmp))
	script = strings.Replace(script, "/tmp/noca-service-lifecycle.lock", shellQuote(filepath.Join(tmp, "lock")), 1)
	run := func() error { return exec.CommandContext(t.Context(), "bash", "-c", script).Run() }
	if err := os.Mkdir(filepath.Dir(root), 0700); err != nil {
		t.Fatal(err)
	}
	if err := run(); err != nil {
		t.Errorf("missing services directory blocked reinstall: %v", err)
	}
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	checkCloneStageCleanup(t, root, run)
	stage := filepath.Join(root, "active")
	for _, secure := range []bool{false, true} {
		checkCloneCredentialFile(t, stage, secure)
	}
	if err := os.Symlink(stage, filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}
	if run() == nil {
		t.Fatal("unexpectedly traversed a symlinked stage")
	}
}

func checkCloneStageCleanup(t *testing.T, root string, run func() error) {
	t.Helper()
	versions := []string{"old", ".legacy", "active"}
	for _, version := range versions {
		stage := filepath.Join(root, version)
		if err := os.Mkdir(stage, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(stage, "service-auth-token"), []byte("old\tread\nother\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := run(); err != nil {
			t.Fatal(err)
		}
	}
	for _, version := range versions {
		if _, err := os.Stat(filepath.Join(root, version, "service-auth-token")); !os.IsNotExist(err) {
			t.Fatalf("stale credential survived in %s", version)
		}
	}
}

func checkCloneCredentialFile(t *testing.T, stage string, secure bool) {
	t.Helper()
	i := RemoteServiceInstaller{local: true}
	file := filepath.Join(stage, "service-auth-token")
	if err := os.WriteFile(file, []byte("old\tread\n"+hashServiceToken("other")+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := i.replaceServiceAuth(t.Context(), nil, stage, "new", secure); err != nil {
			t.Fatal(err)
		}
	}
	want := "new"
	if secure {
		want = hashServiceToken(want)
	}
	data, err := os.ReadFile(file)
	if err != nil || string(data) != want+"\n" {
		t.Fatal("previous credentials survived replacement")
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("credential permissions are not private")
	}
}
