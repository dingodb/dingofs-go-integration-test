package cases

import (
	"context"
	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"path/filepath"
	"testing"
	"time"
)

func TestDirectoryIdentityHandlersExist(t *testing.T) {
	for _, tc := range []struct {
		name   string
		run    Handler
		checks []string
	}{
		{"manifest", ReaddirStatManifestConsistency, []string{"baseline", "exact-set", "stat-identities", "writer-manifest-expected", "reader-manifest-expected", "manifest-match"}},
		{"three-client", ThreeClientConvergence, []string{"baseline", "reader1-set", "reader2-set", "identity-convergence"}},
		{"permission", PermissionChangeVisibility, []string{"baseline", "mutation", "reader1-mode", "reader2-mode", "same-inode"}},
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

// Use the POSIX manifest implementation on the same files used by localClient.
type identityManifestClient struct {
	*heldLocal
	view *posix.Root
}

func newIdentityManifestClient(t *testing.T) *identityManifestClient {
	t.Helper()
	mount := t.TempDir()
	owner, err := posix.Open(mount, "test", "identity")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { owner.Close(false) })
	view, err := posix.OpenShared(mount, "test", "identity")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { view.Close(false) })
	return &identityManifestClient{&heldLocal{localClient: localClient{filepath.Join(mount, ".dingofs-test", "test", "identity")}}, view}
}

func (c *identityManifestClient) BuildManifest(_ context.Context, path string) (executor.ManifestSummary, executor.OpResult, error) {
	s, err := c.view.BuildManifest(path)
	return s, executor.OpResult{Bytes: s.Entries}, err
}

type wrongManifestClient struct {
	*identityManifestClient
	fault string
}

func (r wrongManifestClient) BuildManifest(ctx context.Context, path string) (executor.ManifestSummary, executor.OpResult, error) {
	s, result, err := r.identityManifestClient.BuildManifest(ctx, path)
	if err != nil {
		return s, result, err
	}
	switch r.fault {
	case "empty":
		s.Entries, s.Files, s.Samples = 0, 0, nil
	case "name":
		s.Samples[0].Path = "unknown"
	case "content":
		s.Samples[0].ContentSHA256 = s.Samples[1].ContentSHA256
	}
	return s, result, nil
}

func TestMatchingWrongManifestsFail(t *testing.T) {
	for _, fault := range []string{"empty", "name", "content"} {
		t.Run(fault, func(t *testing.T) {
			tc, _ := Lookup("metadata.readdir_stat_manifest_consistency")
			l, _ := check.New(tc.Spec)
			c := successfulCaseContext(t, tc.ID, l)
			c.Client = wrongManifestClient{c.Client.(*identityManifestClient), fault}
			c.Reader = wrongManifestClient{c.Reader.(*identityManifestClient), fault}
			c.ConsistencyContract, c.ConsistencyWindow = "final-consistency", 5*time.Millisecond
			if err := tc.Run(context.Background(), c); err == nil || l.Finish().Status != report.Fail {
				t.Fatalf("matching manifests with %s fault accepted: %v", fault, err)
			}
		})
	}
}

type wrongReaderIdentity struct {
	*heldLocal
	wrongSize bool
}

func (r wrongReaderIdentity) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	m, op, err := r.heldLocal.Stat(ctx, name)
	if r.wrongSize {
		m.Size++
	} else {
		m.Inode = 77
	}
	return m, op, err
}

func TestMatchingWrongReaderIdentitiesFail(t *testing.T) {
	for _, fault := range []string{"inode", "size"} {
		t.Run(fault, func(t *testing.T) {
			tc, _ := Lookup("metadata.three_client_convergence")
			l, _ := check.New(tc.Spec)
			c := successfulCaseContext(t, tc.ID, l)
			c.WriterMetadata = nil // The multi-client runner supplies metadata through client1.
			for _, role := range []string{"client2", "client3"} {
				c.Clients[role] = wrongReaderIdentity{c.Clients[role].(*heldLocal), fault == "size"}
			}
			c.ConsistencyContract, c.ConsistencyWindow = "final-consistency", 5*time.Millisecond
			if err := tc.Run(context.Background(), c); err == nil || l.Finish().Status != report.Fail {
				t.Fatalf("matching wrong %s accepted: %v", fault, err)
			}
		})
	}
}
