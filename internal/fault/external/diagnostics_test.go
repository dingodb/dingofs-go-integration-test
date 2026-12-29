package external

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/configfile"
	env "dingofs-test/internal/environment"
)

func TestLogObservations(t *testing.T) {
	t.Setenv("DINGOFS_FAULT_DIAGNOSTICS", "1")
	run := strings.Repeat("A", 26)
	e := environment{SSHUser: "rocky", WorkRoot: "/work", Dingo: "/usr/bin/dingo", Nodes: []node{{Host: "127.0.0.1", ClientPort: 11179}}}
	j := &journal{dir: t.TempDir(), OwnerRunID: run, Plan: Plan{env: e}}
	f := flow{j: j, c: &client{env: e, run: run}}
	f.observeStart("fs1", "verify_mount", nil)
	f.observeStart("fs1", "mount_client", attributes{"path_root": "/tmp/unrelated"})
	if files, _ := os.ReadDir(j.dir); len(files) > 0 {
		t.Fatal("unconfirmed client emitted")
	}
	f.observeStart("fs1", "mount_client_expect_fail", nil)
	f.observeStart("fs1", "mount_client", attributes{"path_root": "/tmp/dingofs-" + run})
	if files, _ := os.ReadDir(j.dir); len(files) != 2 {
		t.Fatal(files)
	}
	d := diagnosticDriver{j: j}
	base := "/work/" + run + "-client1"
	r := env.Resource{Role: "client1", Host: "rocky@127.0.0.1", Owned: true, ConfigFile: &configfile.Snapshot{
		Path: base + "/client.conf", Flags: map[string]string{"log_dir": base + "/log", "vfs_dummy_server_port": "11179"}}}
	if loc, ok := d.location(r); !ok || loc.Directory != base+"/log" {
		t.Fatal(loc)
	}
	r.ConfigFile.Flags["log_dir"] = "/other/" + run + "-client1/log"
	if _, ok := d.location(r); ok {
		t.Fatal("escaped root")
	}
}

func TestLogProbeTransport(t *testing.T) {
	dir := t.TempDir()
	// Fake SSH executes only the embedded read-only probe against the fixture.
	script := `#!/bin/sh
exec /usr/bin/python3 -
`
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	e := environment{SSHUser: "rocky", identity: "/dev/null", Dingo: "/usr/bin/dingo"}
	j := &journal{dir: dir, Plan: Plan{env: e}}
	if err := os.WriteFile(filepath.Join(dir, "console.log"), []byte("EIO SECRET\n"), 0600); err != nil {
		t.Fatal(err)
	}
	loc := logLocation{Role: "client1", Host: "127.0.0.1", Directory: dir}
	j.sample(context.Background(), loc, "")
	data, err := os.ReadFile(filepath.Join(dir, "sample-client1.json"))
	if err != nil || !strings.Contains(string(data), "EIO") || strings.Contains(string(data), "SECRET") {
		t.Fatalf("%s: %v", data, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	loc.Role = "client2"
	j.sample(ctx, loc, "")
	if _, err := os.Stat(filepath.Join(dir, "sample-client2.json")); !os.IsNotExist(err) {
		t.Fatal("cancelled probe produced evidence")
	}
}
