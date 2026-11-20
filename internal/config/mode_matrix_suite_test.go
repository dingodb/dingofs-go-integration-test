package config

import (
	"dingofs-test/internal/environment"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestFortyActiveLegacyProfilesHaveExplicitNamesAndSameSettings(t *testing.T) {
	zero, no := 0, false
	tests := []struct {
		file, group, role, profile string
		want                       environment.ProfileSpec
	}{
		{"managed/cross-client-consistency.yaml", "writer-reader-writeback", "client2", "cache-mode-local-disk-cache-writeback-default-suffix", environment.ProfileSpec{CacheStore: "disk", EnableCache: true, EnableStage: true, Writeback: true, FillGroupCache: &no}},
		{"managed/cross-client-consistency.yaml", "writer-reader-vfs-dentry-off", "client2", "metadata-cache-vfs-dentry-ttl-zero", environment.ProfileSpec{CacheStore: "disk", DentryCacheTTLS: &zero}},
		{"managed/cross-client-consistency.yaml", "writer-reader-vfs-inode-off", "client2", "metadata-cache-vfs-inode-attr-ttl-zero", environment.ProfileSpec{CacheStore: "disk", InodeAttrTTLS: &zero}},
		{"managed/cross-client-consistency.yaml", "writer-reader-fuse-off", "client2", "metadata-cache-fuse-attr-entry-ttl-zero-readdir-off", environment.ProfileSpec{CacheStore: "disk", AttrCacheTimeoutS: &zero, EntryCacheTimeoutS: &zero, ReaddirCache: &no}},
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
	path := filepath.Join("..", "..", "configs", "suites", "managed/single-client-cache-modes.yaml")
	modes := []struct{ name, special string }{
		{"cache-mode-no-cache", "cache.no_cache_read"},
		{"cache-mode-local-disk-cache-cto", "cache.local_disk_read"},
		{"cache-mode-local-disk-cache-writeback", "cache.local_disk_writeback_read"},
		{"cache-mode-local-stage-remote-fill-false-cto", "cache.local_stage_remote_fill_false_cto_read"},
		{"cache-mode-local-stage-remote-fill-false-writeback", "cache.local_stage_remote_fill_false_writeback_read"},
		{"cache-mode-local-stage-remote-fill-true-cto", "cache.local_stage_remote_fill_true_cto_read"},
		{"cache-mode-local-stage-remote-fill-true-writeback", "cache.local_stage_remote_fill_true_writeback_read"},
		{"cache-mode-remote-only-fill-false-cto", "cache.remote_read_fill_false"},
		{"cache-mode-remote-only-fill-false-writeback", "cache.remote_writeback_read"},
		{"cache-mode-remote-only-fill-true-cto", "cache.remote_read"},
		{"cache-mode-remote-only-fill-true-writeback", "cache.remote_writeback_read"},
	}
	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			cfg, err := loadFormalGroup(path, mode.name)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"fs.smoke", "data.overwrite", mode.special}
			if len(cfg.Groups) != 1 || cfg.Groups[0].ID != mode.name || len(cfg.Groups[0].Clients) != 1 || cfg.Groups[0].Clients[0].Profile != mode.name || !reflect.DeepEqual(cfg.Groups[0].Cases, want) || !reflect.DeepEqual(cfg.Required[mode.name], want) {
				t.Fatalf("wrong %s binding: %+v", mode.name, cfg)
			}
		})
	}
	for _, tc := range []struct {
		name  string
		count int
	}{
		{"single-client-all", 11},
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
				if cfg.Groups[i].ID != mode.name || !reflect.DeepEqual(cfg.Required[mode.name], cfg.Groups[i].Cases) {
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
	path := filepath.Join("..", "..", "configs", "suites", "managed/cross-client-consistency.yaml")
	baseline := []string{
		"meta.rename_visibility", "meta.negative_dentry_create_publish", "data.truncate_visibility", "data.truncate_extend_zero_fill",
		"data.fsync_visibility", "data.close_to_open_visibility", "meta.single_dir_create_visibility", "meta.deep_path_functionality",
		"data.unlink_recreate_visibility", "meta.rename_overwrite_atomicity", "meta.negative_dentry_rename_publish",
		"meta.rename_recreate_old_visibility", "meta.batch_namespace_visibility", "meta.directory_tree_rename_visibility",
		"data.append_visibility", "data.truncate_append_visibility",
	}
	cases := []struct {
		name, writer, reader   string
		writerPort, readerPort int
		want                   []string
	}{
		{"writer-reader-baseline", "cache-mode-no-cache", "cache-mode-no-cache", 0, 0, baseline},
		{"writer-reader-local-read-on", "cache-mode-local-disk-cache-on-stage-off-cto", "cache-mode-local-disk-cache-on-stage-off-cto", 0, 0, []string{"data.unlink_recreate_visibility", "data.close_to_open_visibility", "meta.rename_overwrite_atomicity"}},
		{"writer-reader-remote-reader", "cache-mode-no-cache", "cache-mode-remote-only-fill-true-cto", 0, 0, []string{"data.overwrite_visibility", "data.remote_cache_overwrite_visibility", "data.unlink_recreate_visibility"}},
		{"writer-reader-remote-shared", "cache-mode-remote-only-fill-true-cto", "cache-mode-remote-only-fill-true-cto", 0, 0, []string{"data.remote_shared_cache_overwrite_visibility", "data.close_to_open_visibility", "meta.remote_cache_rename_overwrite_atomicity"}},
		{"writer-reader-writeback", "cache-mode-local-disk-cache-writeback-default-suffix", "cache-mode-local-disk-cache-writeback-default-suffix", 0, 0, []string{"meta.rename_overwrite_atomicity", "data.fsync_visibility", "data.close_to_open_visibility"}},
		{"writer-reader-vfs-dentry-off", "cache-mode-no-cache", "metadata-cache-vfs-dentry-ttl-zero", 0, 0, []string{"meta.negative_dentry_rename_publish"}},
		{"writer-reader-vfs-inode-off", "cache-mode-no-cache", "metadata-cache-vfs-inode-attr-ttl-zero", 0, 0, []string{"meta.negative_dentry_rename_publish"}},
		{"writer-reader-fuse-off", "cache-mode-no-cache", "metadata-cache-fuse-attr-entry-ttl-zero-readdir-off", 0, 0, []string{"meta.negative_dentry_rename_publish"}},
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
	path := filepath.Join("..", "..", "configs", "suites", "managed/cross-client-consistency.yaml")
	cases := []struct {
		name, profile, id      string
		writerPort, readerPort int
	}{
		{"writer-reader-baseline-chunk-boundary", "cache-mode-no-cache", "data.chunk_boundary_partial_overwrite", 0, 0},
		{"writer-reader-baseline-remount", "cache-mode-no-cache", "data.remount_persistence", 0, 0},
		{"writer-reader-writeback-restart-recovery", "cache-mode-local-disk-cache-writeback", "data.writeback_restart_recovery", 0, 0},
		{"writer-reader-writeback-remote-persistence", "cache-mode-local-disk-cache-writeback-default-suffix", "data.writeback_remote_persistence", 0, 0},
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
			if group.ID != tc.name || group.ClientBinary != "/home/dingofs/.dingo/components/dingo-client/main/dingo-client" || group.ConsistencyContract != "final-consistency" || group.ConsistencyWindow != 10*time.Second || !reflect.DeepEqual(group.Cases, []string{tc.id}) || !reflect.DeepEqual(cfg.Required[group.ID], group.Cases) {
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
			if tc.id == "data.writeback_restart_recovery" {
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
		cfg, err := loadHistoricalSelection(path, "cross-client-restart-all", names)
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.Groups) != 4 || len(cfg.Required) != 4 {
			t.Fatalf("wrong aggregate: %+v", cfg)
		}
		for i, tc := range cases {
			if cfg.Groups[i].ID != tc.name || !reflect.DeepEqual(cfg.Groups[i].Cases, []string{tc.id}) || !reflect.DeepEqual(cfg.Required[tc.name], cfg.Groups[i].Cases) {
				t.Fatalf("wrong group %d: %+v", i, cfg.Groups[i])
			}
		}
	})
}

func TestFortyDualClientConfigurationSuites(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "suites", "managed/cross-client-consistency.yaml")
	for _, tc := range []struct {
		name   string
		groups []string
	}{
		{"writer-reader-baseline-all", []string{"writer-reader-baseline", "writer-reader-baseline-chunk-boundary", "writer-reader-baseline-remount"}},
		{"writer-reader-writeback-all", []string{"writer-reader-writeback", "writer-reader-writeback-restart-recovery", "writer-reader-writeback-remote-persistence"}},
		{"cross-client-all", []string{
			"writer-reader-baseline", "writer-reader-baseline-chunk-boundary", "writer-reader-baseline-remount",
			"writer-reader-local-read-on", "writer-reader-remote-reader", "writer-reader-remote-shared",
			"writer-reader-writeback", "writer-reader-writeback-restart-recovery", "writer-reader-writeback-remote-persistence",
			"writer-reader-vfs-dentry-off", "writer-reader-vfs-inode-off", "writer-reader-fuse-off",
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
		{"managed/single-client-cache-modes.yaml", "single-client-all"},
		{"managed/cross-client-consistency.yaml", "cross-client-all"},
		{"managed/cache-consistency.yaml", "cache-cross-client-all"},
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
	if len(got) != len(want) {
		t.Fatalf("case catalog size changed: got %d want %d, cases=%v", len(got), len(want), got)
	}
	for _, id := range want {
		if !got[id] {
			t.Errorf("case %s lost from 40 mode matrix", id)
		}
	}
}
