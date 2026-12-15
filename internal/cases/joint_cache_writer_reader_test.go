package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"testing"
)

type staleJointReader struct {
	Client
	staleAt, calls int
	first          []byte
}

func (r *staleJointReader) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	b, op, err := r.Client.ReadFile(ctx, path)
	r.calls++
	if r.calls == 1 {
		r.first = append([]byte(nil), b...)
	}
	if r.calls == r.staleAt {
		return append([]byte(nil), r.first...), op, err
	}
	return b, op, err
}
func TestJointCacheDualRejectsFirstStaleObservation(t *testing.T) {
	c, ok := Lookup("cache.member_outage_overwrite_visibility")
	if !ok {
		t.Fatal("missing writer-reader fault case")
	}
	for _, staleAt := range []int{0, 2, 3} {
		f := newCacheNodeFixture()
		_ = f.Start(context.Background(), "member1")
		client := localClient{t.TempDir()}
		reader := &staleJointReader{Client: client, staleAt: staleAt}
		ledger, _ := check.New(c.Spec)
		err := c.Run(context.Background(), &CaseContext{Client: client, Reader: reader, CacheControl: f, Checks: ledger, Seed: 13, ConsistencyContract: "close-to-open"})
		result := ledger.Finish()
		if f.members["member1"].State != 1 {
			t.Fatalf("member not recovered on read %d", staleAt)
		}
		if staleAt == 0 && (err != nil || result.Status != report.Pass || reader.calls != 3 || result.VerifiedBytes != 3*65536) {
			t.Fatalf("success: %v %+v reads=%d", err, result, reader.calls)
		}
		if staleAt != 0 && (err == nil || result.Status != report.Fail || reader.calls != staleAt) {
			t.Fatalf("stale read retried/passed: %v %+v reads=%d", err, result, reader.calls)
		}
	}
}
func TestJointCacheDualRequiresStrictContract(t *testing.T) {
	c, ok := Lookup("cache.member_outage_overwrite_visibility")
	if !ok {
		t.Fatal("missing writer-reader fault case")
	}
	ledger, _ := check.New(c.Spec)
	client := localClient{t.TempDir()}
	f := newCacheNodeFixture()
	err := c.Run(context.Background(), &CaseContext{Client: client, Reader: client, CacheControl: f, Checks: ledger, ConsistencyContract: "bounded-convergence"})
	if err == nil || len(f.actions) != 0 {
		t.Fatal("non-strict contract executed")
	}
}
