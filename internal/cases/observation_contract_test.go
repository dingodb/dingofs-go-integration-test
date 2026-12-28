package cases

import (
	"context"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
)

func TestCaseContractBoundaries(t *testing.T) {
	for _, tc := range []struct {
		id, phase string
		rule      string
		seconds   int
	}{
		{"data.close_to_open_append_visibility", "v2", CloseToOpen, 0},
		{"meta.rename_overwrite_atomicity", "final", Atomicity, 0},
		{"data.rename_open_fd_persistence", "rename", FileHandle, 0},
		{"metadata.ctime_cross_client", "created", CacheExpiry, 0},
		{"meta.remote_metadata_matrix", "overwritten", CacheExpiry, 0},
		{"meta.remote_metadata_matrix", "renamed", CacheExpiry, 6},
		{"metadata.unlink_recreate_identity", "unlink", CacheExpiry, 6},
		{"meta.negative_dentry_create_publish", "created", FinalConsistency, 30},
	} {
		c, ok := Lookup(tc.id)
		if !ok || c.Execution.Contract() != tc.rule {
			t.Errorf("%s: %v", tc.id, c.Execution)
			continue
		}
		ctx := CaseContext{caseID: tc.id, rule: tc.rule, ConsistencyWindow: 30 * time.Second, CacheBoundaries: []report.CacheBoundary{
			NewCacheBoundary("client2", InodeTTLFlag, 0, "test"), NewCacheBoundary("client2", DentryTTLFlag, 5, "test"),
		}}
		if w, err := ctx.observationWindow(tc.phase); err != nil || w != time.Duration(tc.seconds)*time.Second {
			t.Errorf("%s/%s: %v %v", tc.id, tc.phase, w, err)
		}
	}
	c := CaseContext{CacheBoundaries: []report.CacheBoundary{NewCacheBoundary("client2", ChunkTTLFlag, 0, "config"), NewCacheBoundary("client3", ChunkTTLFlag, 30, "config")}}
	if c.cacheWindow("client2", ChunkTTLFlag) != time.Second || c.cacheWindow("client3", ChunkTTLFlag) != 31*time.Second {
		t.Fatal("hot and cold reader TTLs were not kept separate")
	}
}

func TestCaseLocalConsistencyWindow(t *testing.T) {
	for _, tc := range []struct {
		id, window string
		want       time.Duration
	}{
		{"data.overwrite_visibility", "5s", 5 * time.Second},
		{"data.overwrite_visibility", "0s", 0},
		{"data.overwrite_visibility", "61s", 0},
		{"data.disjoint_pwrite", "1s", 0},
		{"data.close_to_open_append_visibility", "30s", 0},
		{"fs.smoke", "1s", 0},
	} {
		original, _ := Lookup(tc.id)
		raw, err := definitionFiles.ReadFile(original.Definition.SourcePath)
		if err != nil {
			t.Fatal(err)
		}
		src := "consistency_window: " + tc.window + "\n" + strings.Replace(string(raw), "id: "+tc.id, "id: data.copy", 1)
		c, err := CompileDefinition("copy.yaml", []byte(src))
		if tc.want == 0 {
			if err == nil || !strings.Contains(err.Error(), "consistency_window") {
				t.Errorf("%s %s: %v", tc.id, tc.window, err)
			}
		} else if err != nil || c.PublicationWindow() != tc.want || original.PublicationWindow() != 10*time.Second {
			t.Errorf("%s %s: %v %v", tc.id, tc.window, c.PublicationWindow(), err)
		}
	}
}

func TestContractsImmediateWithLongLegacyWindow(t *testing.T) {
	for _, id := range []string{"data.rename_open_fd_persistence", "data.disjoint_pwrite", "metadata.ctime_cross_client", "data.close_to_open_visibility"} {
		t.Run(id, func(t *testing.T) {
			s, _ := Lookup(id)
			ledger, _ := check.New(s.Spec)
			c := successfulCaseContext(t, id, ledger)
			c.ConsistencyContract = s.Execution.Contract()
			c.ConsistencyWindow = 30 * time.Second
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			if err := s.Run(ctx, c); err != nil || ledger.Finish().Status != report.Pass {
				t.Fatalf("unexpected wait or check failure: %v", err)
			}
		})
	}
}
