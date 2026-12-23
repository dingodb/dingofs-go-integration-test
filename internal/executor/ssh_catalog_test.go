package executor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSSHLoginCatalogTransport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ssh.yaml")
	write := func(name, data string, perm os.FileMode) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), perm); err != nil {
			t.Fatal(err)
		}
	}
	write("ssh.yaml", `version: 1
hosts:
  192.0.2.1:
    users:
      one: {password: test-marker}
      two: {identity_file: ~/.ssh/key}
`, 0600)
	if err := os.Mkdir(filepath.Join(dir, ".ssh"), 0700); err != nil {
		t.Fatal(err)
	}
	write(".ssh/key", "test", 0600)
	// Fake local transport. These tests must never dial the target.
	write("sshpass", "#!/bin/sh\n[ \"$1\" = -e ] && [ \"$SSHPASS\" = test-marker ] || exit 3\nshift\nexec \"$@\"\n", 0700)
	write("ssh", "#!/bin/sh\nexit 0\n", 0700)
	t.Setenv("PATH", dir)
	t.Setenv("HOME", dir)
	t.Setenv("DINGOFS_SSH_CREDENTIALS_FILE", path)
	for _, entry := range []string{"--internal-helper", "--internal-environment", "--internal-regression", "--internal-cache-node", "--internal-managed", "--internal-config-file", "--internal-port-lease"} {
		ep := RemoteEndpoint{Host: "one@192.0.2.1", Helper: "/bin/runner"}
		cmd, err := RemoteCommand(t.Context(), ep, entry)
		if err != nil {
			t.Fatal(err)
		}
		args := strings.Join(cmd.Args, " ")
		if strings.Contains(args, "test-marker") || strings.Contains(args, path) || !strings.Contains(args, "sshpass -e ssh ") || !strings.Contains(args, "StrictHostKeyChecking=yes") || cmd.Run() != nil {
			t.Fatal("password transport failed", entry)
		}
	}
	for _, ep := range []RemoteEndpoint{
		{Host: "one@192.0.2.1", Port: 2222}, {Host: "two@192.0.2.1"}, {Host: "other@192.0.2.1"},
		{Host: "one@192.0.2.1", IdentityFile: "/explicit"},
	} {
		cmd, err := SSHCommand(ep, "--internal-helper")
		if err != nil {
			t.Fatal(err)
		}
		args := strings.Join(cmd.Args, " ")
		if strings.Contains(args, "sshpass") || !strings.Contains(args, "BatchMode=yes") {
			t.Fatal("credentials crossed login boundaries")
		}
		if ep.Host == "two@192.0.2.1" && !strings.Contains(args, filepath.Join(dir, ".ssh/key")) {
			t.Fatal("missing selected key")
		}
		if ep.IdentityFile != "" && !strings.Contains(args, "/explicit") {
			t.Fatal("explicit key ignored")
		}
	}
	write("ssh.yaml", "invalid test-marker", 0600)
	if _, err := SSHCommand(RemoteEndpoint{Host: "one@192.0.2.1"}, "--internal-helper"); err == nil || strings.Contains(err.Error(), "test-marker") {
		t.Fatal("missing or unsafe failure")
	}
	if _, err := SSHCommand(RemoteEndpoint{Host: "one@192.0.2.1", Password: "explicit"}, "--internal-helper"); err != nil {
		t.Fatal(err)
	}
}
