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

func localStageRemoteMetrics(stage, cache, remoteRead, hits, misses, localLoad, remoteCache, remotePut uint64) []byte {
	return []byte(fmt.Sprintf("dingo_version : \"main-test\"\n"+
		"dingofs_disk_cache_group_stage_total_bytes : %d\n"+
		"dingofs_disk_cache_group_cache_total_bytes : %d\n"+
		"dingofs_disk_cache_group_load_total_bytes : %d\n"+
		"dingofs_remote_cache_cluster_range_total_bytes : %d\n"+
		"dingofs_remote_cache_hit_count : %d\n"+
		"dingofs_remote_cache_miss_count : %d\n"+
		"dingofs_remote_cache_cluster_cache_total_bytes : %d\n"+
		"dingofs_remote_cache_cluster_put_total_bytes : %d\n", stage, cache, localLoad, remoteRead, hits, misses, remoteCache, remotePut))
}

func TestLocalStageRemoteFillFalseCTOReadPath(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		afterWrite, first, second []byte
		want                      report.Status
	}{
		{"remote reads", localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), localStageRemoteMetrics(0, 0, 65636, 3, 0, 0, 0, 0), localStageRemoteMetrics(0, 0, 131172, 5, 0, 0, 0, 0), report.Pass},
		{"local stage on write", localStageRemoteMetrics(65536, 0, 100, 1, 0, 0, 0, 0), localStageRemoteMetrics(65536, 0, 65636, 3, 0, 0, 0, 0), localStageRemoteMetrics(65536, 0, 131172, 5, 0, 0, 0, 0), report.Fail},
		{"local cache on write", localStageRemoteMetrics(0, 65536, 100, 1, 0, 0, 0, 0), localStageRemoteMetrics(0, 65536, 65636, 3, 0, 0, 0, 0), localStageRemoteMetrics(0, 65536, 131172, 5, 0, 0, 0, 0), report.Fail},
		{"remote fill on write", localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 65536, 0), localStageRemoteMetrics(0, 0, 65636, 3, 0, 0, 65536, 0), localStageRemoteMetrics(0, 0, 131172, 5, 0, 0, 65536, 0), report.Fail},
		{"local first read", localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), localStageRemoteMetrics(0, 0, 100, 1, 0, 65536, 0, 0), localStageRemoteMetrics(0, 0, 65636, 3, 0, 65536, 0, 0), report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0)
			f := &cacheFixture{stats: [][]byte{initial, tc.afterWrite, tc.afterWrite, tc.afterWrite, tc.first, tc.first, tc.first, tc.second}}
			ledger, e := check.New(check.Spec{Required: []string{"write-complete", "write-no-local-stage", "write-no-local-cache", "write-no-remote-cache", "write-no-remote-stage", "first-length", "first-content", "first-cache-path", "second-length", "second-content", "second-cache-path", "deleted"}})
			if e != nil {
				t.Fatal(e)
			}
			var write cachepath.LocalWriteEvidence
			var first, second cachepath.Evidence
			e = LocalStageRemoteFillFalseCTORead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &write, BaselineCacheEvidence: &first, CacheEvidence: &second})
			if got := ledger.Finish(); got.Status != tc.want {
				t.Fatalf("result=%+v write=%+v first=%+v second=%+v err=%v", got, write, first, second, e)
			}
		})
	}
}

func TestLocalStageRemoteFillTrueCTOReadPath(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		afterWrite, first, second []byte
		want                      report.Status
	}{
		{"remote fill and reads", localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 65536, 0), localStageRemoteMetrics(0, 0, 65636, 3, 0, 0, 65536, 0), localStageRemoteMetrics(0, 0, 131172, 5, 0, 0, 65536, 0), report.Pass},
		{"no remote fill", localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), nil, nil, report.Fail},
		{"local stage on write", localStageRemoteMetrics(65536, 0, 100, 1, 0, 0, 65536, 0), nil, nil, report.Fail},
		{"local cache on write", localStageRemoteMetrics(0, 65536, 100, 1, 0, 0, 65536, 0), nil, nil, report.Fail},
		{"local first read", localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 65536, 0), localStageRemoteMetrics(0, 0, 100, 1, 0, 65536, 65536, 0), localStageRemoteMetrics(0, 0, 65636, 3, 0, 65536, 65536, 0), report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0)
			f := &cacheFixture{stats: [][]byte{initial, tc.afterWrite, tc.afterWrite, tc.afterWrite, tc.first, tc.first, tc.first, tc.second}}
			ledger, e := check.New(check.Spec{Required: []string{"write-complete", "write-no-local-stage", "write-no-local-cache", "write-remote-fill", "first-length", "first-content", "first-cache-path", "second-length", "second-content", "second-cache-path", "deleted"}})
			if e != nil {
				t.Fatal(e)
			}
			var write cachepath.LocalWriteEvidence
			var first, second cachepath.Evidence
			e = LocalStageRemoteFillTrueCTORead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &write, BaselineCacheEvidence: &first, CacheEvidence: &second})
			if got := ledger.Finish(); got.Status != tc.want {
				t.Fatalf("result=%+v write=%+v first=%+v second=%+v err=%v", got, write, first, second, e)
			}
		})
	}
}
