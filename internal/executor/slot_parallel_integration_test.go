package executor_test

import (
	"context"
	"dingofs-test/internal/runner"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunnerRejectsLegacyClientSlots(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "suite.yaml")
	input := `version: 3
environment: {mode: attached, driver: dingofs}
client_slots:
  a: {clients: {client1: alpha}}
groups:
  legacy:
    client_slots: [a]
    clients: {client1: {}}
    cases: [fs.smoke]
`
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := runner.Run(context.Background(), runner.Options{ConfigPath: path, GroupName: "legacy", OutputDir: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "client_slots") {
		t.Fatalf("legacy slots accepted: %v", err)
	}
}
