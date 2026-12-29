package cachepath

import (
	"strings"
	"testing"
)

func writebackMetrics(stage, remoteCache, remotePut uint64) []byte {
	return []byte("dingo_version : \"main-test\"\n" +
		"dingofs_disk_cache_group_stage_total_bytes : " + u(stage) + "\n" +
		"dingofs_disk_cache_group_cache_total_bytes : 0\n" +
		"dingofs_remote_cache_cluster_cache_total_bytes : " + u(remoteCache) + "\n" +
		"dingofs_remote_cache_cluster_put_total_bytes : " + u(remotePut) + "\n")
}

func TestEvaluateLocalWritebackRequiresStageWithoutRemoteFill(t *testing.T) {
	before, err := ParseLocalWrite(writebackMetrics(0, 0, 0))
	if err != nil {
		t.Fatal(err)
	}
	staged, err := ParseLocalWrite(writebackMetrics(65536, 0, 0))
	if err != nil {
		t.Fatal(err)
	}
	if got := EvaluateLocalWrite(before, staged); got.Status != Pass || got.StageBytes != 65536 {
		t.Fatalf("stage not credited: %+v", got)
	}
	if got := EvaluateLocalWrite(before, before); got.Status != Fail {
		t.Fatalf("missing stage accepted: %+v", got)
	}
	remote, _ := ParseLocalWrite(writebackMetrics(65536, 1, 0))
	if got := EvaluateLocalWrite(before, remote); got.Status != Fail {
		t.Fatalf("remote fill accepted: %+v", got)
	}
	if _, err := ParseLocalWrite([]byte(strings.Replace(string(writebackMetrics(0, 0, 0)), "dingofs_disk_cache_group_stage_total_bytes", "unknown", 1))); err == nil {
		t.Fatal("missing stage metric accepted")
	}
}

func TestEvaluateLocalWritebackReadRequiresLoadOnBothReads(t *testing.T) {
	base, _ := ParseLocal(localMetrics(0, 0, 0), "host:mount")
	first, _ := ParseLocal(localMetrics(65536, 0, 0), "host:mount")
	second, _ := ParseLocal(localMetrics(131072, 0, 0), "host:mount")
	if got := EvaluateLocalRead(base, base, base, first, 65536); got.Status != Pass || got.LoadBytes != 65536 {
		t.Fatalf("first read: %+v", got)
	}
	if got := EvaluateLocalRead(first, first, first, second, 65536); got.Status != Pass || got.LoadBytes != 65536 {
		t.Fatalf("second read: %+v", got)
	}
	if got := EvaluateLocalRead(first, first, first, first, 65536); got.Status != Fail {
		t.Fatalf("missing local load accepted: %+v", got)
	}
}

func TestEvaluateRemoteStageWriteRequiresRemotePutWithoutLocalWrite(t *testing.T) {
	before, _ := ParseLocalWrite(writebackMetrics(0, 0, 0))
	for _, tc := range []struct {
		name              string
		stage, cache, put uint64
		want              Status
	}{
		{"remote stage", 0, 0, 65536, Pass},
		{"missing remote stage", 0, 0, 0, Fail},
		{"local stage", 65536, 0, 65536, Fail},
		{"remote cache also filled", 0, 65536, 65536, Pass},
	} {
		t.Run(tc.name, func(t *testing.T) {
			after, _ := ParseLocalWrite(writebackMetrics(tc.stage, tc.cache, tc.put))
			if got := EvaluateRemoteStageWrite(before, after); got.Status != tc.want {
				t.Fatalf("status=%s want=%s evidence=%+v", got.Status, tc.want, got)
			}
		})
	}
	if got := EvaluateRemoteStageWrite(before, LocalWriteSnapshot{Version: "new"}); got.Status != Inconclusive {
		t.Fatalf("metric change accepted: %+v", got)
	}
}
