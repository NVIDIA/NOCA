// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/NVIDIA/NemoCUA/internal/openshell"
	"github.com/NVIDIA/NemoCUA/internal/portal"
	"github.com/NVIDIA/NemoCUA/internal/sandbox"
)

func testPortalController(calls *[]string) *portalTaskController {
	return &portalTaskController{
		record:  func(id string) (sandbox.Record, error) { return sandbox.Record{ID: id, AgentRuntime: "native"}, nil },
		run:     func(_ context.Context, action portal.Action) error { *calls = append(*calls, action.Kind); return nil },
		pending: func(context.Context, portal.Action) (bool, error) { return false, nil },
	}
}

func TestPortalResumeUsesSavedTaskDirectoryAndExistingCLIPath(t *testing.T) {
	installTaskSandboxRecord(t, sandbox.Record{ID: "agent", AgentRuntime: "codex", LinkedVM: "vm-alpha", ActiveTaskRunsDir: "/tmp/custom-runs"})
	stubManagedGatewayManifest(t)
	linker := installSuccessfulTaskLinker(t, "agent")
	runtime := &fakeGatewayRuntime{currentAgent: true, results: []openshell.Result{
		{Stdout: `{"tasks":[{"task_id":"t1","status":"paused"}]}`},
		{Stdout: `{"task_id":"t1","status":"paused"}`},
		{Stdout: `{"events":[{"seq":8,"kind":"progress","data":{}}]}`},
		{Stdout: "123"},
		{Stdout: `{"events":[{"seq":9,"kind":"runner_acquired","data":{"pid":123}}]}`},
	}}
	old := resolveGatewayRuntime
	resolveGatewayRuntime = func(io.Writer) (gatewayCommandRunner, error) { return runtime, nil }
	t.Cleanup(func() { resolveGatewayRuntime = old })
	if err := runPortalTaskAction(t.Context(), portal.Action{AgentID: "agent", TaskID: "t1", Kind: "resume"}); err != nil {
		t.Fatal(err)
	}
	if linker.gotEnsureContext != t.Context() {
		t.Fatal("portal resume did not pass its operation context to linking")
	}
	for _, args := range runtime.argsHistory {
		if !strings.Contains(strings.Join(args, " "), "/tmp/custom-runs") {
			t.Fatalf("resume escaped the saved task directory: %v", args)
		}
	}
	if err := clearSandboxActiveTask("agent", "t1"); err != nil {
		t.Fatal(err)
	}
	if got := taskRunsDirForExistingTask("agent"); got != "/tmp/custom-runs" {
		t.Fatal(got)
	}
}

func TestPortalResponseRecordsAnswerBeforeResuming(t *testing.T) {
	var calls []string
	controller := testPortalController(&calls)
	action := portal.Action{AgentID: "a", TaskID: "t1", Kind: "respond", RequestID: "r1", Decision: "approve", Continue: true}
	result, err := controller.Execute(t.Context(), action)
	if err != nil || !reflect.DeepEqual(calls, []string{"respond", "resume"}) || result.Warning != "" {
		t.Fatalf("calls=%v result=%+v err=%v", calls, result, err)
	}
}

func TestPortalResponseDoesNotResumeWithOtherPendingInputs(t *testing.T) {
	var calls []string
	controller := testPortalController(&calls)
	controller.pending = func(context.Context, portal.Action) (bool, error) { return true, nil }
	result, err := controller.Execute(t.Context(), portal.Action{AgentID: "a", TaskID: "t1", Kind: "respond", RequestID: "r1", Message: "answer", Continue: true})
	if err != nil || !reflect.DeepEqual(calls, []string{"respond"}) || !strings.Contains(result.Message, "remaining requests") {
		t.Fatalf("calls=%v result=%+v err=%v", calls, result, err)
	}
}

func TestPortalResponsePreservesPartialSuccessWhenResumeFails(t *testing.T) {
	var calls []string
	controller := testPortalController(&calls)
	controller.run = func(_ context.Context, action portal.Action) error {
		calls = append(calls, action.Kind)
		if action.Kind == "resume" {
			return errors.New("provider-secret")
		}
		return nil
	}
	result, err := controller.Execute(t.Context(), portal.Action{AgentID: "a", TaskID: "t1", Kind: "respond", RequestID: "r1", Message: "answer", Continue: true})
	if err != nil || result.Warning == "" || !strings.Contains(result.Message, "Response saved") || strings.Contains(result.Warning, "provider-secret") {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestPortalResponseFailureDoesNotAttemptResume(t *testing.T) {
	var calls []string
	controller := testPortalController(&calls)
	controller.run = func(_ context.Context, action portal.Action) error {
		calls = append(calls, action.Kind)
		return errors.New("stale_request")
	}
	_, err := controller.Execute(t.Context(), portal.Action{AgentID: "a", TaskID: "t1", Kind: "respond", RequestID: "r1", Decision: "deny", Continue: true})
	if err == nil || !reflect.DeepEqual(calls, []string{"respond"}) || !strings.Contains(err.Error(), "no longer pending") {
		t.Fatalf("calls=%v err=%v", calls, err)
	}
}

func TestPortalControlsRejectUnknownAndLiteAgents(t *testing.T) {
	var calls []string
	controller := testPortalController(&calls)
	controller.record = func(string) (sandbox.Record, error) { return sandbox.Record{Lite: true, AgentRuntime: "native"}, nil }
	_, err := controller.Execute(t.Context(), portal.Action{AgentID: "a", TaskID: "t1", Kind: "pause"})
	if err == nil || len(calls) != 0 {
		t.Fatalf("calls=%v err=%v", calls, err)
	}
	controller.record = func(string) (sandbox.Record, error) { return sandbox.Record{}, errors.New("missing") }
	if _, err := controller.Execute(t.Context(), portal.Action{AgentID: "a", TaskID: "t1", Kind: "resume"}); err == nil {
		t.Fatal("unknown agent accepted")
	}
}
