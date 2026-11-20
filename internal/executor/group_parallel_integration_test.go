package executor_test

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/runner"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type parallelGroupDriver struct {
	matrixDriver
	entered chan<- string
	release <-chan struct{}
}

func (d *parallelGroupDriver) Start(ctx context.Context, g environment.GroupSpec, c environment.ClientSpec) (environment.Resource, error) {
	d.entered <- g.ID
	select {
	case <-d.release:
	case <-ctx.Done():
		return environment.Resource{}, ctx.Err()
	}
	return d.matrixDriver.Start(ctx, g, c)
}

func TestFixedClientGroupsSerializeAndKeepReportOrder(t *testing.T) {
	runManagedGroupsParallel(t, false)
}
func TestDynamicManagedGroupsRunInParallelAndReportPorts(t *testing.T) {
	runManagedGroupsParallel(t, true)
}
func runManagedGroupsParallel(t *testing.T, dynamic bool) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	root, output := t.TempDir(), t.TempDir()
	entered, release := make(chan string, 2), make(chan struct{})
	var mu sync.Mutex
	drivers := map[string]*parallelGroupDriver{}
	engine := runner.Engine{DriverFactory: func(g environment.GroupSpec) environment.Driver {
		d := &parallelGroupDriver{matrixDriver: matrixDriver{root: root}, entered: entered, release: release}
		mu.Lock()
		drivers[g.ID] = d
		mu.Unlock()
		return d
	}}
	config := fmt.Sprintf(`version: 3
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
      work_root: %s
profiles:
  baseline: {cache_store: disk, enable_cache: false, enable_stage: false, cache_group: "", vfs_data_writeback: false}
groups:
  first:
    clients:
      client1: {profile: baseline, work_root: "%s/first", dummy_server_port: 12001}
    cases: [fs.smoke]
  second:
    clients:
      client1: {profile: baseline, work_root: "%s/second", dummy_server_port: 12002}
    cases: [data.overwrite]
suites:
  parallel: {groups: [first, second]}
run: {output: "%s", group_jobs: 2, jobs: 1, timeout: 10s}
`, root, root, root, output)
	if dynamic {
		l, e := net.Listen("tcp4", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		p := l.Addr().(*net.TCPAddr).Port
		l.Close()
		if p > 65520 {
			p = 65000
		}
		config = strings.Replace(config, "    settings:\n", fmt.Sprintf("    settings:\n      runtime: {ports: {range: [%d, %d]}}\n", p, p+10), 1)
		config = strings.Replace(config, fmt.Sprintf(", work_root: %q, dummy_server_port: 12001", root+"/first"), "", 1)
		config = strings.Replace(config, fmt.Sprintf(", work_root: %q, dummy_server_port: 12002", root+"/second"), "", 1)
	}
	path := filepath.Join(root, "run.yaml")
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	bin, _ := os.Executable()
	gateDone := make(chan bool, 1)
	go func() {
		timer := time.NewTimer(5 * time.Second)
		defer timer.Stop()
		if !dynamic {
			select {
			case <-entered:
			case <-timer.C:
				close(release)
				gateDone <- false
				return
			}
			select {
			case <-entered:
				close(release)
				gateDone <- false
				return
			case <-time.After(200 * time.Millisecond):
			}
			close(release)
			select {
			case <-entered:
				gateDone <- true
			case <-timer.C:
				gateDone <- false
			}
			return
		}
		for i := 0; i < 2; i++ {
			select {
			case <-entered:
			case <-timer.C:
				close(release)
				gateDone <- false
				return
			}
		}
		close(release)
		gateDone <- true
	}()
	r, err := engine.Run(context.Background(), runner.Options{ConfigPath: path, SuiteName: "parallel", HelperPath: bin})
	if err != nil {
		t.Fatal(err)
	}
	if !<-gateDone {
		t.Fatal("group preparations violated expected concurrency")
	}
	if !r.Passed() || !r.SuiteComplete || len(r.Groups) != 2 || len(r.Cases) != 2 {
		t.Fatalf("report: %+v", r)
	}
	if dynamic {
		a, b := r.Groups[0].ClientPorts["client1"], r.Groups[1].ClientPorts["client1"]
		if a == 0 || b == 0 || a == b {
			t.Fatalf("runtime port evidence missing or duplicate: %d %d", a, b)
		}
		if r.Environment["first.client_port_leases"] == "" || r.Environment["second.client_port_leases"] == "" {
			t.Fatal("lease evidence missing")
		}
	}
	if !dynamic && r.PeakGroupJobs != 1 {
		t.Fatalf("fixed client shared concurrently: peak=%d", r.PeakGroupJobs)
	}
	for i, id := range []string{"first", "second"} {
		if r.Groups[i].GroupID != id || r.Cases[i].GroupID != id || r.Groups[i].CloseCount != 1 {
			t.Fatalf("order/cleanup: %+v", r.Groups)
		}
		if len(drivers[id].stops) != 1 {
			t.Fatalf("missing cleanup: %s", id)
		}
	}
}
