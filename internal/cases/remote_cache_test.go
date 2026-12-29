package cases

import (
	"bytes"
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"fmt"
	"strconv"
	"syscall"
	"testing"
	"time"
)

type cacheFixture struct {
	payload     []byte
	stats       [][]byte
	reads       int
	directErrno int
	corruptRead int
}

func (f *cacheFixture) WriteFile(_ context.Context, _ string, b []byte) (executor.OpResult, error) {
	f.payload = bytes.Clone(b)
	return executor.OpResult{Bytes: int64(len(b))}, nil
}
func (f *cacheFixture) ReadFile(context.Context, string) ([]byte, executor.OpResult, error) {
	return bytes.Clone(f.payload), executor.OpResult{Bytes: int64(len(f.payload))}, nil
}
func (f *cacheFixture) ReadFileDirect(context.Context, string) ([]byte, executor.OpResult, error) {
	f.reads++
	if f.directErrno != 0 {
		return nil, executor.OpResult{Errno: f.directErrno}, nil
	}
	b := bytes.Clone(f.payload)
	if f.reads == f.corruptRead {
		b[0] ^= 0xff
	}
	return b, executor.OpResult{Bytes: int64(len(b))}, nil
}
func (f *cacheFixture) Remove(context.Context, string) (executor.OpResult, error) {
	return executor.OpResult{}, nil
}
func (f *cacheFixture) Exists(context.Context, string) (bool, executor.OpResult, error) {
	return false, executor.OpResult{}, nil
}
func (f *cacheFixture) CacheStats(context.Context) ([]byte, executor.OpResult, error) {
	if len(f.stats) == 0 {
		return nil, executor.OpResult{}, fmt.Errorf("missing stats fixture")
	}
	b := f.stats[0]
	f.stats = f.stats[1:]
	return b, executor.OpResult{Bytes: int64(len(b))}, nil
}
func (f *cacheFixture) Identity() executor.Identity {
	return executor.Identity{HostID: "h", MountID: 42, Source: "DingoFS:fixture"}
}

func cacheMetrics(remote, hits, misses, local uint64) []byte {
	return []byte(fmt.Sprintf("dingo_version : \"main-test\"\n"+
		"dingofs_remote_cache_cluster_range_total_bytes : %s\n"+
		"dingofs_remote_cache_hit_count : %s\n"+
		"dingofs_remote_cache_miss_count : %s\n"+
		"dingofs_disk_cache_group_load_total_bytes : %s\n"+
		"dingofs_remote_cache_cluster_cache_total_bytes : 0\n"+
		"dingofs_remote_cache_cluster_put_total_bytes : 0\n",
		strconv.FormatUint(remote, 10), strconv.FormatUint(hits, 10), strconv.FormatUint(misses, 10), strconv.FormatUint(local, 10)))
}

func TestRemoteCacheCaseSeparatesDataAndPath(t *testing.T) {
	for _, tc := range []struct {
		name        string
		stats       [][]byte
		status      report.Status
		path        cachepath.Status
		reads       int
		directErrno int
		corruptRead int
	}{
		{name: "concurrent extra remote hit", stats: [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(165636, 2, 0, 0)}, status: report.Inconclusive, path: cachepath.Inconclusive, reads: 2},
		{name: "unrelated small hit", stats: [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(101, 2, 0, 0)}, status: report.Inconclusive, path: cachepath.Inconclusive, reads: 2},
		{name: "exact remote read", stats: [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(65636, 2, 0, 0)}, status: report.Pass, path: cachepath.Pass, reads: 2},
		{name: "local path", stats: [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 65536)}, status: report.Fail, path: cachepath.Fail, reads: 2},
		{name: "missing metric", stats: [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), []byte("dingo_version : \"main-test\"\n")}, status: report.Inconclusive, path: cachepath.Inconclusive, reads: 2},
		{name: "unsupported direct read", directErrno: int(syscall.EOPNOTSUPP), status: report.Inconclusive, path: cachepath.Inconclusive, reads: 1},
		{name: "measured data corruption", stats: [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0)}, status: report.Fail, reads: 2, corruptRead: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &cacheFixture{stats: tc.stats, directErrno: tc.directErrno, corruptRead: tc.corruptRead}
			testCase, ok := findCacheCase()
			if !ok {
				t.Fatal("cache case absent")
			}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			var evidence cachepath.Evidence
			err = testCase.Run(context.Background(), &CaseContext{Client: f, Cache: f, Checks: ledger, Seed: 7, CacheQuietPeriod: time.Millisecond, CacheEvidence: &evidence})
			result := ledger.Finish()
			if result.Status != tc.status || evidence.Status != tc.path || f.reads != tc.reads {
				t.Fatalf("status=%s path=%+v direct reads=%d err=%v checks=%+v", result.Status, evidence, f.reads, err, result.Checks)
			}
		})
	}
}

func findCacheCase() (Case, bool) {
	for _, s := range Catalog() {
		if s.ID == "cache.remote_read" {
			return s, true
		}
	}
	return Case{}, false
}
