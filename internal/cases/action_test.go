package cases

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

// Model a writer corrupting its input buffer before persisting it. The verifier
// must reproduce the original bytes independently of this buffer.
type mutatingWriter struct{ Client }

func (w mutatingWriter) WriteFile(ctx context.Context, name string, p []byte) (executor.OpResult, error) {
	p[17] ^= 0xff
	return w.Client.WriteFile(ctx, name, p)
}

func TestExecutableReadRegeneratesExpectedContent(t *testing.T) {
	tc, _ := Lookup("fs.smoke")
	l, _ := check.New(tc.Spec)
	err := tc.Run(context.Background(), &CaseContext{Client: mutatingWriter{localClient{t.TempDir()}}, Checks: l, Seed: 103})
	r := l.Finish()
	if err == nil || r.Status != report.Fail || r.VerifiedBytes != 0 {
		t.Fatalf("same-length corrupted read: err=%v result=%+v", err, r)
	}
	if last := r.Checks[len(r.Checks)-1]; last.Key != "content/v1" || last.Passed || !strings.Contains(last.Detail, "offset=17") {
		t.Fatalf("missing mismatch location: %+v", last)
	}
}

type shortWriter struct{ Client }

func (w shortWriter) WriteFile(ctx context.Context, name string, p []byte) (executor.OpResult, error) {
	return w.Client.WriteFile(ctx, name, p[:len(p)-1])
}

func TestExecutableShortWriteStopsBeforeRead(t *testing.T) {
	tc, _ := Lookup("data.overwrite")
	l, _ := check.New(tc.Spec)
	err := tc.Run(context.Background(), &CaseContext{Client: shortWriter{localClient{t.TempDir()}}, Checks: l, Seed: 19})
	r := l.Finish()
	if err == nil || r.Status != report.Fail || r.VerifiedBytes != 0 || len(r.Checks) != 1 || r.Checks[0].Key != "write-complete/v1" || r.Checks[0].Passed {
		t.Fatalf("short write: err=%v result=%+v", err, r)
	}
}

func TestExecutablePilotsPreserveCoverage(t *testing.T) {
	for _, tt := range []struct {
		id       string
		checks   []string
		verified int64
	}{
		{"fs.smoke", []string{"write-complete/v1", "length/v1", "content/v1", "deleted"}, 65536},
		{"data.overwrite", []string{"write-complete/v1", "length/v1", "content/v1", "write-complete/v2", "length/v2", "content/v2", "deleted"}, 131072},
		{"data.disjoint_pwrite", []string{"initial-size", "write-count", "final-digest", "reader-converged", "block-content"}, 32768},
	} {
		t.Run(tt.id, func(t *testing.T) {
			tc, _ := Lookup(tt.id)
			l, _ := check.New(tc.Spec)
			c := successfulCaseContext(t, tt.id, l)
			if err := tc.Run(context.Background(), c); err != nil {
				t.Fatal(err)
			}
			r := l.Finish()
			var observed []string
			for _, item := range r.Checks {
				observed = append(observed, item.Key)
			}
			if tc.Execution.Clients.SameNamespaceRoot != (tt.id == "data.disjoint_pwrite") {
				t.Fatalf("unexpected same-namespace-root requirement: %+v", tc.Execution.Clients)
			}
			if r.Status != report.Pass || r.VerifiedBytes != tt.verified || !slices.Equal(observed, tt.checks) || tc.Definition.Version != 2 {
				t.Fatalf("version=%d bytes=%d checks=%v status=%s", tc.Definition.Version, r.VerifiedBytes, observed, r.Status)
			}
		})
	}
}

type shortPositionedWriter struct{ sparseLocal }

func (w shortPositionedWriter) WriteSharedAtSync(ctx context.Context, p string, offset int64, data []byte) (executor.OpResult, error) {
	if offset == 4096 {
		return executor.OpResult{Bytes: 4095}, nil
	}
	return w.sparseLocal.WriteSharedAtSync(ctx, p, offset, data)
}

func TestDisjointShortWriteIdentifiesRoleOffsetAndByteCount(t *testing.T) {
	tc, _ := Lookup("data.disjoint_pwrite")
	l, _ := check.New(tc.Spec)
	c := successfulCaseContext(t, tc.ID, l)
	c.ReaderBoundary = shortPositionedWriter{c.ReaderBoundary.(*disjointLocal).sparseLocal}
	err := tc.Run(context.Background(), c)
	for _, want := range []string{"client2", "offset=4096", "expected=4096", "actual=4095"} {
		if !strings.Contains(fmt.Sprint(err), want) {
			t.Fatalf("missing %q in error: %v", want, err)
		}
	}
	if r := l.Finish(); r.Status != report.Fail || r.VerifiedBytes != 0 {
		t.Fatalf("short write coverage: %+v", r)
	}
}

// Misroute two even blocks to one another's offsets. Both are fully written
// and the final file length is correct.
type misplacedBoundaryWrite struct{ sparseLocal }

func (w misplacedBoundaryWrite) WriteAtSync(ctx context.Context, name string, off int64, data []byte) (executor.OpResult, error) {
	switch off {
	case 0:
		off = 8192
	case 8192:
		off = 0
	}
	return w.sparseLocal.WriteAtSync(ctx, name, off, data)
}

func TestDisjointSwappedBlocksIdentifyWrongFileOffset(t *testing.T) {
	tc, _ := Lookup("data.disjoint_pwrite")
	l, _ := check.New(tc.Spec)
	c := successfulCaseContext(t, tc.ID, l)
	c.WriterBoundary = misplacedBoundaryWrite{c.WriterBoundary.(*disjointLocal).sparseLocal}
	c.ConsistencyContract = "final-consistency"
	c.ConsistencyWindow = time.Millisecond
	err := tc.Run(context.Background(), c)
	if err == nil || !strings.Contains(err.Error(), "file_offset=0") || !strings.Contains(err.Error(), "block=0") {
		t.Fatalf("could not locate incorrect write: %v", err)
	}
	if r := l.Finish(); r.Status != report.Fail || r.VerifiedBytes != 0 {
		t.Fatalf("accepted corrupt write: %+v", r)
	}
}
