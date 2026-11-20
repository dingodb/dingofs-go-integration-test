package environment

import "testing"

func TestSubdirTopologyIdentifiesDeferredClient(t *testing.T) {
	g := GroupSpec{Mode: "managed", Clients: []ClientSpec{
		{Role: "client1"},
		{Role: "client2", SubdirSourceRole: "client1", Subdir: "nested/scope"},
	}}
	topology, err := g.SubdirTopology()
	if err != nil {
		t.Fatal(err)
	}
	if topology.SourceRole != "client1" || topology.Subdir != "nested/scope" || len(topology.DependentRoles) != 1 || topology.DependentRoles[0] != "client2" {
		t.Fatalf("unexpected topology: %+v", topology)
	}
	if !g.DeferredClient("client2") || g.DeferredClient("client1") {
		t.Fatalf("unexpected deferred roles")
	}
}

func TestSubdirTopologyLeavesOrdinaryGroupEmpty(t *testing.T) {
	g := GroupSpec{Mode: "managed", Clients: []ClientSpec{{Role: "client1"}, {Role: "client2"}}}
	topology, err := g.SubdirTopology()
	if err != nil || topology.SourceRole != "" || len(topology.DependentRoles) != 0 {
		t.Fatalf("ordinary topology = %+v, %v", topology, err)
	}
}

func TestSubdirTopologyRejectsAmbiguousViews(t *testing.T) {
	for name, clients := range map[string][]ClientSpec{
		"different subtrees": {{Role: "client1"}, {Role: "client2", SubdirSourceRole: "client1", Subdir: "scope"}, {Role: "client3", SubdirSourceRole: "client1", Subdir: "other"}},
		"different sources":  {{Role: "client1"}, {Role: "client2", SubdirSourceRole: "client1", Subdir: "scope"}, {Role: "client3", SubdirSourceRole: "observer", Subdir: "scope"}, {Role: "observer"}},
		"chained source":     {{Role: "client1"}, {Role: "client2", SubdirSourceRole: "client1", Subdir: "scope"}, {Role: "client3", SubdirSourceRole: "client2", Subdir: "nested"}},
		"unsafe subtree":     {{Role: "client1"}, {Role: "client2", SubdirSourceRole: "client1", Subdir: "../scope"}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := (GroupSpec{Mode: "managed", Clients: clients}).SubdirTopology(); err == nil {
				t.Fatal("ambiguous topology accepted")
			}
		})
	}
}
