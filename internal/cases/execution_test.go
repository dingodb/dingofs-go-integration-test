package cases

import (
	"dingofs-test/internal/cachepath"
	"testing"
)

func TestExecutionJointModeRequiresOwnedSingleClient(t *testing.T) {
	good := jointNormalRegistration("fill_write_read", cachepath.JointFillCTO).Execution
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*ExecutionRequirements){
		func(e *ExecutionRequirements) { e.JointMode = "unknown" },
		func(e *ExecutionRequirements) { e.Capabilities = []string{"client.remount"} },
		func(e *ExecutionRequirements) { e.Clients = ClientRequirements{Mode: NoClients} },
		func(e *ExecutionRequirements) { e.CacheMembers = []string{"member2"} },
	} {
		e := good.Clone()
		mutate(&e)
		if e.Validate() == nil {
			t.Fatalf("invalid joint requirements accepted: %+v", e)
		}
	}
}

func TestExecutionRejectsMissingMode(t *testing.T) {
	if (ExecutionRequirements{}).Validate() == nil {
		t.Fatal("missing mode accepted")
	}
}

func TestRegisteredResourceRequirements(t *testing.T) {
	cache, ok := ExecutionFor("cache_node.member_list")
	if !ok || len(cache.CacheMembers) != 3 || cache.CacheMembers[2] != "member3" {
		t.Fatalf("cache members missing from registration: %+v", cache)
	}
	cache.CacheMembers[0] = "changed"
	again, _ := ExecutionFor("cache_node.member_list")
	if again.CacheMembers[0] != "member1" {
		t.Fatal("cache member requirement aliases registration")
	}
	strict, _ := ExecutionFor("data.close_to_open_overwrite_visibility")
	if len(strict.ConsistencyContracts) != 1 || strict.ConsistencyContracts[0] != "final-consistency" {
		t.Fatalf("strict contract missing: %+v", strict)
	}
	bounded, _ := ExecutionFor("data.unlink_open_fd")
	if len(bounded.ConsistencyContracts) != 1 || bounded.ConsistencyContracts[0] != "final-consistency" {
		t.Fatalf("bounded contract missing: %+v", bounded)
	}
}

func TestExecutionRejectsInvalidResourceRequirements(t *testing.T) {
	for _, tc := range []struct {
		name string
		r    Registration
	}{
		{"duplicate contract", withContracts(pairRegistration(nil), "close-to-open", "close-to-open")},
		{"unknown contract", withContracts(pairRegistration(nil), "future")},
		{"missing pair contract", withContracts(pairRegistration(nil))},
		{"single-client contract", withContracts(singleRegistration(nil), "close-to-open")},
		{"duplicate cache member", withCacheMembers(cacheRegistration(nil), "member1", "member1")},
		{"invalid cache member", withCacheMembers(cacheRegistration(nil), "../member")},
		{"client case cache member", withCacheMembers(pairRegistration(nil), "member1")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.r.Execution.Validate(); err == nil {
				t.Fatalf("invalid requirements accepted: %+v", tc.r.Execution)
			}
		})
	}
}
func TestExecutionMultiBinding(t *testing.T) {
	c := ClientRequirements{Mode: WriterReaders, MinReaders: 2, IndependentMounts: true, SameFilesystem: true}
	for _, roles := range [][]string{{"client1", "client2", "reader3"}, {"client1", "client2", "client3", "client"}} {
		if _, e := c.BindRoles(roles); e == nil {
			t.Fatal("invalid roles accepted")
		}
	}
	got, e := c.BindRoles([]string{"client4", "client1", "client3", "client2"})
	if e != nil || len(got) != 4 {
		t.Fatalf("%v %v", got, e)
	}
}
func TestExecutionLookupCopiesCapabilities(t *testing.T) {
	a, _ := ExecutionFor("data.fsync_crash_recovery")
	a.Capabilities[0] = "changed"
	b, _ := ExecutionFor("data.fsync_crash_recovery")
	if b.Capabilities[0] == "changed" {
		t.Fatal("shared capabilities")
	}
}

func TestExecutionInvalidCapabilities(t *testing.T) {
	for _, r := range []Registration{singleRegistration(nil, "client.remount"), pairRegistration(nil, "client.crash"), pairRegistration(nil, "cache.member.observe", "cache.member.control"), cacheRegistration(nil, "cache.member.control")} {
		if r.Execution.Validate() == nil {
			t.Fatalf("invalid execution accepted: %+v", r.Execution)
		}
	}
	if _, e := (ClientRequirements{Mode: NoClients}).BindRoles([]string{"client"}); e == nil {
		t.Fatal("no-client bound a client")
	}
}
func TestExecutionCatalogRejectsActorOutsideContract(t *testing.T) {
	d := CaseDefinition{Category: "filesystem-function", Steps: []StepDefinition{{ID: "read", Actor: "client2"}}}
	if validateRegisteredDefinition(d, singleRegistration(nil).Execution) == nil {
		t.Fatal("unbound reader accepted")
	}
	d.Steps = nil
	if validateRegisteredDefinition(d, cacheRegistration(nil).Execution) == nil {
		t.Fatal("filesystem case accepted no-client contract")
	}
}
