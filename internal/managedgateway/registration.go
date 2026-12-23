// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package managedgateway

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/NVIDIA/NOCA/internal/credentials"
	"github.com/NVIDIA/NOCA/internal/openshell"
)

type registrationRuntime interface {
	RunWithEnv(context.Context, map[string]string, ...string) (openshell.Result, error)
}

// AddRegistration imports the managed registration without changing the user's
// active gateway. OpenShell's gateway add always selects its new registration,
// so run it in an isolated config directory and publish only the registration.
func AddRegistration(ctx context.Context, v Manifest, rt registrationRuntime, store *credentials.Store) error {
	target, err := registrationUserPath(v)
	if err != nil {
		return err
	}
	secure := RegistrationProtected(v)
	var root string
	if secure {
		root, err = RegistrationConfigDirectory(v)
	} else {
		// Keep the temporary directory on the destination filesystem so that
		// publishing the registration is an atomic rename.
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		root, err = os.MkdirTemp(filepath.Dir(target), ".noca-registration-")
		if err == nil {
			defer func() { _ = os.RemoveAll(root) }()
		}
	}
	if err != nil {
		return err
	}
	if _, err := rt.RunWithEnv(ctx, map[string]string{
		"OPENSHELL_LOCAL_TLS_DIR": v.TLSDir,
		"XDG_CONFIG_HOME":         root,
	}, "gateway", "add", v.Endpoint, "--local", "--name", v.Name); err != nil {
		return err
	}
	if secure {
		return PersistRegistration(ctx, v, store)
	}
	return publishRegistration(filepath.Join(root, "openshell", "gateways", v.Name), target)
}

func publishRegistration(source, target string) error {
	// OpenShell omits metadata-less directories from gateway list. Replace
	// those leftovers only after the new import succeeds; leave registrations
	// with metadata and symlinks untouched if they appeared during import.
	if info, err := os.Lstat(target); err == nil && info.IsDir() {
		if _, err := os.Lstat(filepath.Join(target, "metadata.json")); os.IsNotExist(err) {
			if err := os.RemoveAll(target); err != nil {
				return err
			}
		} else if err == nil {
			return fmt.Errorf("gateway registration directory %q already contains metadata.json; inspect this directory and, if stale, move it aside before retrying", target)
		}
	}
	return os.Rename(source, target)
}
