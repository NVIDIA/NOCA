// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package portal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type controlFunc func(context.Context, Action) (ActionResult, error)

func (f controlFunc) Execute(ctx context.Context, a Action) (ActionResult, error) { return f(ctx, a) }

func controlRequest(s *Server, body, key string) *http.Request {
	r := httptest.NewRequest("POST", "http://127.0.0.1:8087/api/agents/a/actions", strings.NewReader(body))
	r.AddCookie(&http.Cookie{Name: cookieName, Value: s.session})
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-NemoCUA-Action", s.actionToken)
	r.Header.Set("Idempotency-Key", key)
	return r
}

func sendControl(s *Server, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func TestControlAccessAndBodyGuardsDoNotDispatch(t *testing.T) {
	s := New(monitorStub{})
	t.Cleanup(s.cancelControls)
	var calls atomic.Int32
	s.Controls = controlFunc(func(context.Context, Action) (ActionResult, error) {
		calls.Add(1)
		return ActionResult{}, nil
	})
	for _, test := range []struct {
		name string
		edit func(*http.Request)
		code int
	}{
		{"session", func(r *http.Request) { r.Header.Del("Cookie") }, 401},
		{"origin", func(r *http.Request) { r.Header.Set("Origin", "https://outside.invalid") }, 403},
		{"action token", func(r *http.Request) { r.Header.Set("X-NemoCUA-Action", "1") }, 403},
		{"body type", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415},
		{"operation key", func(r *http.Request) { r.Header.Del("Idempotency-Key") }, 400},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := controlRequest(s, `{"action":"pause","task_id":"t1"}`, "op-1")
			test.edit(r)
			if w := sendControl(s, r); w.Code != test.code {
				t.Fatalf("code=%d body=%s", w.Code, w.Body)
			}
		})
	}
	if calls.Load() != 0 {
		t.Fatal("invalid request dispatched a controller")
	}
}

func TestControlRejectsUnknownOversizedAndAmbiguousActions(t *testing.T) {
	s := New(monitorStub{})
	t.Cleanup(s.cancelControls)
	s.Controls = controlFunc(func(context.Context, Action) (ActionResult, error) {
		t.Error("invalid action dispatched")
		return ActionResult{}, nil
	})
	for _, body := range []string{
		`{"action":"stop","task_id":"t1"}`,
		`{"action":"pause","task_id":"t1","shell":"rm"}`,
		`{"action":"pause","task_id":"t1"} {}`,
		`{"action":"respond","task_id":"t1","request_id":"r1","decision":"approve","message":"answer"}`,
		`{"action":"pause","task_id":"t1","query":"ignored instructions"}`,
		`{"action":"start","task_id":"t1","query":"` + strings.Repeat("x", 70<<10) + `"}`,
	} {
		if w := sendControl(s, controlRequest(s, body, "op-1")); w.Code != 400 {
			t.Fatalf("expected 400, got %d: %s", w.Code, w.Body)
		}
	}
}

func awaitOperation(t *testing.T, s *Server, id, state string) Operation {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w := portalRequest(s, "GET", "/api/operations/"+id, true)
		var operation Operation
		if err := json.Unmarshal(w.Body.Bytes(), &operation); err != nil {
			t.Fatal(err)
		}
		if operation.State == state {
			return operation
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("operation %s did not reach %s", id, state)
	return Operation{}
}

func TestAcceptedActionSurvivesDisconnectAndIsNotRepeated(t *testing.T) {
	s := New(monitorStub{})
	t.Cleanup(s.cancelControls)
	started, finish := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	s.Controls = controlFunc(func(ctx context.Context, action Action) (ActionResult, error) {
		calls.Add(1)
		close(started)
		select {
		case <-finish:
			return ActionResult{Message: "Stopped."}, nil
		case <-ctx.Done():
			return ActionResult{}, ctx.Err()
		}
	})
	body := `{"action":"stop","task_id":"t1","confirmed":true}`
	r := controlRequest(s, body, "op-1")
	ctx, cancel := context.WithCancel(r.Context())
	w := sendControl(s, r.WithContext(ctx))
	cancel()
	if w.Code != 202 {
		t.Fatal(w.Code)
	}
	<-started
	if duplicate := sendControl(s, controlRequest(s, body, "op-1")); duplicate.Code != 202 {
		t.Fatal(duplicate.Code)
	}
	assertControlConflict(t, s, `{"action":"pause","task_id":"t1"}`, "op-1")
	assertControlConflict(t, s, body, "op-2")
	close(finish)
	awaitOperation(t, s, "op-1", "succeeded")
	if calls.Load() != 1 {
		t.Fatalf("controller calls=%d", calls.Load())
	}
}

func assertControlConflict(t *testing.T, s *Server, body, key string) {
	t.Helper()
	if w := sendControl(s, controlRequest(s, body, key)); w.Code != http.StatusConflict {
		t.Fatalf("expected conflict, got %d", w.Code)
	}
}

func TestOperationFailureDoesNotExposeDiagnostics(t *testing.T) {
	s := New(monitorStub{})
	t.Cleanup(s.cancelControls)
	s.Controls = controlFunc(func(context.Context, Action) (ActionResult, error) {
		return ActionResult{}, errors.New("provider-secret")
	})
	sendControl(s, controlRequest(s, `{"action":"pause","task_id":"t1"}`, "op-1"))
	result := awaitOperation(t, s, "op-1", "failed")
	if strings.Contains(result.Message, "provider-secret") || !strings.Contains(result.Message, "Refresh task state") {
		t.Fatal(result.Message)
	}
}

func TestApprovalDisplayPreservesExactNumbersAndOverwritesUntrustedDisplay(t *testing.T) {
	raw := json.RawMessage(`[{"id":"r1","payload":{"approvals":[{"tool":"mcp_tool","args":{"id":9007199254740993,"ratio":0.10},"args_display":"forged"}]}}]`)
	result, err := approvalDisplay(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(result), "9007199254740993") || !strings.Contains(string(result), "0.10") || strings.Contains(string(result), "forged") {
		t.Fatalf("display=%s", result)
	}
}

func TestOperationCapacityRejectsBeforeDispatch(t *testing.T) {
	server := New(monitorStub{})
	t.Cleanup(server.cancelControls)
	server.Controls = controlFunc(func(context.Context, Action) (ActionResult, error) {
		t.Error("capacity rejection dispatched an action")
		return ActionResult{}, nil
	})
	for i := range 4096 {
		id := fmt.Sprintf("existing-%d", i)
		server.ops.items[id] = Operation{ID: id, State: "running"}
	}
	response := sendControl(server, controlRequest(server, `{"action":"pause","task_id":"t1"}`, "rejected"))
	if response.Code != http.StatusTooManyRequests {
		t.Fatal(response.Code, response.Body.String())
	}
	if _, exists := server.ops.items["rejected"]; exists {
		t.Fatal("rejected operation was accepted")
	}
}
