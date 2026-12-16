package config

import (
	"dingofs-test/internal/environment"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestFortyActiveLegacyProfilesHaveExplicitNamesAndSameSettings(t *testing.T) {
	zero, no := 0, false
	tests := []struct {
		file, group, role, profile string
		want                       environment.ProfileSpec
	}{
		{"managed/client/consistency.yaml", "cache-smoke--dual.local-writeback.default-suffix", "client2", "local-writeback-default-suffix", environment.ProfileSpec{CacheStore: "disk", EnableCache: true, EnableStage: true, Writeback: true, FillGroupCache: &no}},
		{"managed/client/consistency.yaml", "integration--dual.no-cache.reader-vfs-dentry-off", "client2", "vfs-dentry-off", environment.ProfileSpec{CacheStore: "disk", DentryCacheTTLS: &zero}},
		{"managed/client/consistency.yaml", "integration--dual.no-cache.reader-vfs-inode-attr-off", "client2", "vfs-inode-attr-off", environment.ProfileSpec{CacheStore: "disk", InodeAttrTTLS: &zero}},
		{"managed/client/consistency.yaml", "integration--dual.no-cache.reader-fuse-metadata-off", "client2", "fuse-metadata-off", environment.ProfileSpec{CacheStore: "disk", AttrCacheTimeoutS: &zero, EntryCacheTimeoutS: &zero, ReaddirCache: &no}},
	}
	for _, tc := range tests {
		t.Run(tc.group, func(t *testing.T) {
			path := filepath.Join("..", "..", "configs", "suites", tc.file)
			cfg, err := loadFormalGroup(path, tc.group)
			if err != nil {
				t.Fatal(err)
			}
			var gotName string
			for _, client := range cfg.Groups[0].Clients {
				if client.Role == tc.role {
					gotName = client.Profile
				}
			}
			if gotName != tc.profile {
				t.Fatalf("%s profile = %q, want %q", tc.role, gotName, tc.profile)
			}
			if got := cfg.Groups[0].Profiles[gotName]; !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("%s effective settings changed: got %+v, want %+v", gotName, got, tc.want)
			}
		})
	}
}

func TestFortySingleClientModeMatrix(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "suites", "managed/client/cache.yaml")
	modes := []struct{ environment, name, special string }{
		{"single.no-cache.stage-on", "no-cache", "cache.no_cache_read"},
		{"single.local-read.stage-on", "local-read-cache", "cache.local_disk_read"},
		{"single.local-writeback.all-suffixes", "local-writeback", "cache.local_disk_writeback_read"},
		{"single.local-stage-shared-remote.fill-on-read", "local-stage-shared-remote-fill-on-read", "cache.local_stage_remote_fill_false_cto_read"},
		{"single.local-stage-shared-remote.writeback-fill-off", "local-stage-shared-remote-writeback-fill-off", "cache.local_stage_remote_fill_false_writeback_read"},
		{"single.local-stage-shared-remote.fill-on-write", "local-stage-shared-remote-fill-on-write", "cache.local_stage_remote_fill_true_cto_read"},
		{"single.local-stage-shared-remote.writeback-fill-on", "local-stage-shared-remote-writeback-fill-on", "cache.local_stage_remote_fill_true_writeback_read"},
		{"single.shared-remote.fill-on-read", "shared-remote-fill-on-read", "cache.remote_read_fill_false"},
		{"single.shared-remote.writeback-fill-off", "shared-remote-writeback-fill-off", "cache.remote_writeback_read"},
		{"single.shared-remote.fill-on-write", "shared-remote-fill-on-write", "cache.remote_read"},
		{"single.shared-remote.writeback-fill-on", "shared-remote-writeback-fill-on", "cache.remote_writeback_read"},
	}
	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			batch := "integration--" + mode.environment
			cfg, err := loadFormalGroup(path, batch)
			if err != nil {
				t.Fatal(err)
			}
			if mode.special == "cache.remote_writeback_read" {
				fill := cfg.Groups[0].Profiles[mode.name].FillGroupCache
				if fill == nil || *fill != (mode.name == "shared-remote-writeback-fill-on") {
					t.Fatalf("remote writeback matrix lost the required fill setting for %s", mode.name)
				}
			}
			want := []string{"fs.smoke", "data.overwrite", mode.special}
			if len(cfg.Groups) != 1 || cfg.Groups[0].ID != batch || len(cfg.Groups[0].Clients) != 1 || cfg.Groups[0].Clients[0].Profile != mode.name || !reflect.DeepEqual(cfg.Groups[0].Cases, want) || !reflect.DeepEqual(cfg.Required[batch], want) {
				t.Fatalf("wrong %s binding: %+v", mode.name, cfg)
			}
		})
	}
	for _, tc := range []struct {
		name  string
		count int
	}{
		{"integration", 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := loadFormalSuite(path, tc.name)
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Groups) != tc.count || len(cfg.Required) != tc.count {
				t.Fatalf("wrong aggregate %s: %+v", tc.name, cfg)
			}
			for i, mode := range modes {
				batch := "integration--" + mode.environment
				if cfg.Groups[i].ID != batch || !reflect.DeepEqual(cfg.Required[batch], cfg.Groups[i].Cases) {
					t.Fatalf("wrong aggregate group %d: %+v", i, cfg.Groups[i])
				}
			}
		})
	}
	for _, name := range []string{"local-read-off-v1", "local-read-on-v1"} {
		if _, err := loadFormalGroup(path, name); err == nil {
			t.Errorf("obsolete group %s is still active", name)
		}
	}
}

func TestFortyDualClientModeMatrix(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "suites", "managed/client/consistency.yaml")
	defaultCases := []string{
		"meta.rename_visibility", "meta.negative_dentry_create_publish", "data.truncate_visibility", "data.truncate_extend_zero_fill",
		"data.fsync_visibility", "data.close_to_open_visibility", "meta.single_dir_create_visibility", "meta.deep_path_functionality",
		"data.unlink_recreate_visibility", "meta.rename_overwrite_atomicity", "meta.negative_dentry_rename_publish",
		"meta.rename_recreate_old_visibility", "meta.batch_namespace_visibility", "meta.directory_tree_rename_visibility",
		"data.append_visibility", "data.truncate_append_visibility",
		"meta.readdir_mutation", "data.disjoint_pwrite", "data.sparse_seek_write", "meta.readdir_pagination_large_dir", "data.unlink_open_fd", "data.chunk_boundary_partial_overwrite", "data.remount_persistence",
	}
	cases := []struct {
		name, writer, reader   string
		writerPort, readerPort int
		want                   []string
	}{
		{"integration--dual.no-cache.stage-on", "no-cache", "no-cache", 0, 0, defaultCases},
		{"cache-smoke--dual.local-read.stage-off", "local-read-cache-stage-off", "local-read-cache-stage-off", 0, 0, []string{"data.unlink_recreate_visibility", "meta.rename_overwrite_atomicity", "data.close_to_open_visibility"}},
		{"cache-smoke--dual.writer-no-cache.reader-shared-remote", "no-cache", "shared-remote-fill-on-write", 0, 0, []string{"data.overwrite_visibility", "data.remote_cache_overwrite_visibility", "data.unlink_recreate_visibility"}},
		{"cache-smoke--dual.shared-remote.fill-on-write", "shared-remote-fill-on-write", "shared-remote-fill-on-write", 0, 0, []string{"data.remote_shared_cache_overwrite_visibility", "data.close_to_open_visibility", "meta.remote_cache_rename_overwrite_atomicity"}},
		{"cache-smoke--dual.local-writeback.default-suffix", "local-writeback-default-suffix", "local-writeback-default-suffix", 0, 0, []string{"meta.rename_overwrite_atomicity", "data.fsync_visibility", "data.close_to_open_visibility"}},
		{"integration--dual.no-cache.reader-vfs-dentry-off", "no-cache", "vfs-dentry-off", 0, 0, []string{"meta.negative_dentry_rename_publish"}},
		{"integration--dual.no-cache.reader-vfs-inode-attr-off", "no-cache", "vfs-inode-attr-off", 0, 0, []string{"meta.negative_dentry_rename_publish"}},
		{"integration--dual.no-cache.reader-fuse-metadata-off", "no-cache", "fuse-metadata-off", 0, 0, []string{"meta.negative_dentry_rename_publish"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := loadFormalGroup(path, tc.name)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.GroupName != tc.name || cfg.SuiteName != "" || len(cfg.Groups) != 1 || len(cfg.Required) != 1 {
				t.Fatalf("wrong group: %+v", cfg)
			}
			group := cfg.Groups[0]
			if group.ID != tc.name || group.ClientBinary != "/home/dingofs/.dingo/components/dingo-client/main/dingo-client" || group.ConsistencyContract != "final-consistency" || group.ConsistencyWindow != 10*time.Second || !reflect.DeepEqual(group.Cases, tc.want) || !reflect.DeepEqual(cfg.Required[group.ID], tc.want) {
				t.Fatalf("wrong group: %+v", group)
			}
			roles := map[string]struct {
				profile string
				port    int
			}{}
			for _, client := range group.Clients {
				roles[client.Role] = struct {
					profile string
					port    int
				}{client.Profile, client.DummyServerPort}
			}
			if len(roles) != 2 || roles["client1"].profile != tc.writer || roles["client2"].profile != tc.reader || roles["client1"].port != tc.writerPort || roles["client2"].port != tc.readerPort {
				t.Fatalf("wrong roles: %+v", roles)
			}
		})
	}
	t.Run("cross-client-regular-all", func(t *testing.T) {
		names := make([]string, len(cases))
		for i, tc := range cases {
			names[i] = tc.name
		}
		cfg, err := loadHistoricalSelection(path, "cross-client-regular-all", names)
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.Groups) != len(cases) || len(cfg.Required) != len(cases) {
			t.Fatalf("wrong aggregate: %+v", cfg)
		}
		for i, tc := range cases {
			if cfg.Groups[i].ID != tc.name || !reflect.DeepEqual(cfg.Groups[i].Cases, tc.want) || !reflect.DeepEqual(cfg.Required[tc.name], tc.want) {
				t.Fatalf("wrong group %d: %+v", i, cfg.Groups[i])
			}
		}
	})
}

func TestFortyLifecycleModeMatrix(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "suites", "managed/client/consistency.yaml")
	cases := []struct {
		name, profile, id      string
		writerPort, readerPort int
	}{
		{"integration--dual.no-cache.stage-on", "no-cache", "data.chunk_boundary_partial_overwrite", 0, 0},
		{"integration--dual.no-cache.stage-on", "no-cache", "data.remount_persistence", 0, 0},
		{"integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery", "local-writeback", "data.writeback_restart_recovery", 0, 0},
		{"integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence", "local-writeback", "data.writeback_remote_persistence", 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := loadFormalGroup(path, tc.name)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.GroupName != tc.name || cfg.SuiteName != "" || len(cfg.Groups) != 1 {
				t.Fatalf("wrong group: %+v", cfg)
			}
			group := cfg.Groups[0]
			if group.ID != tc.name || group.ClientBinary != "/home/dingofs/.dingo/components/dingo-client/main/dingo-client" || group.ConsistencyContract != "final-consistency" || group.ConsistencyWindow != 10*time.Second || !slices.Contains(group.Cases, tc.id) || !reflect.DeepEqual(cfg.Required[group.ID], group.Cases) {
				t.Fatalf("wrong lifecycle group: %+v", group)
			}
			roles := map[string]struct {
				profile string
				port    int
			}{}
			for _, client := range group.Clients {
				roles[client.Role] = struct {
					profile string
					port    int
				}{client.Profile, client.DummyServerPort}
			}
			if tc.id == "data.writeback_restart_recovery" || tc.id == "data.writeback_remote_persistence" {
				p := group.Profiles[tc.profile]
				if p.WritebackSuffix == nil || *p.WritebackSuffix != "" {
					t.Fatal("recovery must stage all suffixes")
				}
			}
			if len(roles) != 2 || roles["client1"].profile != tc.profile || roles["client2"].profile != tc.profile || roles["client1"].port != tc.writerPort || roles["client2"].port != tc.readerPort {
				t.Fatalf("wrong lifecycle roles: %+v", roles)
			}
		})
	}
	t.Run("cross-client-restart-all", func(t *testing.T) {
		names := make([]string, len(cases))
		for i, tc := range cases {
			names[i] = tc.name
		}
		cfg, err := loadHistoricalSelection(path, "cross-client-restart-all", appendUnique(nil, names))
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.Groups) != 3 || len(cfg.Required) != 3 {
			t.Fatalf("wrong aggregate: %+v", cfg)
		}
		for _, tc := range cases {
			if !slices.Contains(cfg.Required[tc.name], tc.id) {
				t.Fatalf("missing %s in batch %s", tc.id, tc.name)
			}
		}
	})
}

func TestFortyDualClientConfigurationSuites(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "suites", "managed/client/consistency.yaml")
	for _, tc := range []struct {
		name   string
		groups []string
	}{
		{"writer-reader-baseline-all", []string{"integration--dual.no-cache.stage-on"}},
		{"writer-reader-writeback-all", []string{"cache-smoke--dual.local-writeback.default-suffix", "integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery", "integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence"}},
		{"cross-client-all", []string{
			"integration--dual.no-cache.stage-on",
			"cache-smoke--dual.local-read.stage-off", "cache-smoke--dual.writer-no-cache.reader-shared-remote", "cache-smoke--dual.shared-remote.fill-on-write",
			"cache-smoke--dual.local-writeback.default-suffix", "integration--dual.local-writeback.all-suffixes--data.writeback_restart_recovery", "integration--dual.local-writeback.all-suffixes--data.writeback_remote_persistence",
			"integration--dual.no-cache.reader-vfs-dentry-off", "integration--dual.no-cache.reader-vfs-inode-attr-off", "integration--dual.no-cache.reader-fuse-metadata-off",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := loadHistoricalSelection(path, tc.name, tc.groups)
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Groups) != len(tc.groups) || len(cfg.Required) != len(tc.groups) {
				t.Fatalf("wrong aggregate %s: %+v", tc.name, cfg)
			}
			for i, name := range tc.groups {
				if cfg.Groups[i].ID != name || !reflect.DeepEqual(cfg.Groups[i].Cases, cfg.Required[name]) {
					t.Fatalf("wrong group %d in %s: %+v", i, tc.name, cfg.Groups[i])
				}
			}
		})
	}
	if _, err := loadFormalSuite(path, "writer-reader-reader-metadata-off"); err == nil {
		t.Fatal("removed metadata isolation suite remains selectable")
	}
	if _, err := os.Stat(filepath.Join("..", "..", "configs", "suites", "40-lifecycle-modes.yaml")); !os.IsNotExist(err) {
		t.Fatalf("old lifecycle suite file still exists or cannot be checked: %v", err)
	}
}

func TestFortyModeMatrixPreservesCaseCatalog(t *testing.T) {
	targets := []struct{ file, suite string }{
		{"managed/client/cache.yaml", "integration"},
		{"managed/client/consistency.yaml", "integration"},
		{"managed/client/consistency.yaml", "cache-consistency"},
		{"managed/client/recovery.yaml", "integration"},
	}
	got := map[string]bool{}
	for _, target := range targets {
		cfg, err := loadFormalSuite(filepath.Join("..", "..", "configs", "suites", target.file), target.suite)
		if err != nil {
			t.Fatal(err)
		}
		for _, group := range cfg.Groups {
			for _, id := range group.Cases {
				got[id] = true
			}
		}
	}
	want := []string{
		"data.sparse_seek_write", "meta.readdir_mutation", "data.disjoint_pwrite", "meta.readdir_pagination_large_dir", "data.unlink_open_fd",
		"cache.local_disk_read", "cache.local_disk_writeback_read", "cache.local_stage_remote_fill_false_cto_read",
		"cache.local_stage_remote_fill_false_writeback_read", "cache.local_stage_remote_fill_true_cto_read",
		"cache.local_stage_remote_fill_true_writeback_read", "cache.no_cache_read", "data.remote_cache_overwrite_visibility",
		"cache.remote_read", "cache.remote_read_fill_false", "data.remote_shared_cache_overwrite_visibility",
		"cache.remote_writeback_read", "meta.remote_cache_rename_overwrite_atomicity", "data.append_visibility",
		"data.chunk_boundary_partial_overwrite", "data.close_to_open_visibility", "data.fsync_visibility",
		"data.overwrite", "data.overwrite_visibility", "data.remount_persistence", "data.truncate_append_visibility",
		"data.truncate_extend_zero_fill", "data.truncate_visibility", "data.unlink_recreate_visibility",
		"data.writeback_remote_persistence", "data.writeback_restart_recovery", "fs.smoke",
		"meta.batch_namespace_visibility", "meta.deep_path_functionality", "meta.directory_tree_rename_visibility",
		"meta.negative_dentry_create_publish", "meta.negative_dentry_rename_publish",
		"meta.rename_overwrite_atomicity", "meta.rename_recreate_old_visibility", "meta.rename_visibility",
		"meta.single_dir_create_visibility",
	}
	for _, id := range want {
		if !got[id] {
			t.Errorf("case %s lost from 40 mode matrix", id)
		}
	}
}
