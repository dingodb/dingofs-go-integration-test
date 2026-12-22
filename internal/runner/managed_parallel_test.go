package runner

import (
	"context"
	"slices"
	"testing"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/config"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

func TestManagedNamespaceReviewIsOnlyForSeparateSessions(t *testing.T) {
	g := environment.GroupSpec{
		Mode: "managed", ConsistencyContract: "final-consistency",
		Clients: []environment.ClientSpec{
			{Role: "client1", PortRange: []int{12000, 12100}},
			{Role: "client2", PortRange: []int{12000, 12100}},
		},
	}
	for id := range managedNamespaceContracts {
		c := mustCase(t, id)
		g.Cases = []string{id}
		if !reviewedManagedGroup(g, c) || groupResources(g).Exclusive || policyFor(c).Mode != runAloneMode || !requiresIsolation(g, c) {
			t.Errorf("%s: recheck contract, same-session isolation and standalone evidence", id)
		}
		c.ContractDigest = "changed"
		if reviewedManagedGroup(g, c) {
			t.Errorf("%s retained review with a modified contract", id)
		}
	}
	g.Cases = []string{"meta.remote_metadata_matrix"}
	for _, change := range []func(*environment.GroupSpec){
		func(g *environment.GroupSpec) { g.Mode = "attached" },
		func(g *environment.GroupSpec) { g.ConsistencyContract = "close-to-open" },
		func(g *environment.GroupSpec) { g.Clients[0].PortRange = nil; g.Clients[0].DummyServerPort = 12001 },
		func(g *environment.GroupSpec) { g.Clients[1].SubdirSourceRole = "client1" },
		func(g *environment.GroupSpec) { g.Cases = append(g.Cases, "metadata.cross_client_manifest_10k") },
	} {
		other := g
		other.Clients = slices.Clone(g.Clients)
		change(&other)
		if !groupResources(other).Exclusive {
			t.Errorf("unexpected cross-group admission: %+v", other)
		}
	}
}

func TestManagedSuiteParallelism(t *testing.T) {
	for _, test := range []struct {
		file, suite  string
		jobs, groups int
	}{
		{"cache/read-path", "cache-read-path", 2, 11},
		{"consistency/close-to-open", "close-to-open", 1, 5},
		{"consistency/visibility", "cache-smoke", 2, 4},
		{"consistency/visibility", "cache-consistency", 2, 11},
		{"consistency/metadata", "metadata-cache", 1, 13},
		{"consistency/metadata", "metadata-single", 2, 6},
	} {
		t.Run(test.suite, func(t *testing.T) {
			cfg, err := config.LoadSelectionEnvironmentFile("../../configs/suites/"+test.file+".yaml", "", test.suite, "../../configs/environments/40-dingofs-DingoStore.yaml")
			if err != nil {
				t.Fatal(err)
			}
			tasks := makeGroupTasks(cfg)
			if cfg.GroupJobs != 2 || cfg.Jobs != test.jobs || len(tasks) != test.groups {
				t.Fatalf("%d groups, limits %d/%d", len(tasks), cfg.GroupJobs, cfg.Jobs)
			}
			for _, task := range tasks {
				c := task.Candidates[0]
				if c.Exclusive {
					t.Errorf("%s lost cross-group eligibility: %v", c.Spec.ID, c.ExclusiveReasons)
				}
			}
		})
	}
}

func TestSharedCacheWaitsOnlyForConflictingObservations(t *testing.T) {
	group := func(id, name, caseID string) environment.GroupSpec {
		return environment.GroupSpec{
			ID: id, Mode: "managed", Cases: []string{caseID}, WorkRoot: "/" + id,
			Clients:  []environment.ClientSpec{{Role: "client1", Profile: "p", PortRange: []int{12000, 12100}}},
			Profiles: map[string]environment.ProfileSpec{"p": {CacheGroup: name}},
		}
	}
	const endpoint = "10.0.0.1:50020"
	cfg := environment.Config{
		CacheGroups: map[string]cachegroup.Spec{
			"a":     {Name: "a", ExpectedMembers: []string{endpoint}},
			"alias": {Name: "alias", ExpectedMembers: []string{endpoint}},
		},
		Groups: []environment.GroupSpec{
			group("first", "a", "fs.smoke"), group("second", "a", "fs.smoke"),
			group("observer", "alias", "cache.remote_read"), group("other", "b", "fs.smoke"),
		},
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	start := make(chan string, 4)
	stop := map[string]chan struct{}{}
	for _, g := range cfg.Groups {
		stop[g.ID] = make(chan struct{})
	}
	done := make(chan []groupOutcome, 1)
	go func() {
		results, _ := scheduleGroups(ctx, 3, makeGroupTasks(cfg), func(ctx context.Context, g environment.GroupSpec) report.Report {
			start <- g.ID
			select {
			case <-stop[g.ID]:
			case <-ctx.Done():
			}
			return report.Report{}
		})
		done <- results
	}()
	for range 3 {
		if receiveGroup(t, start) == "observer" {
			t.Fatal("observer ran during ordinary traffic")
		}
	}
	close(stop["first"])
	close(stop["second"])
	if receiveGroup(t, start) != "observer" {
		t.Fatal("did not dispatch observer after both groups finished")
	}
	close(stop["observer"])
	close(stop["other"])
	results := <-done
	if ctx.Err() != nil || !slices.Contains(results[2].WaitReasons, "resource:cache-member:"+endpoint) ||
		results[2].ExecutionStartOffset < max(results[0].ExecutionEndOffset, results[1].ExecutionEndOffset) {
		t.Fatalf("observation window not isolated: %v", results[2].WaitReasons)
	}
}

func TestCacheObservationBlocksTrafficAndQuarantinesOnlyItsResources(t *testing.T) {
	for _, dirty := range []bool{true, false} {
		tasks := []groupTask{scheduleTask("observer", "cache-group:a"), scheduleTask("traffic"), scheduleTask("other")}
		tasks[1].Candidates[0].SharedKeys = []string{"cache-group:a"}
		tasks[2].Candidates[0].SharedKeys = []string{"cache-group:b"}
		started := make(chan string, 3)
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		release := make(chan struct{})
		done := make(chan []groupOutcome, 1)
		go func() {
			out, _ := scheduleGroups(ctx, 2, tasks, func(ctx context.Context, g environment.GroupSpec) report.Report {
				started <- g.ID
				if g.ID == "observer" {
					select {
					case <-release:
					case <-ctx.Done():
					}
					if dirty {
						return report.Report{CleanupErrors: []string{"unverified cleanup"}}
					}
				}
				return report.Report{}
			})
			done <- out
		}()
		first, second := receiveGroup(t, started), receiveGroup(t, started)
		close(release)
		out := <-done
		cancel()
		if first == "traffic" || second == "traffic" || !out[2].Started || out[1].Started == dirty {
			t.Fatalf("unexpected starts %s %s, dirty=%v", first, second, dirty)
		}
	}
}

func TestSharedCacheCleanupFailureBlocksTrafficAndObservations(t *testing.T) {
	const key = "cache-member:10.0.0.1:50020"
	tasks := []groupTask{scheduleTask("dirty"), scheduleTask("traffic"), scheduleTask("observer", key), scheduleTask("other")}
	for _, i := range []int{0, 1} {
		tasks[i].Candidates[0].SharedKeys = []string{key}
	}
	tasks[3].Candidates[0].SharedKeys = []string{"cache-member:10.0.0.2:50020"}
	out, _ := scheduleGroups(t.Context(), 1, tasks, func(_ context.Context, g environment.GroupSpec) report.Report {
		if g.ID == "dirty" {
			return report.Report{CleanupErrors: []string{"unverified cleanup"}}
		}
		return report.Report{}
	})
	if !out[0].Started || out[1].Started || out[2].Started || !out[3].Started {
		t.Fatal("shared member quarantine must affect only subsequent users of the same member")
	}
}
