package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLegacyRunPaths(t *testing.T) {
	for old, next := range legacyRunPaths {
		dir := "../../configs/runs"
		if got := resolveRunPath(filepath.Join(dir, old)); got != filepath.Join(dir, next) {
			t.Errorf("%s resolved to %s", old, got)
		}
	}
	dir := filepath.Join(t.TempDir(), "configs/runs")
	if err := os.MkdirAll(filepath.Join(dir, "client"), 0755); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(dir, "client-baseline.yaml")
	for _, file := range []string{old, filepath.Join(dir, "client/baseline.yaml")} {
		if err := os.WriteFile(file, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if resolveRunPath(old) != old {
		t.Fatal("existing manifest was redirected")
	}
}
