// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package portal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/NVIDIA/NemoCUA/internal/sandbox"
)

type registryStub struct {
	records []sandbox.Record
	err     error
}

func (r registryStub) ListSandboxes() ([]sandbox.Record, error) {
	return append([]sandbox.Record(nil), r.records...), r.err
}

type readerStub struct {
	list   func(context.Context, string, string) (json.RawMessage, error)
	status json.RawMessage
	events func(after, limit int) (json.RawMessage, error)
}

func (r readerStub) List(ctx context.Context, target, dir string) (json.RawMessage, error) {
	return r.list(ctx, target, dir)
}

func (r readerStub) Status(context.Context, string, string, string) (json.RawMessage, error) {
	return r.status, nil
}

func (r readerStub) Events(_ context.Context, _, _ string, limit int, _ string) (json.RawMessage, error) {
	return r.events(0, limit)
}

func (r readerStub) EventsPage(_ context.Context, _, _ string, after, limit int, _ string) (json.RawMessage, error) {
	return r.events(after, limit)
}

func TestOverviewIsolatesUnavailableAgentsAndUsesRecordedRunsDirectory(t *testing.T) {
	registry := registryStub{records: []sandbox.Record{
		{ID: "offline", AgentRuntime: "native"},
		{ID: "online", AgentRuntime: "codex", LinkedVM: "vm-1", ActiveTaskRunsDir: "/custom/runs"},
		{ID: "lite", Lite: true},
	}}
	source := NewSource(registry, func(record sandbox.Record) (TaskReader, error) {
		if record.Lite {
			t.Error("Lite sandbox must not invoke an agent")
		}
		return readerStub{list: func(_ context.Context, id, dir string) (json.RawMessage, error) {
			if id == "offline" {
				return nil, errors.New("provider-secret must not reach the browser")
			}
			if dir != "/custom/runs" {
				t.Errorf("runs directory = %q", dir)
			}
			return json.RawMessage(`{"tasks":[{"task_id":"t1","query":"Build a report","state":"completed","revision":12}]}`), nil
		}}, nil
	})
	source.VMNames = func() map[string]string { return map[string]string{"vm-1": "Windows"} }
	agents, err := source.Overview(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(agents) != 3 || agents[0].ID != "lite" || agents[1].Available || !agents[2].Available {
		t.Fatalf("agents = %+v", agents)
	}
	if agents[2].VMName != "Windows" || len(agents[2].Tasks) != 1 || agents[2].Tasks[0].ID != "t1" {
		t.Fatalf("online agent = %+v", agents[2])
	}
	raw, _ := json.Marshal(agents)
	if strings.Contains(string(raw), "provider-secret") {
		t.Fatal("raw command error leaked")
	}
}

func TestOverviewRejectsMalformedDataInsteadOfShowingAnIdleAgent(t *testing.T) {
	for _, payload := range []string{`{}`, `{"tasks":null}`, `not json`} {
		source := NewSource(registryStub{records: []sandbox.Record{{ID: "a"}}}, func(sandbox.Record) (TaskReader, error) {
			return readerStub{list: func(context.Context, string, string) (json.RawMessage, error) {
				return json.RawMessage(payload), nil
			}}, nil
		})
		agents, err := source.Overview(t.Context())
		if err != nil || len(agents) != 1 || agents[0].Available || agents[0].Error == "" {
			t.Fatalf("payload %q: agents=%+v error=%v", payload, agents, err)
		}
	}
}

func TestOverviewBoundsConcurrentReadsAndCancelsWaitingReads(t *testing.T) {
	var active, peak atomic.Int32
	records := make([]sandbox.Record, 12)
	for i := range records {
		records[i].ID = fmt.Sprint(i)
	}
	source := NewSource(registryStub{records: records}, func(sandbox.Record) (TaskReader, error) {
		return readerStub{list: func(ctx context.Context, _, _ string) (json.RawMessage, error) {
			count := active.Add(1)
			defer active.Add(-1)
			for current := peak.Load(); count > current; current = peak.Load() {
				if peak.CompareAndSwap(current, count) {
					break
				}
			}
			<-ctx.Done()
			return nil, ctx.Err()
		}}, nil
	})
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	agents, err := source.Overview(ctx)
	if err != nil || len(agents) != 12 || peak.Load() > 4 || active.Load() != 0 {
		t.Fatalf("agents=%d peak=%d active=%d err=%v", len(agents), peak.Load(), active.Load(), err)
	}
}

func TestTaskDetailsOmitCheckpointAndConfiguration(t *testing.T) {
	source := NewSource(registryStub{records: []sandbox.Record{{ID: "known"}}}, func(sandbox.Record) (TaskReader, error) {
		return readerStub{status: json.RawMessage(`{"task_id":"t1","query":"Report","state":"running","used_requests":2,"steps":[],"plan":{"steps":[]},"checkpoint":{"history":"private-history"},"api_key":"provider-secret"}`)}, nil
	})
	detail, err := source.Task(t.Context(), "known", "t1")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(detail)
	if err != nil || detail.Query != "Report" || strings.Contains(string(raw), "private-history") || strings.Contains(string(raw), "provider-secret") {
		t.Fatalf("detail = %s, error = %v", raw, err)
	}
	if _, err := source.Task(t.Context(), "unknown", "t1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown agent: %v", err)
	}
}

func TestEventPollingStartsAtTailThenAdvancesWithoutRescanning(t *testing.T) {
	var cursors []int
	source := NewSource(registryStub{records: []sandbox.Record{{ID: "a"}}}, func(sandbox.Record) (TaskReader, error) {
		return readerStub{events: func(after, limit int) (json.RawMessage, error) {
			cursors = append(cursors, after)
			if limit != 100 {
				t.Errorf("limit=%d", limit)
			}
			return json.RawMessage(fmt.Sprintf(`{"events":[{"seq":%d,"kind":"progress","data":{"checkpoint":{"private":"history"},"status":"running"}}]}`, max(200, after)+1)), nil
		}}, nil
	})
	first, err := source.Events(t.Context(), "a", "t1", 0)
	if err != nil {
		t.Fatal(err)
	}
	next, err := source.Events(t.Context(), "a", "t1", first.Next)
	if err != nil || len(cursors) != 2 || cursors[1] != 201 || next.Next != 202 {
		t.Fatalf("cursors=%v next=%+v err=%v", cursors, next, err)
	}
	if _, present := next.Events[0].Data["checkpoint"]; present {
		t.Fatal("event response contains a checkpoint")
	}
}

func TestRegistryErrorIsNotAnEmptyWorkspace(t *testing.T) {
	source := NewSource(registryStub{err: errors.New("unreadable")}, nil)
	if _, err := source.Overview(t.Context()); err == nil {
		t.Fatal("registry failure was hidden")
	}
}

func TestEventPayloadRequiresAnExplicitEventList(t *testing.T) {
	for _, payload := range []string{`{}`, `{"events":null}`, `not json`, `{"events":[]}`} {
		for _, after := range []int{0, 100} {
			source := NewSource(registryStub{records: []sandbox.Record{{ID: "a"}}}, func(sandbox.Record) (TaskReader, error) {
				return readerStub{events: func(int, int) (json.RawMessage, error) {
					return json.RawMessage(payload), nil
				}}, nil
			})
			page, err := source.Events(t.Context(), "a", "t1", after)
			if payload != `{"events":[]}` {
				if err == nil {
					t.Fatalf("accepted malformed event payload %q", payload)
				}
				continue
			}
			if err != nil || page.Events == nil || len(page.Events) != 0 || page.Next != after {
				t.Fatalf("empty event list: page=%+v err=%v", page, err)
			}
		}
	}
}
