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

func TestLocalDiskCacheAsyncFill(t *testing.T) {
	before := localCaseMetrics(0, 196626, 0)
	filled := localCaseMetrics(0, 262162, 0)
	hit := localCaseMetrics(65536, 262162, 0)
	for _, tc := range []struct {
		name    string
		samples [][]byte
		want    cachepath.Status
	}{
		{"delayed fill then hit", [][]byte{before, filled, filled, filled, hit}, cachepath.Pass},
		{"never filled", [][]byte{before, before, before, before, before}, cachepath.Fail},
		{"remote traffic", [][]byte{localCaseMetrics(0, 262162, 1)}, cachepath.Fail},
		{"load without fill", [][]byte{localCaseMetrics(65536, 196626, 0)}, cachepath.Fail},
		{"counter reset", [][]byte{localCaseMetrics(0, 0, 0)}, cachepath.Inconclusive},
		{"missing metrics", nil, cachepath.Inconclusive},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &cacheFixture{stats: append([][]byte{before, before, before, before, before}, tc.samples...)}
			ledger, err := check.New(check.Spec{Required: []string{"write-complete", "write-no-remote-cache", "write-no-remote-stage", "first-length", "first-content", "first-cache-path", "second-length", "second-content", "second-cache-path", "deleted"}})
			if err != nil {
				t.Fatal(err)
			}
			var first, second cachepath.LocalEvidence
			err = LocalDiskCacheRead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, BaselineLocalEvidence: &first, LocalEvidence: &second})
			if first.Status != tc.want || len(f.stats) != 0 {
				t.Fatalf("first=%+v unused=%d err=%v", first, len(f.stats), err)
			}
			if tc.want == cachepath.Pass {
				if err != nil || ledger.Finish().Status != report.Pass || f.reads != 2 || first.CacheBytes != 65536 || second.LoadBytes != 65536 {
					t.Fatalf("reads=%d first=%+v second=%+v err=%v", f.reads, first, second, err)
				}
			} else if err == nil || f.reads != 1 {
				t.Fatalf("reads=%d err=%v", f.reads, err)
			}
		})
	}
}

func TestDevLocalFillBackoff(t *testing.T) {
	ctx := WithLocalFillBackoff(t.Context())
	for poll, ms := range []int{50, 100, 200, 400, 800} {
		if localFillDelay(ctx, poll) != time.Duration(ms)*time.Millisecond || localFillDelay(t.Context(), poll) != 50*time.Millisecond {
			t.Fatalf("unexpected polling interval at probe %d", poll)
		}
	}
	before := localCaseMetrics(0, 18, 0)
	filled := localCaseMetrics(0, 65554, 0)
	hit := localCaseMetrics(65536, 65554, 0)
	// Four unchanged samples after the first read. Only the final poll
	// observes asynchronous fill. The second read must still be a hit.
	f := &cacheFixture{stats: [][]byte{
		before, before, before, before, before,
		before, before, before, before, filled,
		filled, filled, hit,
	}}
	tc, ok := Lookup("cache.local_disk_read")
	if !ok {
		t.Fatal("missing local cache case")
	}
	ledger, err := check.New(tc.Spec)
	if err != nil {
		t.Fatal(err)
	}
	var first, second cachepath.LocalEvidence
	start := time.Now()
	err = LocalDiskCacheRead(ctx, &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, BaselineLocalEvidence: &first, LocalEvidence: &second})
	if err != nil || time.Since(start) < 1550*time.Millisecond || ledger.Finish().Status != report.Pass || f.reads != 2 || len(f.stats) != 0 || first.CacheBytes != 65536 || second.LoadBytes != 65536 {
		t.Fatalf("unexpected measurements reads=%d unused=%d first=%+v second=%+v err=%v", f.reads, len(f.stats), first, second, err)
	}
}
