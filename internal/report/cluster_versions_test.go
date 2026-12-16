package report

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"dingofs-test/internal/cachegroup"
)

func TestClusterVersionEvidenceRoundTrip(t *testing.T) {
	r := regressionRun("observed", time.Now(), Pass)
	r.Context = &Context{Version: 1, Components: map[string]string{"cluster": "main-2222222"}}
	r.MDSVersions = []VersionEvidence{
		{Component: "mds", Target: "mds-1", Version: "main-2222222", Source: "MDS 指标"},
		{Component: "mds", Target: "mds-2", Source: "MDS 指标未采集"},
	}
	r.ClientConfigs = []ClientConfigEvidence{{Role: "client1", Status: "generated", Version: "main-2222222 [local]"}}
	node := cachegroup.NodeResource{
		MemberID: "a", StartToken: "start",
		BinaryVersions: []string{"main-1111111 [local]", "main-2222222 [ci/cd]"},
		NodeRead:       &cachegroup.NodeReadSnapshot{MemberID: "a", Version: "main-2222222"},
	}
	r.Cases[0].CacheSession = &cachegroup.SessionEvidence{Resources: []cachegroup.NodeResource{node}}
	r.Cases[0].ServerFlush = &cachegroup.FlushEvidence{
		BeforeRestart: &cachegroup.FlushSnapshot{MemberID: "a", Version: "main-1111111"},
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var saved Report
	if err := json.Unmarshal(b, &saved); err != nil {
		t.Fatal(err)
	}
	s := saved.Summary()
	if s.Verdict != "PASS" || s.ExitCode != 0 {
		t.Fatal("missing version or a mixed build changed the verdict")
	}
	want := []VersionEvidence{
		{"cluster", "", "main-2222222", "CI 声明"},
		{"client", "client1", "main-2222222 [local]", "启动程序 --version"},
		{"cache", "a", "main-1111111 [local]", "缓存进程 --version"},
		{"cache", "a", "main-2222222 [ci/cd]", "缓存进程 --version"},
		{"cache", "a", "main-1111111", "缓存成员指标"},
		{"cache", "a", "main-2222222", "缓存成员指标"},
	}
	want = append(want, r.MDSVersions...)
	if len(s.Versions) != len(want) {
		t.Fatalf("unexpected evidence: %+v", s.Versions)
	}
	for _, v := range want {
		if !slices.Contains(s.Versions, v) {
			t.Fatalf("lost evidence: %+v", v)
		}
	}
	view := portalSnapshot(saved, s, "")
	if !view.UsesRemoteCache || view.VersionGap {
		t.Fatalf("unexpected node coverage: cache=%v, gap=%v", view.UsesRemoteCache, view.VersionGap)
	}
	saved.Cases[0].CacheSession.Resources = append(saved.Cases[0].CacheSession.Resources, cachegroup.NodeResource{MemberID: "b", StartToken: "another-start"})
	if !portalSnapshot(saved, s, "").VersionGap {
		t.Fatal("an unmeasured cache node must prevent full verification")
	}
}
