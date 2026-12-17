package executor

import (
	"context"
	"fmt"
	"syscall"
	"time"

	"dingofs-test/internal/drivers/posix"
)

// Run only inside the supervised helper: FUSE metadata calls may block in kernel.
// The supervisor can terminate this process when its handshake budget expires.
func probeInitialMount(ctx context.Context, spec StartSpec, initial bool, probe probeFunc) (Identity, error) {
	if initial && spec.ProbeOnly && spec.RequireWritable {
		id, err := probe(spec.Mount, spec.OutputDir)
		if err != nil || id.FSType != "fuse.dingofs" {
			return id, err
		}
		// Check the mount as seen by the writer, including read-only bind
		// mounts. Do not create a file just to test permissions.
		var fs syscall.Statfs_t
		if err := syscall.Statfs(spec.Mount, &fs); err != nil {
			return Identity{}, fmt.Errorf("statfs %s: %w", spec.Mount, err)
		}
		const stReadonly = 1 // Linux ST_RDONLY
		if fs.Flags&stReadonly != 0 {
			return Identity{}, fmt.Errorf("writer mount %s: %w", spec.Mount, syscall.EROFS)
		}
		return id, nil
	}
	if !initial || !spec.WaitForMountRoot {
		return probe(spec.Mount, spec.OutputDir)
	}
	timeout := spec.RequestTimeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	bounded, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	for {
		if err := bounded.Err(); err != nil {
			return Identity{}, err
		}
		id, err := probe(spec.Mount, spec.OutputDir)
		if posix.Errno(err) != int(syscall.ENOENT) {
			return id, err
		}
		select {
		case <-bounded.Done():
			return Identity{}, bounded.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}
