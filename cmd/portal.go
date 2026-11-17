// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/NVIDIA/NemoCUA/internal/portal"
	"github.com/NVIDIA/NemoCUA/internal/sandbox"
)

func newPortalCommand() *cobra.Command {
	var address string
	command := &cobra.Command{
		Use: "portal", Short: "Monitor agents and control their tasks in a local web portal",
		Long: "Start a local web portal for registered agent sandboxes. Inspect saved work, start or resume tasks, pause or stop tasks, answer questions, and approve or deny tool requests. Open the printed URL in your browser; keep this process running.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cancel := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer cancel()
			server := portal.New(newPortalSource())
			server.Controls = newPortalTaskController()
			return server.Run(ctx, address, cmd.OutOrStdout())
		},
	}
	command.Flags().StringVar(&address, "listen", "127.0.0.1:0", "Loopback address for the portal (port 0 selects a free port)")
	return command
}

func newPortalSource() *portal.Source {
	source := portal.NewSource(sandbox.NewStore(configPathSandboxes()), func(record sandbox.Record) (portal.TaskReader, error) {
		return newHarnessClient(record.ID)
	})
	source.VMNames = func() map[string]string {
		names := make(map[string]string)
		records, err := newVMStore().List()
		if err == nil {
			for _, record := range records {
				names[record.ID] = record.DisplayName
			}
		}
		return names
	}
	return source
}

func init() {
	rootCmd.AddCommand(newPortalCommand())
}
