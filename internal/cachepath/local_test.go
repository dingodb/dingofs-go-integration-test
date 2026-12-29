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
	if got := EvaluateLocal(base, base, base, filled, true, 65536); got.Status != Pass || got.CacheBytes != 65536 {
		t.Fatalf("first read: %+v", got)
	}
	if got := EvaluateLocal(filled, filled, filled, loaded, false, 65536); got.Status != Pass || got.LoadBytes != 65536 {
		t.Fatalf("second read: %+v", got)
	}
	if got := EvaluateLocal(base, base, base, remote, true, 65536); got.Status != Fail {
		t.Fatalf("remote read accepted: %+v", got)
	}
	if got := EvaluateLocal(base, filled, filled, loaded, false, 65536); got.Status != Inconclusive {
		t.Fatalf("busy window accepted: %+v", got)
	}
}

func TestLocalActivityMustMatchReadSize(t *testing.T) {
	base, _ := ParseLocal(localMetrics(0, 0, 0), "host:mount")
	for _, n := range []uint64{1, 65537} {
		fill, _ := ParseLocal(localMetrics(0, n, 0), "host:mount")
		load, _ := ParseLocal(localMetrics(n, 0, 0), "host:mount")
		if EvaluateLocal(base, base, base, fill, true, 65536).Status != Inconclusive ||
			EvaluateLocalRead(base, base, base, load, 65536).Status != Inconclusive {
			t.Fatalf("accepted %d bytes of unrelated traffic", n)
		}
	}
}
