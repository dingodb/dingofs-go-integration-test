package acceptance

import (
	"dingofs-test/internal/config"
	"testing"
)

func TestBatchEnvironmentMatchesSuiteTopology(t *testing.T) {
	t.Chdir("../..") // Resolve the public suite’s reference_environment from the repository root.
	for source, want := range map[string]string{
		"configs/suites/managed/cluster-specific/16-tikv.yaml":   "configs/environments/16-tikv.yaml",
		"configs/suites/attached/filesystem.yaml":                "configs/environments/16-tikv.yaml",
		"configs/suites/managed/filesystem/management.yaml":      "configs/environments/40-dingostore.yaml",
		"configs/suites/managed/distributed-cache/capacity.yaml": "configs/environments/40-dingostore.yaml",
		"configs/suites/managed/client/consistency.yaml":         "configs/environments/40-dingostore.yaml",
	} {
		if got := config.FormalSuiteEnvironment(source); got != want {
			t.Errorf("%s: got %s, want %s", source, got, want)
		}
	}
}
