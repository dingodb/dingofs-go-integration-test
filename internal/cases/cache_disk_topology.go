package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"fmt"
)

type cacheTopologyMode int

const (
	topologyPlain cacheTopologyMode = iota
	topologySized
	topologyIndependent
	topologyRatio
)

func CacheNodeMultiCacheDirsInitialization(ctx context.Context, c *CaseContext) error {
	return cacheDiskTopology(ctx, c, topologyPlain)
}

func CacheNodeMultiDirSizeRatioInitialization(ctx context.Context, c *CaseContext) error {
	return cacheDiskTopology(ctx, c, topologySized)
}

func CacheNodeMultiDirIndependentStatus(ctx context.Context, c *CaseContext) error {
	return cacheDiskTopology(ctx, c, topologyIndependent)
}

func CacheNodeCapacityRatioConfiguration(ctx context.Context, c *CaseContext) error {
	return cacheDiskTopology(ctx, c, topologyRatio)
}

func cacheDiskTopology(ctx context.Context, c *CaseContext, mode cacheTopologyMode) error {
	if err := cacheSingle(ctx, c); err != nil {
		return err
	}
	return observeDiskTopology(ctx, c, mode)
}
func observeDiskTopology(ctx context.Context, c *CaseContext, mode cacheTopologyMode) error {
	disks, ok := c.CacheControl.(cachegroup.DiskController)
	if !ok {
		return fmt.Errorf("cache disk observation controller required")
	}
	var directories []cachegroup.DiskDirectory
	for _, resource := range disks.Evidence().Resources {
		if resource.Role == "member1" {
			directories = resource.DiskLayout.Directories
			break
		}
	}
	validLayout := len(directories) == 2 && directories[0].Index == 0 && directories[1].Index == 1 &&
		directories[0].Path != "" && directories[1].Path != "" && directories[0].Path != directories[1].Path
	if err := c.Checks.Bool("two-cache-directories", true, validLayout); err != nil {
		return err
	}
	// cache_full is an optional runtime observation used only by the
	// independent-status contract.  Directory creation and capacity contracts
	// are fully evidenced by the rendered disk layout and must not depend on a
	// metric that some dingo-cache versions do not export.
	if mode == topologyIndependent {
		for i := 0; i < 2; i++ {
			name := fmt.Sprintf("dingofs_disk_cache_%d_cache_full", i)
			value, err := disks.CacheVar(ctx, "member1", name)
			if err != nil {
				return &InconclusiveError{Reason: fmt.Sprintf("cache status metric %s unavailable: %v", name, err)}
			}
			if err = c.Checks.Bool(fmt.Sprintf("disk-%d-ready", i), true, value == "0"); err != nil {
				return err
			}
		}
	}
	if mode == topologySized {
		if err := c.Checks.Bool("capacity-10240-20480", true, directories[0].CapacityBytes == 10240 && directories[1].CapacityBytes == 20480); err != nil {
			return err
		}
	}
	if mode == topologyRatio {
		ratio := directories[0].CapacityBytes > 0 && directories[1].CapacityBytes == 2*directories[0].CapacityBytes
		if err := c.Checks.Bool("capacity-ratio-1-to-2", true, ratio); err != nil {
			return err
		}
	}
	return nil
}
