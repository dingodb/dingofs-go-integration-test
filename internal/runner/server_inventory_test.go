package runner

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/envlock"
	"dingofs-test/internal/preparation"
)

// Exercise the actual adapter protocol, with local files standing in for MDS
// nodes. Only offline plans use the real inventory, never a remote lease.
func TestServerInventorySmoke(t *testing.T) {
	root := t.TempDir()
	d := filepath.Join(root, "environments")
	presets := filepath.Join(root, "deployments")
	if err := os.Mkdir(d, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(presets, os.DirFS("../../configs/deployments")); err != nil {
		t.Fatal(err)
	}
	write := func(name, contents string) string {
		t.Helper()
		p := filepath.Join(d, name)
		if err := os.WriteFile(p, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	opts := Options{DryRun: true, EnvironmentPath: "../../configs/environments/40-dingofs-DingoStore.yaml", RunFile: "../../configs/runs/smoke.yaml"}
	plain, err := Plan(context.Background(), opts)
	if err != nil || plain.Preparation != nil {
		t.Fatal(err)
	}
	cfg, err := configuration(opts)
	if err != nil || cfg.Deployment == nil {
		t.Fatal(err)
	}
	adapter, err := filepath.Abs("../../tools/dingofs_environment_adapter.py")
	if err != nil {
		t.Fatal(err)
	}
	journal := filepath.Join(d, "journal")
	version := write("version", "old")
	probe := write("probe.py", `import json, sys
print(json.dumps(dict(id=sys.argv[1],host=sys.argv[1],healthy=True,version=open(sys.argv[2]).read())))`)
	upgrade := write("upgrade.py", `import sys
open(sys.argv[1], "w").write("new")`)
	var components []map[string]any
	for _, host := range cfg.Deployment.Endpoints {
		c := preparation.Component{ID: host, Host: host, Kind: "server", TargetVersion: "new"}
		components = append(components, map[string]any{"spec": c, "inspect_argv": []string{"/usr/bin/python3", probe, host, version}})
	}
	binding := preparation.ServerBinding{Deployment: *cfg.Deployment, Environment: "40-dingofs", Filesystem: "dingofs-main-auto"}
	inv := map[string]any{"version": 1, "adapter": adapter, "cluster_id": binding.ClusterID, "binding": binding, "timeout_seconds": 10, "lock_file": filepath.Join(d, "lock"), "journal_file": journal, "components": components, "upgrade_steps": []any{}}
	save := func() {
		t.Helper()
		b, err := json.Marshal(inv)
		if err != nil {
			t.Fatal(err)
		}
		opts.ServerInventory = write("inventory.json", string(b))
	}
	save()
	opts.Upgrade = true
	if _, err = configuration(opts); err == nil {
		t.Fatal("read-only inventory authorized upgrade")
	}
	inv["upgrade_steps"] = []any{map[string]any{"name": "upgrade-mds", "argv": []string{"/usr/bin/python3", upgrade, version}}}
	save()
	plan, err := Plan(context.Background(), opts)
	if err != nil || plan.Preparation == nil || plan.Preparation.Status != "NOT_PROBED" || len(plan.Items) != len(plain.Items) {
		t.Fatalf("offline plan: %v", err)
	}
	if _, err = os.Stat(journal); !os.IsNotExist(err) {
		t.Fatal("offline plan invoked adapter")
	}
	spec := plan.Preparation.Spec
	ctx := context.Background()
	if _, err = preparation.Execute(ctx, spec, false); err == nil || !strings.Contains(err.Error(), "want") {
		t.Fatalf("expected version rejection: %v", err)
	}
	if e, err := preparation.Preview(ctx, spec, true); err != nil || len(e.Steps) != 1 || e.Before.Components[0].Version != "old" {
		t.Fatalf("preview: %+v %v", e, err)
	}
	if e, err := preparation.Execute(ctx, spec, true); err != nil || len(e.Steps) != 3 || e.After.Components[0].Version != "new" {
		t.Fatalf("upgrade: %+v %v", e, err)
	}
	if e, err := preparation.Execute(ctx, spec, true); err != nil || len(e.Steps) != 1 || e.Policy != "already-current" {
		t.Fatalf("repeated upgrade: %+v %v", e, err)
	}
	if _, err := preparation.Execute(ctx, spec, false); err != nil {
		t.Fatal(err)
	}
	// Even an otherwise valid replacement after planning cannot be executed.
	binding.Managed = "mds-tikv"
	inv["binding"] = binding
	save()
	if _, err = configuration(opts); err == nil {
		t.Fatal("accepted different managed cluster")
	}
	if e, err := preparation.Execute(ctx, spec, true); err == nil || !strings.Contains(e.Steps[0].Stderr, "inventory changed") {
		t.Fatalf("unnoticed replacement: %+v", e)
	}
	inv["binding"] = spec.Server
	inv["components"] = components[:2]
	save()
	if _, err = configuration(opts); err == nil {
		t.Fatal("accepted incomplete inventory")
	}
	inv["components"] = components
	save()
	opts.Batches = 2
	if _, err = configuration(opts); err == nil {
		t.Fatal("accepted repeated upgrade in sequence")
	}

	t.Run("reject different integration endpoint before inspection", func(t *testing.T) {
		b, err := os.ReadFile(opts.EnvironmentPath)
		if err != nil {
			t.Fatal(err)
		}
		storage, err := os.ReadFile("../../configs/environments/storage.yaml")
		if err != nil {
			t.Fatal(err)
		}
		write("storage.yaml", string(storage))
		local := opts
		local.Batches = 0
		local.EnvironmentPath = write("other.yaml", strings.Replace(string(b), `mds_entry: 3`, `mds: ["10.220.32.16:6910"]`, 1))
		if _, err := configuration(local); err == nil || !strings.Contains(err.Error(), "deployment_ref conflicts with integration.mds") {
			t.Fatalf("wrong endpoint: %v", err)
		}
	})
	t.Run("failed upgrade quarantines local test site", func(t *testing.T) {
		// A new, unpinned site ID plus a temporary coordinator prevents any SSH.
		t.Setenv("DINGOFS_ENV_LOCK_DIR", d)
		t.Setenv("DINGOFS_ENVIRONMENT_ID", "")
		read := func(path string) string {
			t.Helper()
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			return string(b)
		}
		write("storage.yaml", read("../../configs/environments/storage.yaml"))
		local := opts
		write("../deployments/localtest.yaml", strings.Replace(read(filepath.Join(presets, "40-dingofs.yaml")), "name: 40-dingofs", "name: localtest", 1))
		local.EnvironmentPath = write("local.yaml", strings.Replace(read(opts.EnvironmentPath), `deployment_ref: "40-dingofs"`, `deployment_ref: "localtest"`, 1))
		local.DryRun = false
		local.Batches = 0
		suite, err := filepath.Abs("../../configs/suites/consistency/namespace.yaml")
		if err != nil {
			t.Fatal(err)
		}
		local.RunFile = write("run.yaml", "version: 1\nselections:\n- config: "+suite+"\n  suite: smoke\nrun: {timeout: 30s, output: "+d+"}\n")
		binding.Managed = "v5.1"
		binding.Environment = "localtest"
		binding.ClusterID = "localtest"
		inv["cluster_id"] = "localtest"
		inv["binding"] = binding
		write("version", "old")
		write("upgrade.py", "raise SystemExit(7)")
		save()
		c, err := configuration(local)
		if err != nil || c.EnvironmentLock.Remote != nil || c.OutputDir != d {
			t.Fatalf("expected local test config: %v", err)
		}
		p, err := Plan(ctx, local)
		if err != nil || p.Preparation == nil || len(p.Preparation.Steps) != 1 || len(p.Items) == 0 || p.Items[0].Applicability != "PENDING_UPGRADE" {
			t.Fatalf("preview: %v", err)
		}
		r, err := Run(ctx, local)
		if err == nil || r.Preparation == nil || r.Preparation.After == nil || r.EnvironmentLock == nil || r.EnvironmentLock.Status != "quarantined" {
			t.Fatalf("unexpected result: %v %+v %+v", err, r.Preparation, r.EnvironmentLock)
		}
		if !strings.Contains(read(filepath.Join(r.Environment["output"], "report.json")), "quarantined") {
			t.Fatal("missing recovery evidence")
		}
		if _, err = Plan(ctx, local); !errors.Is(err, envlock.ErrRecovery) {
			t.Fatalf("quarantine bypassed: %v", err)
		}
	})
}
