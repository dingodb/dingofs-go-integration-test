package runner

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"slices"
	"testing"
	"time"
)

func TestGroupResourceClaimsAllowReviewedSharedCacheAccess(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := environment.GroupSpec{ID: "a", Mode: "managed", WorkRoot: "/work/a", Cases: []string{"fs.smoke"}, Clients: []environment.ClientSpec{{ID: "alpha", Role: "client1", Host: "alias-a", DummyServerPort: 11101, Profile: "p"}}, Profiles: map[string]environment.ProfileSpec{"p": {CacheGroup: "shared"}}}
	a := groupResources(g)
	g.ID = "b"
	g.WorkRoot = "/work/b"
	g.Clients[0].ID = "beta"
	g.Clients[0].Host = "alias-b"
	g.Clients[0].DummyServerPort = 11102
	b := groupResources(g)
	if haveSharedKey(a.Keys, b.Keys) {
		t.Fatalf("ordinary access to a shared cache should not serialize independent clients: %v %v", a.Keys, b.Keys)
	}
	g.Cases = []string{"cache.remote_read"}
	b = groupResources(g)
	a = groupResources(environment.GroupSpec{ID: "a", Mode: "managed", WorkRoot: "/work/a", Cases: []string{"cache.remote_read"}, Clients: []environment.ClientSpec{{ID: "alpha", Role: "client1", DummyServerPort: 11101, Profile: "p"}}, Profiles: map[string]environment.ProfileSpec{"p": {CacheGroup: "shared"}}})
	if !haveSharedKey(a.Keys, b.Keys) {
		t.Fatalf("metric observations on the same cache must serialize: %v %v", a.Keys, b.Keys)
	}
	if a.Exclusive || b.Exclusive {
		t.Fatal("reviewed namespace cases should allow group parallelism")
	}
}

func TestBorrowedCacheMembersAreClaimedOnlyForObservations(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	base := environment.GroupSpec{Mode: "managed", Cases: []string{"fs.smoke"}, Clients: []environment.ClientSpec{{ID: "client", DummyServerPort: 12001, Profile: "p"}}, Profiles: map[string]environment.ProfileSpec{"p": {CacheGroup: "shared"}}}
	cfg := environment.Config{Groups: []environment.GroupSpec{base}, CacheGroups: map[string]cachegroup.Spec{"shared": {Name: "shared", ExpectedMembers: []string{"10.0.0.1:50020"}}}}
	ordinary := makeGroupTasks(cfg)[0].Candidates[0]
	if slices.Contains(ordinary.Keys, "cache-member:10.0.0.1:50020") {
		t.Fatalf("ordinary cache access claimed a global metric source: %v", ordinary.Keys)
	}
	cfg.Groups[0].Cases = []string{"cache.remote_read"}
	observed := makeGroupTasks(cfg)[0].Candidates[0]
	if !slices.Contains(observed.Keys, "cache-member:10.0.0.1:50020") {
		t.Fatalf("cache observation did not claim its metric source: %v", observed.Keys)
	}
}
func TestGroupUnknownAndStrictContractsRemainExclusive(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	for _, g := range []environment.GroupSpec{{Cases: []string{"future.case"}}, {Cases: []string{"fs.smoke"}, ConsistencyContract: "close-to-open"}} {
		if !groupResources(g).Exclusive {
			t.Fatalf("unsafe group allowed: %+v", g)
		}
	}
}
func haveSharedKey(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}

func TestClaimedAttachedIdentityCannotChangeBeforeExecution(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	before := map[string]executor.Identity{"client": {HostID: "host", MountID: 10}}
	after := map[string]executor.Identity{"client": {HostID: "host", MountID: 11}}
	if err := validateClaimedIdentities(before, after); err == nil {
		t.Fatal("changed mount can escape scheduled resource claims")
	}
	if err := validateClaimedIdentities(before, before); err != nil {
		t.Fatal(err)
	}
}

func TestGroupIsolationIsSeparateFromCaseConcurrency(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	c := mustCase(t, "data.append_visibility")
	if policyFor(c) != parallelPolicy {
		t.Fatal("audited namespace case should allow intra-group concurrency")
	}
	if groupResources(environment.GroupSpec{Cases: []string{c.ID}}).Exclusive {
		t.Fatal("isolated clients can run reviewed namespace groups concurrently")
	}
	c.Definition.Version++
	if groupCaseIsolated(c) {
		t.Fatal("new definition version must be reviewed")
	}
}

func TestPaginationIsolationIsVersionedAndPreservesResourceGuards(t *testing.T) {
	c := mustCase(t, "meta.readdir_pagination_large_dir")
	g := environment.GroupSpec{Mode: "managed", Cases: []string{c.ID}, Clients: []environment.ClientSpec{
		{Role: "client1", Profile: "p", PortRange: []int{12000, 12100}},
	}}
	if policyFor(c) != metadataLoadPolicy || groupResources(g).Exclusive {
		t.Fatal("pagination must run alone inside the managed session only")
	}
	c.Definition.Version++
	if policyFor(c) != unreviewedPolicy || groupCaseIsolated(c) {
		t.Fatal("unreviewed pagination version lost its global barrier")
	}
	g.Profiles = map[string]environment.ProfileSpec{"p": {CacheGroup: "shared"}}
	if !slices.Contains(groupResources(g).Keys, "cache-group:shared") {
		t.Fatal("cache observations may be polluted by pagination")
	}
	g.ConsistencyContract = "close-to-open"
	if !groupResources(g).Exclusive {
		t.Fatal("strict timing protection lost")
	}
	g.ConsistencyContract, g.Mode = "final-consistency", "attached"
	if !groupResources(g).Exclusive {
		t.Fatal("unverified borrowed client allowed to overlap")
	}
}

func TestReviewedNamespaceGroupsOverlapOnIndependentClients(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	cfg := environment.Config{Groups: []environment.GroupSpec{
		{ID: "a", Mode: "managed", WorkRoot: "/work/a", ConsistencyContract: "bounded-convergence", Cases: []string{"data.append_visibility"}, Clients: []environment.ClientSpec{{ID: "a", DummyServerPort: 12001}}},
		{ID: "b", Mode: "managed", WorkRoot: "/work/b", ConsistencyContract: "bounded-convergence", Cases: []string{"meta.rename_visibility"}, Clients: []environment.ClientSpec{{ID: "b", DummyServerPort: 12002}}},
	}}
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	done := make(chan bool, 1)
	go func() {
		for i := 0; i < 2; i++ {
			select {
			case <-entered:
			case <-ctx.Done():
				close(release)
				done <- false
				return
			}
		}
		close(release)
		done <- true
	}()
	_, peak := scheduleGroups(ctx, 2, makeGroupTasks(cfg), func(context.Context, environment.GroupSpec) report.Report {
		entered <- struct{}{}
		<-release
		return report.Report{}
	})
	if !<-done || peak != 2 {
		t.Fatalf("reviewed groups did not overlap: peak=%d", peak)
	}
}

func TestSequenceRetainsSourceClaims(t *testing.T) {
	for _, extra := range []string{"cache.remote_read", "unknown.case"} {
		g := environment.GroupSpec{ID: "one", Mode: "managed", Cases: []string{"fs.smoke", extra}, Clients: []environment.ClientSpec{{ID: "alpha", Role: "client1", DummyServerPort: 11101, Profile: "p"}}, Profiles: map[string]environment.ProfileSpec{"p": {CacheGroup: "shared"}}}
		cfg := environment.Config{ConfigVersion: 4, Groups: []environment.GroupSpec{g}, GroupCandidates: map[string][]environment.GroupSpec{"one": {g}}, Required: map[string][]string{}}
		ids := []string{"fs.smoke"}
		if e := filterSuiteTasks(&cfg, Options{SequenceCases: ids, BusinessCases: ids}); e != nil {
			t.Fatal(e)
		}
		for _, filtered := range []environment.GroupSpec{cfg.Groups[0], cfg.GroupCandidates["one"][0]} {
			claims := groupResources(filtered)
			if !slices.Equal(filtered.Cases, ids) || !slices.Contains(claims.Keys, "cache-group:shared") || claims.Exclusive != groupResources(g).Exclusive {
				t.Fatalf("filtered %s: %+v", extra, claims)
			}
		}
	}
}
