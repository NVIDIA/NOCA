// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package portal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"sort"
	"sync"
	"testing"
)

// The fixture exercises the real HTTP operation queue and browser UI without a model.
type controlsBrowserFixture struct {
	mu      sync.Mutex
	tasks   map[string]TaskDetail
	actions []Action
	clock   int
}

func (f *controlsBrowserFixture) Overview(context.Context) ([]Agent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	tasks := make([]Task, 0, len(f.tasks))
	for _, task := range f.tasks {
		tasks = append(tasks, task.Task)
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID < tasks[j].ID })
	return []Agent{
		{ID: "native-agent", Runtime: "native", VM: "vm-1", VMName: "Linux", Available: true, Tasks: tasks},
		{ID: "codex-agent", Runtime: "codex", VM: "vm-2", VMName: "Windows", Available: true, Tasks: []Task{}},
	}, nil
}

func (f *controlsBrowserFixture) Task(_ context.Context, _, id string) (TaskDetail, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	task, ok := f.tasks[id]
	if !ok {
		return TaskDetail{}, ErrNotFound
	}
	f.clock++
	task.Revision = f.clock // Force changed snapshots to test draft preservation.
	return task, nil
}

func (f *controlsBrowserFixture) Events(context.Context, string, string, int) (EventPage, error) {
	return EventPage{Events: []Event{}}, nil
}

func (f *controlsBrowserFixture) Execute(_ context.Context, a Action) (ActionResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.actions = append(f.actions, a)
	if a.TaskID == "reject-task" {
		return ActionResult{}, &ActionError{Message: "Fixture rejected this task."}
	}
	task := f.tasks[a.TaskID]
	switch a.Kind {
	case "start":
		task = TaskDetail{Task: Task{ID: a.TaskID, Query: a.Query, State: "awaiting_feedback", Mode: "sequential"},
			Plan: json.RawMessage(`{"steps":[{"id":"save","description":"Save the chosen label."}]}`), Steps: json.RawMessage(`[]`),
			Requests: json.RawMessage(`[{"id":"question-1","kind":"input","status":"pending","payload":{"question":"Which label: blue or green?"}}]`)}
	case "respond":
		switch a.RequestID {
		case "question-1":
			task.Requests = json.RawMessage(`[{"id":"approval-1","kind":"input","status":"pending","host_verified":true,"payload":{"question":"Approve the sandbox file write?","approvals":[{"call_id":"write-1","tool":"task_command","args_display":"{\"label\":\"blue\",\"id\":9007199254740993}","args":{"label":"blue"}}]}}]`)
		case "approval-1":
			task.Requests = json.RawMessage(`[]`)
			task.State = "running"
			if a.Decision == "deny" {
				task.State = "failed"
				task.Final = json.RawMessage(`{"conclusion":"Tool use denied."}`)
			}
		default:
			return ActionResult{}, &ActionError{Message: "Request is no longer pending."}
		}
	case "pause":
		task.State = "paused"
	case "resume":
		task.State = "running"
	case "stop":
		task.State = "stopped"
	case "inject":
		task.Query += "\nCorrection: " + a.Message
	default:
		return ActionResult{}, fmt.Errorf("unsupported action")
	}
	f.tasks[a.TaskID] = task
	return ActionResult{Message: "Task action completed."}, nil
}

func TestPortalControlsBrowser(t *testing.T) {
	if os.Getenv("NEMOCUA_PORTAL_PLAYWRIGHT") == "" {
		t.Skip("set NEMOCUA_PORTAL_PLAYWRIGHT")
	}
	fixture := &controlsBrowserFixture{tasks: make(map[string]TaskDetail)}
	s := New(fixture)
	s.Controls = fixture
	t.Cleanup(s.cancelControls)
	server := httptest.NewServer(s.Handler())
	defer server.Close()
	command := exec.CommandContext(t.Context(), "node", "testdata/controls-browser.cjs", server.URL+"/#token="+s.bootstrap)
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("control browser checks: %v\n%s", err, out)
	} else {
		t.Log(string(out))
	}
	fixture.mu.Lock()
	defer fixture.mu.Unlock()
	assertFixtureActions(t, fixture.actions)
}

func assertFixtureActions(t *testing.T, actions []Action) {
	t.Helper()
	kinds := map[string]int{}
	for _, a := range actions {
		kinds[a.Kind]++
		if a.Kind == "respond" && a.RequestID == "question-1" {
			if a.Message != "blue" || (a.TaskID != "control-flow" && a.TaskID != "deny-flow") {
				t.Errorf("unexpected recorded feedback: %+v", a)
			}
		}
		if a.Kind == "start" && a.ApproveTools {
			t.Error("manual approval task unexpectedly disabled approvals")
		}
	}
	for _, kind := range []string{"start", "respond", "pause", "resume", "stop", "inject"} {
		if kinds[kind] == 0 {
			t.Errorf("browser did not exercise %s", kind)
		}
	}
}
