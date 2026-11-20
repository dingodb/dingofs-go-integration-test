package cachegroup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const diskFixtureSize int64 = 500 << 20
const diskFixtureMinFree uint64 = 10 << 20

type DiskFixtureEvidence struct {
	BackingFile, LoopDevice, MountPoint string
	Device                              uint64
	FreeRatio                           float64
	SizeBytes                           int64
	FillBytes                           uint64
}
type diskFixtureOps interface {
	CreateBacking(string, int64) error
	AttachLoop(string) (string, error)
	MakeFilesystem(string) error
	Mount(string, string) error
	Device(string) (uint64, error)
	Statfs(string) (uint64, uint64, error)
	Fill(string, uint64) error
	Exists(string) (bool, error)
	RemoveFiller(string) error
	Unmount(string) error
	Detach(string) error
	Remove(string) error
}

func prepareDiskFixture(root, mountName string, ratio float64, ops diskFixtureOps) (e DiskFixtureEvidence, err error) {
	if root == "/" || !filepath.IsAbs(root) || filepath.Clean(root) != root || !plainName(mountName) || ratio != .05 && ratio != .10 {
		return e, fmt.Errorf("unsafe disk fixture target")
	}
	e = DiskFixtureEvidence{BackingFile: filepath.Join(root, "fixture.img"), MountPoint: filepath.Join(root, mountName), SizeBytes: diskFixtureSize}
	backing, attached, mounted, filled := false, false, false, false
	defer func() {
		if err == nil {
			return
		}
		var cleanup []error
		if filled {
			cleanup = append(cleanup, ops.RemoveFiller(e.MountPoint))
		}
		if mounted {
			cleanup = append(cleanup, ops.Unmount(e.MountPoint))
		}
		if attached {
			cleanup = append(cleanup, ops.Detach(e.LoopDevice))
		}
		if backing {
			cleanup = append(cleanup, ops.Remove(e.BackingFile))
		}
		err = errors.Join(append([]error{err}, cleanup...)...)
	}()
	if err = ops.CreateBacking(e.BackingFile, diskFixtureSize); err != nil {
		return e, err
	}
	backing = true
	if e.LoopDevice, err = ops.AttachLoop(e.BackingFile); err != nil {
		return e, err
	}
	if !strings.HasPrefix(e.LoopDevice, "/dev/loop") {
		return e, fmt.Errorf("invalid loop identity")
	}
	attached = true
	if err = ops.MakeFilesystem(e.LoopDevice); err != nil {
		return e, err
	}
	if err = ops.Mount(e.LoopDevice, e.MountPoint); err != nil {
		return e, err
	}
	mounted = true
	if e.Device, err = ops.Device(e.MountPoint); err != nil {
		return e, err
	}
	if e.Device == 0 {
		return e, fmt.Errorf("zero fixture device identity")
	}
	free, total, statErr := ops.Statfs(e.MountPoint)
	if statErr != nil {
		return e, statErr
	}
	target := uint64(float64(total) * ratio)
	if target > 1<<20 {
		target -= 1 << 20
	}
	if target < diskFixtureMinFree {
		target = diskFixtureMinFree
	}
	if free > target {
		e.FillBytes = free - target
		if err = ops.Fill(e.MountPoint, e.FillBytes); err != nil {
			return e, err
		}
		filled = true
	}
	free, total, err = ops.Statfs(e.MountPoint)
	if err != nil {
		return e, err
	}
	if total == 0 {
		return e, fmt.Errorf("zero fixture capacity")
	}
	e.FreeRatio = float64(free) / float64(total)
	if e.FreeRatio >= ratio || free < diskFixtureMinFree {
		return e, fmt.Errorf("fixture free ratio not achieved")
	}
	return e, nil
}

func cleanupDiskFixture(e DiskFixtureEvidence, ops diskFixtureOps) error {
	if !cleanAbsolute(e.BackingFile) || !cleanAbsolute(e.MountPoint) ||
		filepath.Dir(e.BackingFile) != filepath.Dir(e.MountPoint) ||
		filepath.Base(e.BackingFile) != "fixture.img" ||
		!strings.HasPrefix(e.LoopDevice, "/dev/loop") || e.Device == 0 {
		return fmt.Errorf("unsafe disk fixture evidence")
	}
	exists, err := ops.Exists(e.BackingFile)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	device, err := ops.Device(e.MountPoint)
	if err != nil {
		return err
	}
	if device != e.Device {
		return fmt.Errorf("disk fixture mount identity changed")
	}
	var cleanup []error
	cleanup = append(cleanup, ops.RemoveFiller(e.MountPoint))
	cleanup = append(cleanup, ops.Unmount(e.MountPoint))
	cleanup = append(cleanup, ops.Detach(e.LoopDevice))
	cleanup = append(cleanup, ops.Remove(e.BackingFile))
	return errors.Join(cleanup...)
}

type linuxDiskFixtureOps struct{}

func runFixtureCommand(binary string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%s failed: %w: %s", filepath.Base(binary), err, strings.TrimSpace(string(out[:min(len(out), 4096)])))
	}
	if len(out) > 4096 {
		return nil, fmt.Errorf("fixture command output too large")
	}
	return out, nil
}

func runPrivilegedFixtureCommand(binary string, args ...string) ([]byte, error) {
	if !cleanAbsolute(binary) {
		return nil, fmt.Errorf("invalid privileged fixture command")
	}
	return runFixtureCommand("/usr/bin/sudo", append([]string{"-n", binary}, args...)...)
}
func (linuxDiskFixtureOps) CreateBacking(path string, size int64) error {
	if size != diskFixtureSize {
		return fmt.Errorf("invalid backing size")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	err = f.Truncate(size)
	ce := f.Close()
	if err == nil {
		err = ce
	}
	return err
}
func (linuxDiskFixtureOps) AttachLoop(path string) (string, error) {
	out, err := runPrivilegedFixtureCommand("/usr/sbin/losetup", "--find", "--show", path)
	return strings.TrimSpace(string(out)), err
}
func (linuxDiskFixtureOps) MakeFilesystem(loop string) error {
	_, err := runPrivilegedFixtureCommand("/usr/sbin/mkfs.ext4", "-q", "-m", "0", loop)
	return err
}
func (linuxDiskFixtureOps) Mount(loop, path string) error {
	_, err := runPrivilegedFixtureCommand("/usr/bin/mount", "-t", "ext4", "-o", "nodev,nosuid,noexec", loop, path)
	if err == nil {
		_, err = runPrivilegedFixtureCommand("/usr/bin/chown", strconv.Itoa(os.Getuid())+":"+strconv.Itoa(os.Getgid()), path)
	}
	return err
}
func (linuxDiskFixtureOps) Device(path string) (uint64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, fmt.Errorf("unsupported fixture stat")
	}
	return uint64(stat.Dev), nil
}
func (linuxDiskFixtureOps) Statfs(path string) (uint64, uint64, error) {
	var s syscall.Statfs_t
	if err := syscall.Statfs(path, &s); err != nil {
		return 0, 0, err
	}
	return s.Bfree * uint64(s.Bsize), s.Blocks * uint64(s.Bsize), nil
}
func (linuxDiskFixtureOps) Fill(path string, n uint64) error {
	_, err := runFixtureCommand("/usr/bin/fallocate", "-l", strconv.FormatUint(n, 10), filepath.Join(path, "filler"))
	return err
}
func (linuxDiskFixtureOps) Exists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}
func (linuxDiskFixtureOps) RemoveFiller(path string) error {
	err := os.Remove(filepath.Join(path, "filler"))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
func (linuxDiskFixtureOps) Unmount(path string) error {
	_, err := runPrivilegedFixtureCommand("/usr/bin/umount", path)
	return err
}
func (linuxDiskFixtureOps) Detach(loop string) error {
	_, err := runPrivilegedFixtureCommand("/usr/sbin/losetup", "-d", loop)
	return err
}
func (linuxDiskFixtureOps) Remove(path string) error {
	err := os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
