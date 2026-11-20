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

func withObjectMetrics(raw []byte, get, put uint64) []byte {
	return append(append([]byte(nil), raw...), []byte(fmt.Sprintf("dingofs_block_read_block_bps_total_count : %d\ndingofs_block_write_block_bps_total_count : %d\n", get, put))...)
}

func TestNoCacheReadRejectsCacheTraffic(t *testing.T) {
	base := withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0, 0)
	write := func(stage, remotePut uint64) []byte {
		return withObjectMetrics(localStageRemoteMetrics(stage, 0, 100, 1, 0, 0, 0, remotePut), 0, 65536)
	}
	read := func(remote, local uint64) []byte {
		return withObjectMetrics(localStageRemoteMetrics(0, 0, remote, 1, 0, local, 0, 0), 65536, 65536)
	}
	for _, tc := range []struct {
		name          string
		written, read []byte
		want          report.Status
	}{
		{"no cache traffic", write(0, 0), read(100, 0), report.Pass},
		{"local stage on write", write(65536, 0), nil, report.Fail},
		{"remote stage on write", write(0, 65536), nil, report.Fail},
		{"remote read", write(0, 0), read(65636, 0), report.Fail},
		{"local read", write(0, 0), read(100, 65536), report.Fail},
		{"missing object put", withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0, 0), nil, report.Fail},
		{"missing object get", write(0, 0), withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0, 65536), report.Fail},
		{"missing object metric", localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), nil, report.Inconclusive},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &cacheFixture{stats: [][]byte{base, base, tc.written, tc.written, tc.written, tc.read}}
			ledger, err := check.New(check.Spec{Required: []string{"write-complete", "write-object-put", "write-no-local-stage", "write-no-local-cache", "write-no-remote-cache", "write-no-remote-stage", "read-length", "read-content", "read-object-get", "read-no-cache-path", "deleted"}})
			if err != nil {
				t.Fatal(err)
			}
			var write cachepath.LocalWriteEvidence
			var read cachepath.Evidence
			var objectWrite, objectRead cachepath.ObjectEvidence
			err = NoCacheRead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &write, CacheEvidence: &read, ObjectWriteEvidence: &objectWrite, ObjectReadEvidence: &objectRead})
			if got := ledger.Finish(); got.Status != tc.want {
				t.Fatalf("status=%s want=%s err=%v write=%+v read=%+v", got.Status, tc.want, err, write, read)
			}
			if tc.want == report.Pass && (objectWrite.QuietBefore == nil || objectWrite.QuietAfter == nil || objectRead.QuietBefore == nil || objectRead.QuietAfter == nil) {
				t.Fatalf("quiet object evidence missing: write=%+v read=%+v", objectWrite, objectRead)
			}
		})
	}
}

func TestNoCacheReadRejectsBackgroundObjectTrafficBeforeRead(t *testing.T) {
	base := withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0, 0)
	written := withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0, 65536)
	background := withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0, 131072)
	f := &cacheFixture{stats: [][]byte{base, base, written, written, background}}
	ledger, err := check.New(check.Spec{Required: []string{"write-complete", "write-object-put", "write-no-local-stage", "write-no-local-cache", "write-no-remote-cache", "write-no-remote-stage", "read-length", "read-content", "read-object-get", "read-no-cache-path", "deleted"}})
	if err != nil {
		t.Fatal(err)
	}
	var cacheWrite cachepath.LocalWriteEvidence
	var cacheRead cachepath.Evidence
	var objectWrite, objectRead cachepath.ObjectEvidence
	err = NoCacheRead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &cacheWrite, CacheEvidence: &cacheRead, ObjectWriteEvidence: &objectWrite, ObjectReadEvidence: &objectRead})
	if got := ledger.Finish(); got.Status != report.Inconclusive || f.reads != 0 || err == nil {
		t.Fatalf("background traffic accepted: result=%+v reads=%d err=%v", got, f.reads, err)
	}
}

func TestNoCacheReadRejectsBackgroundObjectTrafficBeforeWrite(t *testing.T) {
	base := withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0, 0)
	background := withObjectMetrics(localStageRemoteMetrics(0, 0, 100, 1, 0, 0, 0, 0), 0, 65536)
	f := &cacheFixture{stats: [][]byte{base, background}}
	ledger, err := check.New(check.Spec{Required: []string{"write-complete"}})
	if err != nil {
		t.Fatal(err)
	}
	var cacheWrite cachepath.LocalWriteEvidence
	var cacheRead cachepath.Evidence
	var objectWrite, objectRead cachepath.ObjectEvidence
	err = NoCacheRead(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, LocalWriteEvidence: &cacheWrite, CacheEvidence: &cacheRead, ObjectWriteEvidence: &objectWrite, ObjectReadEvidence: &objectRead})
	if err == nil || f.payload != nil || objectWrite.Status != cachepath.Inconclusive {
		t.Fatalf("background write traffic accepted: err=%v wrote=%v evidence=%+v", err, f.payload != nil, objectWrite)
	}
}
