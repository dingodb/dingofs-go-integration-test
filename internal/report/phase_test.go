package report

import (
	"encoding/json"
	"testing"
	"time"
)

func TestPhaseRecordWireFormat(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	record := PhaseRecord{
		At: at, RunID: "run", SessionID: "session", InstanceID: "case-1", CaseID: "data.fsync_visibility",
		ActorID: "client2", TaskID: "read", Phase: "reader-open", State: "failed",
		Path: "payload", Bytes: 8, Digest: "hash", Errno: 5, Error: "read error",
	}
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]any{
		"at": "2026-01-02T03:04:05Z", "run_id": "run", "session_id": "session", "instance_id": "case-1", "case_id": "data.fsync_visibility",
		"actor_id": "client2", "task_id": "read", "phase": "reader-open", "state": "failed", "path": "payload",
		"bytes": float64(8), "sha256": "hash", "errno": float64(5), "error": "read error",
	} {
		if fields[k] != want {
			t.Errorf("%s = %v, want %v", k, fields[k], want)
		}
	}
}
