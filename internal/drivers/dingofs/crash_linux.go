package dingofs

import (
	"context"
	"dingofs-test/internal/environment"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

// CrashWriter never unmounts or sends TERM before the explicit fault. Stop
// handles the dead client's mount only after the caller has closed helpers.
func (d *Driver) CrashWriter(ctx context.Context, r environment.Resource) error {
	if r.Host != "" {
		return fmt.Errorf("remote client crash recovery unsupported")
	}
	p, err := d.lookup(r)
	if err != nil {
		return err
	}
	if r.Role != "client1" || p.resource.Role != "client1" || r.Path != p.resource.Path || r.CacheDir != p.resource.CacheDir || r.Executable != p.resource.Executable ||
		p.group.Mode != "managed" || p.group.WorkRoot == "" || !filepath.IsAbs(p.group.WorkRoot) || filepath.Dir(filepath.Dir(r.Path)) != p.expectedMountRoot() || filepath.Base(r.Path) != "mount" {
		return fmt.Errorf("writer fault scope not proven")
	}
	id, mounted, err := mountIdentity(r.Path)
	if err != nil || !mounted || r.MountID == 0 || id.MountID != r.MountID || id.FSType != "fuse.dingofs" || id.Source != "DingoFS:"+p.group.Filesystem || id.Root != "/" || id.Source != r.Identity.Source || id.Device != r.Identity.Device {
		return fmt.Errorf("writer fault mount identity not proven: %v", err)
	}
	return killOwnedProcess(ctx, p, r)
}

func killOwnedProcess(ctx context.Context, p *process, r environment.Resource) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.PID < 2 || !sameProcess(p.resource, r) {
		return fmt.Errorf("writer fault tracked identity mismatch")
	}
	// Linux assigns these syscall numbers on both supported architectures.
	// There is deliberately no PID-based fallback on older kernels.
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return fmt.Errorf("pidfd fault unsupported on %s", runtime.GOARCH)
	}
	fd, _, errno := syscall.Syscall(434 /* pidfd_open */, uintptr(r.PID), 0, 0)
	if errno != 0 {
		return fmt.Errorf("pidfd_open: %w", errno)
	}
	defer syscall.Close(int(fd))
	actual, err := processIdentity(r.PID)
	if err != nil || !sameProcess(r, actual) {
		return fmt.Errorf("writer fault process identity changed: %v", err)
	}
	select {
	case <-p.done:
		return fmt.Errorf("writer exited before requested fault")
	default:
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	_, _, errno = syscall.Syscall6(424 /* pidfd_send_signal */, fd, uintptr(syscall.SIGKILL), 0, 0, 0, 0)
	if errno != 0 {
		return fmt.Errorf("pidfd SIGKILL: %w", errno)
	}
	bounded, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	select {
	case <-p.done:
		// A CLI supervisor reports its own exit status. The pidfd signal above
		// targets the verified component and must be followed by its disappearance.
		if p.cmd.Process.Pid != r.PID {
			if _, err := os.Stat(fmt.Sprintf("/proc/%d", r.PID)); !os.IsNotExist(err) {
				return fmt.Errorf("writer SIGKILL exit not confirmed")
			}
			return nil
		}
		if p.cmd.ProcessState == nil || p.cmd.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
			return fmt.Errorf("writer exit was not SIGKILL")
		}
		return nil
	case <-bounded.Done():
		return fmt.Errorf("writer SIGKILL exit not confirmed: %w", bounded.Err())
	}
}

func (p *process) expectedMountRoot() string {
	if p.mountRoot != "" {
		return p.mountRoot
	}
	return p.group.WorkRoot
}
