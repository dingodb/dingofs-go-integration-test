package cases

import (
	"context"
	"errors"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

// Both local operations can otherwise run to completion on one scheduler
// thread before the other goroutine runs. Synchronize only these test doubles.
type mutationPagesFixture struct {
	firstPair    chan struct{}
	renamed      bool
	transientBad bool
	pagedLocal
	calls    int
	finalBad bool
}

func (p *mutationPagesFixture) Rename(ctx context.Context, old, new string) (executor.OpResult, error) {
	if !p.renamed {
		p.renamed = true
		select {
		case p.firstPair <- struct{}{}:
		case <-time.After(5 * time.Second):
			return executor.OpResult{}, errors.New("first scan did not start")
		}
	}
	return p.pagedLocal.Rename(ctx, old, new)
}

func (p *mutationPagesFixture) ReadDirPagesAt(ctx context.Context, path string, size int) ([][]string, executor.OpResult, error) {
	p.calls++
	if p.calls == 1 {
		select {
		case <-p.firstPair:
		case <-time.After(5 * time.Second):
			return nil, executor.OpResult{}, errors.New("first rename did not start")
		}
	}
	if (p.transientBad && p.calls == 1) || p.finalBad {
		return [][]string{{"transient", "transient"}}, executor.OpResult{}, nil
	}
	return p.pagedLocal.ReadDirPagesAt(ctx, path, size)
}

func TestFinalReaddirMutationIntermediateDuplicates(t *testing.T) {
	for _, bad := range []bool{false, true} {
		testCase, _ := Lookup("meta.readdir_mutation")
		ledger, _ := check.New(testCase.Spec)
		c := successfulCaseContext(t, testCase.ID, ledger)
		reader := c.ReaderDirectory.(*mutationPagesFixture)
		reader.transientBad, reader.finalBad = true, bad
		c.ConsistencyContract, c.ConsistencyWindow = "final-consistency", 5*time.Millisecond
		err := testCase.Run(context.Background(), c)
		if reader.calls < 2 {
			t.Fatal("no concurrent and final observations")
		}
		if bad {
			if err == nil {
				t.Fatal("accepted duplicate final listing")
			}
		} else if err != nil || ledger.Finish().Status != report.Pass {
			t.Fatalf("intermediate duplicate failed: %v", err)
		}
	}
}

func TestReaddirRequiresOverlappingCalls(t *testing.T) {
	start := time.Now()
	for _, tt := range []struct {
		from, to int
		hit      bool
	}{{1, 2, false}, {2, 2, false}, {2, 4, true}, {4, 6, false}, {0, 7, true}} {
		o := scanOverlap{start: start}
		o.record(0, "rename", 1, start.Add(2), start.Add(4))
		o.record(1, "scan", 1, start.Add(time.Duration(tt.from)), start.Add(time.Duration(tt.to)))
		ledger, _ := check.New(check.Spec{Required: []string{"concurrent-scan"}})
		var observations []report.VisibilityObservation
		err := o.check(&CaseContext{Checks: ledger, Observations: &observations})
		if tt.hit {
			if err != nil || len(observations) != 2 || ledger.Finish().Status != report.Pass {
				t.Fatalf("missing overlap %+v: %v", tt, err)
			}
		} else if _, ok := err.(*InconclusiveError); !ok || ledger.Finish().Status != report.Inconclusive {
			t.Fatalf("false overlap %+v: %v", tt, err)
		}
	}
}
