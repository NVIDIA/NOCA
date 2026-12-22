// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package managedgateway

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/NVIDIA/NOCA/internal/openshell"
)

type registrationRuntimeFunc func(map[string]string) error

func (f registrationRuntimeFunc) RunWithEnv(_ context.Context, env map[string]string, _ ...string) (openshell.Result, error) {
	return openshell.Result{}, f(env)
}

func TestAddRegistrationPreservesSelection(t *testing.T) {
	for _, selected := range []string{"", "external", "missing-registration"} {
		for _, outcome := range []string{"success", "failure"} {
			t.Run(selected+"/"+outcome, func(t *testing.T) {
				checkRegistrationImport(t, selected, outcome == "failure")
			})
		}
	}
}

func checkRegistrationImport(t *testing.T, selected string, fail bool) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	configRoot := filepath.Join(home, ".config")
	t.Setenv("XDG_CONFIG_HOME", "")
	// Exercise both the default config location and XDG override.
	if selected != "" {
		configRoot = t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", configRoot)
	}
	active := filepath.Join(configRoot, "openshell", "active_gateway")
	if selected != "" {
		writeRegistrationFixture(t, active, selected)
	}
	v := Manifest{Name: "noca-test", TLSDir: filepath.Join(home, "tls")}
	wantErr := errors.New("import failed after writing config")
	var importRoot string
	rt := registrationRuntimeFunc(func(env map[string]string) error {
		importRoot = env["XDG_CONFIG_HOME"]
		if importRoot == "" || importRoot == configRoot || env["OPENSHELL_LOCAL_TLS_DIR"] != v.TLSDir {
			t.Fatalf("import environment = %v", env)
		}
		writeRegistrationFixture(t, filepath.Join(importRoot, "openshell", "gateways", v.Name, "metadata.json"), "registration")
		// Reproduce the upstream add command's implicit selection.
		writeRegistrationFixture(t, filepath.Join(importRoot, "openshell", "active_gateway"), v.Name)
		if fail {
			return wantErr
		}
		return nil
	})
	err := AddRegistration(context.Background(), v, rt, nil)
	if fail {
		if !errors.Is(err, wantErr) {
			t.Fatalf("add registration: %v", err)
		}
	} else if err != nil {
		t.Fatal(err)
	}
	assertRegistrationFile(t, active, selected, selected == "")
	assertRegistrationFile(t, filepath.Join(configRoot, "openshell", "gateways", v.Name, "metadata.json"), "registration", fail)
	if _, err := os.Stat(importRoot); !os.IsNotExist(err) {
		t.Fatalf("temporary import survived: %v", err)
	}
}

func writeRegistrationFixture(t *testing.T, path, value string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(value), 0o600); err != nil {
		t.Fatal(err)
	}
}

func assertRegistrationFile(t *testing.T, path, want string, absent bool) {
	t.Helper()
	got, err := os.ReadFile(path)
	if absent {
		if !os.IsNotExist(err) {
			t.Fatalf("%s should be absent: %q, %v", path, got, err)
		}
	} else if err != nil || string(got) != want {
		t.Fatalf("%s = %q, %v; want %q", path, got, err, want)
	}
}
