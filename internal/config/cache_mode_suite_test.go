package config

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestFortyCacheModeSuitesMatchReferenceConfMatrix(t *testing.T) {
	type mode struct {
		name, store, group            string
		cache, stage, fill, writeback bool
	}
	modes := []mode{
		{"no-cache", "none", "", false, true, false, false},
		{"local-disk-cache-cto", "disk", "", true, true, false, false},
		{"local-disk-cache-writeback", "disk", "", true, true, false, true},
		{"local-stage-remote-fill-false-cto", "disk", "client-gn-auto", false, true, false, false},
		{"local-stage-remote-fill-false-writeback", "disk", "client-gn-auto", false, true, false, true},
		{"local-stage-remote-fill-true-cto", "disk", "client-gn-auto", false, true, true, false},
		{"local-stage-remote-fill-true-writeback", "disk", "client-gn-auto", false, true, true, true},
		{"remote-only-fill-false-cto", "none", "client-gn-auto", false, true, false, false},
		{"remote-only-fill-false-writeback", "none", "client-gn-auto", false, true, false, true},
		{"remote-only-fill-true-cto", "none", "client-gn-auto", false, true, true, false},
		{"remote-only-fill-true-writeback", "none", "client-gn-auto", false, true, true, true},
	}
	path := filepath.Join("..", "..", "configs", "suites", "managed/single-client-cache-modes.yaml")
	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			name := "cache-mode-" + tc.name
			cfg, err := loadFormalGroup(path, name)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.ConfigVersion != 3 || cfg.GroupName != name || cfg.SuiteName != "" || len(cfg.Groups) != 1 || cfg.Groups[0].ID != name || len(cfg.Groups[0].Clients) != 1 || cfg.Groups[0].Clients[0].Role != "client1" || cfg.Groups[0].Clients[0].Profile != name {
				t.Fatalf("wrong suite binding: %+v", cfg)
			}
			profile := cfg.Groups[0].Profiles[name]
			if profile.CacheStore != tc.store || profile.CacheGroup != tc.group || profile.EnableCache != tc.cache || profile.EnableStage != tc.stage || profile.Writeback != tc.writeback || profile.FillGroupCache == nil || *profile.FillGroupCache != tc.fill {
				t.Fatalf("wrong conf for %s: %+v", name, profile)
			}
			if tc.writeback && (profile.WritebackSuffix == nil || *profile.WritebackSuffix != "") || !tc.writeback && profile.WritebackSuffix != nil {
				t.Fatalf("wrong writeback suffix for %s: %+v", name, profile.WritebackSuffix)
			}
			want := []string{"fs.smoke", "data.overwrite"}
			if tc.name == "remote-only-fill-true-cto" {
				want = append(want, "cache.remote_read")
			}
			if tc.name == "remote-only-fill-false-cto" {
				want = append(want, "cache.remote_read_fill_false")
			}
			if tc.name == "no-cache" {
				want = append(want, "cache.no_cache_read")
			}
			if tc.name == "remote-only-fill-false-writeback" || tc.name == "remote-only-fill-true-writeback" {
				want = append(want, "cache.remote_writeback_read")
			}
			if tc.name == "local-disk-cache-cto" {
				want = append(want, "cache.local_disk_read")
			}
			if tc.name == "local-disk-cache-writeback" {
				want = append(want, "cache.local_disk_writeback_read")
			}
			if tc.name == "local-stage-remote-fill-false-cto" {
				want = append(want, "cache.local_stage_remote_fill_false_cto_read")
			}
			if tc.name == "local-stage-remote-fill-true-cto" {
				want = append(want, "cache.local_stage_remote_fill_true_cto_read")
			}
			if tc.name == "local-stage-remote-fill-false-writeback" {
				want = append(want, "cache.local_stage_remote_fill_false_writeback_read")
				if !reflect.DeepEqual(cfg.Groups[0].Clients[0].PortRange, []int{12000, 12100}) {
					t.Fatalf("runtime API port range missing: %+v", cfg.Groups[0].Clients[0])
				}
			}
			if tc.name == "local-stage-remote-fill-true-writeback" {
				want = append(want, "cache.local_stage_remote_fill_true_writeback_read")
				if !reflect.DeepEqual(cfg.Groups[0].Clients[0].PortRange, []int{12000, 12100}) {
					t.Fatalf("runtime API port range missing: %+v", cfg.Groups[0].Clients[0])
				}
			}
			if !reflect.DeepEqual(cfg.Groups[0].Cases, want) || !reflect.DeepEqual(cfg.Required[name], want) {
				t.Fatalf("wrong config smoke cases: %+v", cfg.Groups[0].Cases)
			}
		})
	}
}

func TestFortyCacheModeAllKeepsOneSessionPerProfile(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "suites", "managed/single-client-cache-modes.yaml")
	cfg, err := loadFormalSuite(path, "single-client-all")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SuiteName != "single-client-all" || len(cfg.Groups) != 11 || len(cfg.Required) != 11 {
		t.Fatalf("wrong aggregate suite: %+v", cfg)
	}
	for _, group := range cfg.Groups {
		want := []string{"fs.smoke", "data.overwrite"}
		if group.ID == "cache-mode-remote-only-fill-true-cto" {
			want = append(want, "cache.remote_read")
		}
		if group.ID == "cache-mode-remote-only-fill-false-cto" {
			want = append(want, "cache.remote_read_fill_false")
		}
		if group.ID == "cache-mode-no-cache" {
			want = append(want, "cache.no_cache_read")
		}
		if group.ID == "cache-mode-remote-only-fill-false-writeback" || group.ID == "cache-mode-remote-only-fill-true-writeback" {
			want = append(want, "cache.remote_writeback_read")
		}
		if group.ID == "cache-mode-local-disk-cache-cto" {
			want = append(want, "cache.local_disk_read")
		}
		if group.ID == "cache-mode-local-disk-cache-writeback" {
			want = append(want, "cache.local_disk_writeback_read")
		}
		if group.ID == "cache-mode-local-stage-remote-fill-false-cto" {
			want = append(want, "cache.local_stage_remote_fill_false_cto_read")
		}
		if group.ID == "cache-mode-local-stage-remote-fill-true-cto" {
			want = append(want, "cache.local_stage_remote_fill_true_cto_read")
		}
		if group.ID == "cache-mode-local-stage-remote-fill-false-writeback" {
			want = append(want, "cache.local_stage_remote_fill_false_writeback_read")
		}
		if group.ID == "cache-mode-local-stage-remote-fill-true-writeback" {
			want = append(want, "cache.local_stage_remote_fill_true_writeback_read")
		}
		if len(group.Clients) != 1 || group.Clients[0].Profile != group.ID || !reflect.DeepEqual(group.Cases, want) || !reflect.DeepEqual(cfg.Required[group.ID], group.Cases) {
			t.Fatalf("wrong group lifecycle input: %+v", group)
		}
	}
}
