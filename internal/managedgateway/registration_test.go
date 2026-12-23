// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package managedgateway

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	if err := os.Unsetenv("XDG_CONFIG_HOME"); err != nil {
		t.Fatal(err)
	}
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

func TestAddRegistrationRejectsSetButEmptyXDGConfigHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	rt := registrationRuntimeFunc(func(map[string]string) error {
		t.Fatal("empty XDG_CONFIG_HOME must be rejected before importing")
		return nil
	})
	err := AddRegistration(context.Background(), Manifest{Name: "noca-test"}, rt, nil)
	if err == nil || !strings.Contains(err.Error(), "XDG_CONFIG_HOME") {
		t.Fatalf("expected an explicit XDG_CONFIG_HOME error, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".config")); !os.IsNotExist(err) {
		t.Fatalf("empty XDG_CONFIG_HOME fell back to ~/.config: %v", err)
	}
}

func TestAddRegistrationRepairsMetadataLessDirectory(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprint("import-fails=", fail), func(t *testing.T) {
			configRoot := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", configRoot)
			v := Manifest{Name: "noca-test", TLSDir: filepath.Join(t.TempDir(), "tls")}
			target := filepath.Join(configRoot, "openshell", "gateways", v.Name)
			leftover := filepath.Join(target, "client", "tls.crt")
			active := filepath.Join(configRoot, "openshell", "active_gateway")
			writeRegistrationFixture(t, leftover, "leftover")
			writeRegistrationFixture(t, active, "external")
			wantErr := errors.New("import failed")
			rt := registrationRuntimeFunc(func(env map[string]string) error {
				writeRegistrationFixture(t, filepath.Join(env["XDG_CONFIG_HOME"], "openshell", "gateways", v.Name, "metadata.json"), "registration")
				if fail {
					return wantErr
				}
				return nil
			})
			err := AddRegistration(context.Background(), v, rt, nil)
			if fail {
				if !errors.Is(err, wantErr) {
					t.Fatalf("import error = %v, want %v", err, wantErr)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			assertRegistrationFile(t, active, "external", false)
			assertRegistrationFile(t, filepath.Join(target, "metadata.json"), "registration", fail)
			assertRegistrationFile(t, leftover, "leftover", !fail)
		})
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

func TestPublishRegistrationPreservesExistingMetadata(t *testing.T) {
	for name, metadata := range map[string]string{
		"valid":        `{"name":"existing","gateway_endpoint":"http://127.0.0.1:9","is_remote":false,"gateway_port":0,"auth_mode":"plaintext"}`,
		"malformed":    `{"name":`,
		"wrong schema": `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			source, target := filepath.Join(root, "import"), filepath.Join(root, "existing")
			writeRegistrationFixture(t, filepath.Join(source, "metadata.json"), "new")
			writeRegistrationFixture(t, filepath.Join(target, "metadata.json"), metadata)
			err := publishRegistration(source, target)
			if err == nil || !strings.Contains(err.Error(), target) || !strings.Contains(err.Error(), "move it aside") {
				t.Fatalf("expected an error identifying the directory and cleanup, got %v", err)
			}
			assertRegistrationFile(t, filepath.Join(source, "metadata.json"), "new", false)
			assertRegistrationFile(t, filepath.Join(target, "metadata.json"), metadata, false)
		})
	}
}

func TestPublishRegistrationDoesNotReplaceSymlink(t *testing.T) {
	root := t.TempDir()
	source, target, foreign := filepath.Join(root, "import"), filepath.Join(root, "existing"), filepath.Join(root, "foreign")
	writeRegistrationFixture(t, filepath.Join(source, "metadata.json"), "new")
	writeRegistrationFixture(t, filepath.Join(foreign, "client", "tls.crt"), "keep")
	if err := os.Symlink(foreign, target); err != nil {
		t.Fatal(err)
	}
	if err := publishRegistration(source, target); err == nil {
		t.Fatal("publication replaced a symlink")
	}
	if got, err := os.Readlink(target); err != nil || got != foreign {
		t.Fatalf("registration symlink changed: %q, %v", got, err)
	}
	assertRegistrationFile(t, filepath.Join(foreign, "client", "tls.crt"), "keep", false)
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
