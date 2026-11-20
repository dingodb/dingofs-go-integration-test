package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

type intermediateDuplicatePages struct {
	pagedLocal
	calls    int
	finalBad bool
}

func (p *intermediateDuplicatePages) ReadDirPagesAt(ctx context.Context, path string, size int) ([][]string, executor.OpResult, error) {
	p.calls++
	if p.calls == 1 || p.finalBad {
		return [][]string{{"transient", "transient"}}, executor.OpResult{}, nil
	}
	return p.pagedLocal.ReadDirPagesAt(ctx, path, size)
}

func TestFinalReaddirMutationIntermediateDuplicates(t *testing.T) {
	for _, bad := range []bool{false, true} {
		testCase, _ := Lookup("meta.readdir_mutation")
		ledger, _ := check.New(testCase.Spec)
		c := successfulCaseContext(t, testCase.ID, ledger)
		reader := &intermediateDuplicatePages{pagedLocal: c.ReaderDirectory.(pagedLocal), finalBad: bad}
		c.ReaderDirectory = reader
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
