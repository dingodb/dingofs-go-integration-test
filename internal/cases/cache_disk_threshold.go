package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"fmt"
)

func CacheNodeFreeSpaceThreshold10Pct(ctx context.Context, c *CaseContext) error {
	return cacheDiskThreshold(ctx, c, .10, "90.00")
}

func CacheNodeFreeSpaceThreshold5Pct(ctx context.Context, c *CaseContext) error {
	return cacheDiskThreshold(ctx, c, .05, "90.00")
}

func cacheDiskThreshold(ctx context.Context, c *CaseContext, threshold float64, marker string) error {
	if err := cacheSingle(ctx, c); err != nil {
		return err
	}
	return observeDiskThreshold(ctx, c, threshold, marker)
}
func observeDiskThreshold(ctx context.Context, c *CaseContext, threshold float64, marker string) error {
	disks, ok := c.CacheControl.(cachegroup.DiskController)
	if !ok {
		return fmt.Errorf("cache disk observation controller required")
	}
	var fixture *cachegroup.DiskFixtureEvidence
	for _, resource := range disks.Evidence().Resources {
		if resource.Role == "member1" {
			fixture = resource.DiskFixture
			break
		}
	}
	validFixture := fixture != nil && fixture.SizeBytes == 500<<20 && fixture.Device != 0 && fixture.FreeRatio >= 0 && fixture.FreeRatio < threshold
	if err := c.Checks.Bool("fixture-below-threshold", true, validFixture); err != nil {
		return err
	}
	value, err := disks.CacheVar(ctx, "member1", "dingofs_disk_cache_0_cache_full")
	if err != nil {
		return &InconclusiveError{Reason: "cache status metric dingofs_disk_cache_0_cache_full unavailable: " + err.Error()}
	}
	if err = c.Checks.Bool("disk-0-full", true, value == "1"); err != nil {
		return err
	}
	stopMarker := "stop(cache=Y"
	if threshold == .05 {
		stopMarker = "stop(cache=Y,stage=Y)"
	}
	found, err := disks.CacheLogContains(ctx, "member1", stopMarker)
	if err != nil {
		return err
	}
	if err = c.Checks.Bool("high-usage-stop", true, found); err != nil {
		return err
	}
	found, err = disks.CacheLogContains(ctx, "member1", marker)
	if err != nil {
		return err
	}
	return c.Checks.Bool("threshold-marker", true, found)
}
