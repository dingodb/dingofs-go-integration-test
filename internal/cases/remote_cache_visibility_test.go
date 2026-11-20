package cases

import (
	"bytes"
	"context"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"testing"
	"time"
)

type visibilityData struct {
	current, first []byte
	writes         int
	present        bool
}

type visibilityClient struct {
	data         *visibilityData
	staleAfterV2 bool
	stats        [][]byte
	directReads  int
}

func (c *visibilityClient) WriteFile(_ context.Context, _ string, payload []byte) (executor.OpResult, error) {
	c.data.writes++
	c.data.current = bytes.Clone(payload)
	if c.data.writes == 1 {
		c.data.first = bytes.Clone(payload)
	}
	c.data.present = true
	return executor.OpResult{Bytes: int64(len(payload))}, nil
}
func (c *visibilityClient) ReadFile(_ context.Context, _ string) ([]byte, executor.OpResult, error) {
	return bytes.Clone(c.data.current), executor.OpResult{Bytes: int64(len(c.data.current))}, nil
}
func (c *visibilityClient) ReadFileDirect(_ context.Context, _ string) ([]byte, executor.OpResult, error) {
	c.directReads++
	payload := c.data.current
	if c.staleAfterV2 && c.data.writes == 2 {
		payload = c.data.first
	}
	return bytes.Clone(payload), executor.OpResult{Bytes: int64(len(payload))}, nil
}
func (c *visibilityClient) Remove(_ context.Context, _ string) (executor.OpResult, error) {
	c.data.present = false
	return executor.OpResult{}, nil
}
func (c *visibilityClient) Exists(_ context.Context, _ string) (bool, executor.OpResult, error) {
	return c.data.present, executor.OpResult{}, nil
}
func (c *visibilityClient) CacheStats(_ context.Context) ([]byte, executor.OpResult, error) {
	if len(c.stats) == 0 {
		return nil, executor.OpResult{}, nil
	}
	value := c.stats[0]
	c.stats = c.stats[1:]
	return value, executor.OpResult{Bytes: int64(len(value))}, nil
}
func (c *visibilityClient) Identity() executor.Identity {
	return executor.Identity{HostID: "host", MountID: 42, Source: "DingoFS:fixture", Root: "/"}
}

func TestRemoteCacheVisibilityRequiresFreshContentAndRemotePath(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stale  bool
		stats  [][]byte
		status report.Status
		path   cachepath.Status
	}{
		{"fresh and remote", false, [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(65636, 3, 0, 0)}, report.Pass, cachepath.Pass},
		{"stale version", true, nil, report.Fail, ""},
		{"missing metrics", false, [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), []byte("dingo_version: main-test\n")}, report.Inconclusive, cachepath.Inconclusive},
		{"local path", false, [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 65536)}, report.Fail, cachepath.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var testCase Case
			for _, candidate := range Catalog() {
				if candidate.ID == "data.remote_cache_overwrite_visibility" {
					testCase = candidate
				}
			}
			if testCase.ID == "" {
				t.Fatal("remote cache visibility case missing")
			}
			shared := &visibilityData{}
			writer := &visibilityClient{data: shared}
			reader := &visibilityClient{data: shared, staleAfterV2: tc.stale, stats: tc.stats}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			var evidence cachepath.Evidence
			err = testCase.Run(context.Background(), &CaseContext{Client: writer, Reader: reader, Cache: reader, Checks: ledger, Seed: 7, ConsistencyWindow: 20 * time.Millisecond, CacheQuietPeriod: time.Millisecond, CacheEvidence: &evidence})
			result := ledger.Finish()
			if result.Status != tc.status || evidence.Status != tc.path {
				t.Fatalf("status=%s path=%+v direct_reads=%d err=%v checks=%+v", result.Status, evidence, reader.directReads, err, result.Checks)
			}
		})
	}
}

func TestSharedRemoteCacheOverwriteRequiresMeasuredOldAndNewVersions(t *testing.T) {
	var testCase Case
	for _, candidate := range Catalog() {
		if candidate.ID == "data.remote_shared_cache_overwrite_visibility" {
			testCase = candidate
		}
	}
	if testCase.ID == "" {
		t.Fatal("shared remote cache overwrite case missing")
	}
	for _, tc := range []struct {
		name       string
		stale      bool
		stats      [][]byte
		wantStatus report.Status
	}{
		{"both measured paths", false, [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(65636, 3, 0, 0), cacheMetrics(65636, 3, 0, 0), cacheMetrics(65636, 3, 0, 0), cacheMetrics(131172, 5, 0, 0)}, report.Pass},
		{"stale v2", true, [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), cacheMetrics(65636, 3, 0, 0)}, report.Fail},
		{"missing v1 metrics", false, [][]byte{cacheMetrics(100, 1, 0, 0), cacheMetrics(100, 1, 0, 0), []byte("dingo_version: main-test\n")}, report.Inconclusive},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shared := &visibilityData{}
			writer := &visibilityClient{data: shared}
			reader := &visibilityClient{data: shared, staleAfterV2: tc.stale, stats: tc.stats}
			ledger, err := check.New(testCase.Spec)
			if err != nil {
				t.Fatal(err)
			}
			var baseline, latest cachepath.Evidence
			err = testCase.Run(context.Background(), &CaseContext{Client: writer, Reader: reader, Cache: reader, Checks: ledger, Seed: 7, ConsistencyWindow: 20 * time.Millisecond, CacheQuietPeriod: time.Millisecond, BaselineCacheEvidence: &baseline, CacheEvidence: &latest})
			result := ledger.Finish()
			if result.Status != tc.wantStatus {
				t.Fatalf("status=%s want=%s err=%v checks=%+v", result.Status, tc.wantStatus, err, result.Checks)
			}
			if tc.wantStatus == report.Pass {
				if baseline.Status != cachepath.Pass || latest.Status != cachepath.Pass || reader.directReads < 6 || len(reader.stats) != 0 || result.VerifiedBytes != 262144 {
					t.Fatalf("missing measured paths: baseline=%+v latest=%+v direct_reads=%d verified=%d", baseline, latest, reader.directReads, result.VerifiedBytes)
				}
				foundBaseline := false
				for _, item := range result.Checks {
					foundBaseline = foundBaseline || item.Key == "cache-path/v1" && item.Passed
				}
				if !foundBaseline {
					t.Fatal("v1 remote cache path check missing")
				}
			}
		})
	}
}
