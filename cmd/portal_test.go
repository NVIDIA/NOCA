// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"io"
	"strings"
	"testing"
)

func TestPortalCommandRejectsNetworkListenAddress(t *testing.T) {
	command := newPortalCommand()
	command.SetOut(io.Discard)
	command.SetErr(io.Discard)
	command.SetArgs([]string{"--listen", "0.0.0.0:8087"})
	if err := command.ExecuteContext(t.Context()); err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("expected loopback error, got %v", err)
	}
}
