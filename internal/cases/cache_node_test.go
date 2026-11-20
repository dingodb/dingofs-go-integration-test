package cases

import (
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
	"errors"
	"go.yaml.in/yaml/v3"
	"strings"
	"testing"
	"testing/fstest"
)

func cachePtr[T any](v T) *T { return &v }

type cacheNodeFixture struct {
	members    map[string]cachegroup.Member
	actions    []string
	failAction string
	brokenWait bool
	vars       map[string]string
	varReads   []string
	logs       map[string]bool
	resources  []cachegroup.NodeResource
}

func newCacheNodeFixture() *cacheNodeFixture {
	return &cacheNodeFixture{
		members: map[string]cachegroup.Member{},
		vars: map[string]string{
			"dingofs_disk_cache_0_cache_full": "0",
			"dingofs_disk_cache_1_cache_full": "0",
		},
		logs: map[string]bool{"stop(cache=Y": true, "stop(cache=Y,stage=Y)": true, "90.00": true, "95.00": true},
		resources: []cachegroup.NodeResource{{
			Role: "member1", MemberID: "member1",
			DiskFixture: &cachegroup.DiskFixtureEvidence{FreeRatio: .04, SizeBytes: 500 << 20, Device: 77},
			DiskLayout: cachegroup.DiskLayout{Directories: []cachegroup.DiskDirectory{
				{Index: 0, CapacityBytes: 10240, Path: "/fixture/data-0"},
				{Index: 1, CapacityBytes: 20480, Path: "/fixture/data-1"},
			}},
		}, {Role: "member2", MemberID: "member2"}, {Role: "member3", MemberID: "member3"}},
	}
}
func (f *cacheNodeFixture) action(a, r string) error {
	f.actions = append(f.actions, a+":"+r)
	if a == f.failAction {
		return errors.New("injected action failure")
	}
	return nil
}
func (f *cacheNodeFixture) Start(_ context.Context, r string) error {
	if err := f.action("start", r); err != nil {
		return err
	}
	f.members[r] = cachegroup.Member{ID: r, GroupName: "fixture", State: 1, Locked: cachePtr(true), Weight: 100}
	return nil
}
func (f *cacheNodeFixture) Stop(_ context.Context, r string) error {
	if err := f.action("stop", r); err != nil {
		return err
	}
	m := f.members[r]
	m.State = 3
	m.GroupName = ""
	f.members[r] = m
	return nil
}
func (f *cacheNodeFixture) Kill(_ context.Context, r string) error {
	if err := f.action("kill", r); err != nil {
		return err
	}
	m := f.members[r]
	m.State = 3
	f.members[r] = m
	return nil
}
func (f *cacheNodeFixture) Leave(_ context.Context, r string) error {
	if err := f.action("leave", r); err != nil {
		return err
	}
	m := f.members[r]
	m.GroupName = ""
	f.members[r] = m
	return nil
}
func (f *cacheNodeFixture) Unlock(_ context.Context, r string) error {
	if err := f.action("unlock", r); err != nil {
		return err
	}
	m := f.members[r]
	if m.State != 3 {
		return errors.New("unlock before offline")
	}
	m.Locked = cachePtr(false)
	f.members[r] = m
	return nil
}
func (f *cacheNodeFixture) Delete(_ context.Context, r string) error {
	if err := f.action("delete", r); err != nil {
		return err
	}
	m := f.members[r]
	if m.State != 3 || m.Locked == nil || *m.Locked {
		return errors.New("delete before offline unlocked")
	}
	delete(f.members, r)
	return nil
}
func (f *cacheNodeFixture) SetWeight(_ context.Context, r string, w float64) error {
	if err := f.action("weight", r); err != nil {
		return err
	}
	m := f.members[r]
	m.Weight = w
	f.members[r] = m
	return nil
}
func (f *cacheNodeFixture) Observe(_ context.Context, global bool) (cachegroup.Snapshot, error) {
	s := cachegroup.Snapshot{Global: global, GroupName: "fixture"}
	for _, m := range f.members {
		if global || m.GroupName == "fixture" {
			s.Members = append(s.Members, m)
		}
	}
	return s, nil
}
func (f *cacheNodeFixture) Wait(ctx context.Context, w cachegroup.Expectation) (cachegroup.Snapshot, error) {
	s, _ := f.Observe(ctx, true)
	if f.brokenWait {
		return s, errors.New("query unavailable")
	}
	if w.GroupName == "" {
		w.GroupName = "fixture"
	}
	return s, cachegroup.CheckSnapshot(s, w)
}
func (f *cacheNodeFixture) Close(context.Context) error { return f.action("close", "") }
func (f *cacheNodeFixture) Evidence() cachegroup.SessionEvidence {
	return cachegroup.SessionEvidence{GroupName: "fixture", Resources: f.resources}
}
func (f *cacheNodeFixture) CacheVar(_ context.Context, _ string, name string) (string, error) {
	f.varReads = append(f.varReads, name)
	v, ok := f.vars[name]
	if !ok {
		return "", errors.New("missing cache var")
	}
	return v, nil
}
func (f *cacheNodeFixture) CacheLogContains(_ context.Context, _ string, marker string) (bool, error) {
	return f.logs[marker], nil
}
func TestCacheNodeHandlersNeedNoMountAndHonorContract(t *testing.T) {
	ids := []string{"cache_node.start_conf", "cache_node.member_list", "cache_node.member_weight", "cache_node.member_unlock", "cache_node.member_leave", "cache_node.member_delete", "cache_node.sigterm_restart", "cache_node.sigkill_restart"}
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			c, ok := Lookup(id)
			if !ok {
				t.Fatal("missing cache node case")
			}
			l, err := check.New(c.Spec)
			if err != nil {
				t.Fatal(err)
			}
			f := newCacheNodeFixture()
			if err := c.Run(context.Background(), &CaseContext{CacheControl: f, Checks: l}); err != nil {
				t.Fatal(err)
			}
			if got := l.Finish(); got.Status != report.Pass {
				t.Fatalf("contract incomplete: %+v", got)
			}
			if c.Execution.Clients.Mode != NoClients {
				t.Fatal("cache case requires client mount")
			}
			if id == "cache_node.member_leave" {
				for _, a := range f.actions {
					if strings.HasPrefix(a, "kill:") || strings.HasPrefix(a, "stop:") {
						t.Fatal("leave is disguised stop")
					}
				}
			}
			if id == "cache_node.member_delete" {
				if _, ok := f.members["member2"]; ok {
					t.Fatal("member not deleted")
				}
			}
		})
	}
}
func TestCacheNodeFailuresNeverPassOrContinueMutation(t *testing.T) {
	c, ok := Lookup("cache_node.member_delete")
	if !ok {
		t.Fatal("missing case")
	}
	for _, mode := range []string{"start", "kill", "unlock", "delete", "query"} {
		t.Run(mode, func(t *testing.T) {
			f := newCacheNodeFixture()
			if mode == "query" {
				f.brokenWait = true
			} else {
				f.failAction = mode
			}
			l, _ := check.New(c.Spec)
			err := c.Run(context.Background(), &CaseContext{CacheControl: f, Checks: l})
			if err == nil {
				t.Fatal("failure accepted")
			}
			if mode == "query" && len(f.actions) != 0 {
				t.Fatal("mutated after failed initial query")
			}
			if l.Finish().Status == report.Pass {
				t.Fatal("failed case marked pass")
			}
		})
	}
}

func TestCacheNodeDefinitionRejectsInvalidMemberRequirements(t *testing.T) {
	c, ok := Lookup("cache_node.member_delete")
	if !ok {
		t.Fatal("missing case")
	}
	for _, change := range []func(*Registration){
		func(r *Registration) { r.Execution.CacheMembers = nil },
		func(r *Registration) { r.Execution.CacheMembers = []string{"member1", "member1"} },
	} {
		d := cloneDefinition(c.Definition)
		r := registrations[d.ID]
		change(&r)
		data, err := yaml.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		_, err = LoadCatalog(fstest.MapFS{"definitions/cache_node/case.yaml": {Data: data}}, map[string]Registration{d.ID: r})
		if err == nil {
			t.Fatal("invalid cache-node registration accepted")
		}
	}
	d := cloneDefinition(c.Definition)
	d.Steps[0].Actor = "client"
	data, err := yaml.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = LoadCatalog(fstest.MapFS{"definitions/cache_node/case.yaml": {Data: data}}, map[string]Registration{d.ID: registrations[d.ID]}); err == nil {
		t.Fatal("invalid cache-node actor accepted")
	}
}
func TestCacheNodeCatalogReturnsIndependentRequirements(t *testing.T) {
	c, _ := Lookup("cache_node.member_delete")
	c.Execution.CacheMembers[0] = "mutated"
	c.Execution.Capabilities[0] = "mutated"
	again, _ := Lookup("cache_node.member_delete")
	if again.Execution.CacheMembers[0] != "member1" || again.Execution.Capabilities[0] != "cache.member.observe" {
		t.Fatal("catalog requirements share mutable backing arrays")
	}
}

func TestCacheWaitDoesNotMarkTransportFailureAsProductFailure(t *testing.T) {
	for _, tc := range []struct {
		name      string
		transport bool
		want      report.Status
	}{
		{"transport", true, report.Inconclusive}, {"state mismatch", false, report.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCacheNodeFixture()
			f.brokenWait = tc.transport
			l, _ := check.New(check.Spec{Required: []string{"online"}})
			err := cacheWait(context.Background(), &CaseContext{CacheControl: f, Checks: l}, "online", cachegroup.Expectation{Count: cachePtr(1)})
			if err == nil {
				t.Fatal("failure missing")
			}
			if got := l.Finish(); got.Status != tc.want {
				t.Fatalf("ledger status=%s want=%s", got.Status, tc.want)
			}
		})
	}
}
