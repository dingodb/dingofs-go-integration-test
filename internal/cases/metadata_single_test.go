package cases

import (
	"context"
	"errors"
	"os"
	"strings"
	"syscall"
	"testing"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type singleLocal struct {
	*boundaryFixture
	root *posix.Root
}

func singleContext(t *testing.T, l *check.Ledger) *CaseContext {
	c := publicationContext(t, l)
	for role, v := range c.Clients {
		p := v.(*publicationFixture)
		x := &singleLocal{boundaryFixture: &boundaryFixture{p0Fixture: &p0Fixture{treeLocal: p.treeLocal}}, root: p.root}
		c.Clients[role] = x
	}
	c.Client, c.Reader = c.Clients["client1"], c.Clients["client2"]
	return c
}

func (f *singleLocal) WriteFile(_ context.Context, name string, b []byte) (executor.OpResult, error) {
	file, e := f.root.OpenFile(name, true)
	if e != nil {
		return executor.OpResult{}, e
	}
	n, e := file.Write(b)
	return executor.OpResult{Bytes: int64(n)}, errors.Join(e, file.Close())
}
func (f *singleLocal) Mkdir(_ context.Context, name string) (executor.OpResult, error) {
	return executor.OpResult{}, f.root.Mkdir(name)
}
func (f *singleLocal) Rmdir(_ context.Context, name string) (executor.OpResult, error) {
	return executor.OpResult{}, f.root.Rmdir(name)
}
func (f *singleLocal) Chmod(_ context.Context, name string, mode os.FileMode) (executor.OpResult, error) {
	if f.fault == "ignore-mode" {
		return executor.OpResult{}, nil
	}
	return executor.OpResult{}, f.root.Chmod(name, mode)
}
func (f *singleLocal) Link(_ context.Context, a, b string) (executor.OpResult, error) {
	return executor.OpResult{}, f.root.Link(a, b)
}
func (f *singleLocal) Symlink(_ context.Context, a, b string) (executor.OpResult, error) {
	return executor.OpResult{}, f.root.Symlink(a, b)
}
func (f *singleLocal) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	m, op, e := f.localMetadata.Stat(ctx, name)
	if f.fault == "old-directory" && name == "reuse/marker" {
		m.Inode++
	}
	if f.fault == "nlink" && name == "alias" {
		m.Nlink = 1
	}
	if f.fault == "bad-dir" && name == "left" {
		m.Mode = 0600
	}
	return m, op, e
}
func (f *singleLocal) StatFollow(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	if f.fault == "old-target" && name == "right/ref" {
		name = "left/item"
	}
	return f.boundaryFixture.StatFollow(ctx, name)
}
func (f *singleLocal) ReadDirAt(ctx context.Context, name string) ([]string, executor.OpResult, error) {
	names, op, e := f.treeLocal.ReadDirAt(ctx, name)
	if f.fault == "partial-list" && name == "absent" {
		names = []string{"leak"}
	}
	return names, op, e
}
func (f *singleLocal) Remove(_ context.Context, name string) (executor.OpResult, error) {
	return executor.OpResult{}, f.root.Remove(name)
}
func (f *singleLocal) Truncate(_ context.Context, name string, size int64) (executor.OpResult, error) {
	if f.fault == "tail" && size > 0 {
		size--
	}
	return executor.OpResult{}, f.root.Truncate(name, size)
}
func (f *singleLocal) MetadataProbe(_ context.Context, op, name, target string, ino uint64) (executor.OpResult, error) {
	e := f.root.MetadataProbe(op, name, target, ino)
	if f.fault == op {
		e = syscall.EIO
	}
	if f.fault == "side-effect" && op == "md_truncate_negative" {
		if err := f.root.Truncate("dir/item", 0); err != nil {
			return executor.OpResult{}, err
		}
	}
	return executor.OpResult{Errno: posix.Errno(e)}, eIfNoErrno(e)
}

func TestSingleMetadataOracles(t *testing.T) {
	for _, x := range []struct{ id, role, fault, key string }{
		{"fs.metadata_single", "client1", "bad-dir", "mkdir"},
		{"fs.metadata_single", "client1", "nlink", "hardlink"},
		{"fs.metadata_single", "client1", "old-target", "symlink"},
		{"fs.metadata_single", "client1", "ignore-mode", "chmod"},
		{"fs.metadata_single", "client1", "md_times", "times"},
		{"fs.metadata_single", "client1", "tail", "truncate"},
		{"fs.metadata_errno", "client1", "md_stat_child", "stat/errno"},
		{"fs.metadata_errno", "client1", "partial-list", "list-missing/state"},
		{"fs.metadata_errno", "client1", "md_unlink_missing", "missing/errno"},
		{"fs.metadata_errno", "client1", "md_unlink_repeat", "repeat/errno"},
		{"fs.metadata_errno", "client1", "md_truncate_dir", "directory/errno"},
		{"fs.metadata_errno", "client1", "side-effect", "negative/state"},
		{"meta.directory_reuse_visibility", "client3", "old-directory", "cold"},
		{"meta.directory_reuse_visibility", "client2", "old-directory", "hot"},
	} {
		t.Run(x.role+"-"+x.fault, func(t *testing.T) {
			tc, _ := Lookup(x.id)
			l, _ := check.New(tc.Spec)
			c := singleContext(t, l)
			c.Clients[x.role].(*singleLocal).fault = x.fault
			err := tc.Run(t.Context(), c)
			if err == nil || !strings.Contains(err.Error(), x.key) || l.Finish().Status != report.Fail {
				t.Fatalf("want %s: %v", x.key, err)
			}
		})
	}
}
