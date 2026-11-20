package runner

import (
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"testing"
)

func TestAttachedEvidenceIdentifiesEachClient(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	g := environment.GroupSpec{ID: "group", SlotID: "slot", Clients: []environment.ClientSpec{{Role: "client1", Mount: "/mnt/a"}, {Role: "client2", Mount: "/mnt/b", Host: "remote"}}}
	identities := map[string]executor.Identity{
		"client1": {FSType: "fuse.dingofs", Source: "DingoFS:auto-fs", Root: "/", MountID: 11, HostID: "host-a"},
		"client2": {FSType: "fuse.dingofs", Source: "DingoFS:auto-fs", Root: "/", MountID: 12, HostID: "host-b"},
	}
	processes := map[string]executor.ProcessIdentity{"client1": {User: "first", UID: 1003, GID: 1003}, "client2": {User: "second", UID: 1005, GID: 1005}}
	e := attachedMountEvidence(g, identities, processes)
	if len(e) != 2 || e[0].Filesystem != "auto-fs" || e[0].Role != "client1" || e[0].ProcessIdentity == nil || e[0].ProcessIdentity.UID != 1003 || e[1].Identity.HostID != "host-b" || e[1].ProcessIdentity == nil || e[1].ProcessIdentity.UID != 1005 || e[1].Mount != "/mnt/b" || e[1].GroupID != "group" || e[1].SlotID != "slot" {
		t.Fatalf("%+v", e)
	}
}

func TestDirectMountRetainsPOSIXEntryPoint(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	cfg, err := configuration(Options{Mount: "/tmp/mount", OutputDir: "/tmp/results"})
	if err != nil {
		t.Fatal(err)
	}
	g := cfg.Groups[0]
	if !g.AllowNonDingoFS {
		t.Fatal("direct mount lost POSIX compatibility")
	}
	id := executor.Identity{FSType: "ext4", Source: "/dev/test", Root: "/"}
	if err := g.ValidateAttachedMount(id); err != nil {
		t.Fatal(err)
	}
	mounts := attachedMountEvidence(g, map[string]executor.Identity{"client1": id}, nil)
	if len(mounts) != 1 || mounts[0].Filesystem != "" || mounts[0].Identity.Source != "/dev/test" {
		t.Fatalf("invented DingoFS name: %+v", mounts)
	}
}
