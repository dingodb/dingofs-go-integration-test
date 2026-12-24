package cases

import (
	"bytes"
	"context"
	"strings"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

func (f *transitionFixture) PwriteBlockOnce(ctx context.Context, path string, off int64, b []byte) (executor.OpResult, error) {
	return f.WriteAtSync(ctx, path, off, b)
}

func TestPwriteHistoryOrder(t *testing.T) {
	// Known final bytes for each of the eight blocks. Blocks 0 and 1 have
	// competing writes, but on block 1 the first finished before the second.
	r := historyRound{path: "example"}
	var data []byte
	for block := 0; block < 8; block++ {
		payload := bytes.Repeat([]byte{byte(block + 1)}, historyBlock)
		r.writes = append(r.writes, blockWrite{block: block, generation: block + 1, start: 4, end: 8, data: payload})
		data = append(data, payload...)
	}
	other := bytes.Repeat([]byte{99}, historyBlock)
	r.writes = append(r.writes, blockWrite{block: 0, generation: 9, start: 2, end: 5, data: other}, blockWrite{block: 1, generation: 10, start: 2, end: 3, data: other})
	if err := r.verify(data); err != nil {
		t.Fatal(err)
	}
	copy(data, other)
	if err := r.verify(data); err != nil {
		t.Fatal("legal concurrent winner rejected", err)
	}
	for _, n := range []int{1, historyBlock - 1, historyBlock} {
		bad := bytes.Clone(data)
		copy(bad[historyBlock:], other[:n])
		if err := r.verify(bad); err == nil || !strings.Contains(err.Error(), "block=1") {
			t.Fatalf("accepted %d stale bytes: %v", n, err)
		}
	}
	for _, b := range [][]byte{data[1:], append(bytes.Clone(data), 0)} {
		if r.verify(b) == nil {
			t.Fatal("accepted wrong size")
		}
	}
}

func TestPwriteHistoryFailureEvidence(t *testing.T) {
	tc, _ := Lookup("data.pwrite_history")
	for _, f := range []struct{ role, fault, want string }{
		{"client2", "short", "phase-1"},
		{"client1", "drop", "block="},
		{"client3", "guard", "block=0"},
	} {
		t.Run(f.fault, func(t *testing.T) {
			l, _ := check.New(tc.Spec)
			c := transitionContext(t, l, tc.ID)
			c.Clients[f.role].(*transitionFixture).fault = f.fault
			c.Observations = &[]report.VisibilityObservation{}
			err := tc.Run(t.Context(), c)
			if err == nil || !strings.Contains(err.Error(), f.want) || l.Finish().Status != report.Fail {
				t.Fatalf("fault %s not detected: %v", f.fault, err)
			}
			if len(*c.Observations) < 2 {
				t.Fatal("no write history")
			}
		})
	}
}

type strictReader struct {
	Client
	fault string
	reads int
}

func (r *strictReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	b, op, e := r.Client.ReadFile(ctx, path)
	r.reads++
	// In final-consistency mode the second read precedes the first rename.
	if r.reads == 2 {
		switch r.fault {
		case "missing":
			return nil, executor.OpResult{Errno: int(syscall.ENOENT)}, nil
		case "short":
			op.Bytes--
		case "torn":
			b[0] ^= 1
		case "future":
			b, e = check.Payload(11, "rename-overwrite", 1, 0, len(b))
		}
	}
	return b, op, e
}

func TestStrictRenameChecksEverySampleUnderFinalConsistency(t *testing.T) {
	tc, _ := Lookup("meta.rename_overwrite_strict")
	for fault, want := range map[string]string{"missing": "disappeared", "short": "returned", "torn": "partial or mixed", "future": "unpublished"} {
		t.Run(fault, func(t *testing.T) {
			l, _ := check.New(tc.Spec)
			c := successfulCaseContext(t, tc.ID, l)
			c.ConsistencyContract = "final-consistency"
			c.ConsistencyWindow = time.Millisecond
			c.Reader = &strictReader{Client: c.Reader, fault: fault}
			c.parameters = map[string]string{"rounds": "3", "version_size": "4KiB"}
			err := registrations[tc.ID].Handler(t.Context(), c)
			if err == nil || !strings.Contains(err.Error(), want) || l.Finish().Status != report.Fail {
				t.Fatalf("fault %s: %v", fault, err)
			}
		})
	}
}
