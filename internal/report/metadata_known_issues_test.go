package report

import (
	"os"
	"path/filepath"
	"testing"

	"dingofs-test/internal/steptrace"
)

func TestCluster40MetadataKnownFailures(t *testing.T) {
	ctx, err := LoadContext("../../configs/ci/cluster40-known-issues.yaml")
	if err != nil {
		t.Fatal(err)
	}
	r := Report{Context: ctx}
	const triple = "triple.no-cache.stage-off"
	for _, tc := range []struct {
		id, profile, step, check, detail, issue string
	}{
		{"meta.rename_unlink_race", triple, "race", "atomic", "check atomic failed\nsrc-7 inode=12 rename errno=0 unlink errno=0 request_overlap=true\nclient1 src-7", "YFXM31-45444"},
		{"meta.unlink_unlink_race", triple, "race", "legal", "mc-1 inode=23 mc_unlink errno=0 mc_unlink errno=0 request_overlap=true; client3 stat errno=2", "YFXM31-45444"},
		{"meta.cross_parent_subtree", triple, "publish", "hot", "expected missing left/tree/item, stat=0 read={Bytes:4096 Errno:0}", "meta.cross_parent_subtree"},
		{"meta.cross_parent_replace_read", triple, "final", "peer", "expected missing from/item-1, stat=0 read={Bytes:4096 Errno:0}", "meta.cross_parent_replace_read"},
		{"xattr.namespace_mutation_matrix", "single.no-cache.stage-off", "rejected", "duplicate/errno", "check duplicate/errno failed: expected errno=17 actual=0\ncheck duplicate/user.middle failed: content expected=1 actual=10\ncheck missing/errno failed: expected errno=61 actual=0\ncheck missing/keys failed: got [\"user.missing\"]", "YFXM31-45446"},
		{"metadata.tar_backup_restore", "dual.no-cache.stage-off", "verify", "archive-manifest", "archive: hardlink: mtime: expected 1700000000, got 1798613595: check archive-manifest failed", "YFXM31-45439"},
		{"meta.swap_layered", "dual.layered-cache", "warm", "warm/first", "check warm/first failed: expected=true actual=false", ""},
	} {
		t.Run(tc.id, func(t *testing.T) {
			c := CaseResult{ID: tc.id, EnvironmentProfile: tc.profile, Status: Fail, StepExecutions: []steptrace.Record{{
				Info: steptrace.Info{ID: tc.step}, Status: "FAIL", Detail: tc.detail,
				Results: []steptrace.Check{{Key: tc.check}},
			}}}
			got := r.Matches(c)
			if tc.issue == "" {
				if len(got) != 0 {
					t.Fatalf("unexpected matches: %+v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Issue != tc.issue || got[0].Status != Fail {
				t.Fatalf("matches: %+v", got)
			}
			c.StepExecutions[0].Detail = "unexpected I/O error"
			if len(r.Matches(c)) != 0 {
				t.Fatal("different failure matched")
			}
			c.StepExecutions[0].Detail = tc.detail
			c.EnvironmentProfile = "another-profile"
			if len(r.Matches(c)) != 0 {
				t.Fatal("different profile matched")
			}
		})
	}
}

func TestRejectInvalidStepDetailPattern(t *testing.T) {
	path := filepath.Join(t.TempDir(), "context.yaml")
	input := "version: 1\nknown_issues:\n  - {case: a, environment_profile: p, step: s, issue: i, reason: r, step_detail_pattern: '['}\n"
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadContext(path); err == nil {
		t.Fatal("accepted malformed step_detail_pattern")
	}
}
