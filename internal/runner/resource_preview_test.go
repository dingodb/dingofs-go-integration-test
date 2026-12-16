package runner

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBatchResourceSummaryUsesSelectionNumbersWithoutChangingPlan(t *testing.T) {
	preview := func(source, name string) *ResourcePreview {
		return &ResourcePreview{Environment: "cluster", LockSource: source, Bindings: []ResourceBinding{
			{Mode: "managed", Groups: []string{name}, Clients: []ClientBinding{{Host: "test", Role: "client1"}}},
		}}
	}
	batches := []*ResourcePreview{preview("main", "one"), nil, preview("main", "another"), preview("different", "one")}
	before, _ := json.Marshal(batches)
	out := BatchResourceSummary(batches)
	after, _ := json.Marshal(batches)
	if strings.Count(out, "资源预览") != 2 || !strings.Contains(out, "批次 01、03") || !strings.Contains(out, "批次 04") || string(before) != string(after) {
		t.Fatal(out)
	}
}
