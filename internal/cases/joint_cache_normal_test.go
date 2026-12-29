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
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestJointQuietReportsLateFillAndObjectTraffic(t *testing.T) {
	sample := func(n uint64) []byte {
		return withObjectMetrics(localStageRemoteMetrics(0, n, 65554, 2, 0, 0, 65554, 0), n, 18)
	}
	f := &cacheFixture{stats: [][]byte{sample(18), sample(65554)}}
	_, err := jointQuiet(context.Background(), &CaseContext{Cache: f, CacheQuietPeriod: time.Millisecond})
	var inconclusive *InconclusiveError
	if !errors.As(err, &inconclusive) || !strings.Contains(inconclusive.Reason, "cache_bytes=18->65554, object_get_bytes=18->65554") {
		t.Fatalf("expected both counter changes during quiet window, got %v", err)
	}
}

type jointNormalClient struct {
	localClient
	mode                             cachepath.JointMode
	write, load, hits, object, stage uint64
	expired                          bool
	bad                              bool
	badCount                         bool
	badAt, reads                     int
	names                            []string
}

func (f *jointNormalClient) Truncate(ctx context.Context, p string, n int64) (executor.OpResult, error) {
	return (localMetadata{f.localClient}).Truncate(ctx, p, n)
}
func (f *jointNormalClient) Stat(ctx context.Context, p string) (executor.FileMetadata, executor.OpResult, error) {
	return (localMetadata{f.localClient}).Stat(ctx, p)
}
func (f *jointNormalClient) ReadDir(ctx context.Context) ([]string, executor.OpResult, error) {
	return (localMetadata{f.localClient}).ReadDir(ctx)
}
func (f *jointNormalClient) Rename(ctx context.Context, a, b string) (executor.OpResult, error) {
	return (localMetadata{f.localClient}).Rename(ctx, a, b)
}

func jointSuccessContext(t *testing.T, id string, l *check.Ledger) *CaseContext {
	t.Helper()
	mode := cachepath.JointFillCTO
	if id == "cache.joint_remote_capacity_cycle" || strings.HasSuffix(id, "lazy_fill_read") || strings.HasSuffix(id, "node_read") {
		mode = cachepath.JointLazyCTO
	}
	if strings.Contains(id, "joint_remote_writeback_") {
		mode = cachepath.JointWriteback
	}
	f := &jointNormalClient{localClient: localClient{t.TempDir()}, mode: mode}
	control := &jointNormalController{newCacheNodeFixture(), f}
	_ = control.Start(context.Background(), "member1")
	var phases []cachepath.JointPhaseEvidence
	var usage []cachegroup.DiskUsageSnapshot
	bindings := []report.CacheBindingEvidence{{ExpectedGroup: "fixture", RenderedGroup: "fixture", MountID: 1}}
	var selected cachegroup.Controller = control
	if id == "cache.joint_remote_capacity_cycle" {
		selected = &capacityFixture{jointNormalController: control}
	}
	if mode == cachepath.JointWriteback {
		selected = &flushFixture{jointNormalController: control}
	}
	if strings.HasSuffix(id, "_restart") {
		selected = &restartFixture{flushFixture: selected.(*flushFixture), pending: strings.Contains(id, "pending")}
	}
	var nodeReads []cachegroup.NodeReadEvidence
	return &CaseContext{ClearEvidence: &cachepath.CacheClearEvidence{}, NodeReads: &nodeReads, Client: f, Cache: f, CacheControl: selected, Checks: l, JointPhases: &phases, CacheUsage: &usage, CacheBindings: &bindings, CacheQuietPeriod: time.Nanosecond,
		SingleRemount: func(context.Context, string, []byte) (Client, CacheClient, error) { return f, f, nil }}
}

func TestJointNormalCatalogContracts(t *testing.T) {
	for _, tc := range Catalog() {
		if tc.Execution.JointMode == "" {
			continue
		}
		t.Run(tc.ID, func(t *testing.T) {
			l, _ := check.New(tc.Spec)
			c := jointSuccessContext(t, tc.ID, l)
			err := tc.Run(context.Background(), c)
			if err != nil {
				t.Fatal(err)
			}
			if got := l.Finish(); got.Status != report.Pass {
				t.Fatalf("incomplete read/write contract: %+v", got)
			}
			if len(*c.JointPhases) < 3 {
				t.Fatal("missing measured phases")
			}
		})
	}
}

func (f *jointNormalClient) WriteFile(ctx context.Context, p string, b []byte) (executor.OpResult, error) {
	f.names = append(f.names, p)
	r, e := f.localClient.WriteFile(ctx, p, b)
	if e == nil {
		if f.mode == cachepath.JointWriteback {
			f.stage += uint64(len(b))
		} else {
			f.object += uint64(len(b))
			if f.mode == cachepath.JointFillCTO {
				f.write += uint64(len(b))
			}
		}
	}
	return r, e
}

func TestJointNormalYAMLParametersAndVerifiedBytes(t *testing.T) {
	for _, original := range Catalog() {
		if original.Execution.JointMode == "" {
			continue
		}
		t.Run(original.ID, func(t *testing.T) {
			scenario := strings.TrimPrefix(original.ID, "cache.joint_remote_")
			path := "definitions/cache/joint_remote_" + scenario + ".yaml"
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			changed := strings.ReplaceAll(string(raw), "filename: payload", "filename: custom.bin")
			changed = strings.ReplaceAll(changed, "version_size: 64KiB", "version_size: 8KiB")
			// The capacity fixture has a fixed seed file and pressure model.
			// Reject overrides independently before exercising the original YAML.
			if scenario == "capacity_cycle" {
				for _, invalid := range []string{changed, strings.Replace(string(raw), "version_size: 32KiB", "version_size: 8KiB", 1)} {
					if _, err := CompileDefinition(path, []byte(invalid)); err == nil || !strings.Contains(err.Error(), "capacity cycle requires payload at 32KiB") {
						t.Fatalf("expected fixed capacity parameters, got %v", err)
					}
				}
				changed = string(raw)
			}
			catalog, err := LoadCatalog(fstest.MapFS{path: &fstest.MapFile{Data: []byte(changed)}}, map[string]Registration{original.ID: registrations[original.ID]})
			if err != nil {
				t.Fatal(err)
			}
			l, _ := check.New(original.Spec)
			c := jointSuccessContext(t, original.ID, l)
			err = catalog[0].Run(context.Background(), c)
			if err != nil && scenario != "writeback_flush" {
				t.Fatal(err)
			}
			for i, name := range c.Client.(*jointNormalClient).names {
				expected := "custom.bin"
				if scenario == "capacity_cycle" {
					expected = "payload"
					if i > 0 {
						expected = fmt.Sprintf("candidate-%d", i)
					}
				}
				if name != expected {
					t.Fatalf("parameter ignored: %s", name)
				}
			}
			want := int64(2 * 8192)
			switch scenario {
			case "fill_write_read":
				want = 2 * (16 << 20)
			case "expire_refill":
				want = 3 * (16 << 20)
			case "capacity_cycle":
				want = 2 * (32 << 10)
				if got := len(*c.NodeReads); got != 2*72+2 {
					t.Fatalf("expected cold and warm reads plus refetch and hit, got %d", got)
				}
			case "direct_read":
				want = 2 * (1<<20 + 1)
			case "repeated_hit":
				want = 5 * 8192
			case "overwrite_refresh", "rename_visibility":
				want = 3 * 8192
			}
			if got := l.Finish().VerifiedBytes; got != want {
				t.Fatalf("verified bytes=%d want=%d", got, want)
			}
		})
	}
}
func (f *jointNormalClient) ReadFileDirect(ctx context.Context, p string) ([]byte, executor.OpResult, error) {
	f.reads++
	b, r, e := f.localClient.ReadFile(ctx, p)
	if e == nil {
		f.load += uint64(len(b))
		f.hits++
		if (f.bad || f.badAt == f.reads) && len(b) > 0 {
			b[0] ^= 1
		}
	}
	if f.badCount {
		r.Bytes--
	}
	return b, r, e
}

func TestJointNormalSecondReadNeverRetriesCorruption(t *testing.T) {
	for _, tc := range Catalog() {
		if tc.Execution.JointMode == "" {
			continue
		}
		t.Run(tc.ID, func(t *testing.T) {
			l, _ := check.New(tc.Spec)
			c := jointSuccessContext(t, tc.ID, l)
			f := c.Client.(*jointNormalClient)
			f.badAt = 2
			if err := tc.Run(context.Background(), c); err == nil || l.Finish().Status != report.Fail || f.reads != 2 {
				t.Fatalf("corrupt read not immediately failed: err=%v reads=%d", err, f.reads)
			}
		})
	}
}

type gradualJointFill struct {
	*jointNormalClient
	samples int
}

func (f *gradualJointFill) CacheStats(ctx context.Context) ([]byte, executor.OpResult, error) {
	if f.write == 0 {
		return f.jointNormalClient.CacheStats(ctx)
	}
	f.samples++
	total := f.write
	if f.samples < 4 {
		f.write = total * uint64(f.samples) / 4
	}
	raw, op, err := f.jointNormalClient.CacheStats(ctx)
	f.write = total
	return raw, op, err
}
func TestJointNormalGradualFillConverges(t *testing.T) {
	tc, _ := Lookup("cache.joint_remote_fill_write_read")
	l, _ := check.New(tc.Spec)
	c := jointSuccessContext(t, tc.ID, l)
	f := &gradualJointFill{jointNormalClient: c.Client.(*jointNormalClient)}
	c.Client, c.Cache = f, f
	if err := tc.Run(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	if f.samples < 5 {
		t.Fatal("fill did not settle")
	}
}
func TestJointNormalRejectsInconsistentReadCount(t *testing.T) {
	tc, _ := Lookup("cache.joint_remote_fill_write_read")
	l, _ := check.New(tc.Spec)
	c := jointSuccessContext(t, tc.ID, l)
	c.Client.(*jointNormalClient).badCount = true
	if err := tc.Run(context.Background(), c); err == nil {
		t.Fatal("inconsistent read count accepted")
	}
}
func (f *jointNormalClient) Identity() executor.Identity {
	return executor.Identity{HostID: "host", MountID: 1, Source: "fixture", Root: "/"}
}
func (f *jointNormalClient) CacheStats(context.Context) ([]byte, executor.OpResult, error) {
	raw := fmt.Sprintf(`dingo_version: v1
dingofs_remote_cache_cluster_range_total_bytes: %d
dingofs_remote_cache_hit_count: %d
dingofs_remote_cache_miss_count: 0
dingofs_disk_cache_group_load_total_bytes: 0
dingofs_disk_cache_group_stage_total_bytes: 0
dingofs_disk_cache_group_cache_total_bytes: 0
dingofs_remote_cache_cluster_cache_total_bytes: %d
dingofs_remote_cache_cluster_put_total_bytes: %d
dingofs_block_read_block_bps_total_count: 0
dingofs_block_write_block_bps_total_count: %d
`, f.load, f.hits, f.write, f.stage, f.object)
	return []byte(raw), executor.OpResult{}, nil
}

type jointNormalController struct {
	*cacheNodeFixture
	client *jointNormalClient
}

func (f *jointNormalController) DiskUsage(context.Context, string) (cachegroup.DiskUsageSnapshot, error) {
	n := f.client.write
	if f.client.expired && f.client.reads == 1 {
		n = 0
	}
	return cachegroup.DiskUsageSnapshot{SessionID: "owned", MemberID: "member1", StartToken: "process1", Endpoint: "e", GroupName: "g", CapturedAt: time.Now(), Bytes: map[int]uint64{0: n}}, nil
}

type sequenceJointUsage struct {
	*jointNormalController
	snapshots []cachegroup.DiskUsageSnapshot
}

func (f *sequenceJointUsage) DiskUsage(context.Context, string) (cachegroup.DiskUsageSnapshot, error) {
	s := f.snapshots[0]
	if len(f.snapshots) > 1 {
		f.snapshots = f.snapshots[1:]
	}
	return s, nil
}
func TestJointNormalUsageGrowthIdentityAndDeadline(t *testing.T) {
	base := cachegroup.DiskUsageSnapshot{SessionID: "s", MemberID: "m", StartToken: "p", Endpoint: "e", GroupName: "g", CapturedAt: time.Now(), Bytes: map[int]uint64{0: 100, 1: 200}}
	for _, kind := range []string{"growth", "identity", "missing-directory", "decrease", "deadline"} {
		t.Run(kind, func(t *testing.T) {
			after := base
			after.CapturedAt = base.CapturedAt.Add(time.Second)
			after.Bytes = map[int]uint64{0: 101, 1: 200}
			switch kind {
			case "identity":
				after.StartToken = "other"
			case "missing-directory":
				after.Bytes = map[int]uint64{0: 101}
			case "decrease":
				after.Bytes[1] = 199
			case "deadline":
				after = base
			}
			var evidence []cachegroup.DiskUsageSnapshot
			c := &CaseContext{CacheUsage: &evidence, CacheControl: &sequenceJointUsage{snapshots: []cachegroup.DiskUsageSnapshot{after}}}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
			defer cancel()
			err := waitJointUsage(ctx, c, base, 0)
			if (err == nil) != (kind == "growth") {
				t.Fatalf("unexpected result: %v", err)
			}
			if len(evidence) == 0 {
				t.Fatal("missing usage evidence")
			}
		})
	}
}

func TestJointNormalReferenceHandlers(t *testing.T) {
	for _, scenario := range []string{"fill_write_read", "lazy_fill_read", "repeated_hit", "direct_read"} {
		for _, bad := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/bad=%v", scenario, bad), func(t *testing.T) {
				mode := cachepath.JointFillCTO
				if scenario == "lazy_fill_read" {
					mode = cachepath.JointLazyCTO
				}
				f := &jointNormalClient{localClient: localClient{t.TempDir()}, mode: mode, bad: bad}
				control := &jointNormalController{newCacheNodeFixture(), f}
				_ = control.Start(context.Background(), "member1")
				tc, _ := Lookup("cache.joint_remote_" + scenario)
				l, _ := check.New(tc.Spec)
				var phases []cachepath.JointPhaseEvidence
				var usage []cachegroup.DiskUsageSnapshot
				bindings := []report.CacheBindingEvidence{{ExpectedGroup: "fixture", RenderedGroup: "fixture", MountID: 1}}
				c := &CaseContext{NodeReads: &[]cachegroup.NodeReadEvidence{}, Client: f, Cache: f, CacheControl: control, Checks: l, JointPhases: &phases, CacheUsage: &usage, CacheBindings: &bindings, CacheQuietPeriod: time.Nanosecond}
				err := runJointNormal(context.Background(), c, scenario, mode)
				if bad && err == nil {
					t.Fatal("corrupt payload passed")
				}
				if !bad && err != nil {
					t.Fatal(err)
				}
				if !bad && len(phases) < 3 {
					t.Fatalf("phase evidence missing: %v", phases)
				}
			})
		}
	}
}

func TestMemberQuietWindowRejectsUnrelatedGrowth(t *testing.T) {
	base := cachegroup.DiskUsageSnapshot{SessionID: "s", MemberID: "m", StartToken: "pid", GroupName: "g", Endpoint: "e", CapturedAt: time.Now(), Bytes: map[int]uint64{0: 1}}
	later := base
	later.CapturedAt = base.CapturedAt.Add(time.Second)
	if err := stableUsage(base, later); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*cachegroup.DiskUsageSnapshot){
		func(s *cachegroup.DiskUsageSnapshot) { s.Bytes = map[int]uint64{0: 2} },
		func(s *cachegroup.DiskUsageSnapshot) { s.GroupName = "other" },
		func(s *cachegroup.DiskUsageSnapshot) { s.Endpoint = "other" },
		func(s *cachegroup.DiskUsageSnapshot) { s.CapturedAt = s.CapturedAt.Add(-time.Second) },
	} {
		next := later
		change(&next)
		var inconclusive *InconclusiveError
		if !errors.As(stableUsage(base, next), &inconclusive) {
			t.Fatal(next)
		}
	}
}
