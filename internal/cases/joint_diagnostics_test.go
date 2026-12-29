package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func (f *jointNormalController) NodeReadSnapshot(context.Context, string) (cachegroup.NodeReadSnapshot, error) {
	s := cachegroup.NodeReadSnapshot{SessionID: "owned", MemberID: "member1", StartToken: "process1", Version: "v1"}
	if f.client.mode == cachepath.JointFillCTO {
		s.Hits = uint64(f.client.reads)
		if f.client.expired && f.client.reads >= 2 {
			s.Hits--
			s.Misses = 1
			s.GetRequests = 1
			s.GetBytes = f.client.object
		}
		return s, nil
	}
	if f.client.reads >= 1 {
		s.GetBytes = f.client.object
		s.Misses, s.GetRequests = 1, 1
		s.Hits = uint64(f.client.reads - 1)
	}
	return s, nil
}

type diskResetFixture struct {
	*jointNormalController
	samples int
}

func (f *diskResetFixture) NodeReadSnapshot(ctx context.Context, role string) (cachegroup.NodeReadSnapshot, error) {
	s, err := f.jointNormalController.NodeReadSnapshot(ctx, role)
	f.samples++
	s.Disks = []cachegroup.DiskReadCounters{{Hits: 4, Misses: s.Misses}, {Hits: 2 + s.Hits}}
	if f.samples > 3 {
		// Between the cold and warm windows one counter resets, but the sum is stable.
		s.Disks[0].Hits--
		s.Disks[1].Hits++
	}
	s.Hits += 6
	return s, err
}

func TestNodeReadRejectsDiskCounterResetBetweenWindows(t *testing.T) {
	for _, tc := range Catalog() {
		if tc.ID != "cache.joint_remote_node_read" {
			continue
		}
		ledger, _ := check.New(tc.Spec)
		c := jointSuccessContext(t, tc.ID, ledger)
		c.CacheControl = &diskResetFixture{jointNormalController: c.CacheControl.(*jointNormalController)}
		err := tc.Run(context.Background(), c)
		var inconclusive *InconclusiveError
		if !errors.As(err, &inconclusive) || !strings.Contains(inconclusive.Reason, "between reads") {
			t.Fatalf("counter reset not reported: %v", err)
		}
		return
	}
	t.Fatal("missing node read case")
}

type restartFixture struct {
	*flushFixture
	pending, restarted, missWindow, keepToken bool
}

func (f *restartFixture) RunProcessFaultWhen(ctx context.Context, role string, guard, workload, verify func(context.Context) error) error {
	if err := guard(ctx); err != nil {
		return err
	}
	return f.RunProcessFault(ctx, role, workload, func(ctx context.Context) error {
		f.restarted = true
		return verify(ctx)
	})
}
func (f *restartFixture) FlushSnapshot(ctx context.Context, role string) (cachegroup.FlushSnapshot, error) {
	s, err := f.flushFixture.FlushSnapshot(ctx, role)
	if f.restarted && !f.keepToken {
		s.StartToken = "process2"
	}
	if f.pending && !f.restarted && !f.missWindow && s.SuccessBytes > 0 {
		s.StageBlocks[0] = 1
		s.SuccessBytes, s.SuccessRequests = 0, 0
	}
	if !f.pending && f.restarted {
		s.SuccessBytes, s.SuccessRequests = 0, 0
	}
	return s, err
}

type layeredFixture struct {
	*jointNormalClient
	local     uint64
	skipLocal bool
}

func (f *layeredFixture) ReadFileDirect(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	b, r, e := f.jointNormalClient.ReadFileDirect(ctx, p)
	if f.reads == 2 && !f.skipLocal {
		f.local += uint64(len(b))
		f.load -= uint64(len(b))
		f.hits--
	}
	return b, r, e
}
func (f *layeredFixture) CacheStats(ctx context.Context) ([]byte, executor.OpResult, error) {
	raw, r, e := f.jointNormalClient.CacheStats(ctx)
	raw = withLayeredMeters(raw, f.load+f.local, 0)
	return []byte(strings.Replace(string(raw), "group_load_total_bytes: 0", fmt.Sprintf("group_load_total_bytes: %d", f.local), 1) + "dingofs_disk_cache_0_stage_blocks: 0\n"), r, e
}
func layeredSuccessContext(t *testing.T, l *check.Ledger) *CaseContext {
	c := jointSuccessContext(t, "cache.layered_read", l)
	f := &layeredFixture{jointNormalClient: c.Client.(*jointNormalClient)}
	c.Client, c.Cache = f, f
	c.ClearEvidence = &cachepath.CacheClearEvidence{}
	c.ClearLocalCache = func(context.Context) (cachepath.CacheClearEvidence, error) {
		return cachepath.CacheClearEvidence{Port: 1234, BeforeBytes: 65536, FlagsRestored: true}, nil
	}
	return c
}
func TestLayeredRejectsFallbackAndStaleBytes(t *testing.T) {
	tc, _ := Lookup("cache.layered_read")
	for _, kind := range []string{"fallback", "corrupt", "clear"} {
		t.Run(kind, func(t *testing.T) {
			l, _ := check.New(tc.Spec)
			c := layeredSuccessContext(t, l)
			f := c.Client.(*layeredFixture)
			switch kind {
			case "fallback":
				f.skipLocal = true
			case "corrupt":
				f.badAt = 4
			case "clear":
				c.ClearLocalCache = func(context.Context) (cachepath.CacheClearEvidence, error) {
					return cachepath.CacheClearEvidence{}, nil
				}
			}
			if err := tc.Run(context.Background(), c); err == nil || l.Finish().Status != report.Fail {
				t.Fatal("false pass", err)
			}
		})
	}
}
func TestRestartWindowAndIdentity(t *testing.T) {
	for _, kind := range []string{"missed", "identity", "backend-error"} {
		t.Run(kind, func(t *testing.T) {
			tc, _ := Lookup("cache.joint_remote_writeback_pending_restart")
			if !tc.Execution.ProcessFault() {
				t.Fatal("missing process fault authorization")
			}
			l, _ := check.New(tc.Spec)
			c := jointSuccessContext(t, tc.ID, l)
			f := c.CacheControl.(*restartFixture)
			f.missWindow = kind == "missed"
			f.keepToken = kind == "identity"
			f.invalid = kind == "backend-error"
			err := tc.Run(context.Background(), c)
			var inc *InconclusiveError
			if err == nil || kind != "backend-error" && !errors.As(err, &inc) || f.restarted != (kind == "identity") || f.client.reads != 0 {
				t.Fatalf("err=%v restarted=%v reads=%d", err, f.restarted, f.client.reads)
			}
		})
	}
}
