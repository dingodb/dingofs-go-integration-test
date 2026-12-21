package config

import (
	"bytes"
	"testing"
)

func TestRetentionInventoryAndWorker(t *testing.T) {
	targets, err := RetentionTargets(shared40, "node40", false)
	if err != nil || len(targets) == 0 {
		t.Fatal(err)
	}
	for ep, q := range targets {
		if ep.Host != "dingofs@10.220.32.40" || q.Apply || q.Policy.SuccessDays != 3 || q.Policy.FailureDays != 7 {
			t.Fatal("wrong selection")
		}
		if _, ok := q.Roots["/home/dingofs/mount_dingofs"]; ok {
			t.Fatal("borrowed mount selected")
		}
	}
	if _, err = RetentionTargets(shared40, "node40-sunjj", true); err == nil {
		t.Fatal("selected query-only account")
	}
	raw, _, _, err := ProjectWorker(shared40, "node40", WorkerResources{Clients: []string{"client1"}})
	if err != nil {
		t.Fatal(err)
	}
	worker, _, err := decodeEnvironment(bytes.NewReader(raw), "worker.yaml")
	if err != nil || worker.Environment.Retention == nil || worker.Environment.Retention.FailureDays != 7 {
		t.Fatal(err)
	}
	path := modifiedInventory(t, shared40, map[string]any{"integration.retention.failure_days": 1})
	if err = ValidateInventory(path); err == nil {
		t.Fatal("inverted retention accepted")
	}
	cfg, err := LoadSelectionEnvironmentFile("../../configs/suites/managed/filesystem/management.yaml", "", "integration", shared40)
	if err != nil || cfg.Retention == nil {
		t.Fatal("policy lost during selection", err)
	}
}
