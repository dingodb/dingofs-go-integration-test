package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"errors"
	"strings"
	"testing"
	"time"
)

type regressingBoundaryReader struct {
	virtualBoundaryClient
	reads   int
	statErr error
}

func (r *regressingBoundaryReader) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	if r.statErr != nil {
		return executor.FileMetadata{}, executor.OpResult{}, r.statErr
	}
	return r.virtualBoundaryClient.Stat(ctx, name)
}

func (r *regressingBoundaryReader) DigestFile(ctx context.Context, name string) (string, int64, executor.OpResult, error) {
	r.reads++
	hash, n, result, err := r.virtualBoundaryClient.DigestFile(ctx, name)
	if r.reads > 1 {
		hash = strings.Repeat("0", 64)
	}
	return hash, n, result, err
}

func TestBoundaryPhaseRejectsContentRegression(t *testing.T) {
	plan := boundaryPlans()[0]
	_ = plan.expected() // The handler prepares its oracle before starting this phase's timer.
	reader := &regressingBoundaryReader{virtualBoundaryClient: virtualBoundaryClient{localMetadata{localClient{t.TempDir()}}}}
	ledger, _ := check.New(check.Spec{Required: []string{"baseline-converged", "baseline-" + plan.name + "-size", "baseline-" + plan.name + "-digest", "baseline-" + plan.name + "-guard"}})
	err := verifyBoundaryPhase(context.Background(), &CaseContext{Checks: ledger}, reader, "baseline", time.Now(), time.Second, []boundaryPlan{plan})
	if err == nil || reader.reads < 2 {
		t.Fatalf("boundary first digest accepted without stability observation: reads=%d err=%v", reader.reads, err)
	}
}

func TestBoundaryPhasePreservesMetadataTransportError(t *testing.T) {
	failure := errors.New("metadata transport disconnected")
	reader := &regressingBoundaryReader{virtualBoundaryClient: virtualBoundaryClient{localMetadata{localClient{t.TempDir()}}}, statErr: failure}
	err := verifyBoundaryPhase(context.Background(), &CaseContext{}, reader, "baseline", time.Now(), 20*time.Millisecond, boundaryPlans()[:1])
	if !errors.Is(err, failure) {
		t.Fatalf("metadata transport error swallowed by convergence: %v", err)
	}
}

func TestBoundaryExpectedFilesHaveExactSizesAndDistinctDigests(t *testing.T) {
	plans := boundaryPlans()
	if len(plans) != 6 {
		t.Fatalf("plans=%d", len(plans))
	}
	var total int64
	seen := map[string]bool{}
	hashes := map[string]bool{}
	for _, p := range plans {
		if seen[p.name] {
			t.Fatalf("duplicate %s", p.name)
		}
		seen[p.name] = true
		claim := p.expected()
		if len(claim.SHA256) != 64 || claim.Size != p.size {
			t.Fatalf("claim=%+v", claim)
		}
		if hashes[claim.SHA256] {
			t.Fatalf("duplicate digest for %s", p.name)
		}
		hashes[claim.SHA256] = true
		total += claim.Size
	}
	if total != 402849792 {
		t.Fatalf("single phase bytes=%d", total)
	}
}
