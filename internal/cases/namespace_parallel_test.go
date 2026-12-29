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

type parallelFixture struct {
	*p0Fixture
	id          string
	readsByName map[string]int
	first       bool
	order       chan struct{}
}

func parallelContext(t *testing.T, l *check.Ledger, id string) *CaseContext {
	c := metadataP0Context(t, l)
	for _, role := range []string{"client1", "client2", "client3"} {
		f := &parallelFixture{p0Fixture: c.Clients[role].(*p0Fixture), id: id, readsByName: map[string]int{}}
		c.Clients[role] = f
		if role == "client1" {
			c.Client = f
		}
		if role == "client2" {
			c.Reader = f
		}
	}
	return c
}

func (f *parallelFixture) Mkdir(ctx context.Context, p string) (executor.OpResult, error) {
	if strings.HasPrefix(p, "claim-") {
		if e := f.syncRace(ctx); e != nil {
			return executor.OpResult{}, e
		}
		if f.order != nil {
			if f.first {
				defer func() { f.order <- struct{}{} }()
			} else {
				<-f.order
			}
		}
		if f.fault == "denied" {
			return executor.OpResult{Errno: int(syscall.EACCES)}, nil
		}
	}
	return f.treeLocal.Mkdir(ctx, p)
}

func (f *parallelFixture) WriteFile(ctx context.Context, p string, b []byte) (executor.OpResult, error) {
	if strings.HasPrefix(p, "claim-") || f.id == "meta.parallel_create_unlink" && strings.HasPrefix(p, "right-") {
		if e := f.syncRace(ctx); e != nil {
			return executor.OpResult{}, e
		}
		if f.order != nil {
			if f.first {
				defer func() { f.order <- struct{}{} }()
			} else {
				<-f.order
			}
		}
		if f.fault == "denied" {
			return executor.OpResult{Errno: int(syscall.EACCES)}, nil
		}
		if f.fault == "drop" {
			return executor.OpResult{Bytes: int64(len(b))}, nil
		}
	}
	h, e := os.OpenFile(filepath.Join(f.dir, p), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return executor.OpResult{Errno: posix.Errno(e)}, eIfNoErrno(e)
	}
	n, e := h.Write(b)
	closeErr := h.Close()
	if e == nil {
		e = closeErr
	}
	return executor.OpResult{Bytes: int64(n)}, e
}

func (f *parallelFixture) Remove(ctx context.Context, p string) (executor.OpResult, error) {
	if e := f.syncRace(ctx); e != nil {
		return executor.OpResult{}, e
	}
	return f.localClient.Remove(ctx, p)
}
func (f *parallelFixture) Rename(ctx context.Context, p, q string) (executor.OpResult, error) {
	if e := f.syncRace(ctx); e != nil {
		return executor.OpResult{}, e
	}
	if f.fault == "drop" {
		return executor.OpResult{}, nil
	}
	return f.localMetadata.Rename(ctx, p, q)
}
func (f *parallelFixture) RenameReplace(ctx context.Context, p, q string) (executor.OpResult, error) {
	return f.Rename(ctx, p, q)
}
func (f *parallelFixture) ReadFile(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	f.readsByName[p]++
	if f.uid == 102 && strings.HasPrefix(p, "into/") && f.readsByName[p] == 2 {
		if e := f.syncRace(ctx); e != nil {
			return nil, executor.OpResult{}, e
		}
		if f.fault == "missing" {
			return nil, executor.OpResult{Errno: int(syscall.ENOENT)}, nil
		}
	}
	return f.treeLocal.ReadFile(ctx, p)
}
func (f *parallelFixture) Stat(ctx context.Context, p string) (executor.FileMetadata, executor.OpResult, error) {
	m, r, e := f.p0Fixture.Stat(ctx, p)
	if f.fault == "wrong-inode" && r.Errno == 0 {
		m.Inode++
	}
	return m, r, e
}

func TestParallelNamespaceFailures(t *testing.T) {
	for _, s := range []struct{ id, role, fault, key string }{
		{"warm_exclusive_create", "client2", "denied", "results"},
		{"mkdir_race", "client1", "denied", "results"},
		{"file_directory_race", "client3", "wrong-inode", "cold"},
		{"parallel_create_unlink", "client2", "drop", "results"},
		{"parallel_rename", "client2", "drop", "results"},
		{"cross_parent_replace_read", "client2", "missing", "results"},
		{"cross_parent_reuse", "client3", "wrong-inode", "cold"},
	} {
		t.Run(s.id, func(t *testing.T) {
			id := "meta." + s.id
			tc, _ := Lookup(id)
			l, _ := check.New(tc.Spec)
			c := parallelContext(t, l, id)
			c.Clients[s.role].(*parallelFixture).fault = s.fault
			e := tc.Run(t.Context(), c)
			if e == nil || !strings.Contains(e.Error(), "check "+s.key+" failed") || l.Finish().Status != report.Fail {
				t.Fatalf("expected %s failure: %v", s.key, e)
			}
		})
	}
}

func TestFileDirectoryBothWinners(t *testing.T) {
	for _, role := range []string{"client1", "client2"} {
		t.Run(role, func(t *testing.T) {
			const id = "meta.file_directory_race"
			tc, _ := Lookup(id)
			l, _ := check.New(tc.Spec)
			c := parallelContext(t, l, id)
			order := make(chan struct{})
			for _, actor := range []string{"client1", "client2"} {
				f := c.Clients[actor].(*parallelFixture)
				f.order = order
				f.first = actor == role
			}
			if e := tc.Run(t.Context(), c); e != nil || l.Finish().Status != report.Pass {
				t.Fatalf("winner %s: %v", role, e)
			}
			entries, e := os.ReadDir(c.Client.(*parallelFixture).dir)
			if e != nil || len(entries) != 8 {
				t.Fatalf("entries %d: %v", len(entries), e)
			}
			for _, entry := range entries {
				if entry.IsDir() != (role == "client2") {
					t.Fatalf("wrong winner at %s", entry.Name())
				}
			}
		})
	}
}
