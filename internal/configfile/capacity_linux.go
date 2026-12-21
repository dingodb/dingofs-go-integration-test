package configfile

import (
	"fmt"
	"math"
	"strconv"
	"syscall"
)

// A cache size is normally an upper bound. For explicitly provisioned disks,
// check that the requested size fits without consuming the free-space reserve.
func CheckCapacity(path string, flags map[string]string) error {
	if flags["cache_store"] == "none" || flags["cache_size_mb"] == "" {
		return nil
	}
	size, err := strconv.ParseUint(flags["cache_size_mb"], 10, 43)
	if err != nil {
		return fmt.Errorf("invalid cache_size_mb")
	}
	reserve := 0.0
	if value := flags["free_space_ratio"]; value != "" {
		reserve, err = strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(reserve) || reserve < 0 || reserve >= 1 {
			return fmt.Errorf("invalid free_space_ratio")
		}
	}
	var fs syscall.Statfs_t
	if err := syscall.Statfs(path, &fs); err != nil {
		return err
	}
	available := (float64(fs.Bavail) - float64(fs.Blocks)*reserve) * float64(fs.Bsize)
	if float64(size<<20) > available {
		return fmt.Errorf("insufficient cache space at %s after free_space_ratio reserve", path)
	}
	return nil
}
