package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"testing"
)

func TestOverwriteChecksBothGenerations(t *testing.T) {
	spec := check.Spec{Required: []string{"write-complete/v1", "length/v1", "content/v1", "write-complete/v2", "length/v2", "content/v2", "deleted"}}
	l, _ := check.New(spec)
	err := Overwrite(context.Background(), &CaseContext{Client: localClient{t.TempDir()}, Checks: l, Seed: 1})
	if err != nil || l.Finish().Status != report.Pass {
		t.Fatal("both generations not checked", err, l.Finish())
	}
}
