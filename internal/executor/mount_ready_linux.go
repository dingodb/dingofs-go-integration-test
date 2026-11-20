package executor

import (
	"context"
	"dingofs-test/internal/drivers/posix"
	"syscall"
	"time"
)

// Run only inside the supervised helper: FUSE metadata calls may block in kernel.
// The supervisor can terminate this process when its handshake budget expires.
func probeInitialMount(ctx context.Context, spec StartSpec, initial bool, probe probeFunc) (Identity, error) {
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
