package cases

import (
	"context"
	"dingofs-test/internal/check"
	"testing"
	"time"
)

type diskSamples struct {
	*cacheNodeFixture
	values []string
}

func (s *diskSamples) CacheVar(_ context.Context, _, _ string) (string, error) {
	v := s.values[0]
	s.values = s.values[1:]
	return v, nil
}

func TestDiskFullStartupAndRegression(t *testing.T) {
	for _, tc := range []struct {
		samples []string
		want    bool
	}{
		{[]string{"0", "1", "1"}, true},
		{[]string{"0", "0", "0", "1", "1"}, true},
		{[]string{"1", "0"}, false},
		{[]string{"0", "0", "0", "0"}, false},
	} {
		d := &diskSamples{newCacheNodeFixture(), tc.samples}
		if got, err := stableDiskFull(context.Background(), d, 0); err != nil || got != tc.want || len(d.values) != 0 {
			t.Fatalf("samples=%v got=%v err=%v remaining=%v", tc.samples, got, err, d.values)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := stableDiskFull(ctx, &diskSamples{newCacheNodeFixture(), []string{"0"}}, time.Second); err != context.Canceled {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestCacheDiskThresholdHandlers(t *testing.T) {
	for _, run := range []Handler{CacheNodeFreeSpaceThreshold10Pct, CacheNodeFreeSpaceThreshold5Pct} {
		ledger, err := newCacheThresholdLedger()
		if err != nil {
			t.Fatal(err)
		}
		f := newCacheNodeFixture()
		f.vars["dingofs_disk_cache_0_cache_full"] = "1"
		if err = run(context.Background(), &CaseContext{CacheControl: f, Checks: ledger}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCacheDiskThresholdRejectsInvalidEvidence(t *testing.T) {
	tests := []struct {
		name   string
		run    Handler
		mutate func(*cacheNodeFixture)
	}{
		{"ratio-at-10", CacheNodeFreeSpaceThreshold10Pct, func(f *cacheNodeFixture) { f.resources[0].DiskFixture.FreeRatio = .10 }},
		{"ratio-at-5", CacheNodeFreeSpaceThreshold5Pct, func(f *cacheNodeFixture) { f.resources[0].DiskFixture.FreeRatio = .05 }},
		{"not-full", CacheNodeFreeSpaceThreshold10Pct, func(f *cacheNodeFixture) { f.vars["dingofs_disk_cache_0_cache_full"] = "0" }},
		{"missing-stop", CacheNodeFreeSpaceThreshold10Pct, func(f *cacheNodeFixture) { f.logs["stop(cache=Y"] = false }},
		{"missing-90", CacheNodeFreeSpaceThreshold10Pct, func(f *cacheNodeFixture) { f.logs["90.00"] = false }},
		{"cross-95-for-90", CacheNodeFreeSpaceThreshold10Pct, func(f *cacheNodeFixture) { f.logs["90.00"] = false; f.logs["95.00"] = true }},
		{"stage-not-stopped", CacheNodeFreeSpaceThreshold5Pct, func(f *cacheNodeFixture) { f.logs["stop(cache=Y,stage=Y)"] = false }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newCacheNodeFixture()
			f.vars["dingofs_disk_cache_0_cache_full"] = "1"
			tc.mutate(f)
			ledger, err := newCacheThresholdLedger()
			if err != nil {
				t.Fatal(err)
			}
			if err = tc.run(context.Background(), &CaseContext{CacheControl: f, Checks: ledger}); err == nil {
				t.Fatal("invalid threshold evidence accepted")
			}
		})
	}
}

func newCacheThresholdLedger() (*check.Ledger, error) {
	return check.New(check.Spec{Required: []string{
		"initial-empty", "initial-online", "fixture-below-threshold", "disk-0-full", "high-usage-stop", "threshold-marker",
	}})
}
