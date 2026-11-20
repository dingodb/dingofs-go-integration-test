package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"strconv"
	"testing"
	"time"
)

func withStageBlocks(raw []byte, blocks int) []byte {
	return append(append([]byte(nil), raw...), []byte("dingofs_disk_cache_0_stage_blocks : "+strconv.Itoa(blocks)+"\n")...)
}

func TestLocalStageRemoteFillFalseWritebackTransitionsAfterClear(t *testing.T) {
	initial := withStageBlocks(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0)
	staged := withStageBlocks(localStageRemoteMetrics(65536, 0, 100, 1, 0, 0, 0, 0), 1)
	first := withStageBlocks(localStageRemoteMetrics(65536, 0, 100, 1, 0, 65536, 0, 0), 1)
	drained := withStageBlocks(localStageRemoteMetrics(65536, 65536, 100, 1, 0, 65536, 0, 0), 0)
	remote := withStageBlocks(localStageRemoteMetrics(65536, 65536, 65636, 3, 0, 65536, 0, 0), 0)
	for _, tc := range []struct {
		name          string
		first, second []byte
		clear         cachepath.CacheClearEvidence
		want          report.Status
	}{
		{"local then remote", first, remote, cachepath.CacheClearEvidence{Port: 11505, BeforeBytes: 65536, AfterBytes: 0, FlagsRestored: true}, report.Pass},
		{"first read not local", staged, remote, cachepath.CacheClearEvidence{Port: 11505, BeforeBytes: 65536, AfterBytes: 0, FlagsRestored: true}, report.Fail},
		{"clear did not evict", first, remote, cachepath.CacheClearEvidence{Port: 11505, BeforeBytes: 65536, AfterBytes: 65536, FlagsRestored: true}, report.Fail},
		{"second read not remote", first, drained, cachepath.CacheClearEvidence{Port: 11505, BeforeBytes: 65536, AfterBytes: 0, FlagsRestored: true}, report.Inconclusive},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Write samples, first quiet/read, two drain checks, second quiet/read.
			f := &cacheFixture{stats: [][]byte{initial, staged, staged, staged, tc.first, drained, drained, drained, drained, tc.second}}
			testCase, ok := Lookup("cache.local_stage_remote_fill_false_writeback_read")
			if !ok {
				t.Fatal("missing case")
			}
			ledger, e := check.New(testCase.Spec)
			if e != nil {
				t.Fatal(e)
			}
			var write cachepath.LocalWriteEvidence
			var local cachepath.LocalEvidence
			var remoteEvidence cachepath.Evidence
			var clear cachepath.CacheClearEvidence
			calls := 0
			e = LocalStageRemoteFillFalseWritebackRead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &write, BaselineLocalEvidence: &local, CacheEvidence: &remoteEvidence, ClearLocalCache: func(context.Context) (cachepath.CacheClearEvidence, error) { calls++; return tc.clear, nil }, ClearEvidence: &clear})
			if got := ledger.Finish(); got.Status != tc.want {
				t.Fatalf("result=%+v err=%v write=%+v local=%+v remote=%+v clear=%+v calls=%d", got, e, write, local, remoteEvidence, clear, calls)
			}
			if tc.want == report.Pass && (calls != 1 || local.LoadBytes != 65536 || remoteEvidence.RemoteBytes != 65536 || !clear.FlagsRestored) {
				t.Fatalf("missing path/clear evidence: local=%+v remote=%+v clear=%+v calls=%d", local, remoteEvidence, clear, calls)
			}
		})
	}
}

func TestLocalStageRemoteFillTrueWritebackThreeReads(t *testing.T) {
	initial := withStageBlocks(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0)
	staged := withStageBlocks(localStageRemoteMetrics(65536, 0, 100, 1, 0, 0, 0, 0), 1)
	first := withStageBlocks(localStageRemoteMetrics(65536, 0, 100, 1, 0, 65536, 0, 0), 1)
	second := withStageBlocks(localStageRemoteMetrics(65536, 0, 100, 1, 0, 131072, 0, 0), 1)
	drained := withStageBlocks(localStageRemoteMetrics(65536, 65536, 100, 1, 0, 131072, 0, 0), 0)
	remote := withStageBlocks(localStageRemoteMetrics(65536, 65536, 65636, 3, 0, 131072, 0, 0), 0)
	for _, tc := range []struct {
		name                       string
		afterWrite, second, remote []byte
		want                       report.Status
	}{
		{"three paths", staged, second, remote, report.Pass},
		{"write filled remote", withStageBlocks(localStageRemoteMetrics(65536, 0, 100, 1, 0, 0, 65536, 0), 1), second, remote, report.Fail},
		{"second read not local", staged, first, remote, report.Fail},
		{"third read not remote", staged, second, drained, report.Inconclusive},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &cacheFixture{stats: [][]byte{initial, tc.afterWrite, tc.afterWrite, tc.afterWrite, first, first, first, tc.second, drained, drained, drained, drained, tc.remote}}
			testCase, ok := Lookup("cache.local_stage_remote_fill_true_writeback_read")
			if !ok {
				t.Fatal("missing case")
			}
			ledger, e := check.New(testCase.Spec)
			if e != nil {
				t.Fatal(e)
			}
			var write cachepath.LocalWriteEvidence
			var firstEvidence, secondEvidence cachepath.LocalEvidence
			var remoteEvidence cachepath.Evidence
			var clear cachepath.CacheClearEvidence
			e = LocalStageRemoteFillTrueWritebackRead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &write, BaselineLocalEvidence: &firstEvidence, LocalEvidence: &secondEvidence, CacheEvidence: &remoteEvidence, ClearLocalCache: func(context.Context) (cachepath.CacheClearEvidence, error) {
				return cachepath.CacheClearEvidence{Port: 11506, BeforeBytes: 65536, AfterBytes: 0, FlagsRestored: true}, nil
			}, ClearEvidence: &clear})
			if got := ledger.Finish(); got.Status != tc.want {
				t.Fatalf("result=%+v err=%v write=%+v first=%+v second=%+v remote=%+v", got, e, write, firstEvidence, secondEvidence, remoteEvidence)
			}
		})
	}
}
