package dingofs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/portlease"
)

func testRecovery(t *testing.T) ClientRecovery {
	t.Helper()
	boot, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		t.Fatal(err)
	}
	host := strings.TrimSpace(string(boot))
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	session := strings.Repeat("a", 32)
	return ClientRecovery{
		Run: strings.Repeat("1", 32), Session: session, Root: t.TempDir(), Binary: binary, Filesystem: "fs",
		Claim: ClientClaim{Role: "client1", Resource: session + "-r2-client1", PID: 1 << 30, Start: host + ":1", Executable: binary, ConfigSHA: strings.Repeat("c", 64),
			Mount: posix.Identity{MountID: 99, Device: "0:31", Source: "DingoFS:fs", Root: "/", FSType: "fuse.dingofs", HostID: host},
			Port:  13000, Proof: portlease.Proof{Inode: 20, Device: 1, Supervisor: 1 << 30}},
	}
}
func TestRecoveryRejectsUnknownMountsAndProcesses(t *testing.T) {
	q := testRecovery(t)
	base, err := q.base()
	if err != nil {
		t.Fatal(err)
	}
	mount := filepath.Join(base, "mount")
	raw := "99 4 0:31 / " + mount + " rw - fuse.dingofs DingoFS:fs rw\n"
	if found, err := q.Claim.matchMount(raw, base); err != nil || !found {
		t.Fatal(err)
	}
	for _, wrong := range []string{raw + raw, strings.Replace(raw, "99 ", "12 ", 1), strings.Replace(raw, "DingoFS:fs", "DingoFS:other", 1),
		strings.Replace(raw, "0:31", "0:10", 1), strings.Replace(raw, mount, mount+"/nested", 1), strings.Replace(raw, "-r2-", "-r1-", 1), "garbage"} {
		if _, err := q.Claim.matchMount(wrong, base); err == nil {
			t.Fatal("unexpected mount allowed")
		}
	}
	q.Claim.PID = os.Getpid()
	if _, err := q.Claim.alive(); err == nil {
		t.Fatal("PID reuse ignored")
	}
	q.Claim.Resource = "../../other"
	if _, err := q.base(); err == nil {
		t.Fatal("path escape allowed")
	}
	if err := reconcileLocal(context.Background(), q); err == nil {
		t.Fatal("unknown phase allowed")
	}
}
func TestRecoveryChecksGeneratedConfigAfterClientExit(t *testing.T) {
	q := testRecovery(t)
	base, err := q.base()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(base, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(base, "client.conf")
	if err = os.WriteFile(path, []byte("--vfs_dummy_server_port=13000\n"), 0600); err != nil {
		t.Fatal(err)
	}
	config, err := configfile.Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	config.Kind = "generated_config"
	q.Claim.ConfigSHA = config.SHA256
	c := q.Claim
	client := environment.ClientSpec{Role: c.Role, WorkRoot: filepath.Dir(base), DummyServerPort: c.Port}
	resource := environment.Resource{Kind: "client", Owned: true, Role: c.Role, HostID: c.Mount.HostID, MountID: c.Mount.MountID, ConfigFile: &config, ID: c.Resource,
		Path: filepath.Join(base, "mount"), Executable: c.Executable, StartToken: c.Start, Identity: c.Mount, PID: c.PID}
	if got, err := CaptureClaim(client, resource, c.Proof); err != nil || got != c {
		t.Fatal("claim not captured", err)
	}
	resource.Owned = false
	if _, err = CaptureClaim(client, resource, c.Proof); err == nil {
		t.Fatal("borrowed client accepted")
	}
	if live, err := q.inspect(base); err != nil || live {
		t.Fatal("did not prove exit", err)
	}
	if err = os.WriteFile(path, []byte("--vfs_dummy_server_port=13001\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = q.inspect(base); err == nil {
		t.Fatal("changed configuration accepted")
	}
	q.Claim.Mount.HostID = "other"
	if _, err = q.inspect(base); err == nil {
		t.Fatal("wrong host accepted")
	}
}

func TestRecoverySplitMountRoot(t *testing.T) {
	q := testRecovery(t)
	q.MountRoot = t.TempDir()
	base, err := q.base()
	if err != nil {
		t.Fatal(err)
	}
	mountBase := q.mountBase(base)
	for _, dir := range []string{base, mountBase} {
		if err = os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(base, "client.conf")
	if err = os.WriteFile(path, []byte("--vfs_dummy_server_port=13000\n"), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := configfile.Inspect(path)
	if err != nil {
		t.Fatal(err)
	}
	s.Kind = "generated_config"
	q.Claim.ConfigSHA = s.SHA256
	c := q.Claim
	spec := environment.ClientSpec{Role: c.Role, WorkRoot: filepath.Dir(base), DummyServerPort: c.Port}
	spec.Paths = configfile.Paths{MountRoot: q.MountRoot}.Scope("runtime-"+q.Run, q.Session+"-"+c.Role)
	r := environment.Resource{Kind: "client", Owned: true, Role: c.Role, HostID: c.Mount.HostID, MountID: c.Mount.MountID, ConfigFile: &s, ID: c.Resource, Path: filepath.Join(mountBase, "mount"), Executable: c.Executable, StartToken: c.Start, Identity: c.Mount, PID: c.PID}
	if got, err := CaptureClaim(spec, r, c.Proof); err != nil || got != c {
		t.Fatal("split ownership not captured", err)
	}
	if live, err := q.inspect(base); err != nil || live {
		t.Fatal("exit not confirmed", err)
	}
	r.Path = filepath.Join(base, "mount")
	if _, err = CaptureClaim(spec, r, c.Proof); err == nil {
		t.Fatal("accepted mount outside selected root")
	}
}

func TestRecoveryReadableWorkspace(t *testing.T) {
	q := testRecovery(t)
	q.MountRoot = t.TempDir()
	q.Claim.Workspace = configfile.NewWorkspace(time.Now(), q.Run, q.Session, "writeback--disk")
	base, err := q.base()
	if err != nil || !strings.HasSuffix(base, "/client1/start-03") {
		t.Fatal(base, err)
	}
	if !strings.HasPrefix(q.mountBase(base), q.MountRoot+"/runs/") {
		t.Fatal(q.mountBase(base))
	}
	q.Claim.Workspace.Scenario = "../../other"
	if _, err = q.base(); err == nil {
		t.Fatal("untrusted workspace path accepted")
	}
}
