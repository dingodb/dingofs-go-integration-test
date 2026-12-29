package external

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFaultSplitRuntime(t *testing.T) {
	c := testClient(t)
	c.env.Chaos.Runtime = filepath.Join(t.TempDir(), "fault79")
	state := c.env.executionState()
	shared := c.env.Chaos.State
	profile := filepath.Join(shared, "cache_rebalance_fault")
	if err := os.MkdirAll(filepath.Join(c.root, profile), 0700); err != nil {
		t.Fatal(err)
	}
	lock, err := c.lock()
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	other := *c
	other.env.Chaos.Runtime = ""
	if f, err := other.lock(); err == nil {
		f.Close()
		t.Fatal("different runtime bypassed original lock")
	}
	var visited []string
	var dirty string
	c.invoke = func(_ context.Context, args ...string) ([]byte, error) {
		i := slices.Index(args, "--state-dir")
		if i < 0 || i+1 == len(args) {
			t.Fatal("missing state directory", args)
		}
		dir := args[i+1]
		if args[0] != "list-executions" && dir != state {
			t.Fatal("attempted to mutate shared history", args)
		}
		switch args[0] {
		case "list-executions":
			visited = append(visited, dir)
			if dirty == dir {
				return []byte(`CHAOS_RESULT={"status":"ok","count":1,"executions":[{"execution_id":"old","status":"active","observed_status":"active"}]}`), nil
			}
			return []byte(`CHAOS_RESULT={"status":"ok","count":0,"executions":[]}`), nil
		case "check-executions":
			return []byte(`CHAOS_RESULT={"status":"ok","summary":{"total":0,"clean":0},"executions":[]}`), nil
		case "inject", "heartbeat", "status", "recover":
			status := "active"
			if args[0] == "recover" {
				status = "recovered"
			}
			data, _ := json.Marshal(execution{ID: "test", Owner: owner, OwnerRun: c.run, Scene: c.scenario.Scene, Status: status, Observed: status})
			return append([]byte("CHAOS_RESULT="), data...), nil
		default:
			t.Fatal(args)
			return nil, nil
		}
	}
	if err := c.clean(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(visited, []string{shared, profile, state}) {
		t.Fatal(visited)
	}
	if info, err := os.Stat(state); err != nil || info.Mode().Perm()&0077 != 0 {
		t.Fatal("unsafe state directory", err)
	}
	for _, action := range []string{"inject", "heartbeat", "status", "recover"} {
		want := "active"
		if action == "recover" {
			want = "recovered"
		}
		if err = c.transition(t.Context(), action, want); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{state, shared, profile} {
		dirty = path
		if err = c.clean(t.Context()); err == nil || !strings.Contains(err.Error(), "unresolved") {
			t.Fatal("missed pending execution", path, err)
		}
	}
	dirty = ""
	for _, marker := range []string{c.sharedMarker(), c.marker()} {
		if err = os.WriteFile(marker, []byte("/prior\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if err = c.clean(t.Context()); err == nil {
			t.Fatal("ignored marker", marker)
		}
		if err = os.Remove(marker); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFaultRuntimeIsIndependentOfWorkingDirectory(t *testing.T) {
	e, err := load(inventoryPath)
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(inventoryPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	other, err := load(abs)
	if err != nil || !filepath.IsAbs(e.executionState()) || other.executionState() != e.executionState() {
		t.Fatal(e.executionState(), other.executionState(), err)
	}
}

func TestManagedRuntimeUsesOriginalCanonicalPath(t *testing.T) {
	dir := t.TempDir()
	site := filepath.Join(dir, "site")
	state := filepath.Join(site, "fault", "cluster_10_220_70_79")
	if err := os.MkdirAll(state, 0700); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(inventoryPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DINGOFS_FAULT_RUNTIME_ROOT", state)
	for _, name := range []string{"first", "second"} {
		root := filepath.Join(dir, name)
		cfg := filepath.Join(root, "configs/environments/dedicated/79-dingostore.yaml")
		if err := os.MkdirAll(filepath.Dir(cfg), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cfg, raw, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(site, filepath.Join(root, ".runtime")); err != nil {
			t.Fatal(err)
		}
		e, err := load(cfg)
		if err != nil || e.executionState() != filepath.Join(state, "executions") {
			t.Fatalf("%v: %s", err, e.executionState())
		}
		t.Setenv("DINGOFS_FAULT_RUNTIME_ROOT", root)
		if _, err := load(cfg); err == nil {
			t.Fatal("accepted redirected runtime state")
		}
		t.Setenv("DINGOFS_FAULT_RUNTIME_ROOT", state)
	}
}
