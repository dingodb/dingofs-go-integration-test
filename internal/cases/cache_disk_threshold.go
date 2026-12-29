package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"fmt"
	"time"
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
	full, err := stableDiskFull(ctx, disks, time.Second)
	if err != nil {
		return &InconclusiveError{Reason: "cache status metric dingofs_disk_cache_0_cache_full unavailable: " + err.Error()}
	}
	if err = c.Checks.Bool("disk-0-full", true, full); err != nil {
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

// Membership can be online before the disk monitor publishes its first
// statfs sample. Allow three startup ticks, then require the full flag to
// survive another tick. A falling edge is a failure, not a new warmup.
func stableDiskFull(ctx context.Context, disks cachegroup.DiskController, tick time.Duration) (bool, error) {
	const key = "dingofs_disk_cache_0_cache_full"
	seenFull := false
	for i := 0; i < 4 || seenFull; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return false, ctx.Err()
			case <-time.After(tick):
			}
		}
		value, err := disks.CacheVar(ctx, "member1", key)
		if err != nil {
			return false, err
		}
		if value != "0" && value != "1" {
			return false, fmt.Errorf("invalid full flag %q", value)
		}
		if seenFull {
			return value == "1", nil
		}
		seenFull = value == "1"
	}
	return false, nil
}
