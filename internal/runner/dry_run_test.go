package runner

import (
	"context"
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
)

func TestDryRunSeparatesBatchesCombinationsAndMissingCapabilities(t *testing.T) {
	g := environment.GroupSpec{ID: "first", Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1"}, {Role: "client2"}}, Cases: []string{"fs.smoke", "data.fsync_visibility"}}
	h := g
	h.ID, h.Cases = "fresh", []string{"data.remount_persistence"}
	third := environment.GroupSpec{ID: "third", Mode: "attached", Clients: []environment.ClientSpec{{Role: "client1"}}, Cases: []string{"data.remount_persistence"}}
	deferred := g
	deferred.ID, deferred.Clients = "subdir", []environment.ClientSpec{{Role: "client1"}, {Role: "client2", SubdirSourceRole: "client1", Subdir: "sub"}}
	deferred.Cases = []string{"mount_subdir.nested_mapping"}
	cfg := environment.Config{Groups: []environment.GroupSpec{g, h, third, deferred}}
	var p PlanReport
	if err := fillDryRun(context.Background(), cfg, false, &p); err != nil {
		t.Fatal(err)
	}
	s := p.DryRun
	if s.EnvironmentCombinations != 3 || s.Batches != 3 || s.EstimatedInitializations != 3 || s.CandidateTasks != 5 || s.SelectedTasks != 4 || s.InapplicableTasks != 1 || s.EstimatedInitialMounts != 5 || s.EstimatedFinalUnmounts != 5 || s.InapplicableReasons["client.remount"] != 1 {
		t.Fatalf("summary=%+v items=%+v", s, p.Items)
	}
	cfg.Required = map[string][]string{"first": {"not.selected"}}
	p = PlanReport{}
	if err := fillDryRun(context.Background(), cfg, false, &p); err == nil || p.DryRun.UnmetRequiredSelections != 1 || len(p.Errors) != 1 {
		t.Fatalf("unmet required selection was lost: err=%v plan=%+v", err, p)
	}
}

func TestDryRunCountsProfileExclusionsWhenAllTasksInBatchAreExcluded(t *testing.T) {
	const target = "fs.smoke"
	const reason = "declared profile lacks required remote-cache capability"
	cfg := environment.Config{
		Groups: []environment.GroupSpec{
			{ID: "base", Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1"}}, Cases: []string{target, "data.overwrite"}},
			{ID: "other", Mode: "attached", Clients: []environment.ClientSpec{{Role: "client1"}}},
		},
		Required: map[string][]string{},
		ProfileExclusions: map[string][]environment.ProfileExclusion{
			"other": {{CaseID: target, Reason: reason}, {CaseID: "data.overwrite", Reason: reason}},
		},
	}
	if err := filterSuiteTasks(&cfg, Options{CaseName: target}); err != nil {
		t.Fatal(err)
	}
	var p PlanReport
	if err := fillDryRun(context.Background(), cfg, true, &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Items) != 2 || p.Items[1].GroupID != "other" || p.Items[1].CaseID != target || p.Items[1].Applicability != "SKIP" || len(p.Items[1].Missing) != 1 || p.Items[1].Missing[0] != reason {
		t.Fatalf("items=%+v", p.Items)
	}
	s := p.DryRun
	if s.EnvironmentCombinations != 2 || s.CandidateTasks != 2 || s.UniqueCases != 1 || s.Batches != 1 || s.SelectedTasks != 1 || s.InapplicableTasks != 1 || s.InapplicableReasons[reason] != 1 || s.EstimatedInitialMounts != 1 {
		t.Fatalf("summary=%+v", s)
	}
}

func TestDryRunSessionBoundariesAndSkippedTasks(t *testing.T) {
	client := environment.ClientSpec{Role: "client1"}
	group := environment.GroupSpec{ID: "managed", Mode: "managed", Clients: []environment.ClientSpec{client}, Cases: []string{"fs.smoke"}}
	attached := environment.GroupSpec{ID: "borrowed", Mode: "attached", Clients: []environment.ClientSpec{client}, Cases: []string{"fs.smoke", "data.remount_persistence"}}
	cfg := environment.Config{Jobs: 2, Groups: []environment.GroupSpec{group, attached}}
	var p PlanReport
	if err := fillDryRun(context.Background(), cfg, false, &p); err != nil {
		t.Fatal(err)
	}
	if len(p.BatchPlans) != 2 || p.BatchPlans[0].InitialMounts != 1 || p.BatchPlans[1].InitialMounts != 0 || p.BatchPlans[1].SelectedTasks != 1 || p.BatchPlans[1].ParallelTasks != 1 {
		t.Fatalf("wrong lifecycle or included a skipped task: %+v", p.BatchPlans)
	}
}

func TestManagedRegularBatchPlanRetainsCacheAndLifecycleIsolation(t *testing.T) {
	p, err := Plan(context.Background(), Options{
		RunFile: "../../configs/runs/regular.yaml", EnvironmentPath: "../../configs/environments/40-dingofs.yaml",
		StrictCoverage: true, DryRun: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	metadata := map[string]string{
		"fs.cross_parent_lifecycle":                  "single",
		"fs.directory_failure_integrity":             "single",
		"fs.failed_operations_preserve_state":        "single",
		"xattr.lifecycle_matrix":                     "single",
		"data.symlink_semantics":                     "dual",
		"metadata.readdir_stat_manifest_consistency": "triple",
		"metadata.rename_overwrite_identity":         "triple",
		"metadata.unlink_recreate_identity":          "triple",
		"metadata.permission_change_visibility":      "triple",
	}
	reasons := map[isolationReason]int{}
	// Keep the reviewed fixture counts exact. Additional YAML-only cases
	// must add only RunAlone tasks and their own group barriers.
	added := map[string][]string{}
	newSelected, newSkipped := 0, 0
	var target string
	for _, item := range p.Items {
		c, ok := cases.Lookup(item.CaseID)
		if !ok {
			t.Fatalf("unknown case %s", item.CaseID)
		}
		_, registered := registeredPolicy(c)
		if !registered && c.Reusable() {
			if item.Applicability == "SKIP" {
				newSkipped++
				continue
			}
			if item.Applicability != "PENDING_PROBE" || item.CaseConcurrency == nil || *item.CaseConcurrency != unreviewedPolicy {
				t.Fatalf("unexpected policy for %s: %+v", c.ID, item)
			}
			newSelected++
			added[item.GroupID] = append(added[item.GroupID], "unreviewed-case:"+c.ID)
		}
		if item.Applicability != "PENDING_PROBE" {
			continue
		}
		if item.CaseConcurrency == nil {
			t.Fatalf("missing concurrency policy for %s", item.CaseID)
		}
		if item.Suite == "metadata-regression" {
			topology, ok := metadata[item.CaseID]
			if !ok || item.EnvironmentProfile != topology+".no-cache.stage-off" || *item.CaseConcurrency != unreviewedPolicy {
				t.Fatalf("unexpected metadata selection: %+v", item)
			}
			delete(metadata, item.CaseID)
		}
		reasons[item.CaseConcurrency.Reason]++
		if item.CaseConcurrency.Reason == metadataLoadReason {
			target = item.GroupID
		}
	}
	if len(metadata) != 0 {
		t.Fatalf("missing metadata scenarios: %v", metadata)
	}
	if p.Jobs != 2 || p.GroupJobs != 2 || p.DryRun.SelectedTasks != 104+newSelected || p.DryRun.InapplicableTasks != 89+newSkipped ||
		reasons[""] != 56 || reasons[unreviewedReason] != 21+newSelected || reasons[sharedObservationReason] != 21 || reasons[clientLifecycleReason] != 5 || reasons[metadataLoadReason] != 1 {
		t.Fatalf("unexpected selected policies %+v", reasons)
	}
	total, mounts, observed := 0, 0, 0
	found := false
	for _, b := range p.BatchPlans {
		total += b.SelectedTasks
		mounts += b.InitialMounts
		if b.GroupID == target {
			found = b.SelectedTasks == 23+len(added[target]) && b.ParallelTasks == 20 && b.InitialMounts == 2 && !b.FreshClient
		}
	}
	for _, r := range p.GroupResources {
		for _, reason := range added[r.GroupID] {
			if !slices.Contains(r.Scheduling.ExclusiveReasons, reason) {
				t.Fatalf("missing group barrier %s", reason)
			}
		}
		if r.GroupID == target && len(r.Scheduling.ExclusiveReasons) != len(added[target]) {
			t.Fatalf("unexpected pagination group barriers: %v", r.Scheduling.ExclusiveReasons)
		}
		members, cacheGroups := 0, 0
		for _, claim := range r.Scheduling.ResourceClaims {
			if strings.HasPrefix(claim, "cache-member:") {
				members++
			}
			if strings.HasPrefix(claim, "cache-group:") {
				cacheGroups++
			}
		}
		if cacheGroups > 0 || members > 0 {
			observed++
			if cacheGroups != 1 || members != 3 {
				t.Fatalf("missing cache group/member protection: %v", r.Scheduling.ResourceClaims)
			}
		}
	}
	if !found || total != p.DryRun.SelectedTasks || mounts != p.DryRun.EstimatedInitialMounts ||
		len(p.BatchPlans) != p.DryRun.Batches || observed != 12 {
		t.Fatalf("target=%v total=%d mounts=%d cache batches=%d", found, total, mounts, observed)
	}
}
