package cases

import (
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

func TestRemoteWritebackRequiresRemoteStageAndTwoRemoteReads(t *testing.T) {
	base := withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0, 0)
	metrics := func(stage, remoteRead, hits, localLoad, remotePut, objectGet, objectPut uint64) []byte {
		return withObjectMetrics(localStageRemoteMetrics(stage, 0, remoteRead, hits, 0, localLoad, 0, remotePut), objectGet, objectPut)
	}
	for _, tc := range []struct {
		name                 string
		write, first, second []byte
		want                 report.Status
	}{
		{"remote stage and reads", metrics(0, 100, 1, 0, 65536, 0, 0), metrics(0, 65636, 3, 0, 65536, 0, 0), metrics(0, 131172, 5, 0, 65536, 0, 0), report.Pass},
		{"no remote stage", base, nil, nil, report.Fail},
		{"local stage", metrics(65536, 100, 1, 0, 65536, 0, 0), nil, nil, report.Fail},
		{"local read", metrics(0, 100, 1, 0, 65536, 0, 0), metrics(0, 100, 1, 65536, 65536, 0, 0), nil, report.Fail},
		{"client object PUT", metrics(0, 100, 1, 0, 65536, 0, 65536), nil, nil, report.Fail},
		{"client object GET", metrics(0, 100, 1, 0, 65536, 0, 0), metrics(0, 65636, 3, 0, 65536, 65536, 0), metrics(0, 131172, 5, 0, 65536, 65536, 0), report.Fail},
		{"missing object metrics", localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 65536), nil, nil, report.Inconclusive},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &cacheFixture{stats: [][]byte{base, tc.write, tc.write, tc.write, tc.first, tc.first, tc.first, tc.second, tc.second}}
			ledger, err := check.New(check.Spec{Required: []string{"write-complete", "write-remote-stage", "write-no-local-stage", "write-no-local-cache", "write-no-client-object", "first-length", "first-content", "first-cache-path", "second-length", "second-content", "second-cache-path", "read-no-client-object", "deleted"}})
			if err != nil {
				t.Fatal(err)
			}
			var write cachepath.LocalWriteEvidence
			var first, second cachepath.Evidence
			var objectWrite, objectRead cachepath.ObjectEvidence
			err = RemoteWritebackRead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &write, BaselineCacheEvidence: &first, CacheEvidence: &second, ObjectWriteEvidence: &objectWrite, ObjectReadEvidence: &objectRead})
			if got := ledger.Finish(); got.Status != tc.want {
				t.Fatalf("status=%s want=%s err=%v write=%+v first=%+v second=%+v", got.Status, tc.want, err, write, first, second)
			}
		})
	}
}
