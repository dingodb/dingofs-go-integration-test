package dingofs

import (
	"dingofs-test/internal/environment"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestObserveReadsActualClientLog(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	r, err := processIdentity(cmd.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	console := filepath.Join(dir, "console.log")
	_ = os.WriteFile(console, nil, 0600)
	_ = os.WriteFile(filepath.Join(dir, "dingo-client.INFO.20260922"), []byte("I0922 startup Current flags:\n  --enable_cache=true\n"), 0600)
	p := &process{resource: r, logPath: console, group: environment.GroupSpec{SessionID: "s", OutputDir: t.TempDir()}, rendered: Rendered{Flags: map[string]string{"enable_cache": "true"}}}
	if err = (&Driver{}).observe(p, r); err != nil {
		t.Fatal("actual log evidence rejected", err)
	}
}
