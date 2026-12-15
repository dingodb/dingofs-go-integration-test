package applicability

import (
	"slices"
	"strings"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
)

func TestRoleControlFollowsOwnership(t *testing.T) {
	g := environment.GroupSpec{Mode: "attached", Clients: []environment.ClientSpec{{Role: "client1"}, {Role: "client2"}, {Role: "client3"}}}
	for _, row := range []struct {
		id            string
		stop, restart bool
	}{
		{"data.generation_invalidation_matrix", false, true},
		{"data.two_writer_truncate_append", false, false},
		{"data.writeback_stale_stage_no_replay", true, true},
	} {
		c, ok := cases.Lookup(row.id)
		if !ok {
			t.Fatal(row.id)
		}
		attached := Missing(c, g)
		if slices.Contains(attached, "client.role-stop") != row.stop || slices.Contains(attached, "client.role-restart") != row.restart {
			t.Errorf("%s attached missing %v", row.id, attached)
		}
		owned := g
		owned.Mode = "managed"
		if missing := Missing(c, owned); len(missing) > 0 {
			t.Errorf("%s managed missing %v", row.id, missing)
		}
	}
}

func TestWritebackChecksOnlyTheWriterAndEffectiveSuffix(t *testing.T) {
	fill, all, suffix := false, "", ".other"
	writer := environment.ProfileSpec{CacheStore: "disk", EnableCache: true, EnableStage: true, FillGroupCache: &fill, Writeback: true, WritebackSuffix: &all}
	g := environment.GroupSpec{Mode: "managed", Clients: []environment.ClientSpec{{Role: "client2", Profile: "read"}, {Role: "client1", Profile: "write"}, {Role: "client3", Profile: "read"}}, Profiles: map[string]environment.ProfileSpec{"read": {CacheStore: "none"}}}
	for _, id := range []string{"data.writeback_restart_recovery", "data.writeback_remote_persistence", "data.writeback_stale_stage_no_replay"} {
		c, ok := cases.Lookup(id)
		if !ok {
			t.Fatal(id)
		}
		g.Profiles["write"] = writer
		if why := CacheProfileMismatch(c.Execution, g); why != "" {
			t.Errorf("%s: %s", id, why)
		}
		for _, update := range []func(*environment.ProfileSpec){
			func(p *environment.ProfileSpec) { p.WritebackSuffix = nil },
			func(p *environment.ProfileSpec) { p.WritebackSuffix = &suffix },
			func(p *environment.ProfileSpec) { p.Writeback = false },
			func(p *environment.ProfileSpec) { p.EnableStage = false },
			func(p *environment.ProfileSpec) { p.CacheGroup = "external" },
			func(p *environment.ProfileSpec) { *p = g.Profiles["read"] },
		} {
			p := writer
			update(&p)
			g.Profiles["write"] = p
			if why := CacheProfileMismatch(c.Execution, g); !strings.Contains(why, "client1") {
				t.Errorf("%s accepted invalid writer: %s", id, why)
			}
		}
	}
}

func TestMemberOutageChecksBothRolesAndGroup(t *testing.T) {
	fill := true
	p := environment.ProfileSpec{CacheStore: "none", EnableStage: true, FillGroupCache: &fill, CacheGroup: "isolated"}
	g := environment.GroupSpec{Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1", Profile: "a"}, {Role: "client2", Profile: "b"}}, Profiles: map[string]environment.ProfileSpec{"a": p, "b": p}}
	c, ok := cases.Lookup("cache.member_outage_overwrite_visibility")
	if !ok || !c.Execution.ProcessFault() {
		t.Fatal("missing process fault contract")
	}
	if reason := CacheProfileMismatch(c.Execution, g); reason != "" {
		t.Fatal(reason)
	}
	p.CacheGroup = "other"
	g.Profiles["b"] = p
	if reason := CacheProfileMismatch(c.Execution, g); !strings.Contains(reason, "sharing") {
		t.Fatalf("different groups: %q", reason)
	}
	p.CacheGroup = "isolated"
	p.Writeback = true
	g.Profiles["b"] = p
	if reason := CacheProfileMismatch(c.Execution, g); !strings.Contains(reason, "client2") {
		t.Fatalf("writeback reader: %q", reason)
	}
}

func TestLayeredReadRequiresManagedLocalAndRemoteCache(t *testing.T) {
	tc, ok := cases.Lookup("cache.layered_read")
	if !ok {
		t.Fatal("case missing")
	}
	on, off := true, false
	for _, kind := range []string{"ok", "attached", "local-off", "fill-off", "writeback", "no-group", "no-api", "no-stage"} {
		p := environment.ProfileSpec{CacheStore: "disk", EnableCache: true, EnableStage: true, CacheGroup: "group", FillGroupCache: &on}
		g := environment.GroupSpec{Mode: "managed", Clients: []environment.ClientSpec{{Role: "client1", Profile: "test", DummyServerPort: 1234}}}
		switch kind {
		case "attached":
			g.Mode = "attached"
		case "local-off":
			p.EnableCache = false
		case "fill-off":
			p.FillGroupCache = &off
		case "writeback":
			p.Writeback = true
		case "no-group":
			p.CacheGroup = ""
		case "no-api":
			g.Clients[0].DummyServerPort = 0
		case "no-stage":
			p.EnableStage = false
		}
		g.Profiles = map[string]environment.ProfileSpec{"test": p}
		if got := CacheReadProfileMismatch(tc.Execution, g); (got == "") != (kind == "ok") {
			t.Errorf("case %s mismatch %q", kind, got)
		}
	}
}
