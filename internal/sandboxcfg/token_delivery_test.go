// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package sandboxcfg

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/NVIDIA/NOCA/internal/openshell"
)

func TestDeliverServiceTokenUsesComputeIdentityAndStdin(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX fake executable")
	}
	directory := t.TempDir()
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$TEST_LOG\"\nif [ \"$3\" = ps ]; then printf '%s\\n' \"$TEST_CONTAINER_IDS\"; exit 0; fi\ncat > \"$TEST_LOG.stdin\"\n[ -z \"$TEST_FAILURE\" ] || { echo \"$TEST_FAILURE\" >&2; exit 1; }\necho NOCA_TOKEN_PLACED\n"
	if err := os.WriteFile(filepath.Join(directory, "docker"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(directory, "arguments")
	t.Setenv("PATH", directory+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TEST_LOG", log)
	id := strings.Repeat("a", 64)
	t.Setenv("TEST_CONTAINER_IDS", id)
	const token = "synthetic-service-token"
	deliver := func() error {
		return DeliverServiceToken(context.Background(), "unix:///managed", "instance", "gateway", "workspace", token)
	}
	if err := deliver(); err != nil {
		t.Fatal(err)
	}
	arguments, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--host unix:///managed ps", "sandbox-id=instance", "sandbox-namespace=gateway", "sandbox-workspace=workspace", "exec --interactive --user sandbox:sandbox " + id + " /usr/local/bin/python3 -I -S -c"} {
		if !strings.Contains(string(arguments), want) {
			t.Fatalf("docker arguments missing %q: %s", want, arguments)
		}
	}
	if strings.Contains(string(arguments), token) {
		t.Fatal("token appeared in process arguments")
	}
	if input, _ := os.ReadFile(log + ".stdin"); string(input) != token {
		t.Fatalf("stdin = %q", input)
	}
	t.Setenv("TEST_FAILURE", token)
	if err := deliver(); err == nil || strings.Contains(err.Error(), token) {
		t.Fatalf("unexpected delivery error: %v", err)
	}
	t.Setenv("TEST_FAILURE", "")
	for _, containers := range []string{"", "invalid", id + "\n" + strings.Repeat("b", 64)} {
		t.Setenv("TEST_CONTAINER_IDS", containers)
		if err := deliver(); err == nil {
			t.Fatalf("accepted containers %q", containers)
		}
	}
	if err := DeliverServiceToken(context.Background(), "unix:///managed", "", "gateway", "workspace", token); err == nil {
		t.Fatal("accepted a sandbox without a compute identity")
	}
}

type recordingRunner struct {
	events *[]string
	result openshell.Result
	err    error
}

func (r recordingRunner) Run(_ context.Context, args ...string) (openshell.Result, error) {
	*r.events = append(*r.events, "config "+strings.Join(args, " "))
	return r.result, r.err
}

func TestSetSecureNativeServicesOrdersTokenAndConfig(t *testing.T) {
	const token = "synthetic-service-token"
	var events []string
	deliver := func(_ context.Context, value string) error {
		events = append(events, "token:"+value)
		return nil
	}
	ready := openshell.Result{Stdout: "NOCA_RUNTIME_CREDENTIAL_READY\n"}
	set := func(runner recordingRunner, deliver func(context.Context, string) error, value string) error {
		return SetSecureNativeServices(context.Background(), runner, deliver, "sbx", "10.0.0.1", "Authorization", value, ServiceTLSCAPath)
	}
	order := func() []string {
		var names []string
		for _, event := range events {
			names = append(names, strings.SplitN(event, " ", 2)[0])
			if strings.HasPrefix(event, "config ") && strings.Contains(event, token) {
				t.Fatal("token appeared in sandbox exec arguments")
			}
		}
		events = nil
		return names
	}
	if err := set(recordingRunner{events: &events, result: ready}, deliver, token); err != nil {
		t.Fatal(err)
	}
	if got := order(); !slices.Equal(got, []string{"token:" + token, "config"}) {
		t.Fatalf("link order = %v", got)
	}
	// Unlink stops the agent using the token before removing it.
	if err := set(recordingRunner{events: &events, result: ready}, deliver, ""); err != nil {
		t.Fatal(err)
	}
	if got := order(); !slices.Equal(got, []string{"config", "token:"}) {
		t.Fatalf("unlink order = %v", got)
	}
	if err := set(recordingRunner{events: &events}, nil, token); err == nil || len(events) != 0 {
		t.Fatal("linked without a host-side delivery")
	}
	refuse := func(context.Context, string) error { return errors.New("no container") }
	if err := set(recordingRunner{events: &events, result: ready}, refuse, token); err == nil || len(events) != 0 {
		t.Fatal("changed the config after delivery failed")
	}
	failed := recordingRunner{events: &events, result: openshell.Result{Stderr: "\x1b[2Kcredential_access_denied Linked OK\n"}, err: errors.New("exit 1")}
	if err := set(failed, deliver, token); err == nil || strings.Contains(err.Error(), "credential_access_denied") {
		t.Fatalf("config failure reason = %v", err)
	}
	events = nil
	if err := set(failed, deliver, ""); err == nil || !slices.Equal(order(), []string{"config", "token:"}) {
		t.Fatal("a refused config change kept the token in the sandbox")
	}
	failed.result.Stderr = "\x1b]0;title\aLinked OK"
	if err := set(failed, deliver, token); err == nil || strings.ContainsAny(err.Error(), "\x1b\a") || strings.Contains(err.Error(), "Linked OK") {
		t.Fatalf("sandbox text reached the error: %q", err)
	}
}
