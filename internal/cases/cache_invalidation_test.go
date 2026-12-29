package cases

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type refreshFixture struct {
	localMetadata
	layer, fault                   string
	stage, load, get, remote, hits uint64
	reads                          int
	old                            []byte
}

func (f *refreshFixture) Identity() executor.Identity {
	return executor.Identity{HostID: "fixture", MountID: 23, Source: "DingoFS"}
}
func (f *refreshFixture) WriteFile(ctx context.Context, p string, b []byte) (executor.OpResult, error) {
	op, e := f.localClient.WriteFile(ctx, p, b)
	if f.layer == "writeback" && f.fault != "unstaged" {
		f.stage += uint64(len(b))
	}
	return op, e
}
func (f *refreshFixture) ReadFileDirect(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	b, op, e := f.localClient.ReadFile(ctx, p)
	f.reads++
	if f.reads == 5 && f.fault == "old-tail" {
		b = append(b, f.old[len(b):]...)
		op.Bytes = int64(len(b))
	}
	if f.reads == 1 {
		f.old = b
	}
	if (f.reads == 3 && f.fault == "stale") || (f.reads == 7 && f.fault == "resurrect") {
		b = f.old
		op.Bytes = int64(len(b))
	}
	n := uint64(len(b))
	switch {
	case f.fault == "bypass" && f.reads == 4, f.fault == "late-bypass" && f.reads == 10:
		f.get += n
	case f.layer == "remote" || f.layer == "layered" && f.reads%2 == 1:
		f.remote += n
		if f.fault != "miss" {
			f.hits++
		}
	case f.reads%2 == 1:
		f.get += n
	default:
		f.load += n
	}
	return b, op, e
}
func withLayeredMeters(raw []byte, vfs, gets uint64) []byte {
	return fmt.Appendf(raw, "dingofs_vfs_read_bps_total_count: %d\ndingofs_block_read_block_qps_total_count: %d\n", vfs, gets)
}
func (f *refreshFixture) CacheStats(context.Context) ([]byte, executor.OpResult, error) {
	if f.fault == "missing" {
		return []byte("unavailable"), executor.OpResult{}, nil
	}
	raw := withObjectMetrics(localStageRemoteMetrics(f.stage, 0, f.remote, f.hits, 0, f.load, 0, 0), f.get, 0)
	if f.layer == "layered" {
		raw = withLayeredMeters(raw, f.remote+f.load+f.get, 0)
	}
	return raw, executor.OpResult{}, nil
}
func refreshContext(t *testing.T, l *check.Ledger, id string) *CaseContext {
	base := localMetadata{localClient{t.TempDir()}}
	layer := strings.Split(id, "_")[1]
	a, b := &refreshFixture{localMetadata: base, layer: layer}, &refreshFixture{localMetadata: base, layer: layer}
	return &CaseContext{Client: a, Reader: b, WriterRenameReplace: a, Cache: b, Checks: l, Seed: 11, ConsistencyContract: "final-consistency", ConsistencyWindow: time.Millisecond, CacheQuietPeriod: time.Millisecond, JointPhases: &[]cachepath.JointPhaseEvidence{}}
}
func TestCacheRefreshEvidence(t *testing.T) {
	for _, tc := range Catalog() {
		if !strings.HasPrefix(tc.ID, "cache.refresh_") {
			continue
		}
		trials := map[string]string{"stale": "v2/first/content", "bypass": "v2/repeat/path", "missing": ""}
		if strings.HasSuffix(tc.ID, "_cycles") {
			trials["resurrect"] = "v4/first/content"
			trials["late-bypass"] = "v5/repeat/path"
		}
		if strings.Contains(tc.ID, "writeback") {
			trials["unstaged"] = "v1/stage"
		}
		if strings.Contains(tc.ID, "remote") || strings.Contains(tc.ID, "layered") {
			trials["miss"] = "v1/first/path"
			if strings.HasSuffix(tc.ID, "_cycles") {
				trials["old-tail"] = "v3/first/content"
			}
		}
		for fault, key := range trials {
			t.Run(tc.ID+"/"+fault, func(t *testing.T) {
				l, _ := check.New(tc.Spec)
				c := refreshContext(t, l, tc.ID)
				c.Client.(*refreshFixture).fault = fault
				c.Cache.(*refreshFixture).fault = fault
				e := tc.Run(t.Context(), c)
				if fault == "missing" {
					var inconclusive *InconclusiveError
					if !errors.As(e, &inconclusive) {
						t.Fatalf("expected missing evidence, got %v", e)
					}
				} else if e == nil || !strings.Contains(e.Error(), key) || l.Finish().Status != report.Fail {
					t.Fatalf("expected %s failure: %v", key, e)
				}
			})
		}
	}
}

type delayedRefresh struct {
	*refreshFixture
	samples int
}

func (f *delayedRefresh) CacheStats(ctx context.Context) ([]byte, executor.OpResult, error) {
	if f.reads == 1 {
		f.samples++
		if f.samples > 2 {
			switch f.fault {
			case "async":
				if f.samples == 3 {
					f.get += 65536
				}
			case "busy":
				f.get++
			case "reset":
				f.get = 0
			}
		}
	}
	return f.refreshFixture.CacheStats(ctx)
}
func TestRefreshWaitsBeforeReadOnly(t *testing.T) {
	for _, fault := range []string{"async", "busy", "reset"} {
		t.Run(fault, func(t *testing.T) {
			const id = "cache.refresh_local_overwrite"
			tc, _ := Lookup(id)
			ledger, _ := check.New(tc.Spec)
			c := refreshContext(t, ledger, id)
			f := &delayedRefresh{refreshFixture: c.Cache.(*refreshFixture)}
			f.fault = fault
			c.Cache = f
			e := tc.Run(t.Context(), c)
			if fault == "async" {
				if e != nil || f.reads != 4 || f.samples != 4 || ledger.Finish().Status != report.Pass {
					t.Fatalf("samples=%d reads=%d err=%v", f.samples, f.reads, e)
				}
			} else {
				var inc *InconclusiveError
				if !errors.As(e, &inc) || f.reads != 1 {
					t.Fatalf("reads=%d err=%v", f.reads, e)
				}
			}
		})
	}
}

// Return an internally consistent but stale generation at exactly one
// boundary. A correct later read must not hide a failed observation.
type outageReplayReader struct {
	Client
	offline  *cacheNodeFixture
	replayAt int
	old      []byte
	opens    int
}

func (r *outageReplayReader) ReadFile(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	data, op, err := r.Client.ReadFile(ctx, p)
	r.opens++
	if r.opens == 1 {
		r.old = append([]byte(nil), data...)
	}
	if r.opens == r.replayAt {
		state := r.offline.members["member1"].State
		if r.opens == 2 && state != 3 || r.opens == 3 && state != 1 {
			return nil, op, errors.New("unexpected cache member state")
		}
		return r.old, op, err
	}
	return data, op, err
}
func TestOutageRejectsOldGeneration(t *testing.T) {
	tc, _ := Lookup("cache.member_outage_overwrite_visibility")
	for i, phase := range []string{"v2", "recovered"} {
		t.Run(phase, func(t *testing.T) {
			node := newCacheNodeFixture()
			if e := node.Start(t.Context(), "member1"); e != nil {
				t.Fatal(e)
			}
			a := localClient{t.TempDir()}
			b := &outageReplayReader{Client: a, offline: node, replayAt: i + 2}
			l, _ := check.New(tc.Spec)
			c := &CaseContext{Client: a, Reader: b, CacheControl: node, Checks: l, Seed: 17, ConsistencyContract: "final-consistency", ConsistencyWindow: time.Millisecond}
			e := tc.Run(t.Context(), c)
			if e == nil || !strings.Contains(e.Error(), "reader-content/"+phase) || l.Finish().Status != report.Fail || node.members["member1"].State != 1 || b.opens != b.replayAt {
				t.Fatalf("expected stale %s rejection and member recovery, opens=%d err=%v", phase, b.opens, e)
			}
		})
	}
}

// Content and counters alone would also pass for five writes without unlink.
type cycleWriter struct {
	*refreshFixture
	sizes    []int
	removals []int
}

func (w *cycleWriter) WriteFile(ctx context.Context, p string, b []byte) (executor.OpResult, error) {
	w.sizes = append(w.sizes, len(b))
	return w.refreshFixture.WriteFile(ctx, p, b)
}

func (w *cycleWriter) Remove(ctx context.Context, p string) (executor.OpResult, error) {
	w.removals = append(w.removals, len(w.sizes))
	return w.refreshFixture.Remove(ctx, p)
}

func TestRefreshCycleSequence(t *testing.T) {
	const full = 64 << 10
	for _, layer := range []string{"local", "remote", "layered"} {
		t.Run(layer, func(t *testing.T) {
			tc, ok := Lookup("cache.refresh_" + layer + "_cycles")
			if !ok {
				t.Fatal("missing refresh cycles")
			}
			ledger, err := check.New(tc.Spec)
			if err != nil {
				t.Fatal(err)
			}
			c := refreshContext(t, ledger, tc.ID)
			writer := &cycleWriter{refreshFixture: c.Client.(*refreshFixture)}
			c.Client = writer
			if err := tc.Run(t.Context(), c); err != nil {
				t.Fatal(err)
			}
			want := []int{full, full, full, full, full}
			if layer != "local" {
				want[2] = full / 2
			}
			if !slices.Equal(writer.sizes, want) || !slices.Equal(writer.removals, []int{3}) {
				t.Fatalf("write sizes=%v, unlinks after writes %v", writer.sizes, writer.removals)
			}
		})
	}
}
