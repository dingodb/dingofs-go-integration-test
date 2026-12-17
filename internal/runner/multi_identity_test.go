package runner

import (
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"fmt"
	"testing"
)

func TestMultiMountSetChecksReaderAgainstReader(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	writer := executor.Identity{HostID: "a", FSType: "fuse.dingofs", Source: "fs", Root: "/", MountID: 1, Device: "0:1"}
	reader := writer
	reader.MountID = 2
	reader.Device = "0:2"
	if err := validateMountSet(map[string]executor.Identity{"client1": writer, "client2": reader}, true); err == nil {
		t.Fatal("same host accepted for cross-host test")
	}
	other := writer
	other.HostID = "b"
	identities := map[string]executor.Identity{"client1": writer, "client2": reader, "client3": other}
	if err := validateMountSet(identities, true); err != nil {
		t.Fatal(err)
	}
	identities["client3"] = reader
	if err := validateMountSet(identities, false); err == nil {
		t.Fatal("shared reader mount accepted")
	}
	other.Source = "other-fs"
	identities["client3"] = other
	if err := validateMountSet(identities, false); err == nil {
		t.Fatal("different filesystem accepted")
	}
}
func TestPreparedManagedAllowsSamePathAndMountIDOnDifferentHosts(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	var resources []environment.Resource
	for i, role := range []string{"client1", "client2", "client3"} {
		identity := executor.Identity{HostID: string(rune('a' + i)), FSType: "fuse.dingofs", Source: "fs", Root: "/", MountID: 1, Device: "0:1"}
		resources = append(resources, environment.Resource{Role: role, Owned: true, Path: "/mnt/fs", MountID: 1, HostID: identity.HostID, Identity: identity})
	}
	if err := validatePreparedManagedPair(resources); err != nil {
		t.Fatal(err)
	}
	resources[2].HostID = resources[1].HostID
	resources[2].Identity.HostID = resources[1].HostID
	if err := validatePreparedManagedPair(resources); err == nil {
		t.Fatal("duplicate host mount accepted")
	}
}

func TestManagedExplicitCrossHostRejectsAliases(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	var resources []environment.Resource
	for i, role := range []string{"client1", "client2"} {
		id := executor.Identity{HostID: "same-host", FSType: "fuse.dingofs", Source: "DingoFS:fs", Root: "/", MountID: uint64(i + 1), Device: fmt.Sprintf("0:%d", i+1)}
		resources = append(resources, environment.Resource{Role: role, Owned: true, Path: "/mnt/" + role, MountID: id.MountID, HostID: id.HostID, Identity: id})
	}
	if err := validatePreparedManagedPair(resources); err != nil {
		t.Fatal(err)
	}
	if err := validatePreparedManagedPair(resources, true); err == nil {
		t.Fatal("explicit cross-host topology accepted same actual host")
	}
}
