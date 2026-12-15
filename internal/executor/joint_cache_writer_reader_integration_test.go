package executor_test

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/runner"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type jointCacheController struct {
	cachegroup.Controller
	state   int
	locked  bool
	actions []string
	driver  *matrixDriver
	stopped func() bool
	t       *testing.T
}

func (c *jointCacheController) Evidence() cachegroup.SessionEvidence {
	return cachegroup.SessionEvidence{SessionID: "owned-session", GroupName: "owned-cache", Resources: []cachegroup.NodeResource{{Role: "member1", MemberID: "member1"}}}
}
func (c *jointCacheController) Wait(_ context.Context, w cachegroup.Expectation) (cachegroup.Snapshot, error) {
	if w.GroupName == "" {
		w.GroupName = "owned-cache"
	}
	s := cachegroup.Snapshot{GroupName: "owned-cache", Members: []cachegroup.Member{{ID: "member1", GroupName: "owned-cache", State: c.state, Locked: &c.locked}}}
	return s, cachegroup.CheckSnapshot(s, w)
}
func (c *jointCacheController) RunProcessFault(ctx context.Context, role string, work, verify func(context.Context) error) (err error) {
	defer func() {
		recovery := context.WithoutCancel(ctx)
		if startErr := c.Start(recovery, role); startErr != nil {
			err = startErr
		} else if err == nil {
			err = verify(recovery)
		}
	}()
	if err = c.Kill(ctx, role); err != nil {
		return err
	}
	return work(ctx)
}

func (c *jointCacheController) Kill(context.Context, string) error {
	c.actions = append(c.actions, "kill")
	c.state = 3
	return nil
}
func (c *jointCacheController) Unlock(context.Context, string) error {
	c.actions = append(c.actions, "unlock")
	c.locked = false
	return nil
}
func (c *jointCacheController) Start(context.Context, string) error {
	c.actions = append(c.actions, "restart")
	c.state = 1
	c.locked = true
	return nil
}
func (c *jointCacheController) Close(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if c.stopped != nil && !c.stopped() || c.stopped == nil && (c.driver == nil || len(c.driver.stops) != 1) {
		c.t.Error("cache closed before client")
	}
	c.actions = append(c.actions, "close")
	return nil
}

func TestJointManagedCacheFaultWithRealHelper(t *testing.T)     { runJointHelper(t, false) }
func TestJointDualManagedCacheFaultWithRealHelper(t *testing.T) { runJointHelper(t, true) }
func runJointHelper(t *testing.T, twoClients bool) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "joint-fixture")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	root := t.TempDir()
	input := fmt.Sprintf(`version: 3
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
      work_root: "%s"
  remote_cache:
    isolated_pools:
      test:
        nodes:
          n1: {binary: /fixture/cache, work_root: "%s/cache", listen_ip: 127.0.0.1, listen_port: 51020}
        group_prefix: test
        cluster_id: fixture
        dingo_binary: /fixture/dingo
profiles:
  remote: {cache_store: none, enable_cache: false, enable_stage: true, cache_group_ref: subject, vfs_data_writeback: false, fill_group_cache: true}
groups:
  fault:
    clients:
      client1: {profile: remote, dummy_server_port: 52001}
    resources:
      cache:
        subject: {mode: isolated, pool: test, scope: group, members: [member1], initial_online: [member1]}
    cases: [cache.member_outage_read]
run: {output: "%s/output", jobs: 4, group_jobs: 2, timeout: 2m}
`, root, root, root)
	if twoClients {
		input = strings.Replace(input, "      client1: {profile: remote, dummy_server_port: 52001}", "      client1: {profile: remote, dummy_server_port: 52001}\n      client2: {profile: remote, dummy_server_port: 52002}", 1)
		input = strings.Replace(input, "    resources:", "    consistency_contract: final-consistency\n    resources:", 1)
		input = strings.Replace(input, "cache.member_outage_read", "cache.member_outage_overwrite_visibility", 1)
		shared := filepath.Join(root, "shared")
		if err := os.Mkdir(shared, 0700); err != nil {
			t.Fatal(err)
		}
		for _, role := range []string{"client1", "client2"} {
			if err := os.Symlink(shared, filepath.Join(root, role)); err != nil {
				t.Fatal(err)
			}
		}
	}
	path := filepath.Join(root, "run.yaml")
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	controller := &jointCacheController{state: 1, locked: true, t: t}
	engine := runner.Engine{
		CacheFactory: func(context.Context, cachegroup.SessionOptions) (cachegroup.Controller, error) {
			controller.actions = append(controller.actions, "create")
			return controller, nil
		},
		DriverFactory: func(g environment.GroupSpec) environment.Driver {
			if g.Profiles["remote"].CacheGroup != "owned-cache" {
				t.Fatal("dynamic cache binding missing")
			}
			if twoClients {
				d := &remountDriver{base: root}
				controller.stopped = func() bool { return d.starts == 2 && d.stops == 2 }
				return d
			}
			controller.driver = &matrixDriver{root: root}
			return controller.driver
		},
	}
	bin, _ := os.Executable()
	r, err := engine.Run(context.Background(), runner.Options{AllowProcessFault: true, ConfigPath: path, GroupName: "fault", HelperPath: bin})
	if err != nil || !r.Passed() {
		t.Fatalf("joint case failed: err=%v cases=%+v groups=%+v cleanup=%v", err, r.Cases, r.Groups, r.CleanupErrors)
	}
	if !reflect.DeepEqual(controller.actions, []string{"create", "kill", "unlock", "restart", "close"}) {
		t.Fatal(controller.actions)
	}
	if r.Groups[0].Jobs != 1 || r.PeakGroupJobs != 1 || r.Cases[0].CacheSession == nil || r.EnvironmentLock.Status != "ready" {
		t.Fatalf("missing serialized evidence: %+v", r.Groups)
	}
}
