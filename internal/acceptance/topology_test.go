package acceptance

import (
	"dingofs-test/internal/config"
	"testing"
)

func TestBatchEnvironmentMatchesSuiteTopology(t *testing.T) {
	t.Chdir("../..") // Resolve the public suite’s reference_environment from the repository root.
	for source, want := range map[string]string{
		"configs/suites/cache/member-lifecycle.yaml":   "configs/environments/16-TiKV.yaml",
		"configs/suites/filesystem/existing-mounts.yaml":                "configs/environments/16-TiKV.yaml",
		"configs/suites/management/subdir.yaml":      "configs/environments/40-dingofs-DingoStore.yaml",
		"configs/suites/cache/capacity.yaml": "configs/environments/40-dingofs-DingoStore.yaml",
		"configs/suites/consistency/namespace.yaml":         "configs/environments/40-dingofs-DingoStore.yaml",
	} {
		if got := config.FormalSuiteEnvironment(source); got != want {
			t.Errorf("%s: got %s, want %s", source, got, want)
		}
	}
}
