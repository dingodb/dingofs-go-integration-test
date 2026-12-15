package cases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
)

// A successful syscall is required even though remove contributes no ledger key.
type rejectedOverwriteRemoval struct{ Client }

func (rejectedOverwriteRemoval) Remove(context.Context, string) (executor.OpResult, error) {
	return executor.OpResult{Errno: int(syscall.EACCES)}, nil
}

func TestOverwriteVisibilitySteps(t *testing.T) {
	tc, ok := Lookup("data.overwrite_visibility")
	if !ok {
		t.Fatal("missing cross-client overwrite case")
	}
	ids := []string{"write-v1", "read-v1", "write-v2", "read-v2", "remove", "check-deleted"}
	actors := []string{"client1", "client2", "client1", "client2", "client1", "client2"}
	if len(tc.Definition.Steps) != len(ids) || len(tc.Spec.Required) != 10 {
		t.Fatalf("unexpected step or check count: %+v", tc.Definition)
	}
	for i, step := range tc.Definition.Steps {
		if step.ID != ids[i] || step.Actor != actors[i] || step.Description == "" {
			t.Fatalf("unexpected step %d: %+v", i, step)
		}
		for _, k := range step.Checks {
			if step.Expectations[k] == "" {
				t.Fatalf("%s: missing expectation for %s", step.ID, k)
			}
		}
	}

	for _, test := range []struct {
		name string
		want []string
	}{
		{"normal", []string{"PASS", "PASS", "PASS", "PASS", "PASS", "PASS"}},
		{"stale", []string{"PASS", "PASS", "PASS", "FAIL", "NOT_RUN", "NOT_RUN"}},
		{"remove-denied", []string{"PASS", "PASS", "PASS", "PASS", "FAIL", "NOT_RUN"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			root := localClient{t.TempDir()}
			ledger := visibilityLedger(t)
			rec := &steptrace.Recorder{Checks: ledger.StepChecks, Classify: func(err error) string {
				var mismatch *ConsistencyError
				var target *TargetError
				if errors.As(err, &mismatch) || errors.As(err, &target) {
					return "FAIL"
				}
				return "ERROR"
			}}
			const window = 50 * time.Millisecond
			var obs []report.VisibilityObservation
			c := &CaseContext{Client: root, Reader: root, Checks: ledger, Seed: 1, ConsistencyWindow: window, ConsistencyContract: "final-consistency", Observations: &obs}
			switch test.name {
			case "stale":
				c.Reader = &staleReader{Client: root}
			case "remove-denied":
				c.Client = rejectedOverwriteRemoval{root}
			}
			err := tc.Run(steptrace.WithRecorder(t.Context(), rec), c)
			got := rec.Snapshot()
			if len(got) != len(test.want) {
				t.Fatalf("got %d steps: %v", len(got), err)
			}
			for i, step := range got {
				if step.ID != ids[i] || step.Actor != actors[i] || step.Status != test.want[i] {
					t.Fatalf("step %d want %s, got %+v, err=%v", i, test.want[i], step, err)
				}
			}
			if len(obs) < 2 || obs[0].Phase != "v1" || obs[1].Phase != "v2" || obs[1].RoundStartedElapsed < window ||
				obs[0].Length != 65536 || obs[1].Length != 65536 || len(obs[0].Digest) != 64 || len(obs[1].Digest) != 64 {
				t.Fatalf("wrong read boundary or evidence: %+v", obs)
			}
			result := ledger.Finish()
			switch test.name {
			case "stale":
				var mismatch *ConsistencyError
				if !errors.As(err, &mismatch) || len(obs) != 2 || obs[1].Digest != obs[0].Digest || result.Status == report.Pass {
					t.Fatalf("expected stale read failure, got %v %+v", err, obs)
				}
				// The writer published a full v2. Only the reader saw stale data.
				path := tc.Definition.Parameters["filename"]
				disk, _, readErr := root.ReadFile(t.Context(), path)
				want, payloadErr := check.Payload(c.Seed, path, 2, 0, 65536)
				if readErr != nil || payloadErr != nil || !bytes.Equal(disk, want) || fmt.Sprintf("%x", sha256.Sum256(disk)) == obs[1].Digest {
					t.Fatal("expected full, distinct v2 on disk")
				}
			case "remove-denied":
				var target *TargetError
				if !errors.As(err, &target) || target.Errno != int(syscall.EACCES) || len(obs) != 2 || result.Status == report.Pass {
					t.Fatalf("remove failure not preserved: %v %+v", err, obs)
				}
			default:
				if err != nil || result.Status != report.Pass || len(result.Checks) != 10 || result.VerifiedBytes != 2*65536 {
					t.Fatalf("unexpected verdict: %v %+v", err, result)
				}
				if len(obs) != 3 || obs[1].Digest == obs[0].Digest || obs[2].Phase != "delete" || obs[2].RoundStartedElapsed < window || obs[2].Exists == nil || *obs[2].Exists {
					t.Fatalf("wrong final observations: %+v", obs)
				}
			}
		})
	}
}

func TestOverwritePlanRejectsDrift(t *testing.T) {
	tc, ok := Lookup("data.overwrite_visibility")
	if !ok {
		t.Fatal("missing cross-client overwrite case")
	}
	for _, test := range []struct {
		name   string
		change func(*CaseDefinition)
	}{
		{"role", func(d *CaseDefinition) { d.Steps[1].Actor = "client1" }},
		{"generation", func(d *CaseDefinition) { d.Steps[2].Generation = 1 }},
		{"order", func(d *CaseDefinition) { d.Steps[1], d.Steps[2] = d.Steps[2], d.Steps[1] }},
		{"wrong-operation", func(d *CaseDefinition) { d.Steps[3].Operation = "轮询校验内容" }},
		{"missing-check", func(d *CaseDefinition) { d.Steps[3].Checks = d.Steps[3].Checks[:2] }},
		{"reordered-checks", func(d *CaseDefinition) { slices.Reverse(d.Steps[1].Checks) }},
		{"remove-check", func(d *CaseDefinition) { d.Steps[4].Checks = []string{"removed"} }},
		{"extra-boundary", func(d *CaseDefinition) { d.Steps[3].Boundary = "close-returned" }},
		{"unsafe-filename", func(d *CaseDefinition) { d.Parameters["filename"] = "../file" }},
		{"oversized", func(d *CaseDefinition) { d.Parameters["version_size"] = "16MiB+1" }},
		{"extra-parameter", func(d *CaseDefinition) { d.Parameters["other"] = "1" }},
		{"missing-step", func(d *CaseDefinition) { d.Steps = d.Steps[:5] }},
		{"single-client-substitution", func(d *CaseDefinition) { one, _ := Lookup("data.overwrite"); d.Steps = one.Definition.Steps }},
	} {
		t.Run(test.name, func(t *testing.T) {
			d := cloneDefinition(tc.Definition)
			test.change(&d)
			if err := ValidateDefinition(d); err == nil {
				t.Fatalf("accepted %s", test.name)
			}
		})
	}
}

func TestOverwriteActionsReusableByNewCase(t *testing.T) {
	const path = "definitions/data/overwrite_visibility.yaml"
	raw, err := definitionFiles.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	other := strings.NewReplacer("data.overwrite_visibility", "data.custom_visibility", "64KiB", "8192B", "payload", "custom.bin").Replace(string(raw))
	catalog, err := LoadCatalog(fstest.MapFS{path: {Data: []byte(other)}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tc := catalog[0]
	if tc.ID != "data.custom_visibility" || tc.Execution.Clients.Mode != WriterReader ||
		!tc.Execution.Clients.IndependentMounts || !tc.Execution.Clients.SameFilesystem ||
		!slices.Equal(tc.Execution.ConsistencyContracts, []string{"final-consistency"}) {
		t.Fatalf("wrong client requirements: %+v", tc.Execution)
	}
	ledger := visibilityLedger(t)
	base := localClient{t.TempDir()}
	rec := &steptrace.Recorder{Checks: ledger.StepChecks}
	c := &CaseContext{Client: base, Reader: base, Checks: ledger, Seed: 2, ConsistencyWindow: 30 * time.Millisecond, ConsistencyContract: "final-consistency"}
	if err := tc.Run(steptrace.WithRecorder(t.Context(), rec), c); err != nil {
		t.Fatal(err)
	}
	if result := ledger.Finish(); result.Status != report.Pass || result.VerifiedBytes != 2*8192 {
		t.Fatalf("non-default size not honored: %+v", result)
	}
	for _, s := range rec.Snapshot() {
		if s.Path != "custom.bin" {
			t.Fatalf("wrong path for %s: %s", s.ID, s.Path)
		}
	}
}
