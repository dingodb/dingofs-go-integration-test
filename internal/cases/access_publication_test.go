package cases

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type accessFixture struct {
	*p0Fixture
	mapped            bool
	groupMask, setgid bool
}

func accessContext(t *testing.T, l *check.Ledger) *CaseContext {
	c := metadataP0Context(t, l)
	for _, role := range []string{"client1", "client2"} {
		f := &accessFixture{p0Fixture: c.Clients[role].(*p0Fixture)}
		c.Clients[role] = f
		if role == "client1" {
			c.Client = f
		} else {
			c.Reader = f
		}
	}
	return c
}
func (f *accessFixture) CreateMaskedEntries(ctx context.Context) (executor.OpResult, error) {
	for _, name := range []string{"public", "private"} {
		mode := os.FileMode(0644)
		if name == "private" {
			mode = 0600
		}
		if f.groupMask {
			mode |= 0040
			if name == "public" {
				mode |= 0020
			}
		}
		p := filepath.Join(f.dir, "mask", name)
		if e := os.WriteFile(p, []byte(name), 0600); e != nil {
			return executor.OpResult{}, e
		}
		if e := os.Chmod(p, mode); e != nil {
			return executor.OpResult{}, e
		}
		if e := os.Mkdir(p+"-dir", 0700); e != nil {
			return executor.OpResult{}, e
		}
		if e := os.Chmod(p+"-dir", mode|mode>>2&0111); e != nil {
			return executor.OpResult{}, e
		}
	}
	return executor.OpResult{}, nil
}
func (f *accessFixture) Link(_ context.Context, a, b string) (executor.OpResult, error) {
	return executor.OpResult{}, os.Link(filepath.Join(f.dir, a), filepath.Join(f.dir, b))
}
func (f *accessFixture) ProcessIdentity() executor.ProcessIdentity {
	id := f.p0Fixture.ProcessIdentity()
	id.User = "owner"
	id.PrimaryGroup = "test"
	if !f.mapped && f.uid == 102 {
		id.User = "observer"
		id.PrimaryGroup = "observer"
	}
	return id
}
func (f *accessFixture) MetadataProbe(ctx context.Context, op, p, target string, ino uint64) (executor.OpResult, error) {
	m, _, e := f.Stat(ctx, p)
	if op != "permission_open" || m.Inode != ino || target != "" {
		return executor.OpResult{Errno: int(syscall.EINVAL)}, e
	}
	if m.Mode == 0400 && f.fault != "open-bypass" {
		return executor.OpResult{Errno: int(syscall.EACCES)}, e
	}
	return executor.OpResult{}, e
}
func (f *accessFixture) Stat(ctx context.Context, p string) (executor.FileMetadata, executor.OpResult, error) {
	m, op, e := f.treeLocal.Stat(ctx, p)
	m.UID, m.GID = 101, 101
	m.SetGID = f.setgid && m.IsDir
	if f.fault == "lost-setgid" && p == "mask/private-dir" {
		m.SetGID = false
	}
	if f.fault == "file-setgid" && p == "mask/public" {
		m.SetGID = true
	}
	if f.fault == "group-write" && p == "mask/public" {
		m.Mode &^= 0020
	}
	if f.mapped && f.fault != "raw-id" {
		m.UID = uint32(f.uid)
		m.GID = uint32(f.uid)
	}
	if f.fault == "group" && p == "mask/public" {
		m.GID++
	}
	if f.fault == "mask" && p == "mask/private-dir" {
		m.Mode = 0755
	}
	if f.fault == "alias" && p == "target" && m.Mode == 0400 {
		m.Mode = 0644
	}
	return m, op, e
}
func (f *accessFixture) ReadFile(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	m, _, _ := f.Stat(ctx, p)
	if !f.mapped && f.uid == 102 && m.Mode&0004 == 0 && f.fault != "bypass" {
		return nil, executor.OpResult{Errno: int(syscall.EACCES)}, nil
	}
	return f.treeLocal.ReadFile(ctx, p)
}
func (f *accessFixture) ReadDirAt(ctx context.Context, p string) ([]string, executor.OpResult, error) {
	if !f.mapped && f.uid == 102 && p == "mask/private-dir" && f.fault != "list" {
		return nil, executor.OpResult{Errno: int(syscall.EACCES)}, nil
	}
	return f.treeLocal.ReadDirAt(ctx, p)
}
func maskContext(t *testing.T, l *check.Ledger, id string) *CaseContext {
	c := accessContext(t, l)
	for _, cl := range c.Clients {
		if f, ok := cl.(*accessFixture); ok {
			f.groupMask = id == "metadata.group_mask" || id == "metadata.setgid_directory"
			f.setgid = id == "metadata.setgid_directory"
		}
	}
	return c
}
func TestAccessPublication(t *testing.T) {
	for id, faults := range map[string][]string{"group_mask": {"", "group-write", "group", "list", "bypass"}, "setgid_directory": {"", "group-write", "lost-setgid", "file-setgid", "group", "list", "bypass"}, "creation_mask": {"", "mask", "group", "list", "bypass"}, "alias_permission": {"", "alias", "bypass"}, "replace_permission": {"", "bypass", "alias"}} {
		for _, fault := range faults {
			t.Run(id+"/"+fault, func(t *testing.T) {
				tc, ok := Lookup("metadata." + id)
				if !ok {
					t.Fatal(id)
				}
				l, _ := check.New(tc.Spec)
				c := maskContext(t, l, "metadata."+id)
				c.Reader.(*accessFixture).fault = fault
				e := tc.Run(t.Context(), c)
				status := l.Finish().Status
				if fault == "" && (e != nil || status != report.Pass) || fault != "" && (e == nil || status != report.Fail) {
					t.Fatalf("fault=%s status=%s error=%v", fault, status, e)
				}
			})
		}
	}
}

func TestAccessPublicationMapped(t *testing.T) {
	for _, id := range []string{"group_mask", "setgid_directory", "creation_mask", "alias_permission", "replace_permission"} {
		for _, fault := range []string{"", "raw-id", "open-bypass"} {
			if (id == "group_mask" || id == "setgid_directory" || id == "creation_mask") && fault == "open-bypass" {
				continue
			}
			t.Run(id+"/"+fault, func(t *testing.T) {
				tc, _ := Lookup("metadata." + id)
				l, _ := check.New(tc.Spec)
				c := maskContext(t, l, "metadata."+id)
				c.Client.(*accessFixture).mapped = true
				c.Reader.(*accessFixture).mapped = true
				c.Reader.(*accessFixture).fault = fault
				err := tc.Run(t.Context(), c)
				if (err == nil) != (fault == "") || (l.Finish().Status == report.Pass) != (fault == "") {
					t.Fatalf("fault=%s: %v", fault, err)
				}
			})
		}
	}
}
