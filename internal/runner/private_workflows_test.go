package runner

import (
	"dingofs-test/internal/config"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"testing"
)

func TestPrivateWorkflowPolicy(t *testing.T) {
	for id, rule := range privateWorkflows {
		c := mustCase(t, id)
		if c.ContractDigest != rule.digest || policyFor(c).Mode != runAloneMode {
			t.Errorf("review %s: digest or intra-session policy changed", id)
		}
	}
	for _, tc := range []struct {
		name   string
		light  bool
		groups int
	}{{"metadata-p0", true, 2}, {"namespace-integrity", true, 3}, {"metadata-boundaries", true, 2}, {"integration", false, 3}} {
		file := map[string]string{"integration": "file", "metadata-p0": "permission", "namespace-integrity": "namespace", "metadata-boundaries": "attribute"}[tc.name]
		cfg, err := config.LoadSelectionEnvironmentFile("../../configs/suites/filesystem/"+file+".yaml", "", tc.name, "../../configs/environments/40-dingofs-DingoStore.yaml")
		if err != nil {
			t.Fatal(err)
		}
		if err = resolveOverrides(&cfg); err != nil {
			t.Fatal(err)
		}
		if cfg.Jobs != 1 || cfg.GroupJobs != 2 || len(cfg.Groups) != tc.groups {
			t.Fatal(tc.name, "wrong session limits")
		}
		for _, g := range cfg.Groups {
			for _, slot := range append([]environment.GroupSpec{g}, cfg.GroupCandidates[g.ID]...) {
				if r := groupResources(slot); r.Exclusive {
					t.Fatal(slot.ID, r.ExclusiveReasons)
				}
				for _, cl := range slot.Clients {
					if (cl.OverrideFlags["buffer_pool_mb"] == "64") != tc.light || slot.LightweightClients != tc.light {
						t.Fatal(tc.name, slot.ID, "unexpected client budget")
					}
				}
			}
		}
	}
}

func TestPrivateWorkflowFallback(t *testing.T) {
	makeGroup := func() environment.GroupSpec {
		return environment.GroupSpec{Mode: "managed", LightweightClients: true, ClientBaseConfig: "templates/client.conf", Clients: []environment.ClientSpec{{Profile: "p", PortRange: []int{1, 2}}, {Profile: "p", PortRange: []int{1, 2}}}, Profiles: map[string]environment.ProfileSpec{"p": {}}, Cases: []string{"fs.directory_failure_integrity"}}
	}
	g := makeGroup()
	c := mustCase(t, g.Cases[0])
	if !lightweightEligible(g) {
		t.Fatal("expected lightweight")
	}
	c.ContractDigest = "changed"
	if reviewedPrivateWorkflow(g, c) {
		t.Fatal("stale contract")
	}
	for _, change := range []func(*environment.GroupSpec){
		func(g *environment.GroupSpec) { g.Mode = "attached" },
		func(g *environment.GroupSpec) { g.Clients[0].PortRange = nil },
		func(g *environment.GroupSpec) { g.Clients[0].SubdirSourceRole = "writer" },
		func(g *environment.GroupSpec) { g.Profiles["p"] = environment.ProfileSpec{EnableStage: true} },
		func(g *environment.GroupSpec) { g.Profiles["p"] = environment.ProfileSpec{CacheGroup: "other"} },
		func(g *environment.GroupSpec) { g.MutableTestFilesystem = true },
		func(g *environment.GroupSpec) { g.ConsistencyContract = "close-to-open" },
		func(g *environment.GroupSpec) { g.Cases = append(g.Cases, "metadata.cross_client_manifest_10k") },
		func(g *environment.GroupSpec) { g.LightweightClients = false },
		func(g *environment.GroupSpec) { g.ClientBaseConfig = "/custom" },
	} {
		g := makeGroup()
		change(&g)
		if lightweightEligible(g) {
			t.Fatal("invalid lightweight selection", g.ID)
		}
	}
	g.Clients[0].Overrides = configfile.Overrides{"buffer_pool_mb": {Literal: "128"}}
	cfg := environment.Config{Groups: []environment.GroupSpec{g}}
	if err := resolveOverrides(&cfg); err != nil {
		t.Fatal(err)
	}
	if g.Clients[0].OverrideFlags["buffer_pool_mb"] != "128" || g.Clients[1].OverrideFlags["buffer_pool_mb"] != "" || cfg.Groups[0].LightweightClients {
		t.Fatal("overrode explicit setting or partially switched")
	}
}
