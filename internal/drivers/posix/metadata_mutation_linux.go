package posix

import (
	"fmt"
	"os"
	"syscall"
)

// Chmod changes only permission bits on an unchanged owned regular file or
// directory. Symlinks and special mode bits are rejected.
func (r *Root) Chmod(name string, mode os.FileMode) error {
	if r.readOnly || !SafeRelativePath(name) || mode&^os.FileMode(0777) != 0 {
		return fmt.Errorf("invalid chmod")
	}
	return r.chmodOwned(name, mode)
}

// Only the dedicated creation probe may request setgid on its owned directory.
func (r *Root) chmodOwned(name string, mode os.FileMode) error {
	parent, leaf, err := r.boundPath(name, true)
	if err != nil {
		return err
	}
	defer parent.Close()
	now, err := parent.Lstat(leaf)
	if err != nil || now.Mode()&os.ModeSymlink != 0 || (!now.Mode().IsRegular() && !now.IsDir()) {
		return fmt.Errorf("chmod target is not an owned file or directory: %s: %v", name, err)
	}
	if mode&os.ModeSetgid != 0 && !now.IsDir() {
		return fmt.Errorf("setgid requires an owned directory")
	}
	expected, ok := r.owned[name]
	if now.IsDir() {
		expected, ok = r.ownedDirs[name]
	}
	if !ok || !os.SameFile(expected, now) {
		return fmt.Errorf("refusing to chmod unowned or replaced path %s", name)
	}
	f, err := parent.OpenFile(leaf, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(expected, opened) {
		return fmt.Errorf("chmod target identity changed: %s: %v", name, err)
	}
	if err = f.Chmod(mode); err != nil {
		return err
	}
	after, err := f.Stat()
	if err != nil || !os.SameFile(expected, after) || after.Mode().Perm() != mode.Perm() {
		return fmt.Errorf("chmod verification failed: %s: %v", name, err)
	}
	return nil
}
