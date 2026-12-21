// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package harnesscli

import (
	"reflect"
	"testing"

	"github.com/NVIDIA/NemoCUA/internal/openshell"
)

func TestEventsPageUsesAgentCursorWithoutScanningHistory(t *testing.T) {
	var calls int
	client := &Client{AgentRuntime: "native", Runtime: nativeTestRunner(func(args []string) (openshell.Result, error) {
		calls++
		command, rest := nativeTestCommand(args)
		want := []string{"--task-id", "t1", "--after", "4000", "--limit", "100"}
		if command != "events" || !reflect.DeepEqual(rest, want) {
			t.Fatalf("command=%s args=%v", command, rest)
		}
		return nativeResponse(`{"events":[{"seq":4001,"kind":"progress","data":{}}]}`), nil
	})}
	raw, err := client.EventsPage(t.Context(), "sandbox", "t1", 4000, 100, "/custom/runs")
	if err != nil || calls != 1 || len(raw) == 0 {
		t.Fatalf("calls=%d raw=%s err=%v", calls, raw, err)
	}
}

func TestEventsPageRejectsInvalidRangesBeforeDispatch(t *testing.T) {
	client := &Client{}
	for _, test := range []struct{ after, limit int }{{-1, 100}, {0, 0}, {0, 1001}} {
		if _, err := client.EventsPage(t.Context(), "a", "t1", test.after, test.limit, ""); err == nil {
			t.Fatalf("accepted %+v", test)
		}
	}
}
