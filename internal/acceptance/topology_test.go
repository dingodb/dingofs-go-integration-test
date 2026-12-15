package acceptance

import (
	"dingofs-test/internal/config"
	"testing"
)

func TestBatchEnvironmentMatchesSuiteTopology(t *testing.T) {
	for source, want := range map[string]string{
		"configs/suites/managed/16-tikv.yaml":               "configs/environments/16-tikv-managed.yaml",
		"configs/suites/attached/16-tikv.yaml":              "configs/environments/16-tikv.yaml",
		"configs/suites/managed/filesystem-management.yaml": "configs/environments/40-dingostore-same-host.yaml",
		"configs/suites/managed/cache-capacity.yaml":        "configs/environments/40-dingostore-capacity-local.yaml",
		"configs/suites/managed/consistency.yaml":           "configs/environments/40-dingostore.yaml",
	} {
		if got := config.FormalSuiteEnvironment(source); got != want {
			t.Errorf("%s: got %s, want %s", source, got, want)
		}
	}
}
