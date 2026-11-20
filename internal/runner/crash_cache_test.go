package runner

import (
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"os"
	"path/filepath"
	"testing"
)

func TestOwnedCrashCacheRejectsSymlinkAndUnsafePermissions(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	root := t.TempDir()
	safe := filepath.Join(root, "cache")
	if e := os.Mkdir(safe, 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := ownedCacheIdentity(safe); e != nil {
		t.Fatal(e)
	}
	link := filepath.Join(root, "link")
	if e := os.Symlink(safe, link); e != nil {
		t.Fatal(e)
	}
	if _, e := ownedCacheIdentity(link); e == nil {
		t.Fatal("symlink accepted as owned cache")
	}
	if e := os.Chmod(safe, 0755); e != nil {
		t.Fatal(e)
	}
	if _, e := ownedCacheIdentity(safe); e == nil {
		t.Fatal("shared cache permissions accepted")
	}
}
func TestCrashRestartRejectsRetainedReaderCacheAndMount(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	before := []environment.Resource{
		{Role: "client1", PID: 1, StartToken: "old", Path: "/work/old-w/mount", CacheDir: "/work/old-w/cache", HostID: "host", Identity: executor.Identity{Source: "DingoFS:fs"}},
		{Role: "client2", PID: 2, StartToken: "old", Path: "/work/old-r/mount", CacheDir: "/work/old-r/cache", HostID: "host", Identity: executor.Identity{Source: "DingoFS:fs"}},
	}
	after := append([]environment.Resource(nil), before...)
	after[0].PID = 3
	after[1].PID = 4
	after[0].Path = "/work/new-w/mount"
	after[1].Path = "/work/new-r/mount"
	after[1].CacheDir = "/work/new-r/cache"
	if e := validateRestartReplaced(before, after, "data.fsync_crash_recovery"); e != nil {
		t.Fatal(e)
	}
	for _, kind := range []string{"reader-cache", "mount", "host", "source", "process"} {
		t.Run(kind, func(t *testing.T) {
			rs := append([]environment.Resource(nil), after...)
			switch kind {
			case "reader-cache":
				rs[1].CacheDir = before[1].CacheDir
			case "mount":
				rs[0].Path = before[0].Path
			case "host":
				rs[1].HostID = "other"
			case "source":
				rs[1].Identity.Source = "DingoFS:other"
			case "process":
				rs[0].PID = 1
			}
			if e := validateRestartReplaced(before, rs, "data.fsync_crash_recovery"); e == nil {
				t.Fatal("unsafe replacement accepted")
			}
		})
	}
}
