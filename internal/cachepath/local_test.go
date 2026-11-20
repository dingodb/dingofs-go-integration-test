package cachepath

import "testing"

func localMetrics(load, cache, remote uint64) []byte {
	return []byte("dingo_version : \"main-test\"\n" +
		"dingofs_disk_cache_group_load_total_bytes : " + u(load) + "\n" +
		"dingofs_disk_cache_group_cache_total_bytes : " + u(cache) + "\n" +
		"dingofs_remote_cache_cluster_range_total_bytes : " + u(remote) + "\n")
}

func TestEvaluateLocalReadRequiresFirstCacheAndSecondLoad(t *testing.T) {
	base, err := ParseLocal(localMetrics(0, 0, 0), "host:mount")
	if err != nil {
		t.Fatal(err)
	}
	filled, _ := ParseLocal(localMetrics(0, 65536, 0), "host:mount")
	loaded, _ := ParseLocal(localMetrics(65536, 65536, 0), "host:mount")
	remote, _ := ParseLocal(localMetrics(0, 65536, 65536), "host:mount")
	if got := EvaluateLocal(base, base, base, filled, true); got.Status != Pass || got.CacheBytes != 65536 {
		t.Fatalf("first read: %+v", got)
	}
	if got := EvaluateLocal(filled, filled, filled, loaded, false); got.Status != Pass || got.LoadBytes != 65536 {
		t.Fatalf("second read: %+v", got)
	}
	if got := EvaluateLocal(base, base, base, remote, true); got.Status != Fail {
		t.Fatalf("remote read accepted: %+v", got)
	}
	if got := EvaluateLocal(base, filled, filled, loaded, false); got.Status != Inconclusive {
		t.Fatalf("busy window accepted: %+v", got)
	}
}
