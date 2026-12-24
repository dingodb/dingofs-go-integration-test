package posix

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"syscall"
)

const maxBoundaryFile = 65<<20 + 64<<10

func (r *Root) openBoundaryFile(name string, write bool) (*os.File, error) {
	return r.openPublicationFile(name, write, false)
}

func (r *Root) openPublicationFile(name string, write, appendMode bool) (*os.File, error) {
	parent, leaf, err := r.boundPath(name, write)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	old, owned := r.owned[name]
	if write && !owned {
		return nil, fmt.Errorf("unowned file %s", name)
	}
	if !write && !owned && !r.readOnly {
		return nil, fmt.Errorf("unowned file %s", name)
	}
	before, err := parent.Lstat(leaf)
	if err != nil || !before.Mode().IsRegular() || owned && !os.SameFile(old, before) {
		return nil, fmt.Errorf("file identity changed: %s: %v", name, err)
	}
	flags := os.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	if write {
		flags = os.O_RDWR | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	}
	if appendMode {
		flags |= os.O_APPEND
	}
	f, err := parent.OpenFile(leaf, flags, 0)
	if err != nil {
		return nil, err
	}
	after, err := f.Stat()
	if err != nil || !after.Mode().IsRegular() || !os.SameFile(before, after) {
		f.Close()
		return nil, fmt.Errorf("file identity changed during open: %s: %v", name, err)
	}
	return f, nil
}

func (r *Root) PwriteSync(name string, offset int64, data []byte) error {
	if offset < 0 || offset > maxBoundaryFile || len(data) == 0 || len(data) > 4096 || offset+int64(len(data)) > maxBoundaryFile {
		return fmt.Errorf("invalid positioned write")
	}
	f, err := r.openBoundaryFile(name, true)
	if err != nil {
		return err
	}
	defer f.Close()
	for n := 0; n < len(data); {
		written, e := f.WriteAt(data[n:], offset+int64(n))
		if written > 0 {
			n += written
		}
		if e != nil {
			return e
		}
		if written == 0 {
			return io.ErrShortWrite
		}
	}
	return f.Sync()
}

// PwriteSharedSync permits a second client to update a regular file inside the
// isolated instance. It does not grant ownership to the shared client.
func (r *Root) PwriteSharedSync(name string, offset int64, data []byte) error {
	if !r.readOnly {
		return fmt.Errorf("shared write requires shared root")
	}
	if offset < 0 || offset > maxBoundaryFile || len(data) == 0 || len(data) > 4096 || offset+int64(len(data)) > maxBoundaryFile {
		return fmt.Errorf("invalid positioned write")
	}
	f, err := r.openSharedWrite(name)
	if err != nil {
		return err
	}
	defer f.Close()
	for n := 0; n < len(data); {
		written, e := f.WriteAt(data[n:], offset+int64(n))
		if written > 0 {
			n += written
		}
		if e != nil {
			return e
		}
		if written == 0 {
			return io.ErrShortWrite
		}
	}
	return f.Sync()
}

func (r *Root) TruncateSync(name string, size int64) error {
	if size < 0 || size > maxBoundaryFile {
		return fmt.Errorf("invalid truncate size")
	}
	f, err := r.openBoundaryFile(name, true)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = f.Truncate(size); err != nil {
		return err
	}
	return f.Sync()
}

func (r *Root) DigestFile(name string) (string, int64, error) {
	f, err := r.openBoundaryFile(name, false)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, maxBoundaryFile+1))
	if err != nil {
		return "", n, err
	}
	if n > maxBoundaryFile {
		return "", n, fmt.Errorf("file exceeds digest limit")
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func (r *Root) ReadAt(name string, offset int64, size int) ([]byte, error) {
	if offset < 0 || offset > maxBoundaryFile || size < 0 || size > 4096 {
		return nil, fmt.Errorf("invalid positioned read")
	}
	f, err := r.openBoundaryFile(name, false)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b := make([]byte, size)
	n, err := f.ReadAt(b, offset)
	if err != nil && err != io.EOF {
		return nil, err
	}
	return b[:n], nil
}

func (r *Root) openSharedWrite(name string) (*os.File, error) {
	parent, leaf, err := r.boundPath(name, false)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	before, err := parent.Lstat(leaf)
	if err != nil || !before.Mode().IsRegular() {
		return nil, fmt.Errorf("shared file is not regular: %s: %v", name, err)
	}
	f, err := parent.OpenFile(leaf, os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}

	after, err := f.Stat()
	if err != nil || !after.Mode().IsRegular() || !os.SameFile(before, after) {
		f.Close()
		return nil, fmt.Errorf("shared file identity changed: %s: %v", name, err)
	}
	return f, nil
}

// PwriteBlockOnce preserves the single syscall's byte count, including short
// writes. Do not use os.File.WriteAt here: it retries until the buffer is full.
func (r *Root) PwriteBlockOnce(name string, offset int64, data []byte) (int64, error) {
	const block = 4096
	if (name != "range-1" && name != "range-2") || len(data) != block || offset < 0 || offset >= 8*block || offset%block != 0 {
		return 0, fmt.Errorf("invalid history block")
	}
	var f *os.File
	var err error
	if r.readOnly {
		f, err = r.openSharedWrite(name)
	} else {
		f, err = r.openBoundaryFile(name, true)
	}
	if err != nil {
		return 0, err
	}
	st, err := f.Stat()
	if err != nil || st.Size() != 8*block || !st.Mode().IsRegular() {
		f.Close()
		return 0, fmt.Errorf("expected a 32 KiB history file: %v", err)
	}
	n, err := syscall.Pwrite(int(f.Fd()), data, offset)
	closeErr := f.Close()
	if err != nil {
		return int64(n), err
	}
	return int64(n), closeErr
}
