package posix

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// CreateMaskedEntries runs only in a dedicated, single-request-at-a-time
// helper. The normal creation paths chmod their results, hiding umask bugs.
func (r *Root) CreateMaskedEntries() error {
	for _, item := range []struct {
		name string
		mask int
	}{
		{"public", 0022}, {"private", 0077},
	} {
		if err := r.createMaskedPair(item.name, item.mask); err != nil {
			return err
		}
	}
	return nil
}

func (r *Root) createMaskedPair(name string, mask int) error {
	path := "mask/" + name
	parent, leaf, err := r.boundPath(path, true)
	if err != nil {
		return err
	}
	defer parent.Close()
	previous := syscall.Umask(mask)
	defer syscall.Umask(previous)
	if err = parent.Mkdir(leaf+"-dir", 0777); err != nil {
		return err
	}
	dir, err := parent.OpenFile(leaf+"-dir", os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
	if err != nil {
		r.unsafeMutation = true
		return err
	}
	info, err := dir.Stat()
	err = errors.Join(err, dir.Close())
	now, e := parent.Lstat(leaf + "-dir")
	if err != nil || e != nil || !os.SameFile(info, now) {
		r.unsafeMutation = true
		return fmt.Errorf("masked directory identity %s: %w", path, errors.Join(err, e, errors.New("unverified directory")))
	}
	r.ownedDirs[path+"-dir"] = info
	file, err := parent.OpenFile(leaf, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0666)
	if err != nil {
		return err
	}
	info, err = file.Stat()
	now, e = parent.Lstat(leaf)
	if err != nil || e != nil || !info.Mode().IsRegular() || !os.SameFile(info, now) {
		r.unsafeMutation = true
		return errors.Join(fmt.Errorf("masked file identity %s", path), err, e, file.Close())
	}
	r.owned[path] = info
	_, err = FullWrite(file, []byte(name))
	return errors.Join(err, file.Close())
}

// CreateGroupEntries is restricted to the helper's private mask directory.
// Do not chmod children: the kernel and filesystem determine their initial bits.
func (r *Root) CreateGroupEntries(setgid bool) error {
	if r.readOnly {
		return fmt.Errorf("read-only creation probe")
	}
	if setgid {
		if err := r.chmodOwned("mask", os.ModeSetgid|0755); err != nil {
			return err
		}
	}
	if err := r.createMaskedPair("public", 0002); err != nil {
		return err
	}
	return r.createMaskedPair("private", 0027)
}
