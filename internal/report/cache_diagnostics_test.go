package report

import (
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"strings"
	"testing"
)

func TestCacheDiagnosticEvidenceInReports(t *testing.T) {
	r := Report{Cases: []CaseResult{{
		ID: "cache.layered_read", Status: Fail, InstanceID: "case1",
		JointPhases: []cachepath.JointPhaseEvidence{{StepID: "warm", Phase: cachepath.JointLocalRead, Status: cachepath.Pass, ReadDelta: cachepath.Counters{LocalBytes: 65536}}},
		CacheClear:  &cachepath.CacheClearEvidence{BeforeBytes: 65536, FlagsRestored: true},
		NodeReads:   []cachegroup.NodeReadEvidence{{Phase: "cold", Status: "FAIL", Delta: cachegroup.NodeReadCounters{Misses: 1, GetBytes: 42}}},
		ServerFlush: &cachegroup.FlushEvidence{FaultWindow: "pending", Status: "INCONCLUSIVE"},
	}}}
	raw, err := r.DiagnosticsJSON()
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"cache_clear", "node_reads", "server_flush", "joint_phases"} {
		if !strings.Contains(string(raw), key) {
			t.Fatal("missing diagnostic field", key)
		}
	}
	html, err := RenderHTML(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range []string{RenderMarkdown(r), string(html)} {
		for _, term := range []string{"本地缓存清理前后用量", "回源 42 字节", "pending", "local-read"} {
			if !strings.Contains(doc, term) {
				t.Errorf("missing %s", term)
			}
		}
	}
}
