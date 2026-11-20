package cases

import (
	"context"
	"dingofs-test/internal/check"
	"errors"
	"testing"
)

func TestCacheDiskTopologyHandlers(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  Handler
	}{
		{"multi-dirs", CacheNodeMultiCacheDirsInitialization},
		{"sized-dirs", CacheNodeMultiDirSizeRatioInitialization},
		{"independent-status", CacheNodeMultiDirIndependentStatus},
		{"capacity-ratio", CacheNodeCapacityRatioConfiguration},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ledger, err := newCacheTopologyLedger()
			if err != nil {
				t.Fatal(err)
			}
			if err = tc.run(context.Background(), &CaseContext{CacheControl: newCacheNodeFixture(), Checks: ledger}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestIndependentStatusIsInconclusiveWhenMetricIsUnavailable(t *testing.T) {
	f := newCacheNodeFixture()
	delete(f.vars, "dingofs_disk_cache_1_cache_full")
	ledger, err := newCacheTopologyLedger()
	if err != nil {
		t.Fatal(err)
	}
	err = CacheNodeMultiDirIndependentStatus(context.Background(), &CaseContext{CacheControl: f, Checks: ledger})
	var inconclusive *InconclusiveError
	if !errors.As(err, &inconclusive) {
		t.Fatalf("error=%v, want inconclusive metric capability", err)
	}
}

func TestMultiDirectoryInitializationLeavesStatusChecksToIndependentCase(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  Handler
	}{
		{"initialization", CacheNodeMultiCacheDirsInitialization},
		{"sized-layout", CacheNodeMultiDirSizeRatioInitialization},
		{"capacity-ratio", CacheNodeCapacityRatioConfiguration},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCacheNodeFixture()
			ledger, err := newCacheTopologyLedger()
			if err != nil {
				t.Fatal(err)
			}
			if err = tc.run(context.Background(), &CaseContext{CacheControl: f, Checks: ledger}); err != nil {
				t.Fatal(err)
			}
			if len(f.varReads) != 0 {
				t.Fatalf("layout-only case read status variables: %v", f.varReads)
			}
		})
	}
	f := newCacheNodeFixture()
	ledger, err := newCacheTopologyLedger()
	if err != nil {
		t.Fatal(err)
	}
	if err = CacheNodeMultiDirIndependentStatus(context.Background(), &CaseContext{CacheControl: f, Checks: ledger}); err != nil {
		t.Fatal(err)
	}
	if len(f.varReads) != 2 {
		t.Fatalf("independent status reads=%v", f.varReads)
	}
}

func TestCacheDiskTopologyRejectsBadEvidence(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*cacheNodeFixture)
		run    Handler
	}{
		{"missing-second-dir", func(f *cacheNodeFixture) {
			f.resources[0].DiskLayout.Directories = f.resources[0].DiskLayout.Directories[:1]
		}, CacheNodeMultiCacheDirsInitialization},
		{"duplicate-index", func(f *cacheNodeFixture) { f.resources[0].DiskLayout.Directories[1].Index = 0 }, CacheNodeMultiDirIndependentStatus},
		{"second-full", func(f *cacheNodeFixture) { f.vars["dingofs_disk_cache_1_cache_full"] = "1" }, CacheNodeMultiDirIndependentStatus},
		{"wrong-capacity", func(f *cacheNodeFixture) { f.resources[0].DiskLayout.Directories[1].CapacityBytes = 40960 }, CacheNodeMultiDirSizeRatioInitialization},
		{"reversed-order", func(f *cacheNodeFixture) {
			f.resources[0].DiskLayout.Directories[0], f.resources[0].DiskLayout.Directories[1] = f.resources[0].DiskLayout.Directories[1], f.resources[0].DiskLayout.Directories[0]
		}, CacheNodeMultiDirSizeRatioInitialization},
		{"wrong-ratio", func(f *cacheNodeFixture) { f.resources[0].DiskLayout.Directories[1].CapacityBytes = 30720 }, CacheNodeCapacityRatioConfiguration},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newCacheNodeFixture()
			tc.mutate(f)
			ledger, err := newCacheTopologyLedger()
			if err != nil {
				t.Fatal(err)
			}
			if err := tc.run(context.Background(), &CaseContext{CacheControl: f, Checks: ledger}); err == nil {
				t.Fatal("bad topology accepted")
			}
		})
	}
}

func newCacheTopologyLedger() (*check.Ledger, error) {
	return check.New(check.Spec{Required: []string{
		"initial-empty", "initial-online", "two-cache-directories", "disk-0-ready", "disk-1-ready",
		"capacity-10240-20480", "capacity-ratio-1-to-2",
	}})
}
