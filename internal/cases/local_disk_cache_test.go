package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"fmt"
	"testing"
	"time"
)

func localCaseMetrics(load, cache, remote uint64) []byte {
	return []byte(fmt.Sprintf("dingo_version : \"main-test\"\n"+
		"dingofs_disk_cache_group_load_total_bytes : %d\n"+
		"dingofs_disk_cache_group_cache_total_bytes : %d\n"+
		"dingofs_remote_cache_cluster_range_total_bytes : %d\n"+
		"dingofs_remote_cache_cluster_cache_total_bytes : 0\n"+
		"dingofs_remote_cache_cluster_put_total_bytes : 0\n", load, cache, remote))
}

func TestLocalDiskCacheReadPath(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, second []byte
		want          report.Status
	}{
		{"local first and second", localCaseMetrics(0, 65536, 0), localCaseMetrics(65536, 65536, 0), report.Pass},
		{"first not cached", localCaseMetrics(0, 0, 0), localCaseMetrics(65536, 0, 0), report.Fail},
		{"second not loaded", localCaseMetrics(0, 65536, 0), localCaseMetrics(0, 65536, 0), report.Fail},
		{"remote used", localCaseMetrics(0, 65536, 1), localCaseMetrics(65536, 65536, 1), report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := localCaseMetrics(0, 0, 0)
			f := &cacheFixture{stats: [][]byte{initial, initial, initial, initial, tc.first, tc.first, tc.first, tc.second}}
			ledger, e := check.New(check.Spec{Required: []string{"write-complete", "write-no-remote-cache", "write-no-remote-stage", "first-length", "first-content", "first-cache-path", "second-length", "second-content", "second-cache-path", "deleted"}})
			if e != nil {
				t.Fatal(e)
			}
			var first, second cachepath.LocalEvidence
			e = LocalDiskCacheRead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, BaselineLocalEvidence: &first, LocalEvidence: &second})
			if got := ledger.Finish(); got.Status != tc.want {
				t.Fatalf("result=%+v first=%+v second=%+v err=%v", got, first, second, e)
			}
		})
	}
}
