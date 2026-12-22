package cases

import (
	"context"
	"strings"
	"testing"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/check"
)

type capacityFixture struct {
	*jointNormalController
	fault string
}

func (f *capacityFixture) CacheVar(context.Context, string, string) (string, error) {
	if f.fault == "limit" {
		return "4194304", nil
	}
	return "2097152", nil
}
func (f *capacityFixture) DiskUsage(ctx context.Context, r string) (cachegroup.DiskUsageSnapshot, error) {
	s, e := f.jointNormalController.DiskUsage(ctx, r)
	s.Bytes[0] = min(f.client.object, 2<<20)
	if f.fault == "over" {
		s.Bytes[0] = f.client.object
	}
	return s, e
}
func (f *capacityFixture) NodeReadSnapshot(ctx context.Context, r string) (cachegroup.NodeReadSnapshot, error) {
	s, e := f.jointNormalController.NodeReadSnapshot(ctx, r)
	n := uint64(f.client.reads)
	s.Misses = (n + 1) / 2
	if f.fault == "never" && n > 144 {
		s.Misses = 72
	}
	s.Hits = n - s.Misses
	s.GetRequests = s.Misses
	s.GetBytes = s.Misses * (32 << 10)
	return s, e
}
func TestCapacityCycleRejectsFalsePass(t *testing.T) {
	for fault, key := range map[string]string{"limit": "capacity", "over": "bounded", "never": "refetched"} {
		t.Run(fault, func(t *testing.T) {
			tc, _ := Lookup("cache.joint_remote_capacity_cycle")
			l, _ := check.New(tc.Spec)
			c := jointSuccessContext(t, tc.ID, l)
			c.CacheControl.(*capacityFixture).fault = fault
			if e := tc.Run(t.Context(), c); e == nil || !strings.Contains(e.Error(), key) {
				t.Fatalf("expected failure of %s, got %v", key, e)
			}
		})
	}
}
