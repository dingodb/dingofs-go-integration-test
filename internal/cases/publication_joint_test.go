package cases

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

type jointFixture struct {
	swapped bool
	*publicationFixture
	SyncClient
	HeldFileClient
}

func (f *jointFixture) Stat(ctx context.Context, p string) (executor.FileMetadata, executor.OpResult, error) {
	m, op, e := f.publicationFixture.Stat(ctx, p)
	if fi, err := os.Lstat(filepath.Join(f.dir, p)); err == nil {
		m.Nlink = uint64(fi.Sys().(*syscall.Stat_t).Nlink)
	}
	return m, op, e
}
func (f *jointFixture) SyncInstanceDir(context.Context) (executor.OpResult, error) {
	return executor.OpResult{}, f.root.SyncInstanceDir()
}
func jointPublicationContext(t *testing.T, l *check.Ledger, id string) *CaseContext {
	if id == "data.overlap_serial" {
		return transitionContext(t, l, "data.overlap_ranges")
	}
	c := publicationContext(t, l)
	for k, v := range c.Clients {
		f := v.(*publicationFixture)
		c.Clients[k] = &jointFixture{false, f, &heldSyncClient{localClient: f.localClient}, &heldLocal{localClient: f.localClient}}
	}
	c.Client, c.Reader = c.Clients["client1"], c.Clients["client2"]
	c.Observations = &[]report.VisibilityObservation{}
	if strings.HasPrefix(id, "meta.swap_") {
		d := refreshContext(t, l, id)
		f := d.Cache.(*refreshFixture)
		f.localMetadata = c.Reader.(*jointFixture).localMetadata
		c.Cache, c.CacheQuietPeriod, c.JointPhases = f, d.CacheQuietPeriod, d.JointPhases
	}
	return c
}
func TestJointPublicationFaults(t *testing.T) {
	for _, tc := range Catalog() {
		role, fault := "client2", "old-tree"
		switch tc.ID {
		case "meta.publish_add":
			role, fault = "client3", "stale-root"
		case "meta.publish_delete":
			fault = "dropped-write"
		case "meta.swap_plain", "meta.swap_layered", "meta.swap_local":
		default:
			continue
		}
		t.Run(tc.ID, func(t *testing.T) {
			l, _ := check.New(tc.Spec)
			c := jointPublicationContext(t, l, tc.ID)
			c.Clients[role].(*jointFixture).fault = fault
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			if e := tc.Run(ctx, c); e == nil || ctx.Err() != nil || l.Finish().Status == report.Pass {
				t.Fatalf("fault %s escaped or timed out: %v", fault, e)
			}
		})
	}
}

// Return the right version during convergence, then regress at final check.
func (f *jointFixture) ReadFile(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	if f.fault == "old-tree" && p == "current/files/item-0047.bin" && !f.swapped {
		if _, err := os.Stat(filepath.Join(f.dir, "previous")); err == nil {
			f.swapped = true
			return f.treeLocal.ReadFile(ctx, p)
		}
	}
	return f.publicationFixture.ReadFile(ctx, p)
}

type mixedOverlap struct{ *transitionFixture }

func (m mixedOverlap) ReadAt(ctx context.Context, p string, off int64, n int) ([]byte, executor.OpResult, error) {
	data, op, e := m.transitionFixture.ReadAt(ctx, p, off, n)
	if len(data) == 2048 {
		data[0], data[1] = 0x31, 0x92
	}
	return data, op, e
}
func TestJointPublicationMixedOverlap(t *testing.T) {
	tc, _ := Lookup("data.overlap_serial")
	l, _ := check.New(tc.Spec)
	c := jointPublicationContext(t, l, tc.ID)
	c.Clients["client1"] = mixedOverlap{c.Clients["client1"].(*transitionFixture)}
	if e := tc.Run(t.Context(), c); e == nil || !strings.Contains(e.Error(), "mixed overlap") || l.Finish().Status != report.Fail {
		t.Fatalf("mixed writers accepted: %v", e)
	}
}

type scriptedReopen struct {
	publicationClient
	replies []string
}

func (s *scriptedReopen) ReadFile(context.Context, string) ([]byte, executor.OpResult, error) {
	v := s.replies[0]
	s.replies = s.replies[1:]
	if v == "missing" {
		return nil, executor.OpResult{Errno: int(syscall.ENOENT)}, nil
	}
	return []byte(v), executor.OpResult{Bytes: int64(len(v))}, nil
}
func TestJointPublicationSampling(t *testing.T) {
	for _, v := range []struct {
		name    string
		replies []string
		limit   time.Duration
		pass    bool
	}{
		{"transient", []string{"A", "missing", "B"}, time.Second, true},
		{"unknown", []string{"X"}, time.Second, false},
		{"wrong-length", []string{"BB"}, time.Second, false},
		{"missing-data", []string{""}, time.Second, false},
		{"late", []string{"B"}, time.Nanosecond, false},
	} {
		t.Run(v.name, func(t *testing.T) {
			obs := []report.VisibilityObservation{}
			c := &CaseContext{Observations: &obs}
			r := &scriptedReopen{replies: v.replies}
			e := sampleGenerations(t.Context(), c, r, time.Now(), v.limit, []string{"hot"}, [][]byte{{'A'}}, [][]byte{{'B'}})
			if (e == nil) != v.pass || len(obs) != len(v.replies) {
				t.Fatalf("observations=%v error=%v", obs, e)
			}
		})
	}
}
