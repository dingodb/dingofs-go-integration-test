package cachepath

import "testing"

func TestParseWriteFillCountersRequiresVersionAndBothCounters(t *testing.T) {
	good := []byte("dingo_version : \"main-test\"\ndingofs_remote_cache_cluster_cache_total_bytes : 12\ndingofs_remote_cache_cluster_put_total_bytes : 3\n")
	got, err := ParseWriteFillCounters(good)
	if err != nil || got.Version != "main-test" || got.CacheBytes != 12 || got.PutBytes != 3 {
		t.Fatalf("got %+v, %v", got, err)
	}
	for _, raw := range [][]byte{
		[]byte("dingo_version : \"main-test\"\ndingofs_remote_cache_cluster_cache_total_bytes : 12\n"),
		[]byte("dingo_version : \"main-test\"\ndingofs_remote_cache_cluster_cache_total_bytes : bad\ndingofs_remote_cache_cluster_put_total_bytes : 3\n"),
		append(append([]byte(nil), good...), []byte("dingofs_remote_cache_cluster_put_total_bytes : 3\n")...),
	} {
		if _, err := ParseWriteFillCounters(raw); err == nil {
			t.Fatalf("accepted invalid write fill counters: %q", raw)
		}
	}
}
