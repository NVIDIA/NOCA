// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/NVIDIA/NemoCUA/internal/portal"
	"github.com/NVIDIA/NemoCUA/internal/sandbox"
	"github.com/NVIDIA/NemoCUA/internal/sandboxpkg"
	"github.com/spf13/cobra"
)

type portalTaskController struct {
	record  func(string) (sandbox.Record, error)
	run     func(context.Context, portal.Action) error
	pending func(context.Context, portal.Action) (bool, error)
}

func newPortalTaskController() *portalTaskController {
	return &portalTaskController{
		record: func(id string) (sandbox.Record, error) {
			return sandbox.NewStore(configPathSandboxes()).GetSandbox(id)
		},
		run: runPortalTaskAction, pending: portalPendingInputs,
	}
}

func (c *portalTaskController) Execute(ctx context.Context, action portal.Action) (portal.ActionResult, error) {
	if err := action.Validate(); err != nil {
		return portal.ActionResult{}, &portal.ActionError{Message: err.Error()}
	}
	record, err := c.record(action.AgentID)
	if err != nil {
		return portal.ActionResult{}, &portal.ActionError{Message: "Agent is no longer available in the local registry. Refresh the workspace."}
	}
	if record.Lite || sandboxpkg.ValidateRuntime(record.AgentRuntime) != nil {
		return portal.ActionResult{}, &portal.ActionError{Message: "Task controls require a native or Codex agent sandbox."}
	}
	if err := c.run(ctx, action); err != nil {
		return portal.ActionResult{}, portalCommandError(err)
	}
	if action.Kind == "respond" && action.Continue {
		return c.continueResponse(ctx, action)
	}
	messages := map[string]string{
		"start": "Task start acknowledged.", "resume": "Task resume acknowledged.",
		"pause":   "Pause requested. The agent pauses at a safe boundary.",
		"stop":    "Task stopped. Its saved work is retained.",
		"respond": "Response saved. Resume the task when all requests are answered.",
		"inject":  "Correction queued for the task.",
	}
	return portal.ActionResult{Message: messages[action.Kind]}, nil
}

func (c *portalTaskController) continueResponse(ctx context.Context, action portal.Action) (portal.ActionResult, error) {
	result := portal.ActionResult{Message: "Response saved."}
	pending, err := c.pending(ctx, action)
	if err != nil {
		result.Warning = "Could not check remaining requests. Refresh task data before resuming."
		return result, nil
	}
	if pending {
		result.Message = "Response saved. Answer the remaining requests before continuing."
		return result, nil
	}
	if err := c.run(ctx, portal.Action{AgentID: action.AgentID, TaskID: action.TaskID, Kind: "resume"}); err != nil {
		result.Warning = "The response was saved, but resume could not be confirmed. Refresh task state before using Resume task."
		return result, nil
	}
	result.Message = "Response saved and task resume acknowledged."
	return result, nil
}

// Invoke the same command handlers as the CLI, including managed gateway,
// linked-target checks, model profiles, MCP broker decisions and active-task updates.
func runPortalTaskAction(ctx context.Context, action portal.Action) error {
	command := &cobra.Command{}
	command.SetContext(ctx)
	command.SetOut(io.Discard)
	command.SetErr(io.Discard)
	command.Flags().String(taskIDFlagName, action.TaskID, "")
	command.Flags().String("query", action.Query, "")
	command.Flags().String("message", action.Message, "")
	command.Flags().String(requestIDFlagName, action.RequestID, "")
	command.Flags().String("decision", action.Decision, "")
	command.Flags().Bool(approveToolsFlagName, false, "")
	if action.ApproveTools {
		if err := command.Flags().Set(approveToolsFlagName, "true"); err != nil {
			return err
		}
	}
	handlers := map[string]func(*cobra.Command, string) error{
		"start": runTaskStart, "resume": runTaskStart, "pause": runTaskPause,
		"stop": runTaskStop, "respond": runTaskRespond, "inject": runTaskInject,
	}
	handler, ok := handlers[action.Kind]
	if !ok {
		return fmt.Errorf("unsupported portal action")
	}
	return handler(command, action.AgentID)
}

func portalPendingInputs(ctx context.Context, action portal.Action) (bool, error) {
	client, err := newHarnessClient(action.AgentID)
	if err != nil {
		return false, err
	}
	raw, err := client.Status(ctx, action.AgentID, action.TaskID, taskRunsDirForExistingTask(action.AgentID))
	if err != nil {
		return false, err
	}
	var payload struct {
		Requests []struct{ Kind, Status string }
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false, err
	}
	if payload.Requests == nil {
		return false, fmt.Errorf("missing task input state")
	}
	for _, request := range payload.Requests {
		if request.Kind == "input" && request.Status == "pending" {
			return true, nil
		}
	}
	return false, nil
}

func portalCommandError(err error) error {
	// Match only known CLI/store diagnostics, never reflect arbitrary provider,
	// process or credential text into the browser.
	messages := map[string]string{
		"already has active task": "This agent already has an active task. Pause, stop, or resume its existing task first.",
		"already exists; omit":    "This task ID already exists. Use Resume task or choose a new ID.",
		"terminal task":           "This task has finished and cannot be resumed. Start a new task instead.",
		"terminal_task":           "This task has finished. Refresh task data.",
		"response_conflict":       "This request already has a different response. Refresh task data.",
		"stale_request":           "This request is no longer pending. Refresh task data.",
		"request_not_found":       "This request is no longer available. Refresh task data.",
		"response_type_mismatch":  "Use an answer for a question or approve/deny for a tool request.",
		"control_pending":         "This task already has a pending control request. Wait for it to take effect.",
		"invalid_control_state":   "This action is unavailable in the current task state. Refresh task data.",
		"task_busy":               "The task runner is still active. Refresh task state before trying again.",
		"--approve-tools cannot":  "Automatic tool approval is unavailable for this runtime. Leave the option unchecked.",
	}
	for code, message := range messages {
		if strings.Contains(err.Error(), code) {
			return &portal.ActionError{Message: message}
		}
	}
	return err
}
