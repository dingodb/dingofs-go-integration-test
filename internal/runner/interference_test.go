package runner

import (
	"bytes"
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/payload"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

type swappedReader struct {
	foreign []byte
}

func (r swappedReader) WriteFile(_ context.Context, _ string, b []byte) (executor.OpResult, error) {
	return executor.OpResult{Bytes: int64(len(b))}, nil
}
func (r swappedReader) ReadFile(context.Context, string) ([]byte, executor.OpResult, error) {
	return r.foreign, executor.OpResult{Bytes: int64(len(r.foreign))}, nil
}
func (r swappedReader) Remove(context.Context, string) (executor.OpResult, error) {
	return executor.OpResult{}, nil
}
func (r swappedReader) Exists(context.Context, string) (bool, executor.OpResult, error) {
	return false, executor.OpResult{}, nil
}

func TestSiblingPayloadCannotPass(t *testing.T) {
	tc, _ := cases.Lookup("fs.smoke")
	for _, tt := range []struct {
		group, id string
		want      report.Status
	}{
		{"a", "fs.smoke", report.Pass}, // deterministic replay
		{"b", "fs.smoke", report.Fail},
		{"a", "data.overwrite", report.Fail},
	} {
		data, err := check.Payload(payload.WorkloadSeed(1, tt.group, tt.id), "payload", 1, 0, 65536)
		if err != nil {
			t.Fatal(err)
		}
		ledger, err := check.New(tc.Spec)
		if err != nil {
			t.Fatal(err)
		}
		err = tc.Run(t.Context(), &cases.CaseContext{Seed: payload.WorkloadSeed(1, "a", tc.ID), Checks: ledger, Client: swappedReader{foreign: data}})
		if got := ledger.Finish(); got.Status != tt.want || (err == nil) != (tt.want == report.Pass) {
			t.Fatalf("%s/%s status=%s error=%v", tt.group, tt.id, got.Status, err)
		}
	}
}

func TestParallelApprovalCannotCoverSharedObservations(t *testing.T) {
	tc, _ := cases.Lookup("fs.smoke")
	for _, capability := range []string{"cache.observe", "cache.member.observe", "client.remount", "control.dirstat", "client.role-stop"} {
		tc.Execution.Capabilities = []string{capability}
		if policyFor(tc).Mode == parallelMode {
			t.Errorf("inherited parallel approval for %s", capability)
		}
	}
}

// Both cases use payload generation 1 and the same length. Hold each reader
// until the other case has written and deliberately cross the two streams.
type crossedClient struct {
	swappedReader
	send, receive chan []byte
}

func (c crossedClient) WriteFile(ctx context.Context, _ string, data []byte) (executor.OpResult, error) {
	select {
	case c.send <- bytes.Clone(data):
		return executor.OpResult{Bytes: int64(len(data))}, nil
	case <-ctx.Done():
		return executor.OpResult{}, ctx.Err()
	}
}

func (c crossedClient) ReadFile(ctx context.Context, _ string) ([]byte, executor.OpResult, error) {
	select {
	case data := <-c.receive:
		return data, executor.OpResult{Bytes: int64(len(data))}, nil
	case <-ctx.Done():
		return nil, executor.OpResult{}, ctx.Err()
	}
}

func TestSiblingPayloadConcurrentCrossRead(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var tasks []caseTask
	for i, id := range []string{"fs.smoke", "data.overwrite"} {
		tc, ok := cases.Lookup(id)
		if !ok {
			t.Fatal(id)
		}
		tasks = append(tasks, caseTask{Index: i, Case: tc, Policy: policyFor(tc)})
	}
	streams := []chan []byte{make(chan []byte, 1), make(chan []byte, 1)}
	outcomes, peak := scheduleCases(ctx, 2, tasks, func(ctx context.Context, task caseTask) caseOutcome {
		ledger, err := check.New(task.Case.Spec)
		if err != nil {
			t.Error(err)
			return caseOutcome{}
		}
		client := crossedClient{send: streams[task.Index], receive: streams[1-task.Index]}
		err = task.Case.Run(ctx, &cases.CaseContext{Seed: payload.WorkloadSeed(1, "g", task.Case.ID), Checks: ledger, Client: client})
		if err == nil {
			t.Errorf("%s accepted foreign content", task.Case.ID)
		}
		return caseOutcome{Result: ledger.Finish()}
	})
	if peak != 2 || ctx.Err() != nil {
		t.Fatalf("peak=%d err=%v", peak, ctx.Err())
	}
	for _, o := range outcomes {
		checks := o.Result.Checks
		if o.Result.Status != report.Fail || len(checks) != 3 || checks[1].Key != "length/v1" || !checks[1].Passed || checks[2].Key != "content/v1" || checks[2].Passed {
			t.Fatalf("%s expected content failure after successful length check, got %+v", tasks[o.Index].Case.ID, checks)
		}
	}
}
