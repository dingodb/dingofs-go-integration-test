package suiteindex

import (
	"encoding/json"
	"testing"

	"dingofs-test/internal/regression"
	"dingofs-test/internal/runner"
)

func TestDiffCountsDuplicatesAndOrder(t *testing.T) {
	a := task{id: "a", scenario: "one", sources: []source{{"file", "suite", "profile"}}}
	b := task{id: "b", scenario: "two"}
	before := plan{tasks: []task{a, b, a}}
	after := plan{tasks: []task{a, b, b}}
	before.summarize()
	after.summarize()
	d := compare(before, after)
	if d.Before != d.After || len(d.Removed) != 1 || d.Removed[0].Case != "a" || len(d.Added) != 1 || d.Added[0].Case != "b" {
		t.Fatalf("lost duplicate change: %+v", d)
	}
	after.tasks = []task{a, a, b}
	after.schedule = []schedule{{jobs: 2}}
	after.exclusions = []string{"excluded"}
	d = compare(before, after)
	if len(d.Removed)+len(d.Added) != 0 || !d.Reordered || !d.ScheduleChanged || !d.ExclusionsChanged {
		t.Fatal(d)
	}
}

func TestDiffManagedSuiteMoves(t *testing.T) {
	sample := func(file, scenario string) plan {
		s := source{managedPrefix + file + ".yaml", "integration", "dual"}
		return plan{tasks: []task{{id: "c", scenario: scenario, sources: []source{s}}}, schedule: []schedule{{selection: s}}}
	}
	flat := sample("consistency", "one")
	nested := sample("client/consistency", "one")
	for _, d := range []Diff{compare(flat, nested), compare(nested, flat)} {
		if len(d.MovedConfigs) != 1 || d.ScheduleChanged || d.Reordered || len(d.Added)+len(d.Removed) != 0 {
			t.Fatal(d)
		}
	}
	if d := compare(flat, sample("client/consistency", "two")); len(d.Added) != 1 || len(d.Removed) != 1 {
		t.Fatal("lost scenario change during move", d)
	}
	if d := compare(flat, sample("other/consistency", "one")); len(d.MovedConfigs) != 0 || len(d.Removed) != 1 {
		t.Fatal("unexpected mapping", d)
	}
	both := plan{tasks: append(flat.tasks, nested.tasks...)}
	if d := compare(both, nested); len(d.MovedConfigs) != 0 || len(d.Removed) != 1 {
		t.Fatal("ambiguous move", d)
	}
	original := sample("filesystem", "one")
	previous := sample("filesystem/semantics", "one")
	current := sample("filesystem/basic-operations", "one")
	for _, pair := range [][2]plan{{original, previous}, {original, current}, {previous, current}, {current, previous}} {
		d := compare(pair[0], pair[1])
		if len(d.MovedConfigs) != 1 || d.ScheduleChanged || len(d.Added)+len(d.Removed) != 0 {
			t.Fatal("filesystem rename", d)
		}
	}
	aliases := plan{tasks: append(original.tasks, previous.tasks...)}
	if d := compare(aliases, current); len(d.MovedConfigs) != 0 || len(d.Removed) != 2 || len(d.Added) != 1 {
		t.Fatal("ambiguous historical paths", d)
	}
}

func TestReadSavedPlans(t *testing.T) {
	valid := runner.PlanReport{
		DryRun:     &runner.DryRunSummary{SelectedCases: 1, UniqueScenarios: 1, SelectedTasks: 1, CandidateTasks: 1, Batches: 1, EstimatedInitialMounts: 2},
		BatchPlans: []runner.BatchPlan{{GroupID: "g", SelectedTasks: 1, InitialMounts: 2}},
		Items:      []runner.PlanItem{{GroupID: "g", CaseID: "c", ScenarioID: "s", Applicability: "PENDING_PROBE"}},
	}
	v3 := regression.Plan{
		MatrixSHA256: "matrix", Unique: 1, Scenarios: 1, Tasks: 1,
		Batches: []regression.Batch{{
			Config: "/old/configs/suites/managed/a.yaml", Suite: "smoke", InitialMounts: 2,
			Tasks: []regression.Task{{TaskRef: runner.TaskRef{Case: "c", Group: "g"}, ScenarioID: "s", Disposition: "required"}},
		}},
	}
	v2 := map[string]any{"dry_run": valid.DryRun, "selected_batches": 1, "batches": []any{map[string]any{"plan": valid, "exit_code": 0}}}
	for _, v := range []any{valid, v2, v3} {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		p, err := readPlan(raw)
		if err != nil || p.counts.Cases != 1 || p.counts.Tasks != 1 || p.counts.Mounts != 2 || p.counts.Scenarios != 1 {
			t.Fatal(p, err)
		}
		if p.counts.Excluded == nil && p.tasks[0].sources[0].config != "configs/suites/managed/a.yaml" {
			t.Fatal("checkout leaked into diff")
		}
	}
	v2["selected_batches"] = 2
	v3.Tasks = 2
	badTotals := valid
	badTotals.BatchPlans = []runner.BatchPlan{{GroupID: "g", SelectedTasks: 1, InitialMounts: 3}}
	valid.Errors = []string{"failed"}
	for _, v := range []any{nil, map[string]any{}, valid, badTotals, v2, v3} {
		raw, _ := json.Marshal(v)
		if _, err := readPlan(raw); err == nil {
			t.Errorf("accepted invalid plan %s", raw)
		}
	}
}
