package cases

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type boundaryIOFixture struct {
	*publicationReadFixture
	stats int
}

func boundaryIOContext(t *testing.T, l *check.Ledger) *CaseContext {
	c := publicationReadContext(t, l, "")
	for role, v := range c.Clients {
		c.Clients[role] = &boundaryIOFixture{publicationReadFixture: v.(*publicationReadFixture)}
	}
	c.Client, c.Reader = c.Clients["client1"], c.Clients["client2"]
	c.ConsistencyWindow, c.CacheQuietPeriod = time.Millisecond, time.Millisecond
	c.CacheEvidence = &cachepath.Evidence{}
	return c
}

func (f *boundaryIOFixture) WriteFile(_ context.Context, path string, b []byte) (executor.OpResult, error) {
	file, err := f.root.OpenFile(path, true)
	if err != nil {
		return executor.OpResult{}, err
	}
	n, err := file.Write(b)
	return executor.OpResult{Bytes: int64(n)}, errors.Join(err, file.Close())
}
func (f *boundaryIOFixture) Stat(ctx context.Context, name string) (executor.FileMetadata, executor.OpResult, error) {
	m, op, e := (localMetadata{f.localClient}).Stat(ctx, name)
	if f.fault == "inode" && m.Size == 4097 {
		m.Inode++
	}
	return m, op, e
}
func (f *boundaryIOFixture) ReadAt(_ context.Context, name string, off int64, n int) ([]byte, executor.OpResult, error) {
	b, e := f.root.ReadAt(name, off, n)
	if f.fault == "EOF" && off == 2176 {
		b = []byte{1}
	}
	return b, executor.OpResult{Bytes: int64(len(b))}, e
}
func (f *boundaryIOFixture) DigestFirstOpen(_ context.Context, name string) (string, int64, executor.OpResult, error) {
	f.reads++
	sum, n, e := f.root.DigestFirstOpen(name)
	if f.fault == "stale" && f.reads == 1 || f.fault == "marker" && n == 4095 && f.reads > 7 || f.fault == "regrow" && f.reads == 3 || f.fault == "tail" && n == 2176 {
		sum = "wrong"
	}
	return sum, n, executor.OpResult{Bytes: n}, e
}
func (f *boundaryIOFixture) PublishMutation(_ context.Context, name string, m executor.FileMutation) (executor.OpResult, error) {
	if !m.Sync {
		return executor.OpResult{}, errors.New("unsynced mutation")
	}
	if f.fault == "lost append" && m.Kind == "append" {
		return executor.OpResult{Bytes: int64(len(m.Data))}, nil
	}
	n, e := f.root.PublishMutation(name, m)
	return executor.OpResult{Bytes: n}, e
}
func (f *boundaryIOFixture) RewriteSharedSync(_ context.Context, inode uint64, b []byte) (executor.OpResult, error) {
	if f.fault == "short" {
		return executor.OpResult{Bytes: 2047}, nil
	}
	n, e := f.root.RewriteSharedSync(inode, b)
	return executor.OpResult{Bytes: n}, e
}
func (f *boundaryIOFixture) Identity() executor.Identity {
	if f.fault == "mount change" && f.stats == 2 {
		return executor.Identity{HostID: "cold", MountID: 4}
	}
	return executor.Identity{HostID: "cold", MountID: 3}
}
func (f *boundaryIOFixture) ReadFileDirect(context.Context, string) ([]byte, executor.OpResult, error) {
	return nil, executor.OpResult{}, errors.New("unexpected second read")
}
func (f *boundaryIOFixture) CacheStats(context.Context) ([]byte, executor.OpResult, error) {
	f.stats++
	var raw []byte
	switch {
	case f.stats <= 2 && f.reads == 0:
		raw = cacheMetrics(0, 0, 0, 0)
	case f.stats == 3 && f.reads == 1:
		raw = cacheMetrics(uint64(boundaryInitial), 17, 0, 0)
		if f.fault == "miss" {
			raw = cacheMetrics(uint64(boundaryInitial), 17, 1, 0)
		}
		if f.fault == "short metrics" {
			raw = cacheMetrics(4096, 1, 0, 0)
		}
	default:
		return nil, executor.OpResult{}, errors.New("unexpected cold read sequence")
	}
	var vfs, obj int64
	if f.stats == 3 {
		vfs = boundaryInitial
		if f.fault == "background" {
			vfs++
		}
		if f.fault == "origin" {
			obj = 4096
		}
	}
	raw = fmt.Appendf(raw, "dingofs_vfs_read_bps_total_count : %d\ndingofs_block_read_block_bps_total_count : %d\n", vfs, obj)
	return raw, executor.OpResult{Bytes: int64(len(raw))}, nil
}

func TestBoundaryIORejectsFalsePass(t *testing.T) {
	for _, p := range []struct{ id, role, fault string }{
		{ChunkRemoteFirst, "client3", "origin"}, {ChunkRemoteFirst, "client3", "background"}, {ChunkRemoteFirst, "client3", "mount change"}, {ChunkRemoteFirst, "client3", "stale"}, {ChunkRemoteFirst, "client3", "miss"}, {ChunkRemoteFirst, "client3", "short metrics"}, {ChunkRemoteFirst, "client3", "regrow"},
		{SizeBoundaryTransitions, "client2", "inode"}, {SizeBoundaryTransitions, "client2", "marker"},
		{TruncateAppendHandoff, "client2", "short"}, {TruncateAppendHandoff, "client1", "lost append"}, {TruncateAppendHandoff, "client2", "EOF"}, {TruncateAppendHandoff, "client1", "tail"},
	} {
		t.Run(p.id+"/"+p.fault, func(t *testing.T) {
			tc, _ := Lookup(p.id)
			l, _ := check.New(tc.Spec)
			c := boundaryIOContext(t, l)
			c.Clients[p.role].(*boundaryIOFixture).fault = p.fault
			err := tc.Run(t.Context(), c)
			if p.fault == "background" || p.fault == "origin" || p.fault == "short metrics" || p.fault == "mount change" {
				var inc *InconclusiveError
				if !errors.As(err, &inc) || c.CacheEvidence.Status != cachepath.Inconclusive {
					t.Fatalf("missing cache uncertainty: %v", err)
				}
			} else if err == nil || l.Finish().Status != report.Fail {
				t.Fatalf("missing rejection: %v", err)
			}
		})
	}
}
