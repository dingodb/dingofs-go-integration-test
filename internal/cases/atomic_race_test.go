package cases

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"dingofs-test/internal/check"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
)

type atomicLocal struct {
	*p0Fixture
	root     *posix.Root
	id, role string
	wait     map[string]bool
}

func atomicContext(t *testing.T, id string, l *check.Ledger) *CaseContext {
	c := metadataP0Context(t, l)
	mount := t.TempDir()
	for _, role := range []string{"client1", "client2", "client3"} {
		var r *posix.Root
		var err error
		if role == "client1" {
			r, err = posix.Open(mount, "test", "case")
		} else {
			r, err = posix.OpenShared(mount, "test", "case")
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := r.Close(role == "client1"); err != nil {
				t.Error(err)
			}
		})
		f := &atomicLocal{p0Fixture: c.Clients[role].(*p0Fixture), root: r, id: id, role: role, wait: map[string]bool{}}
		f.dir = filepath.Join(mount, ".dingofs-test/test/case")
		c.Clients[role] = f
		if role == "client1" {
			c.Client = f
		} else if role == "client2" {
			c.Reader = f
		}
	}
	return c
}

func (p *atomicLocal) MetadataProbe(ctx context.Context, op, path, target string, ino uint64) (executor.OpResult, error) {
	if op == "mc_prepare" {
		p.wait[path] = p.id == "meta.chmod_access_race" && p.role == "client2"
	} else if op != "mc_restore" {
		if e := p.syncRace(ctx); e != nil {
			return executor.OpResult{}, e
		}
	}
	err := p.root.AtomicProbe(p.id, p.role, op, path, ino)
	if p.fault == "mask-missing" && op == "mc_unlink" && errors.Is(err, syscall.ENOENT) {
		err = nil
	}
	return executor.OpResult{Errno: posix.Errno(err)}, eIfNoErrno(err)
}

func (p *atomicLocal) WriteFile(_ context.Context, path string, b []byte) (executor.OpResult, error) {
	f, e := p.root.OpenFile(path, true)
	if e != nil {
		return executor.OpResult{}, e
	}
	n, e := f.Write(b)
	return executor.OpResult{Bytes: int64(n)}, errors.Join(e, f.Close())
}

func (p *atomicLocal) Mkdir(_ context.Context, path string) (executor.OpResult, error) {
	return executor.OpResult{}, p.root.Mkdir(path)
}

func (p *atomicLocal) ReadFile(ctx context.Context, name string) ([]byte, executor.OpResult, error) {
	if p.wait[name] {
		delete(p.wait, name)
		if e := p.syncRace(ctx); e != nil {
			return nil, executor.OpResult{}, e
		}
	}
	if os.Geteuid() == 0 && p.id == "meta.chmod_access_race" {
		m, _, err := p.Stat(ctx, name)
		if err == nil && m.Mode == 0 {
			return nil, executor.OpResult{Errno: int(syscall.EACCES)}, nil
		}
	}
	return p.p0Fixture.ReadFile(ctx, name)
}

func (p *atomicLocal) SetXattr(_ context.Context, name, key string, data []byte, flags int) (executor.OpResult, error) {
	return executor.OpResult{}, p.root.SetXattr(name, key, data, flags)
}

func (p *atomicLocal) GetXattr(_ context.Context, name, key string) ([]byte, executor.OpResult, error) {
	val, e := p.root.GetXattr(name, key)
	if p.fault == "torn" {
		val = []byte("ab")
	}
	return val, executor.OpResult{Bytes: int64(len(val))}, e
}

func TestAtomicRaceRejectsIllegalHistories(t *testing.T) {
	missing, exists := int(syscall.ENOENT), int(syscall.EEXIST)
	for id, allowed := range map[string][][2]int{
		"meta.unlink_unlink_race":   {{0, missing}, {missing, 0}},
		"meta.rename_rename_race":   {{0, missing}, {missing, 0}},
		"meta.rmdir_rmdir_race":     {{0, missing}, {missing, 0}},
		"meta.rename_create_race":   {{0, 0}, {0, exists}},
		"meta.unlink_recreate_race": {{0, 0}, {exists, 0}},
		"meta.link_unlink_race":     {{0, 0}, {missing, 0}},
		"meta.chmod_access_race":    {{0, 0}, {0, int(syscall.EACCES)}},
		"meta.xattr_update_race":    {{0, 0}},
	} {
		for _, a := range []int{0, missing, exists, int(syscall.EIO), int(syscall.EACCES)} {
			for _, b := range []int{0, missing, exists, int(syscall.EIO), int(syscall.EACCES)} {
				expected := false
				for _, pair := range allowed {
					if pair == [2]int{a, b} {
						expected = true
					}
				}
				if legalAtomicPair(id, a, b) != expected {
					t.Errorf("%s unexpected result for %d,%d", id, a, b)
				}
			}
		}
	}
	tc, _ := Lookup("meta.xattr_update_race")
	l, err := check.New(tc.Spec)
	if err != nil {
		t.Fatal(err)
	}
	c := atomicContext(t, tc.ID, l)
	c.Clients["client3"].(*atomicLocal).fault = "torn"
	if e := tc.Run(t.Context(), c); e == nil || !strings.Contains(e.Error(), "unexpected attribute") {
		t.Fatalf("missed torn xattr: %v", e)
	}
}

func TestAtomicDoubleUnlinkCapturesColdView(t *testing.T) {
	tc, _ := Lookup("meta.unlink_unlink_race")
	l, err := check.New(tc.Spec)
	if err != nil {
		t.Fatal(err)
	}
	c := atomicContext(t, tc.ID, l)
	for _, role := range []string{"client1", "client2"} {
		c.Clients[role].(*atomicLocal).fault = "mask-missing"
	}
	err = tc.Run(t.Context(), c)
	if err == nil || !strings.Contains(err.Error(), "mc_unlink errno=0 mc_unlink errno=0") ||
		!strings.Contains(err.Error(), "client3 stat errno=2") || !strings.Contains(err.Error(), "read errno=2 bytes=0") {
		t.Fatalf("missing false-success evidence: %v", err)
	}
}
