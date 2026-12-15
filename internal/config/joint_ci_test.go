package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJointCIBaselineAndDiagnosticCoverage(t *testing.T) {
	template := "../../configs/ci/environment.template.yaml"
	if _, err := LoadSelectionEnvironmentFile("../../configs/ci/client-cache-integration.yaml", "", "integration", template); err == nil {
		t.Fatal("unrendered CI template must not be executable")
	}
	data, err := os.ReadFile(template)
	if err != nil {
		t.Fatal(err)
	}
	rendered := filepath.Join(t.TempDir(), "environment.yaml")
	data = []byte(strings.ReplaceAll(strings.ReplaceAll(string(data), "__CI_FILESYSTEM__", "ci-config-test"), "/__CI_WORK_ROOT__", "/tmp/ci-config-test"))
	if err := os.WriteFile(rendered, data, 0600); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name       string
		count      int
		diagnostic bool
	}{
		{"integration", 11, false}, {"diagnostics", 1, true}, {"full", 12, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := LoadSelectionEnvironmentFile("../../configs/ci/client-cache-integration.yaml", "", tt.name, rendered)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[string]bool{}
			for _, g := range cfg.Groups {
				for _, id := range g.Cases {
					if seen[id] {
						t.Fatalf("duplicate case %s", id)
					}
					seen[id] = true
				}
			}
			if len(seen) != tt.count || seen["cache.joint_remote_writeback_flush"] != tt.diagnostic {
				t.Fatalf("unexpected coverage: %v", seen)
			}
			if tt.name != "diagnostics" && (!seen["cache.member_outage_read"] || !seen["cache.member_outage_overwrite_visibility"]) {
				t.Fatal("fault coverage missing")
			}
		})
	}
}
