package runner

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/portlease"
	"dingofs-test/internal/report"
	"net"
	"os"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "--internal-port-lease" {
		if e := portlease.Serve(os.Stdin, os.Stdout); e != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func runtimeTestGroup(t *testing.T) environment.GroupSpec {
	t.Helper()
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	p := l.Addr().(*net.TCPAddr).Port
	l.Close()
	if p > 65520 {
		p = 65000
	}
	return environment.GroupSpec{ID: "first", RunID: ID(), SessionID: ID(), Mode: "managed", WorkRoot: t.TempDir(), Clients: []environment.ClientSpec{{ID: "shared-template", Role: "client1", PortRange: []int{p, p + 10}}}, Cases: []string{"fs.smoke"}}
}
func TestClientRuntimeConcurrentGroupsAndFixedCompatibility(t *testing.T) {
	a := runtimeTestGroup(t)
	b := a
	b.ID = "second"
	b.SessionID = ID()
	cfg := environment.Config{Groups: []environment.GroupSpec{a, b}, GroupJobs: 2}
	helper, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var mu sync.Mutex
	resolved := []environment.GroupSpec{}
	both := make(chan struct{})
	outcomes, peak := scheduleGroups(ctx, 2, makeGroupTasks(cfg), func(ctx context.Context, g environment.GroupSpec) report.Report {
		actual, leases, e := prepareClientRuntime(ctx, g, cfg, helper)
		if e != nil {
			return report.Report{Errors: []string{e.Error()}, Groups: []report.GroupResult{{GroupID: g.ID, State: "Quarantined"}}}
		}
		defer func() {
			for _, l := range leases {
				if e := l.Release(context.Background()); e != nil {
					t.Error(e)
				}
			}
		}()
		mu.Lock()
		resolved = append(resolved, actual)
		if len(resolved) == 2 {
			close(both)
		}
		mu.Unlock()
		select {
		case <-both:
		case <-ctx.Done():
			t.Error("groups did not overlap")
		}
		return report.Report{Groups: []report.GroupResult{{GroupID: g.ID, State: "Closed"}}}
	})
	if peak != 2 || len(resolved) != 2 {
		t.Fatalf("concurrency=%d resolved=%d outcomes=%+v", peak, len(resolved), outcomes)
	}
	x, y := resolved[0].Clients[0], resolved[1].Clients[0]
	if x.DummyServerPort == y.DummyServerPort || x.WorkRoot == y.WorkRoot || x.DummyServerPort == 0 {
		t.Fatalf("resources overlap: %+v %+v", x, y)
	}
	if a.Clients[0].DummyServerPort != 0 || a.Clients[0].WorkRoot != "" {
		t.Fatal("mutated input")
	}
	fixed := a
	fixed.Clients = []environment.ClientSpec{{ID: "fixed", Role: "client1", DummyServerPort: 12345}}
	same, leases, e := prepareClientRuntime(ctx, fixed, cfg, "/missing")
	if e != nil || len(leases) != 0 || !reflect.DeepEqual(same, fixed) {
		t.Fatal("fixed path changed")
	}
}
func TestClientRuntimeKeepsOtherExclusiveClaims(t *testing.T) {
	g := runtimeTestGroup(t)
	g.ConsistencyContract = "close-to-open"
	if !groupResources(g).Exclusive {
		t.Fatal("dynamic ports bypass strict isolation")
	}
	g.ConsistencyContract = ""
	g.Clients[0].PortRange = nil
	g.Clients[0].DummyServerPort = 12345
	keys := groupResources(g).Keys
	if len(keys) < 3 {
		t.Fatalf("fixed claims lost: %v", keys)
	}
}
