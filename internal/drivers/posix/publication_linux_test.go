package posix

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

type failingPublication struct {
	calls                         []string
	syncErr, closeErr, errorWrite error
}

func (f *failingPublication) Write(b []byte) (int, error) {
	f.calls = append(f.calls, "write")
	return len(b), f.errorWrite
}
func (f *failingPublication) WriteAt(b []byte, _ int64) (int, error) { return f.Write(b) }
func (f *failingPublication) Truncate(int64) error {
	f.calls = append(f.calls, "truncate")
	return f.errorWrite
}
func (f *failingPublication) Stat() (os.FileInfo, error) { return nil, io.ErrUnexpectedEOF }
func (f *failingPublication) Sync() error                { f.calls = append(f.calls, "sync"); return f.syncErr }
func (f *failingPublication) Close() error               { f.calls = append(f.calls, "close"); return f.closeErr }
func TestPublicationPreservesSyncAndCloseErrors(t *testing.T) {
	closeFailure := errors.New("close failed")
	syncFailure := errors.New("sync failed")
	for _, sync := range []bool{false, true} {
		f := &failingPublication{syncErr: syncFailure, closeErr: closeFailure}
		_, err := applyPublication(f, FileMutation{Kind: "pwrite", Data: []byte("x"), Sync: sync})
		if !errors.Is(err, closeFailure) || errors.Is(err, syncFailure) != sync {
			t.Fatalf("lost publication failure: %v", err)
		}
		want := 2
		if sync {
			want = 3
		}
		if len(f.calls) != want || f.calls[0] != "write" || f.calls[len(f.calls)-1] != "close" {
			t.Fatalf("incorrect boundaries %v", f.calls)
		}
	}
	f := &failingPublication{errorWrite: io.ErrShortWrite, closeErr: closeFailure}
	_, err := applyPublication(f, FileMutation{Kind: "pwrite", Data: []byte("x"), Sync: true})
	if !errors.Is(err, io.ErrShortWrite) || !errors.Is(err, closeFailure) || len(f.calls) != 2 {
		t.Fatalf("write failure sync or close lost: %v %v", f.calls, err)
	}
}
func TestPublicationRejectsUnownedSymlinkAndReplacement(t *testing.T) {
	mount := t.TempDir()
	root, err := Open(mount, "run", "publication")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close(false)
	path := filepath.Join(mount, ".dingofs-test/run/publication/payload")
	file, err := root.OpenFile("payload", true)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = file.Write([]byte("safe"))
	_ = file.Close()
	outside := filepath.Join(t.TempDir(), "other")
	_ = os.WriteFile(outside, []byte("outside"), 0600)
	if _, err = root.PublishMutation("../other", FileMutation{Kind: "truncate", Size: 0}); err == nil {
		t.Fatal("unsafe path accepted")
	}
	if _, err = root.PublishMutation("unowned", FileMutation{Kind: "truncate", Size: 0}); err == nil {
		t.Fatal("unowned accepted")
	}
	if err = os.Rename(path, path+"-old"); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(outside, path); err != nil {
		t.Fatal(err)
	}
	if _, err = root.PublishMutation("payload", FileMutation{Kind: "truncate", Size: 0}); err == nil {
		t.Fatal("symlink replacement accepted")
	}
	data, _ := os.ReadFile(outside)
	if string(data) != "outside" {
		t.Fatal("outside file changed")
	}
}

func TestFirstOpenDigestHasNoMetadataProbeBeforeRead(t *testing.T) {
	name := filepath.Join(t.TempDir(), "regular")
	if err := os.WriteFile(name, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	f := &orderedFirstOpenReader{Reader: strings.NewReader("payload"), info: info}
	got, n, err := digestFirstOpenHandle(f)
	sum := sha256.Sum256([]byte("payload"))
	if err != nil || n != 7 || got != hex.EncodeToString(sum[:]) || !f.readBeforeStat || !f.closed {
		t.Fatalf("metadata precedes content %+v %s %d %v", f, got, n, err)
	}
}

type orderedFirstOpenReader struct {
	io.Reader
	readBeforeStat, read, closed bool
	info                         os.FileInfo
}

func (f *orderedFirstOpenReader) Read(b []byte) (int, error) { f.read = true; return f.Reader.Read(b) }
func (f *orderedFirstOpenReader) Stat() (os.FileInfo, error) {
	f.readBeforeStat = f.read
	return f.info, nil
}
func (f *orderedFirstOpenReader) Close() error { f.closed = true; return nil }

func TestBoundaryIOGuardedRewrite(t *testing.T) {
	owner, mount := newLinkXattrRoot(t)
	original := bytes.Repeat([]byte{1}, 4096)
	writeOwnedFile(t, owner, "payload", original)
	peer, err := OpenShared(mount, "run", "link-xattr")
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close(false)
	info, err := owner.Lstat("payload")
	if err != nil {
		t.Fatal(err)
	}
	ino := info.Sys().(*syscall.Stat_t).Ino
	next := bytes.Repeat([]byte{2}, 2048)
	for _, p := range []struct {
		r     *Root
		inode uint64
		b     []byte
	}{{owner, ino, next}, {peer, ino + 1, next}, {peer, ino, next[:2047]}} {
		if _, e := p.r.RewriteSharedSync(p.inode, p.b); e == nil {
			t.Fatal("unexpected rewrite")
		}
	}
	path := filepath.Join(mount, ".dingofs-test", "run", "link-xattr", "payload")
	if err = os.Link(path, path+".other"); err != nil {
		t.Fatal(err)
	}
	if _, err = peer.RewriteSharedSync(ino, next); err == nil {
		t.Fatal("changed linked file")
	}
	b, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(b, original) {
		t.Fatal("original file changed", err)
	}
}

// The first pwrite succeeds partially. Exercise the production retry path
// separately from the single-syscall tests in tests/io_boundaries_linux_test.go.
type partialPublication struct {
	failingPublication
	image    []byte
	retryErr error
}

func (f *partialPublication) WriteAt(b []byte, offset int64) (int, error) {
	f.calls = append(f.calls, "write")
	if len(f.calls) == 1 {
		b = b[:2]
	} else if f.retryErr != nil {
		return 0, f.retryErr
	}
	return copy(f.image[offset:], b), nil
}

func TestPublicationPartialWriteErrors(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		retryErr, syncErr, closeErr error
		n                           int64
		image, calls                string
	}{
		{"retry_and_close", syscall.ENOSPC, nil, syscall.EIO, 2, "abWXefgh", "write write close"},
		{"sync", nil, syscall.EIO, nil, 4, "abWXYZgh", "write write sync close"},
		{"close", nil, nil, syscall.ENOSPC, 4, "abWXYZgh", "write write sync close"},
		{"sync_and_close", nil, syscall.EIO, syscall.ENOSPC, 4, "abWXYZgh", "write write sync close"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &partialPublication{
				failingPublication: failingPublication{syncErr: tc.syncErr, closeErr: tc.closeErr},
				image:              []byte("abcdefgh"), retryErr: tc.retryErr,
			}
			n, err := applyPublication(f, FileMutation{Kind: "pwrite", Offset: 2, Data: []byte("WXYZ"), Sync: true})
			if n != tc.n || string(f.image) != tc.image || strings.Join(f.calls, " ") != tc.calls {
				t.Fatalf("returned=%d image=%q calls=%v", n, f.image, f.calls)
			}
			for _, code := range []error{syscall.EIO, syscall.ENOSPC} {
				want := tc.retryErr == code || tc.syncErr == code || tc.closeErr == code
				if errors.Is(err, code) != want {
					t.Fatalf("error=%v want %v present=%v", err, code, want)
				}
			}
		})
	}
}
