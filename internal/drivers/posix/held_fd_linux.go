package posix

import (
	"fmt"
	"io"
	"os"
	"syscall"
)

const maxHeldIO = 64 << 10

// HeldFile is a session-scoped file description pinned to the inode opened by
// OpenHeld. Namespace changes do not retarget it.
type HeldFile struct {
	flags    int
	file     *os.File
	identity os.FileInfo
	writable bool
	closed   bool
}

// OpenHeld safely opens a regular file below the owned instance root without
// truncating it. Writable opens are restricted to files owned by this Root.
func (r *Root) OpenHeld(name string, writable bool) (*HeldFile, error) {
	parent, leaf, err := r.boundPath(name, writable)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	before, err := parent.Lstat(leaf)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, fmt.Errorf("held target is not a regular file: %s", name)
	}
	if owned, ok := r.owned[name]; ok {
		if !os.SameFile(owned, before) {
			return nil, fmt.Errorf("owned file replaced: %s", name)
		}
	} else if writable || !r.readOnly {
		return nil, fmt.Errorf("held open requires owned file: %s", name)
	}
	flags := os.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	if writable {
		flags = os.O_RDWR | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	}
	f, err := parent.OpenFile(leaf, flags, 0)
	if err != nil {
		return nil, err
	}
	after, err := f.Stat()
	if err != nil || !after.Mode().IsRegular() || !os.SameFile(before, after) {
		_ = f.Close()
		return nil, fmt.Errorf("held target identity changed: %s: %v", name, err)
	}
	return &HeldFile{flags: flags, file: f, identity: after, writable: writable}, nil
}

func (h *HeldFile) active() error {
	if h == nil || h.closed || h.file == nil {
		return fmt.Errorf("held file is closed")
	}
	return nil
}

func (h *HeldFile) ReadAt(offset int64, size int) ([]byte, error) {
	if err := h.active(); err != nil {
		return nil, err
	}
	if offset < 0 || size < 0 || size > maxHeldIO {
		return nil, fmt.Errorf("invalid held read bounds")
	}
	if size == 0 {
		return []byte{}, nil
	}
	b := make([]byte, size)
	n, err := h.file.ReadAt(b, offset)
	if err == io.EOF && n > 0 {
		err = nil
	}
	return b[:n], err
}

func (h *HeldFile) WriteAt(offset int64, data []byte) (int, error) {
	if err := h.active(); err != nil {
		return 0, err
	}
	if !h.writable {
		return 0, fmt.Errorf("held file is read-only")
	}
	if offset < 0 || len(data) == 0 || len(data) > maxHeldIO {
		return 0, fmt.Errorf("invalid held write bounds")
	}
	return h.file.WriteAt(data, offset)
}

func (h *HeldFile) Stat() (os.FileInfo, error) {
	if err := h.active(); err != nil {
		return nil, err
	}
	info, err := h.file.Stat()
	if err != nil {
		return nil, err
	}
	if !os.SameFile(h.identity, info) {
		return nil, fmt.Errorf("held file identity changed")
	}
	return info, nil
}

func (h *HeldFile) Close() error {
	if err := h.active(); err != nil {
		return err
	}
	h.closed = true
	err := h.file.Close()
	h.file = nil
	return err
}

// OpenEvidence returns the descriptor and flags used for this live handle.
func (h *HeldFile) OpenEvidence() (int, int) {
	if h.active() != nil {
		return -1, -1
	}
	return int(h.file.Fd()), h.flags
}
