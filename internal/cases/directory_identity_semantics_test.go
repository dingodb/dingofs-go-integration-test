package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"testing"
)

func TestDirectoryIdentityHandlersExist(t *testing.T) {
	for _, tc := range []struct {
		name   string
		run    Handler
		checks []string
	}{
		{"manifest", ReaddirStatManifestConsistency, []string{"exact-set", "stat-identities", "manifest-match"}},
		{"three-client", ThreeClientConvergence, []string{"reader1-set", "reader2-set", "identity-convergence"}},
		{"permission", PermissionChangeVisibility, []string{"reader1-mode", "reader2-mode", "same-inode"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ledger, err := check.New(check.Spec{Required: tc.checks})
			if err != nil {
				t.Fatal(err)
			}
			ctx := successfulCaseContext(t, "metadata."+map[string]string{"manifest": "readdir_stat_manifest_consistency", "three-client": "three_client_convergence", "permission": "permission_change_visibility"}[tc.name], ledger)
			if err = tc.run(context.Background(), ctx); err != nil || ledger.Finish().Status != report.Pass {
				t.Fatalf("result=%+v err=%v", ledger.Finish(), err)
			}
		})
	}
}
