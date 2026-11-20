package posix

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
)

// DigestFirstOpen deliberately does not stat the target before reading it.
// Parent components are pinned and the leaf is opened read-only, no-follow and
// nonblocking. Reads are bounded; type validation occurs after content/EOF so
// getattr cannot repair stale data or a stale length before observation.
func (r *Root) DigestFirstOpen(name string) (string, int64, error) {
	parent, leaf, err := r.boundPath(name, false)
	if err != nil {
		return "", 0, err
	}
	defer parent.Close()
	f, err := parent.OpenFile(leaf, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return "", 0, err
	}
	return digestFirstOpenHandle(f)
}

type firstOpenFile interface {
	io.Reader
	Stat() (os.FileInfo, error)
	Close() error
}

func digestFirstOpenHandle(f firstOpenFile) (digest string, n int64, err error) {
	defer func() { err = errors.Join(err, f.Close()) }()
	hash := sha256.New()
	n, err = io.Copy(hash, io.LimitReader(f, maxBoundaryFile+1))
	if err != nil {
		return "", n, err
	}
	info, err := f.Stat()
	if err != nil {
		return "", n, err
	}
	if !info.Mode().IsRegular() {
		return "", n, fmt.Errorf("first-open target is not regular")
	}
	if n > maxBoundaryFile {
		return "", n, fmt.Errorf("first-open file exceeds read limit")
	}
	return hex.EncodeToString(hash.Sum(nil)), n, nil
}
