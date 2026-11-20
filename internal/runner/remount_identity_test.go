package runner

import (
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"testing"
)

func TestChunkBoundaryRestartAcceptsReusedMountIDWithNewProcessesAndPaths(t *testing.T) {
	t.Setenv("DINGOFS_ENVIRONMENT_ID", "test")
	t.Setenv("DINGOFS_ENV_LOCK_DIR", t.TempDir())
	before := []environment.Resource{
		{Role: "client1", PID: 101, StartToken: "old-w", MountID: 498, Path: "/work/old-w/mount", CacheDir: "/work/old-w/cache", Identity: executor.Identity{Source: "DingoFS:fs"}},
		{Role: "client2", PID: 102, StartToken: "old-r", MountID: 4330, Path: "/work/old-r/mount", CacheDir: "/work/old-r/cache", Identity: executor.Identity{Source: "DingoFS:fs"}},
	}
	after := []environment.Resource{
		{Role: "client1", PID: 201, StartToken: "new-w", MountID: 498, Path: "/work/new-w/mount", CacheDir: "/work/new-w/cache", Identity: executor.Identity{Source: "DingoFS:fs"}},
		{Role: "client2", PID: 202, StartToken: "new-r", MountID: 4330, Path: "/work/new-r/mount", CacheDir: "/work/new-r/cache", Identity: executor.Identity{Source: "DingoFS:fs"}},
	}
	if err := validateRestartReplaced(before, after, "data.chunk_boundary_partial_overwrite"); err != nil {
		t.Fatalf("fresh processes and paths rejected because mount IDs were reused: %v", err)
	}
	reusedPID := append([]environment.Resource(nil), after...)
	reusedPID[0].PID = before[0].PID
	if err := validateRestartReplaced(before, reusedPID, "data.chunk_boundary_partial_overwrite"); err != nil {
		t.Fatalf("new process start token rejected because PID was reused: %v", err)
	}
	for _, tc := range []struct {
		name   string
		change func([]environment.Resource)
	}{
		{"same-process", func(rs []environment.Resource) { rs[0].PID, rs[0].StartToken = 101, "old-w" }},
		{"same-reader-process", func(rs []environment.Resource) { rs[1].PID, rs[1].StartToken = 102, "old-r" }},
		{"same-path", func(rs []environment.Resource) { rs[0].Path = "/work/old-w/mount" }},
		{"same-reader-path", func(rs []environment.Resource) { rs[1].Path = "/work/old-r/mount" }},
		{"same-cache", func(rs []environment.Resource) { rs[0].CacheDir = "/work/old-w/cache" }},
		{"same-reader-cache", func(rs []environment.Resource) { rs[1].CacheDir = "/work/old-r/cache" }},
		{"changed-filesystem", func(rs []environment.Resource) { rs[0].Identity.Source = "DingoFS:other" }},
		{"changed-reader-filesystem", func(rs []environment.Resource) { rs[1].Identity.Source = "DingoFS:other" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			modified := append([]environment.Resource(nil), after...)
			tc.change(modified)
			if err := validateRestartReplaced(before, modified, "data.chunk_boundary_partial_overwrite"); err == nil {
				t.Fatal("accepted unsafe restart identity")
			}
		})
	}
}
