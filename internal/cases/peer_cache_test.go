package cases

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type peerCacheFixture struct {
	*refreshFixture
	misses, put, disk, gets  uint64
	layered, fill, fillPatch bool
	hot                      map[string]string
}

func (f *peerCacheFixture) Mkdir(_ context.Context, p string) (executor.OpResult, error) {
	return executor.OpResult{}, os.Mkdir(filepath.Join(f.dir, p), 0700)
}
func (f *peerCacheFixture) WriteSharedAtSync(ctx context.Context, p string, off int64, b []byte) (executor.OpResult, error) {
	if f.fault == "drop" {
		return executor.OpResult{Bytes: int64(len(b))}, nil
	}
	return (sparseLocal{localMetadata: f.localMetadata}).WriteAtSync(ctx, p, off, b)
}
func (f *peerCacheFixture) ReadFileDirect(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	f.reads++
	if f.fault == "sibling" && f.reads == 3 {
		p = "left/" + filepath.Base(p)
	}
	b, op, e := f.localClient.ReadFile(ctx, p)
	n := uint64(len(b))
	if f.fault == "failed-get" {
		f.remote += n
		f.misses++
	} else if f.layered && f.hot[p] == string(b) && f.fault != "bypass" && f.fault != "no-fill" {
		f.load += n
	} else {
		f.remote += n
		f.hits++
		if f.layered && f.fault != "no-fill" {
			f.gets++
			if f.reads == 1 && f.fillPatch {
				f.disk += 4096
			} else {
				f.disk += n
			}
		}
	}
	f.hot[p] = string(b)
	return b, op, e
}
func (f *peerCacheFixture) CacheStats(context.Context) ([]byte, executor.OpResult, error) {
	var fill uint64
	if f.fill {
		fill = f.put
	}
	raw := withObjectMetrics(localStageRemoteMetrics(0, f.disk, f.remote, f.hits, f.misses, f.load, fill, 0), f.disk, f.put)
	if f.layered {
		raw = withLayeredMeters(raw, f.remote+f.load, f.gets)
	}
	return raw, executor.OpResult{}, nil
}
func peerCacheContext(t *testing.T, l *check.Ledger, id string) *CaseContext {
	base := localMetadata{localClient{t.TempDir()}}
	client := func() *peerCacheFixture {
		return &peerCacheFixture{refreshFixture: &refreshFixture{localMetadata: base}, hot: map[string]string{}}
	}
	a, b := client(), client()

	a.layered = id == "cache.layered_peer_handoff"
	a.fillPatch = a.layered
	b.layered = a.layered || id == "cache.layered_path_isolation"
	c := &CaseContext{Client: a, Reader: b, Cache: b, Checks: l, Seed: 11, ConsistencyContract: "final-consistency", ConsistencyWindow: time.Millisecond, CacheQuietPeriod: time.Millisecond, JointPhases: &[]cachepath.JointPhaseEvidence{}}
	a.fill = id == "cache.remote_group_isolation"
	if a.fill || id == "cache.remote_node_reuse" {
		c.NodeReads = &[]cachegroup.NodeReadEvidence{}
		c.CacheControl = &peerNodeFixture{a: a, b: b}
	}
	return c
}

func TestPeerCacheEvidence(t *testing.T) {
	for _, tc := range []struct{ id, fault, key string }{
		{"remote_lazy_reuse", "failed-get", "cold-path"},
		{"remote_group_isolation", "preheated", "cold-node"},
		{"remote_group_isolation", "refetch", "warm-node"},
		{"remote_node_reuse", "preheated", "cold-node"},
		{"remote_node_reuse", "refetch", "warm-node"},
		{"remote_path_isolation", "sibling", "right-unchanged/content"},
		{"layered_path_isolation", "bypass", "right-unchanged/path"},
		{"layered_peer_handoff", "bypass", "b-before-warm/path"},
		{"layered_peer_handoff", "no-fill", "b-before-warm/path"},
		{"layered_peer_handoff", "drop", "a-after/content"},
		{"remote_peer_handoff", "drop", "a-after/content"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			test, ok := Lookup("cache." + tc.id)
			if !ok {
				t.Fatal(tc.id)
			}
			l, err := check.New(test.Spec)
			if err != nil {
				t.Fatal(err)
			}
			c := peerCacheContext(t, l, test.ID)
			c.Reader.(*peerCacheFixture).fault = tc.fault
			if err = test.Run(t.Context(), c); err == nil || !strings.Contains(err.Error(), tc.key) || l.Finish().Status != report.Fail {
				t.Fatalf("expected %s rejection, got %v", tc.key, err)
			}
			if tc.fault == "no-fill" && c.Reader.(*peerCacheFixture).reads != 2 {
				t.Fatal("expected one cold read and one measured warm read")
			}
		})
	}
}

func (f *peerCacheFixture) WriteFile(ctx context.Context, name string, b []byte) (executor.OpResult, error) {
	op, e := f.refreshFixture.WriteFile(ctx, name, b)
	f.put += uint64(len(b))
	return op, e
}

type peerNodeFixture struct {
	cachegroup.Controller
	a, b *peerCacheFixture
}

func (f *peerNodeFixture) NodeReadSnapshot(context.Context, string) (cachegroup.NodeReadSnapshot, error) {
	s := cachegroup.NodeReadSnapshot{SessionID: "owned", MemberID: "member1", StartToken: "process1", Version: "v1"}
	if f.b.reads > 0 {
		s.GetBytes = f.b.remote / uint64(f.b.reads)
		s.Misses, s.GetRequests = 1, 1
		if f.b.fault == "preheated" {
			s.Hits = 1
			s.Misses = 0
		}
	}
	if (f.a.fill && f.b.reads >= 2) || (!f.a.fill && f.a.reads > 0) {
		s.Hits++
		if f.b.fault == "refetch" {
			s.GetBytes += f.a.remote
			s.GetRequests++
		}
	}
	return s, nil
}
