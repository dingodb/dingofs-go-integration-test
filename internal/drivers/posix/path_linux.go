package posix

import (
	"fmt"
	"os"
	"strings"
	"syscall"
)

func SafeRelativePath(path string) bool {
	for _, part := range strings.Split(path, "/") {
		if !SafeName(part) {
			return false
		}
	}
	return true
}

// openParent pins every parent component with O_NOFOLLOW. Never resolve a
// checked path again through the original string after obtaining this handle.
func (r *Root) openParent(path string, mutation bool) (*os.File, string, error) {
	if !SafeRelativePath(path) {
		return nil, "", fmt.Errorf("unsafe relative path %q", path)
	}
	if mutation && (r.readOnly || r.unsafeMutation) {
		return nil, "", fmt.Errorf("mutations forbidden on this root")
	}
	parts := strings.Split(path, "/")
	parent, err := r.root.OpenFile(".", os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, "", err
	}
	prefix := ""
	for _, part := range parts[:len(parts)-1] {
		fd, e := syscall.Openat(int(parent.Fd()), part, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		if e != nil {
			parent.Close()
			return nil, "", e
		}
		next := os.NewFile(uintptr(fd), part)
		parent.Close()
		parent = next
		if prefix != "" {
			prefix += "/"
		}
		prefix += part
		if mutation {
			old, ok := r.ownedDirs[prefix]
			now, e := parent.Stat()
			if !ok || e != nil || !now.IsDir() || !os.SameFile(old, now) {
				parent.Close()
				return nil, "", fmt.Errorf("unowned or replaced parent %s", prefix)
			}
		}
	}
	return parent, parts[len(parts)-1], nil
}

// os.Root provides no-follow leaf operations and file identities. Rebind it
// to the pinned fd, not to an input-derived pathname. Linux procfs resolves
// this descriptor directly while it is held open.
func (r *Root) boundPath(path string, mutation bool) (*os.Root, string, error) {
	parent, leaf, err := r.openParent(path, mutation)
	if err != nil {
		return nil, "", err
	}
	defer parent.Close()
	root, err := os.OpenRoot(fmt.Sprintf("/proc/self/fd/%d", parent.Fd()))
	return root, leaf, err
}
