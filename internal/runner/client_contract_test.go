package runner

import (
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"strings"
	"testing"
)

func contractResources() (environment.GroupSpec, map[string]environment.Resource) {
	g := environment.GroupSpec{Clients: []environment.ClientSpec{{Role: "client1"}, {Role: "client2"}, {Role: "client3"}}}
	out := map[string]environment.Resource{}
	for i, c := range g.Clients {
		id := executor.Identity{HostID: "host", MountID: uint64(i + 1), Device: []string{"1", "2", "3"}[i], FSType: "fuse.dingofs", Source: "fs", Root: "/"}
		out[c.Role] = environment.Resource{Role: c.Role, HostID: id.HostID, MountID: id.MountID, Identity: id}
	}
	return g, out
}
func TestCaseClientContractRejectsInvalidPreparedBindings(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	c, _ := cases.Lookup("data.multi_reader_visibility")
	for _, kind := range []string{"valid", "same-mount", "other-filesystem", "missing", "unrelated-role"} {
		t.Run(kind, func(t *testing.T) {
			g, resources := contractResources()
			switch kind {
			case "same-mount":
				resources["client3"] = resources["client2"]
			case "other-filesystem":
				r := resources["client3"]
				r.Identity.Source = "other"
				resources["client3"] = r
			case "missing":
				delete(resources, "client3")
			case "unrelated-role":
				g.Clients = append(g.Clients, environment.ClientSpec{Role: "observer"})
			}
			bound, err := validateCaseClients(c, g, resources)
			if (err == nil) != (kind == "valid") {
				t.Fatalf("%s: bound=%v err=%v", kind, bound, err)
			}
			if err == nil && (len(bound) != 3 || bound[0] != "client1") {
				t.Fatalf("wrong bound scope %v", bound)
			}
		})
	}
}
func TestPairBindsOnlyItsRegisteredRoles(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	c, _ := cases.Lookup("data.overwrite_visibility")
	g, resources := contractResources()
	roles, err := validateCaseClients(c, g, resources)
	if err != nil || len(roles) != 2 || roles[0] != "client1" || roles[1] != "client2" {
		t.Fatalf("pair scope=%v err=%v", roles, err)
	}
}

func TestPairWithinCrossHostGroupUsesGroupScopedPermissions(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	c, _ := cases.Lookup("data.overwrite_visibility")
	g, resources := contractResources()
	g.CrossHostPermissionsExplicit = true
	extra := resources["client3"]
	extra.HostID = "other-host"
	extra.Identity.HostID = extra.HostID
	resources["client3"] = extra
	all := map[string]executor.Identity{}
	for role, resource := range resources {
		all[role] = resource.Identity
	}
	if err := validateMountSet(all, true); err != nil {
		t.Fatalf("group should satisfy cross-host preflight: %v", err)
	}
	if _, err := validateCaseClients(c, g, resources); err != nil {
		t.Fatalf("same-host pair inside valid cross-host group rejected: %v", err)
	}
}

func TestSameMountCTOBindsOneRealMount(t *testing.T) {
	g, resources := contractResources()
	g.Clients = g.Clients[:1]
	g.SameClientCTO = true
	c, ok := g.LookupCase("data.close_to_open_visibility")
	if !ok {
		t.Fatal("missing same-client case")
	}
	roles, err := validateCaseClients(c, g, resources)
	if err != nil || len(roles) != 1 || roles[0] != "client1" {
		t.Fatalf("roles %v, error %v", roles, err)
	}
	var r report.CaseResult
	addCaseMetadata(&r, c)
	if strings.Contains(r.CaseName, "跨客户端") || !strings.Contains(r.CaseName, "同客户端") || r.DefinitionSnapshot.Execution.Clients.IndependentMounts {
		t.Fatalf("misleading same-client snapshot: %s", r.CaseName)
	}
	g.SameClientCTO = false
	c, _ = g.LookupCase(c.ID)
	if _, err = validateCaseClients(c, g, resources); err == nil {
		t.Fatal("dual case ran without client2")
	}
}
