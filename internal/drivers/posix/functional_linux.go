package posix

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

func (h *HeldFile) Sync() error {
	if err := h.active(); err != nil {
		return err
	}
	if !h.writable {
		return fmt.Errorf("sync requires writable held file")
	}
	return h.file.Sync()
}

// OffsetProbe is collected in one helper process with two independently
// opened descriptions of the same file. The case owns all verdicts.
type OffsetProbe struct {
	WriteErrno, WriteCount, ZeroRead, ZeroWrite int
	Seek, AfterZero, AfterPread, ReadOnlyOffset int64
	Pread, Sequential, ReadOnly                 []byte
	EOF                                         int
	TruncatedSize                               int64
	SameInode                                   bool
}

func (r *Root) ProbeOffsets() (out OffsetProbe, err error) {
	ro, err := r.OpenHeld("offsets", false)
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, ro.Close()) }()
	rw, err := r.OpenHeld("offsets", true)
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, rw.Close()) }()
	rd, _ := ro.OpenEvidence()
	fd, _ := rw.OpenEvidence()
	out.WriteCount, err = syscall.Write(rd, []byte("!"))
	if err != nil {
		var errno syscall.Errno
		if !errors.As(err, &errno) {
			return out, err
		}
		out.WriteErrno = int(errno)
	}
	if out.Seek, err = syscall.Seek(fd, 2, 0); err != nil {
		return out, err
	}
	if out.ZeroRead, err = syscall.Read(fd, nil); err != nil {
		return out, err
	}
	if out.ZeroWrite, err = syscall.Write(fd, nil); err != nil {
		return out, err
	}
	if out.AfterZero, err = syscall.Seek(fd, 0, 1); err != nil {
		return out, err
	}
	buf := make([]byte, 16)
	n, err := syscall.Pread(fd, buf[:2], 4)
	if err != nil {
		return out, err
	}
	out.Pread = append([]byte(nil), buf[:n]...)
	if out.AfterPread, err = syscall.Seek(fd, 0, 1); err != nil {
		return out, err
	}
	n, err = syscall.Read(fd, buf)
	if err != nil {
		return out, err
	}
	out.Sequential = append([]byte(nil), buf[:n]...)
	if out.EOF, err = syscall.Read(fd, buf); err != nil {
		return out, err
	}
	if out.ReadOnlyOffset, err = syscall.Seek(rd, 0, 1); err != nil {
		return out, err
	}
	n, err = syscall.Read(rd, buf)
	if err != nil {
		return out, err
	}
	out.ReadOnly = buf[:n]
	// Reopen the verified owned descriptor, never re-resolve a mutable path
	// with O_TRUNC. The read-only descriptor must see the same inode shrink.
	f, err := os.OpenFile(fmt.Sprintf("/proc/self/fd/%d", fd), os.O_RDWR|os.O_TRUNC, 0)
	if err != nil {
		return out, err
	}
	info, e := f.Stat()
	if err = errors.Join(e, f.Close()); err != nil {
		return out, err
	}
	after, err := ro.Stat()
	if err != nil {
		return out, err
	}
	out.TruncatedSize = after.Size()
	out.SameInode = os.SameFile(info, after) && info.Size() == 0
	return out, nil
}

// PublicationChange binds the peer's two fixed-name operations to the
// identities captured by the owner before publication. No arbitrary paths.
type PublicationChange struct {
	Tree, Parent, Removed, Added uint64
}

const (
	peerOld = "staged/files/item-0002.bin"
	peerNew = "staged/files/item-0003.bin"
)

func matchesPublication(info os.FileInfo, ino uint64, dir bool) bool {
	if info == nil || ino == 0 || info.IsDir() != dir || (!dir && !info.Mode().IsRegular()) {
		return false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && st.Ino == ino && (dir || st.Nlink == 1)
}

func (r *Root) ChangePublication(x PublicationChange, data []byte) (added uint64, err error) {
	if !r.readOnly || r.ownInstance || x.Added != 0 || len(data) != 123 {
		return 0, fmt.Errorf("invalid peer publication")
	}
	// Pin the entire chain and verify both directory identities before use.
	tree, err := r.root.OpenFile("staged", os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return 0, err
	}
	defer tree.Close()
	st, err := tree.Stat()
	if err != nil || !matchesPublication(st, x.Tree, true) {
		return 0, fmt.Errorf("staged root changed: %v", err)
	}
	fd, err := syscall.Openat(int(tree.Fd()), "files", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return 0, err
	}
	dir := os.NewFile(uintptr(fd), "files")
	defer dir.Close()
	st, err = dir.Stat()
	if err != nil || !matchesPublication(st, x.Parent, true) {
		return 0, fmt.Errorf("staged parent changed: %v", err)
	}
	parent, err := os.OpenRoot(fmt.Sprintf("/proc/self/fd/%d", fd))
	if err != nil {
		return 0, err
	}
	defer parent.Close()
	old, err := parent.Lstat("item-0002.bin")
	if err != nil || !matchesPublication(old, x.Removed, false) {
		return 0, fmt.Errorf("staged leaf changed: %v", err)
	}
	f, err := parent.OpenFile("item-0003.bin", os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0644)
	if err != nil {
		return 0, err
	}
	_, writeErr := FullWrite(f, data)
	info, statErr := f.Stat()
	if err = errors.Join(writeErr, statErr, f.Sync(), f.Close()); err != nil {
		return 0, err
	}
	added = info.Sys().(*syscall.Stat_t).Ino
	if !matchesPublication(info, added, false) {
		return 0, fmt.Errorf("invalid created leaf")
	}
	old, err = parent.Lstat("item-0002.bin")
	if err != nil || !matchesPublication(old, x.Removed, false) {
		return 0, fmt.Errorf("replaced peer deletion target: %v", err)
	}
	return added, syscall.Unlinkat(fd, "item-0002.bin")
}

// Only transfer the new leaf to the original owner when the deletion and
// creation both match the peer's receipt. Rename still verifies the full tree.
func (r *Root) AcceptPublication(x PublicationChange) error {
	if !r.ownInstance || r.owned[peerNew] != nil ||
		!matchesPublication(r.ownedDirs["staged"], x.Tree, true) ||
		!matchesPublication(r.ownedDirs["staged/files"], x.Parent, true) ||
		!matchesPublication(r.owned[peerOld], x.Removed, false) {
		return fmt.Errorf("publication ownership mismatch")
	}
	parent, leaf, err := r.boundPath(peerNew, true)
	if err != nil {
		return err
	}
	defer parent.Close()
	if _, err = parent.Lstat("item-0002.bin"); !os.IsNotExist(err) {
		return fmt.Errorf("peer removal unconfirmed: %v", err)
	}
	info, err := parent.Lstat(leaf)
	if err != nil || !matchesPublication(info, x.Added, false) {
		return fmt.Errorf("peer creation unconfirmed: %v", err)
	}
	delete(r.owned, peerOld)
	r.owned[peerNew] = info
	return nil
}
