package acceptance

import "testing"

func TestBatchEnvironmentMatchesSuiteTopology(t *testing.T) {
	for source, want := range map[string]string{
		"configs/suites/managed/16-tikv.yaml":             "configs/environments/16-tikv-managed.yaml",
		"configs/suites/attached/16-tikv.yaml":            "configs/environments/16-tikv.yaml",
		"configs/suites/managed/filesystem-features.yaml": "configs/environments/40-dingostore-same-host.yaml",
		"configs/suites/managed/cache-consistency.yaml":   "configs/environments/40-dingostore.yaml",
	} {
		if got := environmentForSuite(source); got != want {
			t.Errorf("%s: got %s, want %s", source, got, want)
		}
	}
}
