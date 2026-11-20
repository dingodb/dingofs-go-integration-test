package runner

import (
	"dingofs-test/internal/report"
	"fmt"
	"os"
	"syscall"
)

func ownedCacheIdentity(path string) (report.CacheIdentity, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return report.CacheIdentity{}, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || info.Mode().Perm() != 0700 || stat.Uid != uint32(os.Geteuid()) {
		return report.CacheIdentity{}, fmt.Errorf("writer cache ownership not proven")
	}
	return report.CacheIdentity{Device: uint64(stat.Dev), Inode: stat.Ino}, nil
}
