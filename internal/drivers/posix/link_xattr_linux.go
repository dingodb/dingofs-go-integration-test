package posix

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"syscall"
)

const maxXattrValue = 64 << 10

func procFDPath(file *os.File, leaf string) string {
	base := fmt.Sprintf("/proc/self/fd/%d", file.Fd())
	if leaf == "" {
		return base
	}
	return base + "/" + leaf
}

func (r *Root) Lstat(name string) (os.FileInfo, error) {
	parent, leaf, err := r.openParent(name, false)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	return os.Lstat(procFDPath(parent, leaf))
}

// StatFollow returns metadata for the target of a safe relative symlink. The
// parent directory remains pinned while the lookup is performed.
func (r *Root) StatFollow(name string) (os.FileInfo, error) {
	parent, leaf, err := r.boundPath(name, false)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	return parent.Stat(leaf)
}

func (r *Root) Link(oldName, newName string) error {
	if r.readOnly || r.unsafeMutation || oldName == newName {
		return fmt.Errorf("invalid hardlink")
	}
	old, ok := r.owned[oldName]
	if !ok || !old.Mode().IsRegular() {
		return fmt.Errorf("hardlink source is not an owned regular file")
	}
	source, sourceLeaf, err := r.openParent(oldName, true)
	if err != nil {
		return err
	}
	defer source.Close()
	current, err := os.Lstat(procFDPath(source, sourceLeaf))
	if err != nil {
		return fmt.Errorf("hardlink source lookup: %w", err)
	}
	if !os.SameFile(old, current) || !current.Mode().IsRegular() {
		return fmt.Errorf("hardlink source identity changed")
	}
	destination, destinationLeaf, err := r.openParent(newName, true)
	if err != nil {
		return err
	}
	defer destination.Close()
	if _, err = os.Lstat(procFDPath(destination, destinationLeaf)); !os.IsNotExist(err) {
		if err != nil {
			return fmt.Errorf("hardlink destination lookup: %w", err)
		}
		return fmt.Errorf("hardlink destination exists")
	}
	if err = os.Link(procFDPath(source, sourceLeaf), procFDPath(destination, destinationLeaf)); err != nil {
		return err
	}
	linked, err := os.Lstat(procFDPath(destination, destinationLeaf))
	if err != nil || !os.SameFile(old, linked) || !linked.Mode().IsRegular() {
		r.unsafeMutation = true
		return fmt.Errorf("hardlink result identity cannot be proven: %v", err)
	}
	r.owned[newName] = linked
	return nil
}

func validSymlinkTarget(target string) bool {
	return target != "" && !strings.HasPrefix(target, "/") && SafeRelativePath(target)
}

func (r *Root) Symlink(target, linkName string) error {
	if r.readOnly || r.unsafeMutation || !validSymlinkTarget(target) {
		return fmt.Errorf("invalid symlink target")
	}
	parent, leaf, err := r.openParent(linkName, true)
	if err != nil {
		return err
	}
	defer parent.Close()
	if _, err = os.Lstat(procFDPath(parent, leaf)); !os.IsNotExist(err) {
		return fmt.Errorf("symlink destination exists: %v", err)
	}
	if err = os.Symlink(target, procFDPath(parent, leaf)); err != nil {
		return err
	}
	info, err := os.Lstat(procFDPath(parent, leaf))
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		r.unsafeMutation = true
		return fmt.Errorf("symlink result identity cannot be proven: %v", err)
	}
	r.ownedLinks[linkName] = info
	return nil
}

func (r *Root) Readlink(name string) (string, error) {
	parent, leaf, err := r.openParent(name, false)
	if err != nil {
		return "", err
	}
	defer parent.Close()
	info, err := os.Lstat(procFDPath(parent, leaf))
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		return "", fmt.Errorf("not a symlink: %v", err)
	}
	target, err := os.Readlink(procFDPath(parent, leaf))
	if err != nil || len(target) > 4096 || !validSymlinkTarget(target) {
		return "", fmt.Errorf("unsafe symlink target: %v", err)
	}
	return target, nil
}

func (r *Root) removeOwnedLink(name string) error {
	old, ok := r.ownedLinks[name]
	if !ok {
		return fmt.Errorf("unowned symlink %s", name)
	}
	parent, leaf, err := r.openParent(name, true)
	if err != nil {
		return err
	}
	defer parent.Close()
	current, err := os.Lstat(procFDPath(parent, leaf))
	if err != nil || current.Mode()&os.ModeSymlink == 0 || !os.SameFile(old, current) {
		return fmt.Errorf("owned symlink replaced: %s: %v", name, err)
	}
	if err = os.Remove(procFDPath(parent, leaf)); err != nil {
		return err
	}
	delete(r.ownedLinks, name)
	return nil
}

func validXattrKey(key string) bool {
	return strings.HasPrefix(key, "user.") && len(key) > len("user.") && len(key) <= 255 && !strings.ContainsRune(key, 0)
}

func (r *Root) openXattrTarget(name string, mutation bool) (*os.File, os.FileInfo, error) {
	parent, leaf, err := r.openParent(name, mutation)
	if err != nil {
		return nil, nil, err
	}
	defer parent.Close()
	before, err := os.Lstat(procFDPath(parent, leaf))
	if err != nil || before.Mode()&os.ModeSymlink != 0 || (!before.Mode().IsRegular() && !before.IsDir()) {
		return nil, nil, fmt.Errorf("invalid xattr target: %v", err)
	}
	if mutation {
		owned, ok := r.owned[name]
		if before.IsDir() {
			owned, ok = r.ownedDirs[name]
		}
		if !ok || !os.SameFile(owned, before) {
			return nil, nil, fmt.Errorf("xattr mutation requires owned target")
		}
	}
	flags := os.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	if before.IsDir() {
		flags |= syscall.O_DIRECTORY
	}
	fd, err := syscall.Openat(int(parent.Fd()), leaf, flags|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, nil, err
	}
	file := os.NewFile(uintptr(fd), leaf)
	after, err := file.Stat()
	if err != nil || !os.SameFile(before, after) {
		file.Close()
		return nil, nil, fmt.Errorf("xattr target identity changed: %v", err)
	}
	return file, after, nil
}

func (r *Root) SetXattr(name, key string, value []byte, flags int) error {
	if !validXattrKey(key) || len(value) > maxXattrValue || flags < 0 || flags > 3 {
		return fmt.Errorf("invalid xattr mutation")
	}
	file, _, err := r.openXattrTarget(name, true)
	if err != nil {
		return err
	}
	defer file.Close()
	return syscall.Setxattr(procFDPath(file, ""), key, value, flags)
}

func (r *Root) GetXattr(name, key string) ([]byte, error) {
	if !validXattrKey(key) {
		return nil, fmt.Errorf("invalid xattr key")
	}
	file, _, err := r.openXattrTarget(name, false)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	size, err := syscall.Getxattr(procFDPath(file, ""), key, nil)
	if err != nil {
		return nil, err
	}
	if size < 0 || size > maxXattrValue {
		return nil, fmt.Errorf("xattr value exceeds limit")
	}
	value := make([]byte, size)
	n, err := syscall.Getxattr(procFDPath(file, ""), key, value)
	if err != nil {
		return nil, err
	}
	return value[:n], nil
}

func (r *Root) ListXattr(name string) ([]string, error) {
	file, _, err := r.openXattrTarget(name, false)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	size, err := syscall.Listxattr(procFDPath(file, ""), nil)
	if err != nil {
		return nil, err
	}
	if size < 0 || size > maxXattrValue {
		return nil, fmt.Errorf("xattr list exceeds limit")
	}
	raw := make([]byte, size)
	n, err := syscall.Listxattr(procFDPath(file, ""), raw)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, item := range strings.Split(string(raw[:n]), "\x00") {
		if item == "" {
			continue
		}
		if !validXattrKey(item) {
			return nil, fmt.Errorf("unexpected xattr namespace")
		}
		names = append(names, item)
	}
	sort.Strings(names)
	return names, nil
}

func (r *Root) RemoveXattr(name, key string) error {
	if !validXattrKey(key) {
		return fmt.Errorf("invalid xattr key")
	}
	file, _, err := r.openXattrTarget(name, true)
	if err != nil {
		return err
	}
	defer file.Close()
	return syscall.Removexattr(procFDPath(file, ""), key)
}

// UnlinkSymlink removes only the unchanged link created by this actor.
func (r *Root) UnlinkSymlink(name string) error { return r.removeOwnedLink(name) }
