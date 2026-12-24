package cases

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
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
	snapshot *sync.Mutex
	id       string
	reads    int
	fault    string
}

func transitionContext(t *testing.T, l *check.Ledger, id string) *CaseContext {
	base := localClient{t.TempDir()}
	ch := make(chan struct{})
	clients := map[string]Client{}
	// The success fixture must supply a complete old or new block even when
	// the host filesystem exposes torn buffered reads. Synchronize only after
	// both requests have arrived. The explicit torn-read fault is still injected.
	var snapshot *sync.Mutex
	if id == "data.overwrite_read_race" {
		snapshot = &sync.Mutex{}
	}
	for i := 1; i <= 3; i++ {
		peer := &p0Fixture{racing: ch, uid: 101}
		if i != 1 {
			peer.uid = 102
		}
		clients[fmt.Sprintf("client%d", i)] = &transitionFixture{heldLocal: &heldLocal{localClient: base}, BoundaryClient: sparseLocal{localMetadata: localMetadata{base}}, SyncClient: &heldSyncClient{localClient: base}, syncPeer: peer, id: id, snapshot: snapshot}
	}
	return &CaseContext{Client: clients["client1"], Reader: clients["client2"], Clients: clients, Seed: 11, ConsistencyContract: "final-consistency", ConsistencyWindow: time.Millisecond, Checks: l}
}

func (f *transitionFixture) WriteAtSync(ctx context.Context, p string, o int64, b []byte) (executor.OpResult, error) {
	if (f.id == "data.pwrite_history" && o == 0) || f.id == "data.shrink_prefix_race" || f.id == "data.recreate_dual_write" || f.id == "data.replace_alias_race" || f.id == "data.same_page_writes" || f.id == "data.overlap_ranges" || f.id == "data.overwrite_read_race" {
		if e := f.syncPeer.syncRace(ctx); e != nil {
			return executor.OpResult{}, e
		}
	}
	if f.fault == "drop" {
		return executor.OpResult{Bytes: int64(len(b))}, nil
	}
	if f.snapshot != nil {
		f.snapshot.Lock()
		defer f.snapshot.Unlock()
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
	if f.id == "data.shrink_prefix_race" || f.id == "data.shrink_read_race" {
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
	if f.id != "data.chunk_cut_regrow" && f.id != "data.sparse_double_seam" && f.id != "data.overlap_ranges" {
		if e := f.syncPeer.syncRace(ctx); e != nil {
			return nil, executor.OpResult{}, e
		}
	}
	if f.snapshot != nil {
		f.snapshot.Lock()
		defer f.snapshot.Unlock()
	}
	b, r, e := f.BoundaryClient.ReadAt(ctx, p, o, n)
	if f.fault == "short" && len(b) > 0 {
		b = b[:len(b)-1]
		r.Bytes--
	}
	if f.fault == "stale-tail" && o == (64<<20)-2 && len(b) > 1 {
		b[1] = 0xbd
	}
	if f.fault == "torn" && len(b) > 0 {
		b[0] = 0xff
		b[len(b)-1] = 0xff
	}
	return b, r, e
}

func (f *transitionFixture) RenameReplace(ctx context.Context, a, b string) (executor.OpResult, error) {
	if f.id != "data.replace_linked_pair" && f.id != "data.fdatasync_replace" {
		if e := f.syncPeer.syncRace(ctx); e != nil {
			return executor.OpResult{}, e
		}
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
	if f.fault == "guard" && len(b) > 1664 {
		b[1664] ^= 1
	}
	if f.fault == "dirty-hole" && len(b) > 4097 {
		b[4097] = 0xff
	}
	if f.fault == "tail" && len(b) > 0 {
		b[len(b)-1] ^= 1
	}
	return b, r, e
}

func (f *transitionFixture) Stat(ctx context.Context, p string) (executor.FileMetadata, executor.OpResult, error) {
	m, op, e := f.heldLocal.Stat(ctx, p)
	if f.fault == "mode" && p == "archive/yyyy/mm/tree/sub" {
		m.Mode ^= 1
	}
	if f.fault == "stale-mode" && p == "published" {
		m.Mode = 0600
	}
	if f.fault == "links" && p == "target-link" {
		m.Nlink++
	}
	if f.fault == "copy" && p == "object-0" {
		m.Inode++
	}
	if f.fault == "leaked" && p == "swap-temp" {
		op.Errno = 0
	}
	return m, op, e
}

func (f *transitionFixture) WriteHeldAt(ctx context.Context, off int64, data []byte) (executor.OpResult, error) {
	if f.id == "data.recreate_dual_write" {
		if e := f.syncPeer.syncRace(ctx); e != nil {
			return executor.OpResult{}, e
		}
		if f.fault == "drop" {
			return executor.OpResult{Bytes: int64(len(data))}, nil
		}
	}
	return f.heldLocal.WriteHeldAt(ctx, off, data)
}
func (f *transitionFixture) AppendFile(ctx context.Context, name string, data []byte) (executor.OpResult, error) {
	if f.fault == "skip-append" {
		return executor.OpResult{Bytes: int64(len(data))}, nil
	}
	return (appendLocal{treeLocal{localMetadata{f.localClient}}}).AppendFile(ctx, name, data)
}
func (f *transitionFixture) WriteFileDataSyncOpen(ctx context.Context, name string, data []byte) (executor.OpResult, error) {
	w := &heldDataSyncClient{localClient: f.localClient}
	r, e := w.WriteFileDataSyncOpen(ctx, name, data)
	f.SyncClient.(*heldSyncClient).file = w.file
	return r, e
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
		{"shrink_sparse_patch", "client1", "skip", "participant", "expected length 12548"},
		{"shrink_sparse_patch", "client3", "dirty-hole", "observer", "offset 4097"},
		{"seam_handoff", "client2", "drop", "participant", "offset"},
		{"empty_peer_rewrite", "client2", "short", "mutation", "expected 513 bytes"},
		{"linked_name_reuse", "client3", "tail", "mutation", "offset"},
		{"same_page_writes", "client2", "drop", "participant", "offset"},
		{"same_page_writes", "client3", "guard", "observer", "offset 1664"},
		{"replace_linked_pair", "client3", "links", "observer", "inode/links"},
		{"rotate_then_patch", "client3", "copy", "observer", "inode/links"},
		{"rotate_then_patch", "client3", "leaked", "observer", "expected ENOENT"},
		{"truncate_patch_cycles", "client1", "skip", "mutation", "offset"},
		{"truncate_patch_cycles", "client3", "tail", "observer", "offset"},
		{"alias_patch_refresh", "client1", "drop", "mutation", "offset"},
		{"alias_patch_refresh", "client3", "copy", "observer", "inode/links"},
		{"shrink_prefix_race", "client1", "skip", "participant", "expected length 4097"},
		{"shrink_prefix_race", "client2", "drop", "participant", "offset"},
		{"shrink_prefix_race", "client3", "tail", "observer", "offset 4096"},
		{"replace_alias_race", "client2", "drop", "participant", "offset"},
		{"replace_alias_race", "client3", "tail", "observer", "offset"},
		{"recreate_dual_write", "client1", "drop", "mutation", "old fd offset"},
		{"recreate_dual_write", "client2", "drop", "mutation", "new path round"},
		{"recreate_dual_write", "client3", "copy", "observer", "inode/links"},
		{"sliding_handoff", "client2", "drop", "mutation", "handoff 2"},
		{"sliding_handoff", "client3", "tail", "mutation", "handoff 1"},
		{"deep_tree_move", "client3", "mode", "observer", "expected inode"},
		{"mixed_seam_swap", "client1", "drop", "participant", "offset"},
		{"mixed_seam_swap", "client3", "copy", "observer", "inode/links"},
		{"mixed_tail_handoff", "client2", "drop", "mutation", "peer extension"},
		{"mixed_tail_handoff", "client1", "drop", "participant", "offset"},
		{"sync_rename_close", "client3", "tail", "observer", "offset"},
		{"sparse_double_seam", "client1", "drop", "participant", "sparse digest"},
		{"sparse_double_seam", "client3", "short", "observer", "guard"},
		{"negative_alias_publish", "client3", "stale-mode", "observer", "mode"},
		{"held_alias_rename", "client3", "tail", "observer", "offset"},
		{"alias_append_after_cut", "client1", "skip-append", "mutation", "append 1 EOF"},
		{"alias_append_after_cut", "client3", "tail", "observer", "offset"},
		{"fdatasync_replace", "client3", "copy", "observer", "inode/links"},
		{"fdatasync_replace", "client3", "tail", "observer", "offset"},
		{"chunk_cut_regrow", "client3", "stale-tail", "observer", "guard at"},
		{"chunk_cut_regrow", "client1", "drop", "mutation", "preheat"},
		{"chunk_cut_regrow", "client3", "short", "mutation", "preheat"},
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
