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

func (p *p0Fixture) syncRace(ctx context.Context) error {
	if p.uid == 101 {
		select {
		case p.racing <- struct{}{}:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	select {
	case <-p.racing:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (p *p0Fixture) WriteFile(ctx context.Context, path string, data []byte) (executor.OpResult, error) {
	if !strings.HasPrefix(path, "new-") {
		return p.localClient.WriteFile(ctx, path, data)
	}
	if e := p.syncRace(ctx); e != nil {
		return executor.OpResult{}, e
	}
	if p.fault == "bad-create" {
		return executor.OpResult{Errno: int(syscall.EIO)}, nil
	}
	f, e := os.OpenFile(filepath.Join(p.dir, path), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return executor.OpResult{Errno: posix.Errno(e)}, eIfNoErrno(e)
	}
	n, e := f.Write(data)
	closeErr := f.Close()
	if e == nil {
		e = closeErr
	}
	return executor.OpResult{Bytes: int64(n)}, e
}
func (p *p0Fixture) MetadataProbe(ctx context.Context, op, path, target string, ino uint64) (executor.OpResult, error) {
	from, to := filepath.Join(p.dir, path), filepath.Join(p.dir, target)
	var e error
	switch op {
	case "race_rename", "race_unlink":
		if err := p.syncRace(ctx); err != nil {
			return executor.OpResult{}, err
		}
		if p.fault == "double-success" {
			return executor.OpResult{}, nil
		}
		if p.fault == "bad-unlink" {
			return executor.OpResult{Errno: int(syscall.EIO)}, nil
		}
		if op == "race_rename" {
			e = os.Rename(from, to)
		} else {
			e = syscall.Unlink(from)
		}
	case "rename_conflict":
		e = syscall.Rename(from, to)
		if p.fault == "cycle-accepted" && target == "source/nested" {
			e = nil
		}
	case "rename_nonempty":
		e = syscall.Rename(from, to)
		if p.fault == "damage-target" {
			if err := os.WriteFile(filepath.Join(to, "item"), []byte("broken"), 0600); err != nil {
				return executor.OpResult{}, err
			}
		}
	case "link_exists":
		e = os.Link(from, filepath.Join(p.dir, "target"))
		if p.fault == "link-damage" {
			if err := os.WriteFile(filepath.Join(p.dir, "target"), []byte("bad"), 0600); err != nil {
				return executor.OpResult{}, err
			}
		}
	case "link_missing":
		e = os.Link(filepath.Join(p.dir, "missing"), filepath.Join(p.dir, "new"))
		if p.fault == "wrong-link-errno" {
			e = syscall.EIO
		}
	case "pin_child":
		info, err := os.Stat(from)
		if err != nil || info.Sys().(*syscall.Stat_t).Ino != ino {
			return executor.OpResult{}, syscall.EINVAL
		}
	case "race_child":
		if err := p.syncRace(ctx); err != nil {
			return executor.OpResult{}, err
		}
		if p.fault == "both-win" {
			return executor.OpResult{}, nil
		}
		if path[len(path)-1]%2 == 0 {
			e = syscall.ENOENT
		} else {
			data := []byte(path)
			if p.fault == "wrong-child" {
				data = []byte("wrong")
			}
			e = os.WriteFile(filepath.Join(from, "item"), data, 0644)
		}
	case "deny_chmod":
		if p.fault != "allow-chmod" {
			e = syscall.EPERM
		}
		if p.fault == "mode-changed" {
			if err := os.Chmod(from, 0666); err != nil {
				return executor.OpResult{}, err
			}
		}
	case "deny_write", "deny_rename", "deny_unlink":
		if p.fault != "allow-write" {
			e = syscall.EACCES
		}
	default:
		panic(op)
	}
	return executor.OpResult{Errno: posix.Errno(e)}, eIfNoErrno(e)
}

func (p *p0Fixture) Rmdir(ctx context.Context, path string) (executor.OpResult, error) {
	if strings.HasPrefix(path, "dir-") {
		if err := p.syncRace(ctx); err != nil {
			return executor.OpResult{}, err
		}
		if path[len(path)-1]%2 != 0 {
			return executor.OpResult{Errno: int(syscall.ENOTEMPTY)}, nil
		}
	}
	return p.treeLocal.Rmdir(ctx, path)
}

func TestMetadataP0Extensions(t *testing.T) {
	for _, id := range []string{"fs.hardlink_failure_integrity", "meta.rmdir_create_race", "metadata.denied_mutations"} {
		t.Run(id, func(t *testing.T) {
			tc, ok := Lookup(id)
			if !ok {
				t.Fatal("case not registered")
			}
			l, err := check.New(tc.Spec)
			if err != nil {
				t.Fatal(err)
			}
			c := metadataP0Context(t, l)
			if err = tc.Run(t.Context(), c); err != nil {
				t.Fatal(err)
			}
			if result := l.Finish(); result.Status != report.Pass {
				t.Fatalf("incomplete ledger: %+v", result)
			}
		})
	}
}

func TestNamespaceMutationOracles(t *testing.T) {
	for _, tt := range []struct{ id, role, fault, key string }{
		{"meta.exclusive_create_race", "client2", "bad-create", "exclusive"},
		{"meta.rename_unlink_race", "client2", "bad-unlink", "atomic"},
		{"meta.rename_unlink_race", "client2", "double-success", "atomic"},
		{"metadata.denied_mutations", "client2", "allow-write", "write/errno"},
		{"metadata.denied_mutations", "client2", "allow-chmod", "chmod/errno"},
		{"metadata.denied_mutations", "client2", "mode-changed", "chmod/state"},
		{"fs.hardlink_failure_integrity", "client1", "link-damage", "exists/state"},
		{"fs.hardlink_failure_integrity", "client1", "wrong-link-errno", "missing/errno"},
		{"meta.rmdir_create_race", "client2", "both-win", "legal"},
		{"meta.rmdir_create_race", "client2", "wrong-child", "cold"},
		{"fs.rename_nonempty_integrity", "client1", "damage-target", "target"},
		{"fs.rename_nonempty_integrity", "client1", "cycle-accepted", "cycle/errno"},
		{"meta.cross_parent_subtree", "client3", "stale-subtree", "cold"},
	} {
		t.Run(tt.fault, func(t *testing.T) {
			tc, _ := Lookup(tt.id)
			l, _ := check.New(tc.Spec)
			c := metadataP0Context(t, l)
			c.Clients[tt.role].(*p0Fixture).fault = tt.fault
			err := tc.Run(t.Context(), c)
			if err == nil || !strings.Contains(err.Error(), tt.key) || l.Finish().Status != report.Fail {
				t.Fatalf("expected %s: %v", tt.key, err)
			}
		})
	}
}

func TestNoOverlapDoesNotClaimProductFailure(t *testing.T) {
	ledger, err := check.New(check.Spec{Required: []string{"overlap", "atomic"}})
	if err != nil {
		t.Fatal(err)
	}
	c := &CaseContext{Checks: ledger}
	if _, ok := requireOverlap(c, "overlap", false).(*InconclusiveError); !ok {
		t.Fatal("missing contention accepted")
	}
	if r := ledger.Finish(); r.Status != report.Inconclusive || len(r.Checks) != 0 {
		t.Fatalf("unexpected ledger: %+v", r)
	}
}
