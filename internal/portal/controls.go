// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package portal

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Action identifies a task operation, never an arbitrary CLI command.
type Action struct {
	AgentID      string `json:"-"`
	TaskID       string `json:"task_id,omitempty"`
	Kind         string `json:"action"`
	Query        string `json:"query,omitempty"`
	Message      string `json:"message,omitempty"`
	RequestID    string `json:"request_id,omitempty"`
	Decision     string `json:"decision,omitempty"`
	Continue     bool   `json:"continue,omitempty"`
	Confirmed    bool   `json:"confirmed,omitempty"`
	ApproveTools bool   `json:"approve_tools,omitempty"`
}

func (a Action) Validate() error {
	if !taskIDPattern.MatchString(a.TaskID) {
		return &ActionError{Message: "Use a task ID of 1–128 letters, digits, dots, underscores, or hyphens, starting with a letter or digit."}
	}
	if a.Kind != "start" && (a.Query != "" || a.ApproveTools) {
		return &ActionError{Message: "Instructions and tool policy apply only to a new task."}
	}
	if a.Kind != "respond" && (a.RequestID != "" || a.Decision != "" || a.Continue) {
		return &ActionError{Message: "Request details apply only to a response."}
	}
	if a.Kind != "stop" && a.Confirmed {
		return &ActionError{Message: "Stop confirmation applies only to stopping a task."}
	}
	return a.validateKind()
}

func (a Action) validateKind() error {
	if a.Kind != "respond" && a.Kind != "inject" && a.Message != "" {
		return &ActionError{Message: "A message applies only to feedback or a task correction."}
	}
	switch a.Kind {
	case "start":
		if strings.TrimSpace(a.Query) == "" {
			return &ActionError{Message: "Enter instructions for the new task."}
		}
	case "resume", "pause":
	case "stop":
		if !a.Confirmed {
			return &ActionError{Message: "Confirm that you want to stop this task."}
		}
	case "inject":
		if strings.TrimSpace(a.Message) == "" {
			return &ActionError{Message: "Enter a correction for the task."}
		}
	case "respond":
		return a.validateResponse()
	default:
		return &ActionError{Message: "Unsupported task action."}
	}
	return nil
}

func (a Action) validateResponse() error {
	if !taskIDPattern.MatchString(a.RequestID) {
		return &ActionError{Message: "A valid pending request ID is required."}
	}
	if a.Decision != "" {
		if a.Message != "" || (a.Decision != "approve" && a.Decision != "deny") {
			return &ActionError{Message: "Send either an answer or one approve/deny decision."}
		}
	} else if strings.TrimSpace(a.Message) == "" {
		return &ActionError{Message: "Enter an answer to the request."}
	}
	return nil
}

type ActionResult struct {
	Message string `json:"message"`
	Warning string `json:"warning,omitempty"`
}

type Controller interface {
	Execute(context.Context, Action) (ActionResult, error)
}

// ActionError carries only text that is safe to return to the operator.
type ActionError struct{ Message string }

func (e *ActionError) Error() string { return e.Message }

type Operation struct {
	ID      string `json:"id"`
	AgentID string `json:"agent_id"`
	TaskID  string `json:"task_id"`
	Kind    string `json:"action"`
	State   string `json:"state"`
	ActionResult
	created     time.Time
	fingerprint [32]byte
}

type operations struct {
	mu     sync.Mutex
	items  map[string]Operation
	active map[string]string
}

func (s *Server) control(w http.ResponseWriter, r *http.Request) {
	if s.Controls == nil {
		http.Error(w, "Task controls are unavailable.", http.StatusNotImplemented)
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-NemoCUA-Action")), []byte(s.actionToken)) != 1 {
		http.Error(w, "Portal action header required.", http.StatusForbidden)
		return
	}
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		http.Error(w, "Task actions require JSON.", http.StatusUnsupportedMediaType)
		return
	}
	s.decodeAction(w, r)
}

func (s *Server) decodeAction(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var action Action
	if err := decoder.Decode(&action); err != nil {
		http.Error(w, "Invalid task action body (maximum 64 KiB).", http.StatusBadRequest)
		return
	}
	if decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "Send a single task action.", http.StatusBadRequest)
		return
	}
	action.AgentID = r.PathValue("agent")
	if err := action.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id := r.Header.Get("Idempotency-Key")
	if !taskIDPattern.MatchString(id) {
		http.Error(w, "A unique Idempotency-Key is required.", http.StatusBadRequest)
		return
	}
	s.acceptAction(w, action, id)
}

// Accepted operations survive browser disconnects and can be polled by ID.
func (s *Server) acceptAction(w http.ResponseWriter, action Action, id string) {
	encoded, _ := json.Marshal(struct {
		Agent string
		Action
	}{action.AgentID, action})
	fingerprint := sha256.Sum256(encoded)
	s.ops.mu.Lock()
	defer s.ops.mu.Unlock()
	if old, ok := s.ops.items[id]; ok {
		if old.fingerprint != fingerprint {
			http.Error(w, "Operation ID already belongs to a different action.", http.StatusConflict)
			return
		}
		writeOperation(w, old)
		return
	}
	if _, busy := s.ops.active[action.AgentID]; busy {
		http.Error(w, "Another action is in progress for this agent. Wait for its result.", http.StatusConflict)
		return
	}
	s.ops.prune()
	if len(s.ops.items) >= 4096 {
		http.Error(w, "Operation history is full. Wait before sending another action.", http.StatusServiceUnavailable)
		return
	}
	operation := Operation{ID: id, AgentID: action.AgentID, TaskID: action.TaskID,
		Kind: action.Kind, State: "running", created: time.Now(), fingerprint: fingerprint,
		ActionResult: ActionResult{Message: "Task action is in progress."}}
	s.ops.items[id], s.ops.active[action.AgentID] = operation, id
	go s.runAction(operation, action)
	writeOperation(w, operation)
}

func (o *operations) prune() {
	for id, operation := range o.items {
		if operation.State != "running" && time.Since(operation.created) > 30*time.Minute {
			delete(o.items, id)
		}
	}
}

func (s *Server) runAction(operation Operation, action Action) {
	ctx, cancel := context.WithTimeout(s.controlContext, 3*time.Minute)
	defer cancel()
	result, err := s.Controls.Execute(ctx, action)
	operation.State, operation.ActionResult = "succeeded", result
	if err != nil {
		operation.State = "failed"
		operation.Message = "Action could not be confirmed. Refresh task state before trying again; check the CLI for details."
		var safe *ActionError
		if errors.As(err, &safe) {
			operation.Message = safe.Message
		}
	}
	s.ops.mu.Lock()
	s.ops.items[operation.ID] = operation
	delete(s.ops.active, operation.AgentID)
	s.ops.mu.Unlock()
}

func writeOperation(w http.ResponseWriter, operation Operation) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(operation)
}

func (s *Server) operation(w http.ResponseWriter, r *http.Request) {
	s.ops.mu.Lock()
	operation, ok := s.ops.items[r.PathValue("operation")]
	s.ops.mu.Unlock()
	if !ok {
		http.Error(w, "Operation is no longer available. Refresh task state before trying again.", http.StatusNotFound)
		return
	}
	respondJSON(w, operation)
}
