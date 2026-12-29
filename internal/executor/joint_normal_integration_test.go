package executor_test

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/evidence"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

const normalStats = `dingo_version: fixture
dingofs_vfs_read_bps_total_count: 0
dingofs_remote_cache_cluster_range_total_bytes: 0
dingofs_remote_cache_hit_count: 0
dingofs_remote_cache_miss_count: 0
dingofs_disk_cache_group_load_total_bytes: 0
dingofs_disk_cache_group_stage_total_bytes: 0
dingofs_disk_cache_group_cache_total_bytes: 0
dingofs_remote_cache_cluster_cache_total_bytes: 0
dingofs_remote_cache_cluster_put_total_bytes: 0
dingofs_block_read_block_bps_total_count: 0
dingofs_block_write_block_bps_total_count: 0
`

type normalRemountDriver struct {
	root          string
	starts, stops int
	failStop      bool
}

func (d *normalRemountDriver) Start(_ context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	d.starts++
	id := uint64(98 + d.starts)
	for name, data := range map[string]string{".fixture-mount-id": strconv.FormatUint(id, 10), ".fixture-joint-normal": "", ".stats": normalStats} {
		if err := os.WriteFile(filepath.Join(d.root, name), []byte(data), 0600); err != nil {
			return environment.Resource{}, err
		}
	}
	mount := filepath.Join(d.root, fmt.Sprintf("mount-%d", d.starts))
	if err := os.Symlink(d.root, mount); err != nil {
		return environment.Resource{}, err
	}
	r := environment.Resource{Kind: "fixture-client", ID: g.SessionID, Role: c.Role, Path: mount, PID: 1000 + d.starts, MountID: id, HostID: "fixture-host", StartToken: fmt.Sprint(d.starts), Owned: true, CacheGroup: g.Profiles[c.Profile].CacheGroup}
	r.Identity = executor.Identity{MountID: id, Root: "/", FSType: "fuse.dingofs", Source: "DingoFS:fixture", Device: fmt.Sprintf("0:%d", id), HostID: r.HostID}
	return r, nil
}
func (d *normalRemountDriver) Ready(_ context.Context, r environment.Resource) (environment.Resource, error) {
	return r, nil
}
func (d *normalRemountDriver) Stop(context.Context, environment.Resource) error {
	d.stops++
	if d.failStop {
		return fmt.Errorf("injected stop failure")
	}
	return nil
}

type normalUsageController struct {
	*jointCacheController
	root string
}

func (c *normalUsageController) DiskUsage(context.Context, string) (cachegroup.DiskUsageSnapshot, error) {
	raw, err := os.ReadFile(filepath.Join(c.root, ".stats"))
	if err != nil {
		return cachegroup.DiskUsageSnapshot{}, err
	}
	var n uint64
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "dingofs_remote_cache_cluster_cache_total_bytes:") {
			n, _ = strconv.ParseUint(strings.TrimSpace(strings.SplitN(line, ":", 2)[1]), 10, 64)
		}
	}
	return cachegroup.DiskUsageSnapshot{Endpoint: "127.0.0.1:51020", GroupName: "test", CapturedAt: time.Now(), SessionID: "owned-session", MemberID: "member1", StartToken: "cache-process", Bytes: map[int]uint64{0: n}}, nil
}

func TestJointNormalRemountWithRealHelper(t *testing.T) {
	for _, failStop := range []bool{false, true} {
		t.Run(fmt.Sprint(failStop), func(t *testing.T) {
			t.Setenv("DINGOFS_ENVIRONMENT_ID", "joint-normal-fixture")
			t.Setenv("DINGOFS_TEST_FIXTURE_DINGOFS", "1")
			t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
			root := t.TempDir()
			d := &normalRemountDriver{root: root, failStop: failStop}
			base := &jointCacheController{state: 1, locked: true, t: t, stopped: func() bool { return d.stops == 2 }}
			controller := &normalUsageController{base, root}
			conf := fmt.Sprintf(`version: 3
environment:
  mode: managed
  driver: dingofs
  filesystem: {mode: existing, name: fixture}
  dingo_binary: `+fixtureDingo(t)+`
  mds: ["127.0.0.1:6700"]
  clients:
    instances: {client1: {}, client2: {}, client3: {}}
    settings:
      binary: /fixture/client
      work_root: %s/work
  remote_cache:
    isolated_pools:
      test:
        nodes:
          n1: {binary: /fixture/cache, work_root: %s/cache, listen_ip: 127.0.0.1, listen_port: 51020}
        group_prefix: test
        cluster_id: fixture
        dingo_binary: /fixture/dingo
profiles:
  remote: {cache_store: none, enable_cache: false, enable_stage: true, cache_group_ref: subject, vfs_data_writeback: false, fill_group_cache: true}
groups:
  normal:
    clients:
      client1: {profile: remote, dummy_server_port: 52001}
    resources:
      cache:
        subject: {mode: isolated, pool: test, scope: group, members: [member1], initial_online: [member1]}
    cases: [cache.joint_remote_remount_persistence]
run: {output: %s/output, jobs: 1, timeout: 20s}
`, root, root, root)
			path := filepath.Join(root, "config.yaml")
			if err := os.WriteFile(path, []byte(conf), 0600); err != nil {
				t.Fatal(err)
			}
			engine := runner.Engine{CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) {
				return controller, nil
			}, DriverFactory: func(environment.GroupSpec) environment.Driver { return d }}
			bin, _ := os.Executable()
			r, err := engine.Run(context.Background(), runner.Options{ConfigPath: path, GroupName: "normal", HelperPath: bin})
			if err != nil || len(r.Cases) != 1 {
				t.Fatalf("run: %v %+v", err, r)
			}
			instance := filepath.Join(root, ".dingofs-test", r.RunID, r.Cases[0].InstanceID)
			if failStop {
				if r.Cases[0].Status != report.Error || len(r.CleanupErrors) == 0 || len(base.actions) != 0 {
					t.Fatalf("unsafe cleanup: %+v actions=%v", r, base.actions)
				}
				if _, err := os.Stat(instance); err != nil {
					t.Fatalf("lost retained payload: %v", err)
				}
				return
			}
			c := r.Cases[0]
			requireHelperStep(t, c, "read", "client1", "read_direct")
			requireHelperStep(t, c, "initial-read", "client1", "read_direct")
			requireHelperStep(t, c, "remount", "client1", "close")
			requireHelperStep(t, c, "remount", "client1", "hello")
			requireHelperStep(t, c, "cleanup", "client1", "remove")
			if !r.Passed() || d.starts != 2 || d.stops != 2 || len(c.CacheBindings) != 2 || len(c.JointPhases) != 3 {
				t.Fatalf("remount: %+v starts=%d stops=%d", r, d.starts, d.stops)
			}
			for i, wantStep := range []string{"write", "initial-read", "read"} {
				if got := c.JointPhases[i].StepID; got != wantStep {
					t.Fatalf("joint phase %d step_id=%q, want %q", i, got, wantStep)
				}
			}
			if c.CacheBindings[0].MountID == c.CacheBindings[1].MountID || c.JointPhases[1].Before.Read.Epoch == c.JointPhases[2].Before.Read.Epoch {
				t.Fatal("stale mount or metric epoch")
			}
			if _, err := os.Stat(instance); !os.IsNotExist(err) {
				t.Fatalf("reclaimed directory not cleaned: %v", err)
			}
			for _, change := range []func(*report.CaseResult){
				func(v *report.CaseResult) { v.JointPhases[2].After.Read.Meter.VFSBytes += 65536 },
				func(v *report.CaseResult) { v.JointPhases[2].Path = "neighbour" },
				func(v *report.CaseResult) { v.JointPhases[2].Before = v.JointPhases[1].Before },
				func(v *report.CaseResult) { v.JointPhases = v.JointPhases[:2] },
			} {
				v := c
				v.JointPhases = slices.Clone(c.JointPhases)
				change(&v)
				if err := evidence.Verdict(r, v); err == nil {
					t.Fatal("accepted foreign or missing remount evidence")
				}
			}
			if len(base.actions) != 1 || base.actions[0] != "close" {
				t.Fatalf("cache cleanup: %v", base.actions)
			}
		})
	}
}
