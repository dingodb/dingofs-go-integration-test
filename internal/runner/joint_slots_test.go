package runner

import (
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/environment"
	"slices"
	"testing"
)

func TestJointSlotIsolation(t *testing.T) {
	cfg := environment.Config{GroupJobs: 2}
	r := cachegroup.Resource{Request: cachegroup.Request{Mode: "isolated", Scope: "group", Members: []string{"member1"}, InitialOnline: []string{"member1"}}, Pool: cachegroup.Pool{Nodes: []cachegroup.Node{
		{ID: "a", Host: "node", ListenIP: "192.0.2.1", ListenPort: 12345, WorkRoot: "/tmp/a"},
		{ID: "b", Host: "node", ListenIP: "192.0.2.1", ListenPort: 12346, WorkRoot: "/tmp/b"},
	}}}
	for _, id := range []string{"one", "two"} {
		cfg.Groups = append(cfg.Groups, environment.GroupSpec{ID: id, Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1", PortRange: []int{12000, 12100}}}, Cases: []string{"cache.joint_remote_repeated_hit"}, CacheResources: map[string]cachegroup.Resource{"subject": r}})
	}
	tasks := makeGroupTasks(cfg)
	if len(tasks[0].Candidates) != 2 || len(tasks[1].Candidates) != 2 {
		t.Fatal("missing candidates")
	}
	a, b := tasks[0].Candidates[0], tasks[1].Candidates[1]
	if a.Exclusive || b.Exclusive || len(a.Keys) != 5 || len(b.Keys) != 5 {
		t.Fatal(a.Keys, b.Keys)
	}
	for _, k := range a.Keys {
		if slices.Contains(b.Keys, k) {
			t.Fatal(k)
		}
	}
	if len(cfg.Groups[0].CacheResources["subject"].Pool.Nodes) != 2 {
		t.Fatal("mutated inventory")
	}
	replay := cfg
	replay.Required = map[string][]string{}
	bindJointReplay(&replay)
	if err := narrowManaged(&replay, []TaskRef{{Group: "one", Case: "cache.joint_remote_repeated_hit", Slot: "b"}}); err != nil {
		t.Fatal(err)
	}
	retried := makeGroupTasks(replay)[0].Candidates
	if len(retried) != 1 || retried[0].Spec.SlotID != "b" || !slices.Contains(retried[0].Keys, "port:12346") {
		t.Fatal("retry changed member")
	}
	for _, change := range []func(*environment.Config){
		func(c *environment.Config) { c.GroupJobs = 1 },
		func(c *environment.Config) { c.Groups[0].Cases = []string{"cache.member_outage_read"} },
		func(c *environment.Config) { c.Groups[0].ConsistencyContract = "close-to-open" },
		func(c *environment.Config) { c.Groups[0].Clients = nil },
		func(c *environment.Config) { c.Groups[0].CacheResources["subject"].Pool.Nodes[1].WorkRoot = "/tmp/a" },
	} {
		copy := cfg
		copy.Groups = slices.Clone(cfg.Groups)
		change(&copy)
		if parallelJointBatch(copy) {
			t.Fatal("unsafe overlap")
		}
	}
}

func TestLongDispatchHonorsBarriers(t *testing.T) {
	tasks := []groupTask{scheduleTask("a"), scheduleTask("b"), scheduleTask("exclusive"), scheduleTask("d"), scheduleTask("e")}
	tasks[2].Candidates[0].Exclusive = true
	for _, i := range []int{1, 4} {
		tasks[i].Candidates[0].Spec.Cases = []string{"data.generation_invalidation_matrix"}
	}
	if got := dispatchOrder(tasks, 2); !slices.Equal(got, []int{1, 0, 2, 4, 3}) {
		t.Fatal(got)
	}
	if got := dispatchOrder(tasks, 1); !slices.Equal(got, []int{0, 1, 2, 3, 4}) {
		t.Fatal(got)
	}
}
