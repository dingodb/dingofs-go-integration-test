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

func localWritebackMetrics(stage, load, remoteCache, remotePut, remoteRead uint64) []byte {
	return []byte(fmt.Sprintf("dingo_version : \"main-test\"\n"+
		"dingofs_disk_cache_group_stage_total_bytes : %d\n"+
		"dingofs_disk_cache_group_load_total_bytes : %d\n"+
		"dingofs_disk_cache_group_cache_total_bytes : 0\n"+
		"dingofs_remote_cache_cluster_cache_total_bytes : %d\n"+
		"dingofs_remote_cache_cluster_put_total_bytes : %d\n"+
		"dingofs_remote_cache_cluster_range_total_bytes : %d\n", stage, load, remoteCache, remotePut, remoteRead))
}

func TestLocalDiskWritebackPath(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		afterWrite, first, second []byte
		want                      report.Status
	}{
		{"staged and both local reads", localWritebackMetrics(65536, 0, 0, 0, 0), localWritebackMetrics(65536, 65536, 0, 0, 0), localWritebackMetrics(65536, 131072, 0, 0, 0), report.Pass},
		{"write not staged", localWritebackMetrics(0, 0, 0, 0, 0), localWritebackMetrics(0, 65536, 0, 0, 0), localWritebackMetrics(0, 131072, 0, 0, 0), report.Fail},
		{"first not local", localWritebackMetrics(65536, 0, 0, 0, 0), localWritebackMetrics(65536, 0, 0, 0, 0), localWritebackMetrics(65536, 65536, 0, 0, 0), report.Fail},
		{"second not local", localWritebackMetrics(65536, 0, 0, 0, 0), localWritebackMetrics(65536, 65536, 0, 0, 0), localWritebackMetrics(65536, 65536, 0, 0, 0), report.Fail},
		{"remote fill", localWritebackMetrics(65536, 0, 1, 0, 0), localWritebackMetrics(65536, 65536, 1, 0, 0), localWritebackMetrics(65536, 131072, 1, 0, 0), report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := localWritebackMetrics(0, 0, 0, 0, 0)
			f := &cacheFixture{stats: [][]byte{initial, tc.afterWrite, tc.afterWrite, tc.afterWrite, tc.first, tc.first, tc.first, tc.second}}
			ledger, e := check.New(check.Spec{Required: []string{"write-complete", "write-local-stage", "write-no-remote-cache", "write-no-remote-stage", "first-length", "first-content", "first-cache-path", "second-length", "second-content", "second-cache-path", "deleted"}})
			if e != nil {
				t.Fatal(e)
			}
			var write cachepath.LocalWriteEvidence
			var first, second cachepath.LocalEvidence
			e = LocalDiskWritebackRead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &write, BaselineLocalEvidence: &first, LocalEvidence: &second})
			if got := ledger.Finish(); got.Status != tc.want {
				t.Fatalf("result=%+v write=%+v first=%+v second=%+v err=%v", got, write, first, second, e)
			}
		})
	}
}

func TestLocalDiskWritebackWaitsForUploadTrafficToSettle(t *testing.T) {
	initial := localWritebackMetrics(0, 0, 0, 0, 0)
	staged := localWritebackMetrics(65536, 0, 0, 0, 0)
	uploaded := localWritebackMetrics(65536, 65536, 0, 0, 0)
	first := localWritebackMetrics(65536, 131072, 0, 0, 0)
	second := localWritebackMetrics(65536, 196608, 0, 0, 0)
	f := &cacheFixture{stats: [][]byte{initial, staged, staged, uploaded, uploaded, first, first, first, second}}
	testCase, ok := Lookup("cache.local_disk_writeback_read")
	if !ok {
		t.Fatal("missing case")
	}
	ledger, e := check.New(testCase.Spec)
	if e != nil {
		t.Fatal(e)
	}
	var write cachepath.LocalWriteEvidence
	var baseline, latest cachepath.LocalEvidence
	e = LocalDiskWritebackRead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &write, BaselineLocalEvidence: &baseline, LocalEvidence: &latest})
	if got := ledger.Finish(); e != nil || got.Status != report.Pass || baseline.LoadBytes != 65536 || latest.LoadBytes != 65536 {
		t.Fatalf("status=%+v err=%v baseline=%+v latest=%+v", got, e, baseline, latest)
	}
}
