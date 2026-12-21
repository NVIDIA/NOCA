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
	"testing"
	"time"
)

type browserFixture struct{}

func (browserFixture) Overview(context.Context) ([]Agent, error) {
	tasks := make([]Task, 63)
	for i := range tasks {
		tasks[i] = Task{ID: fmt.Sprintf("task-%02d", i), Query: "Inspect the task and save its result.", State: "completed", Revision: i}
	}
	tasks[0].State = "running"
	tasks[1].State = "awaiting_feedback"
	tasks[2].State = "failed"
	tasks[3].Query = `<img src=x onerror="window.injected=true">`
	return []Agent{
		{ID: "linux-agent", Runtime: "native", VMName: "Linux desktop", Available: true, Tasks: tasks, CheckedAt: time.Now().UTC()},
		{ID: "windows-agent", Runtime: "codex", VMName: "Windows", Available: true, Tasks: []Task{}},
		{ID: "offline-agent", Runtime: "native", Error: "Cannot read tasks.", Tasks: []Task{}},
	}, nil
}

func (browserFixture) Task(_ context.Context, _, id string) (TaskDetail, error) {
	return TaskDetail{
		Task:     Task{ID: id, Query: "Inspect the task and save its result.", State: "completed", Revision: 9},
		Plan:     json.RawMessage(`{"steps":[{"id":"inspect","description":"Inspect the task"},{"id":"save","description":"Save the result","dependencies":["inspect"]}]}`),
		Steps:    json.RawMessage(`[{"step_id":"inspect","status":"completed"},{"step_id":"save","status":"completed"}]`),
		Final:    json.RawMessage(`{"conclusion":"The report was saved.","requirements":[{"requirement_id":"r1","status":"satisfied","reason":"Confirmed by a screenshot."}]}`),
		Requests: json.RawMessage(`[{"status":"pending","question":"Which report?","request_id":"request-1"}]`),
	}, nil
}

func (browserFixture) Events(_ context.Context, _, _ string, after int) (EventPage, error) {
	if after >= 100 {
		return EventPage{Events: []Event{}, Next: after}, nil
	}
	return EventPage{Events: []Event{{Seq: 100, Kind: "audit", Data: map[string]any{"event": "tool_finished", "text": "<script>window.injected=true</script>"}}}, Next: 100}, nil
}

// TestPortalBrowser is enabled in CI after installing the test-only browser tool.
func TestPortalBrowser(t *testing.T) {
	if os.Getenv("NEMOCUA_PORTAL_PLAYWRIGHT") == "" {
		t.Skip("set NEMOCUA_PORTAL_PLAYWRIGHT to the installed playwright module path")
	}
	s := New(browserFixture{})
	server := httptest.NewServer(s.Handler())
	defer server.Close()
	command := exec.CommandContext(t.Context(), "node", "testdata/browser.cjs", server.URL+"/#token="+s.bootstrap)
	if out, err := command.CombinedOutput(); err != nil {
		t.Fatalf("browser checks: %v\n%s", err, out)
	} else {
		t.Log(string(out))
	}
}
