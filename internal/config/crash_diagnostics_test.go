package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCrashDiagnosticsAndCombinedSuitesIsolateBoundaries(t *testing.T) {
	p := filepath.Join("..", "..", "configs", "suites", "recovery/writeback.yaml")
	for _, tc := range []struct {
		name                string
		groups, diagnostics int
	}{{"diagnostics", 8, 8}, {"fault", 5, 0}} {
		file := map[string]string{"fault": "client-crash.yaml", "diagnostics": "crash-diagnostics.yaml"}[tc.name]
		cfg, e := loadFormalSuite(filepath.Join(filepath.Dir(p), file), tc.name)
		if e != nil {
			t.Fatal(e)
		}
		if len(cfg.Groups) != tc.groups {
			t.Fatalf("%s groups=%d", tc.name, len(cfg.Groups))
		}
		counts := map[string]int{}
		diag := 0
		for _, g := range cfg.Groups {
			if g.Mode != "managed" || g.ConsistencyContract != "final-consistency" || len(g.Cases) != 1 || len(g.Clients) != 2 {
				t.Fatalf("unsafe group: %+v", g)
			}
			counts[g.Cases[0]]++
			if strings.HasSuffix(g.Cases[0], "_diagnostic") {
				diag++
			}

			for _, c := range g.Clients {
				if c.DummyServerPort != 0 || len(c.PortRange) != 2 || c.PortRange[0] != 12000 || c.PortRange[1] != 12100 {
					t.Fatal("expected runtime port allocation")
				}

			}
		}
		if diag != tc.diagnostics {
			t.Fatalf("diagnostics=%d", diag)
		}
		if tc.diagnostics > 0 {
			for _, id := range []string{"data.close_only_crash_diagnostic", "data.open_unsynced_crash_diagnostic"} {
				if counts[id] != 4 {
					t.Fatalf("%s count=%d", id, counts[id])
				}
			}
		}
	}
}

func TestAttachedCanSelectCrashDiagnosticsForSkipping(t *testing.T) {
	for _, id := range []string{"data.close_only_crash_diagnostic", "data.open_unsynced_crash_diagnostic"} {
		input := `version: 3
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /tmp/writer}, client2: {mount: /tmp/reader}}}}
groups:
  diagnostic:
    consistency_contract: final-consistency
    consistency_window: 10s
    clients:
      client1: {}
      client2: {}
    cases: [` + id + `]
run: {output: /tmp/crash-diagnostic-results, timeout: 60s}
`
		if _, e := Load(strings.NewReader(input)); e != nil {
			t.Fatalf("attached diagnostic rejected: %v", e)
		}
	}
}
