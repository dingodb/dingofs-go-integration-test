package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/config"
	"dingofs-test/internal/sshcredentials"
)

func TestSSHCredentialsCatalogIsolation(t *testing.T) {
	attachedWorkspace(t)
	t.Setenv(sshcredentials.FileEnv, "")
	t.Setenv("DINGOFS_CREDENTIALS_DIR", "")
	dir := "configs/environments/credentials/40-dingofs"
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(dir, "dingofs@10.220.32.40-22.password")
	if err := os.WriteFile(old, []byte("old-private-marker"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll("configs/credentials", 0700); err != nil {
		t.Fatal(err)
	}
	private := sshcredentials.DefaultFile
	if err := os.WriteFile(private, []byte("version: 1\nhosts:\n  10.220.32.40:\n    users:\n      dingofs: {password: new-private-marker}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	run := func(args string, code int) string {
		t.Helper()
		out.Reset()
		rc := Main(t.Context(), strings.Fields(args), &out, &out)
		if strings.Contains(out.String(), "private-marker") || strings.Contains(out.String(), ".password") {
			t.Fatal("leaked SSH credentials")
		}
		if rc != code {
			t.Fatalf("unexpected exit %d", rc)
		}
		return out.String()
	}
	result := run("devtest credentials check --target 40-dingofs", 0)
	if strings.Count(result, "ssh.yaml 密码") != 2 || !strings.Contains(result, "sunjj@10.220.32.40:22  默认 SSH") {
		t.Fatal("catalog did not match only the selected account and coordinator")
	}
	path := "configs/environments/40-dingofs.yaml"
	inv, err := config.ReadRoutingInventory(path)
	if err != nil {
		t.Fatal(err)
	}
	if ep := inv.Hosts["node40"]; ep.Password != "" || ep.PasswordFile != "" || ep.IdentityFile != "" || inv.Lock.Remote.Endpoint.PasswordFile != "" {
		t.Fatal("secret bound into inventory")
	}
	snapshot, _, _, err := config.ProjectWorker(path, "node40", config.WorkerResources{Clients: []string{"client1"}})
	if err != nil || bytes.Contains(snapshot, []byte("private-marker")) || bytes.Contains(snapshot, []byte("credentials/")) {
		t.Fatal("invalid worker snapshot")
	}
	before := run("devtest plan --target 40-dingofs --run smoke --dry-run", 0)
	if err := os.WriteFile(private, []byte("version: 1\nhosts: [private-marker"), 0600); err != nil {
		t.Fatal(err)
	}
	run("devtest credentials check", 2)
	if err := os.Remove(private); err != nil {
		t.Fatal(err)
	}
	inv, err = config.ReadRoutingInventory(path)
	if err != nil || inv.Hosts["node40"].PasswordFile == "" {
		t.Fatal("legacy fallback unavailable")
	}
	if err := os.Remove(old); err != nil {
		t.Fatal(err)
	}
	after := run("devtest plan --target 40-dingofs --run smoke --dry-run", 0)
	if before != after {
		t.Fatal("controller login changed offline plan")
	}
}
