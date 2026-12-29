package cases

import (
	"context"
	"testing"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
)

func expiredFixture(size uint64) cachepath.CacheClearEvidence {
	return cachepath.CacheClearEvidence{Port: 11506, BeforeBytes: size, RestoredExpireS: 259200, RestoredIntervalMS: 1000, OriginalExpireS: 259200, OriginalIntervalMS: 1000, ExpireS: 1, IntervalMS: 10, FlagsRestored: true}
}
func (f *jointNormalController) ExpireCache(context.Context) (cachepath.CacheClearEvidence, error) {
	f.client.expired = true
	return expiredFixture(f.client.write), nil
}
func expiryContext(t *testing.T, l *check.Ledger) *CaseContext {
	c := hotContext(t, l)
	c.ClearEvidence = &cachepath.CacheClearEvidence{}
	c.ClearLocalCache = func(context.Context) (cachepath.CacheClearEvidence, error) {
		f := c.Client.(*hotFixture)
		f.fault = "expired"
		return expiredFixture(f.fill), nil
	}
	return c
}

func TestCacheExpiryRejectsFalsePass(t *testing.T) {
	for _, fault := range []string{"empty-before", "remaining", "temporary", "restore", "restore-value", "no-refill", "no-hit"} {
		t.Run(fault, func(t *testing.T) {
			tc, _ := Lookup("cache.local_expire_refill")
			l, _ := check.New(tc.Spec)
			c := expiryContext(t, l)
			f := c.Client.(*hotFixture)
			clear := c.ClearLocalCache
			c.ClearLocalCache = func(ctx context.Context) (cachepath.CacheClearEvidence, error) {
				e, err := clear(ctx)
				switch fault {
				case "empty-before":
					e.BeforeBytes = 0
				case "remaining":
					e.AfterBytes = 1
				case "temporary":
					e.ExpireS = 99
				case "restore":
					e.FlagsRestored = false
				case "restore-value":
					e.RestoredIntervalMS++
				case "no-refill":
					f.fault = ""
				case "no-hit":
					f.fault = "last-miss"
				}
				return e, err
			}
			if err := tc.Run(t.Context(), c); err == nil {
				t.Fatal("invalid expiry accepted")
			}
			want := 2
			if fault == "no-refill" {
				want = 3
			}
			if fault == "no-hit" {
				want = 4
			}
			if f.reads != want {
				t.Fatalf("read count=%d want %d", f.reads, want)
			}
		})
	}
}

type badFillMember struct {
	*jointNormalController
	fault string
}

func (b badFillMember) NodeReadSnapshot(ctx context.Context, role string) (cachegroup.NodeReadSnapshot, error) {
	s, err := b.jointNormalController.NodeReadSnapshot(ctx, role)
	switch b.fault {
	case "first-get":
		if b.client.reads == 1 {
			s.GetRequests++
		}
	case "no-refetch":
		if b.client.expired {
			s.GetRequests = 0
			s.GetBytes = 0
		}
	case "final-miss":
		if b.client.reads == 3 {
			s.Misses++
		}
	}
	return s, err
}

func TestRemoteFillRejectsFalsePass(t *testing.T) {
	for _, tt := range []struct {
		scenario, fault string
		reads           int
	}{
		{"fill_write_read", "first-get", 1}, {"expire_refill", "no-refetch", 2}, {"expire_refill", "final-miss", 3},
	} {
		t.Run(tt.fault, func(t *testing.T) {
			tc, _ := Lookup("cache.joint_remote_" + tt.scenario)
			l, _ := check.New(tc.Spec)
			c := jointSuccessContext(t, tc.ID, l)
			f := badFillMember{c.CacheControl.(*jointNormalController), tt.fault}
			c.CacheControl = f
			if err := tc.Run(t.Context(), c); err == nil || f.client.reads != tt.reads {
				t.Fatalf("err=%v reads=%d", err, f.client.reads)
			}
		})
	}
}

func TestRemoteFillThreshold(t *testing.T) {
	base := cachegroup.DiskUsageSnapshot{SessionID: "s", MemberID: "m", StartToken: "p", Endpoint: "e", GroupName: "g", CapturedAt: time.Now(), Bytes: map[int]uint64{0: 333, 1: 333}}
	for _, extra := range []uint64{0, 1} {
		next := base
		next.CapturedAt = base.CapturedAt.Add(time.Second)
		next.Bytes = map[int]uint64{0: 333 + (5 << 20), 1: 333 + (5 << 20) + extra}
		c := &CaseContext{CacheUsage: &[]cachegroup.DiskUsageSnapshot{}, CacheControl: &sequenceJointUsage{snapshots: []cachegroup.DiskUsageSnapshot{next}}}
		ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond*5)
		err := waitJointUsage(ctx, c, base, cachegroup.RemoteFillThreshold)
		cancel()
		if (err == nil) != (extra > 0) {
			t.Fatalf("extra=%d err=%v", extra, err)
		}
	}
}
