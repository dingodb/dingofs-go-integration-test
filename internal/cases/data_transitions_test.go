package cases

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type transitionFixture struct {
	*heldLocal
	BoundaryClient
	SyncClient
	syncPeer *p0Fixture
	id       string
	reads    int
	fault    string
}

func transitionContext(t *testing.T, l *check.Ledger, id string) *CaseContext {
	base := localClient{t.TempDir()}
	ch := make(chan struct{})
	clients := map[string]Client{}
	for i := 1; i <= 3; i++ {
		peer := &p0Fixture{racing: ch, uid: 101}
		if i != 1 {
			peer.uid = 102
		}
		clients[fmt.Sprintf("client%d", i)] = &transitionFixture{heldLocal: &heldLocal{localClient: base}, BoundaryClient: sparseLocal{localMetadata: localMetadata{base}}, SyncClient: &heldSyncClient{localClient: base}, syncPeer: peer, id: id}
	}
	return &CaseContext{Client: clients["client1"], Reader: clients["client2"], Clients: clients, Seed: 11, ConsistencyContract: "final-consistency", ConsistencyWindow: time.Millisecond, Checks: l}
}

func (f *transitionFixture) WriteAtSync(ctx context.Context, p string, o int64, b []byte) (executor.OpResult, error) {
	if f.id == "data.overlap_ranges" || f.id == "data.overwrite_read_race" {
		if e := f.syncPeer.syncRace(ctx); e != nil {
			return executor.OpResult{}, e
		}
	}
	if f.fault == "drop" {
		return executor.OpResult{Bytes: int64(len(b))}, nil
	}
	op, e := f.BoundaryClient.WriteAtSync(ctx, p, o, b)
	if f.fault == "short" {
		op.Bytes--
	}
	return op, e
}

func (f *transitionFixture) WriteSharedAtSync(ctx context.Context, p string, o int64, b []byte) (executor.OpResult, error) {
	return f.WriteAtSync(ctx, p, o, b)
}

func (f *transitionFixture) TruncateSync(ctx context.Context, p string, n int64) (executor.OpResult, error) {
	if f.id == "data.shrink_read_race" {
		if e := f.syncPeer.syncRace(ctx); e != nil {
			return executor.OpResult{}, e
		}
	}
	if f.fault == "skip" && n == 4097 {
		return executor.OpResult{}, nil
	}
	return executor.OpResult{}, os.Truncate(filepath.Join(f.dir, p), n)
}

func (f *transitionFixture) ReadAt(ctx context.Context, p string, o int64, n int) ([]byte, executor.OpResult, error) {
	if f.id != "data.overlap_ranges" {
		if e := f.syncPeer.syncRace(ctx); e != nil {
			return nil, executor.OpResult{}, e
		}
	}
	b, r, e := f.BoundaryClient.ReadAt(ctx, p, o, n)
	if f.fault == "short" && len(b) > 0 {
		b = b[:len(b)-1]
		r.Bytes--
	}
	if f.fault == "torn" && len(b) > 0 {
		b[0] = 0xff
		b[len(b)-1] = 0xff
	}
	return b, r, e
}

func (f *transitionFixture) RenameReplace(ctx context.Context, a, b string) (executor.OpResult, error) {
	if e := f.syncPeer.syncRace(ctx); e != nil {
		return executor.OpResult{}, e
	}
	return f.heldLocal.RenameReplace(ctx, a, b)
}

func (f *transitionFixture) ReadFile(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	f.reads++
	if f.id == "data.replace_held_updates" && f.syncPeer.uid == 102 && f.reads == 2 {
		if e := f.syncPeer.syncRace(ctx); e != nil {
			return nil, executor.OpResult{}, e
		}
	}
	b, r, e := f.heldLocal.ReadFile(ctx, p)
	if f.fault == "tail" && len(b) > 0 {
		b[len(b)-1] ^= 1
	}
	return b, r, e
}

func TestTransitionFalsePass(t *testing.T) {
	for _, s := range []struct{ id, role, fault, key, detail string }{
		{"overlap_ranges", "client1", "torn", "mutation", "unknown byte"},
		{"overlap_ranges", "client2", "short", "mutation", "expected 4096 bytes"},
		{"overlap_ranges", "client2", "drop", "participant", "offset"},
		{"overwrite_read_race", "client2", "torn", "mutation", "illegal race read"},
		{"shrink_read_race", "client2", "short", "mutation", "illegal race read"},
		{"regrow_cycles", "client1", "skip", "mutation", "offset"},
		{"seeded_boundary_patches", "client3", "tail", "observer", "offset"},
		{"writer_return", "client2", "drop", "mutation", "generation 2"},
		{"replace_held_updates", "client1", "tail", "mutation", "new path"},
		{"recreate_held_updates", "client1", "tail", "mutation", "new path"},
		{"fsync_two_readers", "client3", "tail", "mutation", "offset"},
	} {
		t.Run(s.id+"/"+s.fault, func(t *testing.T) {
			id := "data." + s.id
			tc, _ := Lookup(id)
			l, _ := check.New(tc.Spec)
			c := transitionContext(t, l, id)
			c.Clients[s.role].(*transitionFixture).fault = s.fault
			e := tc.Run(t.Context(), c)
			if e == nil || l.Finish().Status != report.Fail || !strings.Contains(e.Error(), "check "+s.key+" failed") || !strings.Contains(e.Error(), s.detail) {
				t.Fatalf("expected %s failure with %q: %v", s.key, s.detail, e)
			}
		})
	}
}
