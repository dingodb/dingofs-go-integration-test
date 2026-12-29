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
	case "rename_nonempty":
		e = syscall.Rename(from, to)
		if p.fault == "damage-target" {
			if err := os.WriteFile(filepath.Join(to, "item"), []byte("broken"), 0600); err != nil {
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

func TestNamespaceMutationOracles(t *testing.T) {
	for _, tt := range []struct{ id, role, fault, key string }{
		{"meta.exclusive_create_race", "client2", "bad-create", "exclusive"},
		{"meta.rename_unlink_race", "client2", "bad-unlink", "atomic"},
		{"meta.rename_unlink_race", "client2", "double-success", "atomic"},
		{"metadata.denied_mutations", "client2", "allow-write", "write/errno"},
		{"fs.rename_nonempty_integrity", "client1", "damage-target", "target"},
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
