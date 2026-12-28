package regression

import (
	"bytes"
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/config"
)

// Reconcile both plans against their individual sources, including cases that
// appear under more than one suite or profile.
func checkPlanSources(t *testing.T, p Plan) map[string]int {
	t.Helper()
	ids := map[string]bool{}
	pairs := map[[2]string]bool{}
	counts := map[string]int{}
	var tasks, blocked, observations int
	for _, b := range p.Batches {
		if len(b.Tasks) == 0 || b.EnvironmentSHA256 == "" {
			t.Fatalf("empty or unidentified batch %s/%s", b.Config, b.Suite)
		}
		for _, task := range b.Tasks {
			if !strings.HasPrefix(task.ScenarioID, "v1-") {
				t.Fatalf("missing scenario identity for %s", task.Case)
			}
			if !ids[task.Case] {
				if _, ok := cases.Lookup(task.Case); !ok {
					t.Fatalf("unregistered case %s", task.Case)
				}
				ids[task.Case] = true
			}
			pairs[[2]string{task.Case, task.Profile}] = true
			if task.Unsupported != "" {
				blocked++
			}
			if counts[task.ScenarioID] == 0 && cases.CrashDiagnosticBoundary(task.Case) != "" {
				observations++
			}
			counts[task.ScenarioID]++
			tasks++
		}
	}
	if p.Tasks != tasks || p.Unique != len(ids) || p.Pairs != len(pairs) || p.Unsupported != blocked {
		t.Fatalf("expected %d tasks, %d cases, %d case/profile pairs, %d blocked", tasks, len(ids), len(pairs), blocked)
	}
	if p.Scenarios != len(counts) || p.Observations != observations || p.Assertions != len(counts)-observations {
		t.Fatalf("expected %d scenarios including %d observations", len(counts), observations)
	}
	return counts
}

func TestFullPlan(t *testing.T) {
	p, err := Build(context.Background(), "../../configs/runs/full.yaml", "../../configs/environments/40-dingofs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	counts := checkPlanSources(t, p)
	if p.Unique != len(cases.Definitions()) || p.Unique < 143 || p.Tasks < 286 || p.Pairs < 262 || len(p.Batches) < 34 {
		t.Fatalf("full plan shrank: %d cases, %d tasks, %d pairs, %d batches", p.Unique, p.Tasks, p.Pairs, len(p.Batches))
	}
	if p.Scenarios < 262 || p.Assertions < 254 || p.Observations != 8 || p.Unsupported != 7 {
		t.Fatal("wrong full scenario counts", p.Scenarios, p.Assertions, p.Observations, p.Unsupported)
	}
	// Check the intended overlap explicitly. The cache smoke subset used
	// to duplicate 12 items here, including three first-create cases.
	repeated := map[string]int{}
	for _, batch := range p.Batches {
		for _, task := range batch.Tasks {
			if counts[task.ScenarioID] > 1 {
				repeated[task.Case]++
			}
		}
	}
	expected := map[string]int{
		"meta.rename_visibility": 2, "data.fsync_visibility": 2,
		"meta.remote_metadata_matrix": 2, "data.two_writer_truncate_append": 2,
		"cache.joint_remote_fill_write_read": 2, "cache.joint_remote_repeated_hit": 2,
		"cache.joint_remote_direct_read": 2, "cache.joint_remote_lazy_fill_read": 2,
	}
	if !maps.Equal(repeated, expected) {
		t.Fatalf("unexpected repeated sources: %v", repeated)
	}
	var fault, control, disk int
	for _, b := range p.Batches {
		if b.Fault {
			fault += len(b.Tasks)
		}
		if b.DiskFixture {
			disk += len(b.Tasks)
		}
		if b.Control && b.Tasks[0].Unsupported == "" {
			control += len(b.Tasks)
		}
	}
	if fault != 25 || control != 3 || disk != 2 {
		t.Fatalf("unexpected plan: %d pairs, %d batches, grants fault=%d, control=%d, disk=%d", p.Pairs, len(p.Batches), fault, control, disk)
	}
}

func TestWorkerInputs(t *testing.T) {
	p, err := Build(t.Context(), "../../configs/runs/full.yaml", "../../configs/environments/40-dingofs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	s := State{Plan: p}
	for _, b := range p.Batches {
		if b.Controller == "" {
			continue
		}
		w, err := s.payload(b, b.options(), "test")
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		for name, data := range w.Files {
			if bytes.Contains(data, []byte("ssh_password")) || strings.Contains(name, "40-dingofs.yaml") {
				t.Fatal("controller inventory forwarded")
			}
			dest := filepath.Join(dir, name)
			if err = os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(dest, data, 0600); err != nil {
				t.Fatal(err)
			}
		}
		local := Batch{Suite: b.Suite, Config: filepath.Join(dir, w.Config), target: route{Environment: filepath.Join(dir, w.Environment)}}
		if err = local.compile(t.Context()); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(local.Tasks, b.Tasks) {
			t.Fatal("worker task identities changed")
		}
	}
}

func TestPermissionFollowsBoundDiskFixture(t *testing.T) {
	const suitePath = "suites/cache/capacity.yaml"
	raw, err := os.ReadFile(filepath.Join("../../configs", suitePath))
	if err != nil {
		t.Fatal(err)
	}
	// Preserve the suite's relative path to its disk layout profiles.
	root := t.TempDir()
	path := filepath.Join(root, suitePath)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(root, "profiles/topologies"), os.DirFS("../../configs/profiles/topologies")); err != nil {
		t.Fatal(err)
	}
	// A normally unprivileged single-member case can be assigned a disk layout
	// that creates a loop device. Permissions follow that resource, not the ID.
	suite := strings.ReplaceAll(string(raw), "cache_node.free_space_threshold_10pct", "cache_node.multi_cache_dirs_initialization")
	if err = os.WriteFile(path, []byte(suite), 0600); err != nil {
		t.Fatal(err)
	}
	b := Batch{Config: path, Suite: "privileged-integration", Profile: "threshold-10pct", target: route{Environment: "../../configs/environments/40-dingofs.yaml"}}
	if err = b.compile(t.Context()); err == nil || !strings.Contains(err.Error(), "node-local") {
		t.Fatal("a non-local disk fixture must not be dispatched", err)
	}
	b.target.snapshot, _, _, err = config.ProjectWorker(b.target.Environment, "node40", config.WorkerResources{Pools: []string{"capacity-tests"}})
	if err != nil {
		t.Fatal(err)
	}
	if err = b.compile(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !b.DiskFixture || len(b.Tasks) != 1 || b.Tasks[0].Case != "cache_node.multi_cache_dirs_initialization" {
		t.Fatal("bound fixture missing from authorization check")
	}
}

func TestSharedRoutePlans(t *testing.T) {
	full, err := Build(t.Context(), "../../configs/runs/full.yaml", "../../configs/environments/40-dingofs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if full.annotations == nil || filepath.Base(full.annotations.Source.Path) != "cluster40-known-issues.yaml" {
		t.Fatal("missing inventory report context")
	}
	for path := range full.Hashes {
		if filepath.Base(filepath.Dir(path)) == "environments" && path != full.Environment {
			t.Fatal("extra inventory", path)
		}
	}
	for _, tc := range []struct {
		entry, route, suite string
		count               int
	}{
		{"cache/capacity", "local-disk", "privileged-integration", 2},
		{"fault/diagnostics", "local-clients", "diagnostics", 8},
	} {
		plan, err := Build(t.Context(), "../../configs/runs/"+tc.entry+".yaml", full.Environment)
		if err != nil {
			t.Fatal(err)
		}
		if plan.annotations != nil {
			t.Fatal("standalone plan inherited full context")
		}
		if len(plan.Batches) != 1 || plan.Tasks != tc.count {
			t.Fatalf("%s: invalid task count", tc.entry)
		}
		b := plan.Batches[0]
		if b.Controller != "node40" || b.Route != tc.route || b.Suite != tc.suite || b.DiskFixture != (tc.route == "local-disk") || b.Fault != (tc.route == "local-clients") {
			t.Fatalf("%s: changed route or grant", tc.entry)
		}
		match := false
		for _, original := range full.Batches {
			if original.Route == tc.route && original.Suite == tc.suite && slices.Equal(original.Tasks, b.Tasks) && original.EnvironmentSHA256 == b.EnvironmentSHA256 {
				match = true
			}
		}
		if !match {
			t.Fatalf("standalone scope differs from full: %s", tc.entry)
		}
	}
}
