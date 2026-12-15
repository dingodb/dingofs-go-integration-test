package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"testing"
)

func TestNestedSubdirHandlersExist(t *testing.T) {
	for _, tc := range []struct {
		id     string
		run    Handler
		checks []string
	}{
		{"mount_subdir.nested_mapping", NestedSubdirMapping, []string{"full-write", "sub-read", "sub-write", "full-read", "mapping-exact"}},
		{"mount_subdir.rename_boundary_visibility", SubdirRenameBoundaryVisibility, []string{"rename-in-visible", "rename-out-absent", "rename-out-full"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			ledger, _ := check.New(check.Spec{Required: tc.checks})
			ctx := successfulCaseContext(t, tc.id, ledger)
			if err := tc.run(context.Background(), ctx); err != nil || ledger.Finish().Status != report.Pass {
				t.Fatalf("result=%+v err=%v", ledger.Finish(), err)
			}
		})
	}
}
