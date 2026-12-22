package runner

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/dingofs"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/filesystem"
	"dingofs-test/internal/portlease"
	"dingofs-test/internal/report"
)

func recoveryFixture() (environment.Config, recoveryInventory) {
	g := environment.GroupSpec{ID: "g", SlotID: "slot", Mode: "managed", Filesystem: "fs", FilesystemLifecycle: &filesystem.Spec{Mode: "existing"},
		WorkRoot: "/configured", ClientBinary: "/opt/dingo-client"}
	entry := recoveryGroup{Slot: g.SlotID, Session: ID(), State: "ready"}
	for _, role := range []string{"client1", "client2"} {
		g.Clients = append(g.Clients, environment.ClientSpec{Role: role, Host: "host-" + role, PortRange: []int{12000, 12100}})
		entry.Clients = append(entry.Clients, dingofs.ClientClaim{Role: role, Resource: entry.Session + "-" + role, PID: 100, Start: "boot:1", Executable: g.ClientBinary, ConfigSHA: strings.Repeat("a", 64),
			Mount: executor.Identity{MountID: 90, HostID: "boot", Source: "DingoFS:fs", Root: "/", FSType: "fuse.dingofs", Device: "0:22"},
			Port:  12001, Proof: portlease.Proof{Device: 2, Inode: 20, Supervisor: 200}})
	}
	cfg := environment.Config{SelectionDigest: strings.Repeat("1", 64), Groups: []environment.GroupSpec{g}}
	return cfg, recoveryInventory{1, ID(), strings.Repeat("b", 64), cfg.SelectionDigest, map[string]recoveryGroup{"g": entry}}
}

func TestRecoveryValidatesAllHostsBeforeActions(t *testing.T) {
	cfg, old := recoveryFixture()
	tracker, err := (Engine{}).newTracker(Options{AutoRecover: true}, cfg, ID(), old.Runner)
	if err != nil {
		t.Fatal(err)
	}
	owner := envlock.Owner{RunID: old.Run, Action: "run", Output: "/untrusted/report"}
	var seen []string
	fail := "inspect:client2"
	tracker.reconcile = func(ctx context.Context, endpoint executor.RemoteEndpoint, q dingofs.ClientRecovery) error {
		if q.Root != "/configured" || q.Run != old.Run || endpoint.Host != "host-"+q.Claim.Role || q.Session != old.Groups["g"].Session {
			t.Fatal(q)
		}
		action := q.Phase + ":" + q.Claim.Role
		seen = append(seen, action)
		if action == fail {
			return errors.New("unconfirmed")
		}
		return nil
	}
	run := func() error {
		b, err := json.Marshal(old)
		if err != nil {
			t.Fatal(err)
		}
		return tracker.verify(context.Background(), owner, b)
	}
	actions := []string{"inspect:client1", "inspect:client2", "stop:client1", "stop:client2", "release:client1", "release:client2"}
	for _, count := range []int{2, 4, 6} {
		seen = nil
		if count == 4 {
			fail = "stop:client2"
		} else if count == 6 {
			fail = ""
		}
		if err = run(); (err == nil) != (count == 6) || !slices.Equal(seen, actions[:count]) {
			t.Fatalf("calls=%v err=%v", seen, err)
		}
	}
	for _, scenario := range []string{"runner", "selection", "run", "slot", "preparing", "unsafe", "missing", "port", "role", "mount", "resource", "proof"} {
		_, old = recoveryFixture()
		owner.RunID = old.Run
		g := old.Groups["g"]
		c := &g.Clients[1]
		switch scenario {
		case "runner":
			old.Runner = "wrong"
		case "selection":
			old.Selection = "wrong"
		case "run":
			old.Run = ID()
		case "slot":
			g.Slot = "other"
		case "preparing", "unsafe":
			g.State = scenario
		case "missing":
			g.Clients = g.Clients[:1]
		case "port":
			c.Port = 12345
		case "role":
			c.Role = "client1"
		case "mount":
			c.Mount.Source = "DingoFS:other"
		case "resource":
			c.Resource = "../client2"
		case "proof":
			c.Proof.Inode = 0
		}
		old.Groups["g"] = g
		seen = nil
		if err = run(); err == nil || len(seen) != 0 {
			t.Fatalf("%s reached driver: %v %v", scenario, err, seen)
		}
	}
}

func TestRecoveryAcceptsRegularManagedSelection(t *testing.T) {
	o, err := defaults(Options{RunFile: "../../configs/runs/regular.yaml", EnvironmentPath: "../../configs/environments/40-dingofs-DingoStore.yaml", StrictCoverage: true, AutoRecover: true})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := configuration(o)
	if err != nil {
		t.Fatal(err)
	}
	if err = resolveSelection(&cfg, o); err != nil {
		t.Fatal(err)
	}
	if _, err = (Engine{}).newTracker(o, cfg, ID(), strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
}

func TestRecoveryOptInAndScope(t *testing.T) {
	cfg, old := recoveryFixture()
	if tr, err := (Engine{}).newTracker(Options{}, cfg, ID(), old.Runner); tr != nil || err != nil {
		t.Fatal("enabled by default")
	}
	for _, o := range []Options{{AllowProcessFault: true}, {AllowDiskFixture: true}, {Upgrade: true}, {AllowFilesystemControl: true}, {FailedFrom: "source"}, {ResumeTasks: []TaskRef{}}} {
		o.AutoRecover = true
		if _, err := (Engine{}).newTracker(o, cfg, ID(), old.Runner); err == nil {
			t.Fatal("incompatible option accepted")
		}
	}
	for _, change := range []func(*environment.GroupSpec){
		func(g *environment.GroupSpec) { g.Mode = "attached" },
		func(g *environment.GroupSpec) { g.FilesystemLifecycle.Mode = "create" },
		func(g *environment.GroupSpec) { g.Clients[0].PortRange = nil },
		func(g *environment.GroupSpec) { g.Clients[0].Subdir = "nested" },
	} {
		cfg, _ := recoveryFixture()
		change(&cfg.Groups[0])
		if _, err := (Engine{}).newTracker(Options{AutoRecover: true}, cfg, ID(), old.Runner); err == nil {
			t.Fatal("unsupported topology accepted")
		}
	}
}
func TestTimeoutRetainsProofOnlyWithConfirmedCleanup(t *testing.T) {
	n := &report.ClientLifecycleCounts{Started: 2, ReadyMounts: 2, Released: 2, ReleasedMounts: 2}
	r := report.Report{Groups: []report.GroupResult{{State: "Quarantined", ClientLifecycle: n}}, Cases: []report.CaseResult{{Status: report.Timeout}}}
	if !recoverableTimeout(r) {
		t.Fatal("expected recoverable timeout")
	}
	n.Released = 1
	if recoverableTimeout(r) {
		t.Fatal("missing release ignored")
	}
	n.Released = 2
	r.CleanupErrors = []string{"unknown helper"}
	if recoverableTimeout(r) {
		t.Fatal("cleanup failure ignored")
	}
	r.CleanupErrors = nil
	r.Cases[0].Status = report.Error
	if recoverableTimeout(r) {
		t.Fatal("unrelated quarantine accepted")
	}
}

func TestRecoveryParallelCheckpointsAndRestartFence(t *testing.T) {
	cfg, old := recoveryFixture()
	second := cfg.Groups[0]
	second.ID = "other"
	cfg.Groups = append(cfg.Groups, second)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	tr, err := (Engine{}).newTracker(Options{AutoRecover: true}, cfg, ID(), old.Runner)
	if err != nil {
		t.Fatal(err)
	}
	spec := envlock.Spec{ID: "parallel", Directory: t.TempDir()}
	lease, err := envlock.Acquire(ctx, spec, envlock.Owner{RunID: tr.inventory.Run, Action: "run"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Close(true, "")
	tr.lease, tr.cancel = lease, cancel
	snapshot := func() map[string]recoveryGroup {
		s, err := envlock.Status(spec)
		if err != nil || s.Recovery == nil || !s.Held {
			t.Fatal("missing durable inventory", err)
		}
		var inv recoveryInventory
		if err = json.Unmarshal(s.Recovery.Inventory, &inv); err != nil {
			t.Fatal(err)
		}
		return inv.Groups
	}
	gs := slices.Clone(cfg.Groups)
	var wg sync.WaitGroup
	for i := range gs {
		gs[i].RunID = tr.inventory.Run
		gs[i].SessionID = ID()
		wg.Add(1)
		go func(g environment.GroupSpec) {
			defer wg.Done()
			if err := tr.preparing(g); err != nil {
				t.Error(err)
				return
			}
			g.Clients = slices.Clone(g.Clients)
			var leases []*executor.PortLease
			var resources []environment.Resource
			for idx, c := range g.Clients {
				claim := old.Groups["g"].Clients[idx]
				role := c.Role
				id := g.SessionID + "-" + role
				root := filepath.Join(g.WorkRoot, "runtime-"+g.RunID, id)
				g.Clients[idx].WorkRoot = root
				g.Clients[idx].DummyServerPort = claim.Port
				leases = append(leases, &executor.PortLease{Host: c.Host, Ports: map[string]int{role: claim.Port}, Proofs: map[string]portlease.Proof{role: claim.Proof}})
				conf := &configfile.Snapshot{Kind: "generated_config", SHA256: claim.ConfigSHA, Path: filepath.Join(root, id, "client.conf"),
					Flags: map[string]string{"vfs_dummy_server_port": "12001"}}
				resources = append(resources, environment.Resource{Owned: true, Kind: "client", Role: role, ID: id, Host: c.Host,
					HostID: claim.Mount.HostID, PID: claim.PID, Executable: claim.Executable, StartToken: claim.Start,
					Identity: claim.Mount, MountID: claim.Mount.MountID, Path: filepath.Join(root, id, "mount"), ConfigFile: conf})
			}
			if err := tr.ready(g, resources, leases); err != nil {
				t.Error(err)
			}
		}(gs[i])
	}
	wg.Wait()
	groups := snapshot()
	for _, g := range gs {
		if groups[g.ID].State != "ready" || len(groups[g.ID].Clients) != 2 || groups[g.ID].Session != g.SessionID {
			t.Fatal("lost parallel checkpoint", g.ID)
		}
	}
	if err = tr.preparing(gs[0]); err != nil {
		t.Fatal(err)
	}
	groups = snapshot()
	if groups["g"].State != "preparing" || len(groups["g"].Clients) != 0 || groups["other"].State != "ready" {
		t.Fatal("stale proof after restart")
	}
	tr.unsafe("other")
	tr.finish(gs[0], report.Report{Groups: []report.GroupResult{{SessionID: gs[0].SessionID, State: "Closed"}}})
	groups = snapshot()
	if len(groups) != 1 || groups["other"].State != "unsafe" {
		t.Fatal("lost cleanup fence")
	}
	if err = lease.Close(true, ""); err != nil {
		t.Fatal(err)
	}
	if err = tr.preparing(gs[0]); err == nil || ctx.Err() == nil {
		t.Fatal("failed checkpoint did not cancel scheduling")
	}
}
