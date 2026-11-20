package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"strings"
	"testing"
	"time"
)

func TestRemoteCacheFillFalseRequiresFirstMissAndSecondHit(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, second []byte
		want          report.Status
	}{
		{"remote first and second", cacheMetrics(65636, 3, 0, 0), cacheMetrics(131172, 5, 0, 0), report.Pass},
		{"first miss", cacheMetrics(65636, 2, 1, 0), cacheMetrics(131172, 3, 1, 0), report.Fail},
		{"second miss", cacheMetrics(65636, 3, 0, 0), cacheMetrics(131172, 4, 1, 0), report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &cacheFixture{stats: [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), tc.first, tc.first, tc.first, tc.second}}
			ledger, err := check.New(check.Spec{Required: []string{"write-complete", "write-no-remote-cache", "write-no-remote-stage", "first-length", "first-content", "first-cache-path", "second-length", "second-content", "second-cache-path", "deleted"}})
			if err != nil {
				t.Fatal(err)
			}
			var first, second cachepath.Evidence
			err = RemoteCacheFillFalseRead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, BaselineCacheEvidence: &first, CacheEvidence: &second})
			result := ledger.Finish()
			if result.Status != tc.want {
				t.Fatalf("result=%+v first=%+v second=%+v err=%v", result, first, second, err)
			}
			if tc.want == report.Pass && (first.Status != cachepath.Pass || second.Status != cachepath.Pass || f.reads != 2) {
				t.Fatalf("missing first/second evidence: first=%+v second=%+v reads=%d", first, second, f.reads)
			}
		})
	}
}

func TestRemoteCacheFillFalseRejectsWriteFill(t *testing.T) {
	base := cacheMetrics(100, 1, 0, 0)
	filled := []byte(strings.Replace(string(base), "dingofs_remote_cache_cluster_cache_total_bytes : 0", "dingofs_remote_cache_cluster_cache_total_bytes : 65536", 1))
	f := &cacheFixture{stats: [][]byte{base, filled}}
	ledger, err := check.New(check.Spec{Required: []string{"write-complete", "write-no-remote-cache", "write-no-remote-stage"}})
	if err != nil {
		t.Fatal(err)
	}
	var first, second cachepath.Evidence
	_ = RemoteCacheFillFalseRead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, BaselineCacheEvidence: &first, CacheEvidence: &second})
	if got := ledger.Finish(); got.Status != report.Fail || f.reads != 0 {
		t.Fatalf("write fill was accepted: result=%+v reads=%d", got, f.reads)
	}
}
