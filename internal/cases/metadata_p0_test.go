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
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

// The permission fixture models the two helper responses. Only the cluster
// test exercises real access control under the two recorded process IDs.
type p0Fixture struct {
	treeLocal
	uid    int
	user   string
	fault  string
	racing chan struct{}
	reads  int
}

func metadataP0Context(t *testing.T, l *check.Ledger) *CaseContext {
	c := publicationContext(t, l)
	racing := make(chan struct{})
	for _, role := range []string{"client1", "client2", "client3"} {
		p := &p0Fixture{treeLocal: c.Clients[role].(*publicationFixture).treeLocal, uid: 101, racing: racing}
		if role == "client2" {
			p.uid = 102
			c.Reader = p
		} else if role == "client1" {
			c.Client = p
		}
		c.Clients[role] = p
	}
	return c
}

func (p *p0Fixture) ProcessIdentity() executor.ProcessIdentity {
	return executor.ProcessIdentity{User: p.user, UID: p.uid, GID: p.uid}
}
func (p *p0Fixture) Chmod(_ context.Context, path string, mode os.FileMode) (executor.OpResult, error) {
	return executor.OpResult{}, os.Chmod(filepath.Join(p.dir, path), mode)
}
func (p *p0Fixture) Stat(ctx context.Context, path string) (executor.FileMetadata, executor.OpResult, error) {
	m, op, err := p.treeLocal.Stat(ctx, path)
	if p.fault == "stale-subtree" && path == "left/tree" {
		return executor.FileMetadata{IsDir: true}, executor.OpResult{}, nil
	}
	if err == nil && op.Errno == 0 {
		m.UID, m.GID, m.Nlink = 101, 101, 1
		if p.fault == "mapped" {
			m.UID, m.GID = 102, 102
		}
		if p.fault == "swap" && path == "right/b" {
			m.Inode++
		}
	}
	return m, op, err
}
func (p *p0Fixture) ReadFile(ctx context.Context, path string) ([]byte, executor.OpResult, error) {
	if p.uid == 102 && path == "private" {
		m, _, err := p.Stat(ctx, path)
		if err != nil {
			return nil, executor.OpResult{}, err
		}
		if m.Mode == 0600 && p.fault != "bypass" {
			return nil, executor.OpResult{Errno: int(syscall.EACCES)}, nil
		}
	}
	if strings.HasPrefix(path, "entry-") {
		p.reads++
		if p.reads == 9 {
			select {
			case <-p.racing:
			case <-ctx.Done():
				return nil, executor.OpResult{}, ctx.Err()
			}
			if p.fault == "partial" {
				return []byte("x"), executor.OpResult{Bytes: 1}, nil
			}
		}
	}
	return p.treeLocal.ReadFile(ctx, path)
}
func (p *p0Fixture) Remove(ctx context.Context, path string) (executor.OpResult, error) {
	if path == "entry-0" {
		select {
		case p.racing <- struct{}{}:
		case <-ctx.Done():
			return executor.OpResult{}, ctx.Err()
		}
	}
	return p.treeLocal.Remove(ctx, path)
}
func (p *p0Fixture) Mkdir(ctx context.Context, path string) (executor.OpResult, error) {
	op, err := p.treeLocal.Mkdir(ctx, path)
	if op.Errno == int(syscall.EEXIST) && p.fault == "damage" {
		err = os.Chmod(filepath.Join(p.dir, "parent/item"), 0400)
	}
	return op, err
}

func TestMetadataP0RejectsFalsePass(t *testing.T) {
	for _, tt := range []struct{ id, role, fault, key string }{
		{"fs.cross_parent_lifecycle", "client1", "swap", "identity"},
		{"fs.directory_failure_integrity", "client1", "damage", "duplicate/state"},
		{"metadata.access_revocation", "client2", "bypass", "denied"},
		{"metadata.access_revocation", "client2", "same", "users"},
		{"metadata.access_revocation", "client2", "mapped", "users"},
		{"meta.unlink_open_race", "client2", "partial", "legal"},
	} {
		t.Run(tt.fault, func(t *testing.T) {
			tc, _ := Lookup(tt.id)
			l, _ := check.New(tc.Spec)
			c := metadataP0Context(t, l)
			p := c.Clients[tt.role].(*p0Fixture)
			p.fault = tt.fault
			if tt.fault == "same" {
				p.uid = 101
			}
			err := tc.Run(t.Context(), c)
			if err == nil || !strings.Contains(err.Error(), tt.key) || l.Finish().Status != report.Fail {
				t.Fatalf("expected %s: %v", tt.key, err)
			}
		})
	}
}

func TestMappedPermissionPrerequisite(t *testing.T) {
	for _, id := range []string{"metadata.access_revocation", "metadata.denied_mutations", "metadata.directory_access_cycle"} {
		t.Run(id, func(t *testing.T) {
			tc, _ := Lookup(id)
			l, _ := check.New(tc.Spec)
			c := boundaryContext(t, l)
			w, r := c.Client.(*boundaryFixture), c.Reader.(*boundaryFixture)
			w.user, r.user, r.fault = "same", "same", "mapped"
			err := tc.Run(t.Context(), c)
			var incomplete *InconclusiveError
			if !errors.As(err, &incomplete) || !strings.Contains(err.Error(), "mapped owner") || l.Finish().Status == report.Pass {
				t.Fatalf("unexpected permission verdict: %v", err)
			}
		})
	}
}
