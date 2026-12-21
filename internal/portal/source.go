// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// Package portal provides monitoring and operator controls for registered agents.
package portal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/NVIDIA/NemoCUA/internal/sandbox"
)

var ErrNotFound = errors.New("agent not found")

// Registry is the local sandbox inventory. Monitoring never reconciles or edits it.
type Registry interface {
	ListSandboxes() ([]sandbox.Record, error)
}

// TaskReader exposes only read operations on a sandbox's task store.
type TaskReader interface {
	List(context.Context, string, string) (json.RawMessage, error)
	Status(context.Context, string, string, string) (json.RawMessage, error)
	Events(context.Context, string, string, int, string) (json.RawMessage, error)
	EventsPage(context.Context, string, string, int, int, string) (json.RawMessage, error)
}

type Task struct {
	ID       string `json:"task_id"`
	Query    string `json:"query"`
	State    string `json:"state"`
	Status   string `json:"status,omitempty"`
	Mode     string `json:"mode"`
	Revision int    `json:"revision"`
}

type Agent struct {
	ID           string    `json:"id"`
	Runtime      string    `json:"runtime"`
	VM           string    `json:"vm"`
	VMName       string    `json:"vm_name"`
	Gateway      string    `json:"gateway"`
	SandboxState string    `json:"sandbox_state"`
	Available    bool      `json:"available"`
	Error        string    `json:"error,omitempty"`
	Tasks        []Task    `json:"tasks"`
	CheckedAt    time.Time `json:"checked_at"`
}

// TaskDetail deliberately omits checkpoints, message histories and configuration.
type TaskDetail struct {
	Task
	UsedRequests     int             `json:"used_requests"`
	Plan             json.RawMessage `json:"plan"`
	Final            json.RawMessage `json:"final"`
	Steps            json.RawMessage `json:"steps"`
	Requests         json.RawMessage `json:"requests"`
	MissingArtifacts []string        `json:"missing_artifacts"`
}

type Event struct {
	Seq  int            `json:"seq"`
	Kind string         `json:"kind"`
	Data map[string]any `json:"data"`
}

type EventPage struct {
	Events []Event `json:"events"`
	Next   int     `json:"next"`
	More   bool    `json:"more"`
}

// Source bounds concurrent sandbox reads, including reads from multiple browsers.
type Source struct {
	Registry Registry
	Client   func(sandbox.Record) (TaskReader, error)
	VMNames  func() map[string]string
	reads    chan struct{}
}

func NewSource(registry Registry, client func(sandbox.Record) (TaskReader, error)) *Source {
	return &Source{Registry: registry, Client: client, reads: make(chan struct{}, 4)}
}

func (s *Source) acquire(ctx context.Context) error {
	select {
	case s.reads <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Source) Overview(ctx context.Context) ([]Agent, error) {
	records, err := s.Registry.ListSandboxes()
	if err != nil {
		return nil, fmt.Errorf("read sandbox registry: %w", err)
	}
	sort.Slice(records, func(i, j int) bool { return records[i].ID < records[j].ID })
	names := map[string]string{}
	if s.VMNames != nil {
		names = s.VMNames()
	}
	agents := make([]Agent, len(records))
	var group sync.WaitGroup
	for index, record := range records {
		group.Go(func() { agents[index] = s.readAgent(ctx, record, names[record.LinkedVM]) })
	}
	group.Wait()
	return agents, nil
}

func (s *Source) readAgent(ctx context.Context, record sandbox.Record, vmName string) Agent {
	agent := Agent{ID: record.ID, Runtime: record.AgentRuntime, VM: record.LinkedVM,
		VMName: vmName, Gateway: record.GatewayName, SandboxState: record.State, Tasks: []Task{}}
	if record.Lite {
		agent.Error = "Lite sandbox; no persisted agent tasks."
	} else if err := s.readTasks(ctx, record, &agent); err != nil {
		// Command errors can include provider diagnostics or credentials. Keep them
		// out of the web response and keep the other agents visible.
		agent.Error = "Cannot read tasks. Check the sandbox and its managed gateway with the CLI."
	}
	agent.CheckedAt = time.Now().UTC()
	return agent
}

func (s *Source) readTasks(ctx context.Context, record sandbox.Record, agent *Agent) error {
	if err := s.acquire(ctx); err != nil {
		return err
	}
	defer func() { <-s.reads }()
	client, err := s.Client(record)
	if err != nil {
		return err
	}
	raw, err := client.List(ctx, record.ID, record.ActiveTaskRunsDir)
	if err != nil {
		return err
	}
	var payload struct {
		Tasks []Task `json:"tasks"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}
	if payload.Tasks == nil {
		return errors.New("missing task list")
	}
	agent.Tasks = payload.Tasks
	agent.Available = true
	return nil
}

func (s *Source) reader(ctx context.Context, id string) (TaskReader, sandbox.Record, error) {
	records, err := s.Registry.ListSandboxes()
	if err != nil {
		return nil, sandbox.Record{}, err
	}
	for _, record := range records {
		if record.ID == id {
			if err := ctx.Err(); err != nil {
				return nil, record, err
			}
			client, err := s.Client(record)
			return client, record, err
		}
	}
	return nil, sandbox.Record{}, ErrNotFound
}

func (s *Source) Task(ctx context.Context, agentID, taskID string) (TaskDetail, error) {
	if err := s.acquire(ctx); err != nil {
		return TaskDetail{}, err
	}
	defer func() { <-s.reads }()
	client, record, err := s.reader(ctx, agentID)
	if err != nil {
		return TaskDetail{}, err
	}
	raw, err := client.Status(ctx, agentID, taskID, record.ActiveTaskRunsDir)
	if err != nil {
		return TaskDetail{}, err
	}
	var detail TaskDetail
	if err := json.Unmarshal(raw, &detail); err != nil {
		return detail, err
	}
	if detail.ID != taskID {
		return detail, errors.New("task response does not match request")
	}
	detail.Requests, err = approvalDisplay(detail.Requests)
	return detail, err
}

// Preserve numeric spelling in approval arguments; browser JSON numbers can lose
// integer precision. Decisions send only the immutable request ID back to the CLI.
func approvalDisplay(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return raw, nil
	}
	var requests []map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&requests); err != nil {
		return nil, err
	}
	for _, request := range requests {
		payload, _ := request["payload"].(map[string]any)
		calls, _ := payload["approvals"].([]any)
		for _, value := range calls {
			if call, ok := value.(map[string]any); ok {
				text, err := json.MarshalIndent(call["args"], "", "  ")
				if err != nil {
					return nil, err
				}
				call["args_display"] = string(text)
			}
		}
	}
	return json.Marshal(requests)
}

// Events reads the latest events once, then uses an advancing cursor for polling.
func (s *Source) Events(ctx context.Context, agentID, taskID string, after int) (EventPage, error) {
	if err := s.acquire(ctx); err != nil {
		return EventPage{}, err
	}
	defer func() { <-s.reads }()
	client, record, err := s.reader(ctx, agentID)
	if err != nil {
		return EventPage{}, err
	}
	var raw json.RawMessage
	if after == 0 {
		raw, err = client.Events(ctx, agentID, taskID, 100, record.ActiveTaskRunsDir)
	} else {
		raw, err = client.EventsPage(ctx, agentID, taskID, after, 100, record.ActiveTaskRunsDir)
	}
	if err != nil {
		return EventPage{}, err
	}
	page := EventPage{Next: after}
	if err := json.Unmarshal(raw, &page); err != nil {
		return page, err
	}
	if page.Events == nil {
		return page, errors.New("missing event list")
	}
	for _, event := range page.Events {
		delete(event.Data, "checkpoint")
		page.Next = max(page.Next, event.Seq)
	}
	page.More = after > 0 && len(page.Events) == 100
	return page, nil
}
