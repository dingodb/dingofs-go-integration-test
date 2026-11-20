package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflineValidateAndList(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	d := t.TempDir()
	p := filepath.Join(d, "suite.yaml")
	e := filepath.Join(d, "env.yaml")
	os.WriteFile(p, []byte("version: 3\ngroups:\n  dev:\n    clients: {client1: {}}\n    cases: [fs.smoke]\nsuites:\n  all: {groups: [dev]}\n"), 0600)
	os.WriteFile(e, []byte("version: 1\nenvironment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /does-not-exist}}}}\n"), 0600)
	for _, args := range [][]string{{"validate", "--config", p, "--environment", e}, {"groups", "list", "--config", p}, {"suites", "list", "--config", p}} {
		var out bytes.Buffer
		if n := Main(context.Background(), args, &out, &out); n != 0 {
			t.Fatalf("%v: %d %s", args, n, out.String())
		}
	}
}
func TestMountCaseFlagRecognized(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	var out bytes.Buffer
	Main(context.Background(), []string{"plan", "--mount", "/missing", "--case", "data.overwrite"}, &out, &out)
	if !strings.Contains(out.String(), `"CaseID":"data.overwrite"`) {
		t.Fatal(out.String())
	}
}
