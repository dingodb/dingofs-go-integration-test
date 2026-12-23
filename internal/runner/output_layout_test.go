package runner

import (
	"os"
	"path/filepath"
	"testing"

	"dingofs-test/internal/config"
	"dingofs-test/internal/report"
)

func TestDefaultOutputLookupWithoutAlias(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "layout-test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	// Even an early helper failure should leave an addressable report.
	r, err := Run(t.Context(), Options{Mount: t.TempDir(), HelperPath: "/missing-layout-test-helper", RunName: "layout-test", OutputDir: config.DefaultOutputDir})
	if r.RunName == "" || r.RunID == "" {
		t.Fatalf("missing run identity: %v", err)
	}
	if _, err := os.Lstat("output/by-name"); !os.IsNotExist(err) {
		t.Fatalf("unexpected name index: %v", err)
	}
	if path, err := report.FindRun("output", r.RunName); err != nil || path != filepath.Join(config.DefaultOutputDir, r.RunID, "report.json") {
		t.Fatal(path, err)
	}
}
