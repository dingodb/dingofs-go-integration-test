package cachepath

import (
	"strconv"
	"strings"
	"testing"
)

func metrics(version string, remoteBytes, hits, misses, localBytes uint64) []byte {
	return []byte("dingo_version : \"" + version + "\"\n" +
		"dingofs_remote_cache_cluster_range_total_bytes : " + u(remoteBytes) + "\n" +
		"dingofs_remote_cache_hit_count : " + u(hits) + "\n" +
		"dingofs_remote_cache_miss_count : " + u(misses) + "\n" +
		"dingofs_disk_cache_group_load_total_bytes : " + u(localBytes) + "\n")
}

func u(v uint64) string { return strconv.FormatUint(v, 10) }

func TestMissingAndMalformedMetricsCannotPass(t *testing.T) {
	good := string(metrics("main-f018", 10, 1, 0, 0))
	for _, raw := range []string{
		strings.Replace(good, "dingofs_remote_cache_miss_count : 0\n", "", 1),
		strings.Replace(good, "dingofs_remote_cache_hit_count : 1", "dingofs_remote_cache_hit_count : bad", 1),
		good + "dingofs_remote_cache_hit_count : 1\n",
	} {
		if _, err := Parse([]byte(raw), "host:mount"); err == nil {
			t.Fatalf("malformed metrics accepted: %q", raw)
		}
	}
}

func TestHitRateUsesWholeMeasuredWindow(t *testing.T) {
	quiet, _ := Parse(metrics("main-f018", 100, 10, 2, 0), "host:mount")
	before, _ := Parse(metrics("main-f018", 100, 10, 2, 0), "host:mount")
	after, _ := Parse(metrics("main-f018", 500, 13, 3, 0), "host:mount")
	e := Evaluate(quiet, before, before, after, 200)
	if e.HitRate != 75 || e.Hits != 3 || e.Misses != 1 || e.Status != Fail {
		t.Fatalf("want 75%% and FAIL for a miss, got %+v", e)
	}
}

func TestValidRemoteOnlyWindowPasses(t *testing.T) {
	quiet, _ := Parse(metrics("main-f018", 100, 10, 2, 0), "host:mount")
	before, _ := Parse(metrics("main-f018", 100, 10, 2, 0), "host:mount")
	after, _ := Parse(metrics("main-f018", 300, 12, 2, 0), "host:mount")
	e := Evaluate(quiet, before, before, after, 200)
	if e.Status != Pass || e.HitRate != 100 || e.RemoteBytes != 200 {
		t.Fatalf("want remote PASS, got %+v", e)
	}
}

func TestUnattributableWindowIsInconclusive(t *testing.T) {
	quiet, _ := Parse(metrics("main-f018", 100, 10, 2, 0), "host:mount")
	busy, _ := Parse(metrics("main-f018", 101, 10, 2, 0), "host:mount")
	validAfter, _ := Parse(metrics("main-f018", 300, 12, 2, 0), "host:mount")
	reset, _ := Parse(metrics("main-f018", 1, 1, 0, 0), "host:mount")
	changed, _ := Parse(metrics("main-other", 300, 12, 2, 0), "host:mount")
	for _, tc := range []struct {
		name              string
		q2, before, after Snapshot
	}{
		{"background traffic", busy, busy, validAfter},
		{"counter reset", quiet, quiet, reset},
		{"process version changed", quiet, quiet, changed},
		{"no remote operation", quiet, quiet, quiet},
	} {
		if got := Evaluate(quiet, tc.q2, tc.before, tc.after, 200); got.Status != Inconclusive {
			t.Errorf("%s: got %+v", tc.name, got)
		}
	}
}
