package cases

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type boundaryFixture struct {
	*p0Fixture
	opens int
}

func boundaryContext(t *testing.T, l *check.Ledger) *CaseContext {
	c := metadataP0Context(t, l)
	for _, id := range []string{"client1", "client2"} {
		f := &boundaryFixture{p0Fixture: c.Clients[id].(*p0Fixture)}
		c.Clients[id] = f
		if id == "client1" {
			c.Client = f
		} else {
			c.Reader = f
		}
	}
	return c
}
func (f *boundaryFixture) NameLimit(context.Context) (int64, executor.OpResult, error) {
	return 255, executor.OpResult{}, nil
}
func (f *boundaryFixture) WriteFile(ctx context.Context, path string, b []byte) (executor.OpResult, error) {
	op, e := f.localClient.WriteFile(ctx, path, b)
	if f.fault == "wrong-length" && len(path) > 255 {
		op.Errno = int(syscall.EINVAL)
	}
	return op, eIfNoErrno(e)
}
func (f *boundaryFixture) RenameReplace(ctx context.Context, a, b string) (executor.OpResult, error) {
	if e := f.syncRace(ctx); e != nil {
		return executor.OpResult{}, e
	}
	return f.localMetadata.RenameReplace(ctx, a, b)
}
func (f *boundaryFixture) private() bool {
	d, e := os.Stat(filepath.Join(f.dir, "gate"))
	return f.uid == 102 && e == nil && d.Mode().Perm() == 0700
}
func (f *boundaryFixture) ReadDirAt(ctx context.Context, path string) ([]string, executor.OpResult, error) {
	if path == "gate" && f.private() {
		return nil, executor.OpResult{Errno: int(syscall.EACCES)}, nil
	}
	return f.treeLocal.ReadDirAt(ctx, path)
}
func (f *boundaryFixture) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	if path == "gate/item" && f.private() && f.fault != "leak" {
		return nil, executor.OpResult{Errno: int(syscall.EACCES)}, nil
	}
	if strings.HasPrefix(path, "current-") && f.uid == 102 {
		f.opens++
		if f.opens > 8 && f.opens <= 16 {
			if e := f.syncRace(ctx); e != nil {
				return nil, executor.OpResult{}, e
			}
			if f.fault == "torn" && f.opens == 11 {
				return make([]byte, 4096), executor.OpResult{Bytes: 4096}, nil
			}
		}
	}
	return f.p0Fixture.ReadFile(ctx, path)
}
func (f *boundaryFixture) Symlink(_ context.Context, target, name string) (executor.OpResult, error) {
	e := os.Symlink(target, filepath.Join(f.dir, name))
	return executor.OpResult{Errno: posix.Errno(e)}, eIfNoErrno(e)
}
func (f *boundaryFixture) UnlinkSymlink(ctx context.Context, name string) (executor.OpResult, error) {
	return f.localClient.Remove(ctx, name)
}
func (f *boundaryFixture) Readlink(_ context.Context, name string) (string, executor.OpResult, error) {
	text, e := os.Readlink(filepath.Join(f.dir, name))
	return text, executor.OpResult{Errno: posix.Errno(e)}, eIfNoErrno(e)
}
func (f *boundaryFixture) Lstat(_ context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	info, e := os.Lstat(filepath.Join(f.dir, name))
	if e != nil {
		return executor.FileMetadata{}, executor.OpResult{Errno: posix.Errno(e)}, eIfNoErrno(e)
	}
	return executor.FileMetadata{Inode: info.Sys().(*syscall.Stat_t).Ino, IsSymlink: info.Mode()&os.ModeSymlink != 0}, executor.OpResult{}, nil
}

func (f *boundaryFixture) StatFollow(_ context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	info, e := os.Stat(filepath.Join(f.dir, name))
	if e != nil {
		code := posix.Errno(e)
		if f.fault == "loop" && name == "first" {
			code = int(syscall.ENOENT)
		}
		return executor.FileMetadata{}, executor.OpResult{Errno: code}, eIfNoErrno(e)
	}
	return executor.FileMetadata{Inode: info.Sys().(*syscall.Stat_t).Ino}, executor.OpResult{}, nil
}

func TestBoundaryOracles(t *testing.T) {
	for _, x := range []struct{ id, role, fault, key string }{
		{"fs.name_byte_boundary", "client1", "wrong-length", "errno"},
		{"fs.symlink_failure_lifecycle", "client1", "loop", "forward"},
		{"metadata.directory_access_cycle", "client2", "leak", "open"},
		{"meta.replace_open_snapshot", "client2", "torn", "atomic"},
	} {
		t.Run(x.fault, func(t *testing.T) {
			tc, _ := Lookup(x.id)
			l, _ := check.New(tc.Spec)
			c := boundaryContext(t, l)
			c.Clients[x.role].(*boundaryFixture).fault = x.fault
			e := tc.Run(t.Context(), c)
			if e == nil || !strings.Contains(e.Error(), x.key) || l.Finish().Status != report.Fail {
				t.Fatalf("expected %s: %v", x.key, e)
			}
		})
	}
}
