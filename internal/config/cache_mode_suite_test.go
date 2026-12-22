package config

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestFortyCacheModeSuitesMatchReferenceConfMatrix(t *testing.T) {
	type mode struct {
		name, store, group            string
		cache, stage, fill, writeback bool
	}
	modes := []mode{
		{"single.no-cache.stage-on", "none", "", false, true, false, false},
		{"single.local-read.stage-on", "disk", "", true, true, false, false},
		{"single.local-writeback.all-suffixes", "disk", "", true, true, false, true},
		{"single.local-stage-shared-remote.fill-on-read", "disk", "client-gn-auto", false, true, false, false},
		{"single.local-stage-shared-remote.writeback-fill-off", "disk", "client-gn-auto", false, true, false, true},
		{"single.local-stage-shared-remote.fill-on-write", "disk", "client-gn-auto", false, true, true, false},
		{"single.local-stage-shared-remote.writeback-fill-on", "disk", "client-gn-auto", false, true, true, true},
		{"single.shared-remote.fill-on-read", "none", "client-gn-auto", false, true, false, false},
		{"single.shared-remote.writeback-fill-off", "none", "client-gn-auto", false, true, false, true},
		{"single.shared-remote.fill-on-write", "none", "client-gn-auto", false, true, true, false},
		{"single.shared-remote.writeback-fill-on", "none", "client-gn-auto", false, true, true, true},
	}
	path := filepath.Join("..", "..", "configs", "suites", "cache/read-path.yaml")
	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			batch := "cache-read-path--" + tc.name
			cfg, err := loadFormalGroup(path, batch)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.ConfigVersion != 4 || cfg.GroupName != batch || cfg.SuiteName != "" || len(cfg.Groups) != 1 || cfg.Groups[0].ID != batch || len(cfg.Groups[0].Clients) != 1 || cfg.Groups[0].Clients[0].Role != "client1" {
				t.Fatalf("wrong suite binding: %+v", cfg)
			}
			name := cfg.Groups[0].Clients[0].Profile
			profile := cfg.Groups[0].Profiles[name]
			if profile.CacheStore != tc.store || profile.CacheGroup != tc.group || profile.EnableCache != tc.cache || profile.EnableStage != tc.stage || profile.Writeback != tc.writeback || profile.FillGroupCache == nil || *profile.FillGroupCache != tc.fill {
				t.Fatalf("wrong conf for %s: %+v", name, profile)
			}
			if tc.writeback && (profile.WritebackSuffix == nil || *profile.WritebackSuffix != "") || !tc.writeback && profile.WritebackSuffix != nil {
				t.Fatalf("wrong writeback suffix for %s: %+v", name, profile.WritebackSuffix)
			}
			want := []string{"fs.smoke", "data.overwrite"}
			if tc.name == "single.shared-remote.fill-on-write" {
				want = append(want, "cache.remote_read")
			}
			if tc.name == "single.shared-remote.fill-on-read" {
				want = append(want, "cache.remote_read_fill_false")
			}
			if tc.name == "single.no-cache.stage-on" {
				want = append(want, "cache.no_cache_read")
			}
			if tc.name == "single.shared-remote.writeback-fill-off" || tc.name == "single.shared-remote.writeback-fill-on" {
				want = append(want, "cache.remote_writeback_read")
			}
			if tc.name == "single.local-read.stage-on" {
				want = append(want, "cache.local_disk_read")
			}
			if tc.name == "single.local-writeback.all-suffixes" {
				want = append(want, "cache.local_disk_writeback_read")
			}
			if tc.name == "single.local-stage-shared-remote.fill-on-read" {
				want = append(want, "cache.local_stage_remote_fill_false_cto_read")
			}
			if tc.name == "single.local-stage-shared-remote.fill-on-write" {
				want = append(want, "cache.local_stage_remote_fill_true_cto_read")
			}
			if tc.name == "single.local-stage-shared-remote.writeback-fill-off" {
				want = append(want, "cache.local_stage_remote_fill_false_writeback_read")
				if !reflect.DeepEqual(cfg.Groups[0].Clients[0].PortRange, []int{12000, 12100}) {
					t.Fatalf("runtime API port range missing: %+v", cfg.Groups[0].Clients[0])
				}
			}
			if tc.name == "single.local-stage-shared-remote.writeback-fill-on" {
				want = append(want, "cache.local_stage_remote_fill_true_writeback_read")
				if !reflect.DeepEqual(cfg.Groups[0].Clients[0].PortRange, []int{12000, 12100}) {
					t.Fatalf("runtime API port range missing: %+v", cfg.Groups[0].Clients[0])
				}
			}
			if !reflect.DeepEqual(cfg.Groups[0].Cases, want) || !reflect.DeepEqual(cfg.Required[batch], want) {
				t.Fatalf("wrong config smoke cases: %+v", cfg.Groups[0].Cases)
			}
		})
	}
}

func TestFortyCacheModeAllKeepsOneSessionPerProfile(t *testing.T) {
	path := filepath.Join("..", "..", "configs", "suites", "cache/read-path.yaml")
	cfg, err := loadFormalSuite(path, "cache-read-path")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SuiteName != "cache-read-path" || len(cfg.Groups) != 11 || len(cfg.Required) != 11 {
		t.Fatalf("wrong aggregate suite: %+v", cfg)
	}
	for _, group := range cfg.Groups {
		want := []string{"fs.smoke", "data.overwrite"}
		if group.ID == "cache-read-path--single.shared-remote.fill-on-write" {
			want = append(want, "cache.remote_read")
		}
		if group.ID == "cache-read-path--single.shared-remote.fill-on-read" {
			want = append(want, "cache.remote_read_fill_false")
		}
		if group.ID == "cache-read-path--single.no-cache.stage-on" {
			want = append(want, "cache.no_cache_read")
		}
		if group.ID == "cache-read-path--single.shared-remote.writeback-fill-off" || group.ID == "cache-read-path--single.shared-remote.writeback-fill-on" {
			want = append(want, "cache.remote_writeback_read")
		}
		if group.ID == "cache-read-path--single.local-read.stage-on" {
			want = append(want, "cache.local_disk_read")
		}
		if group.ID == "cache-read-path--single.local-writeback.all-suffixes" {
			want = append(want, "cache.local_disk_writeback_read")
		}
		if group.ID == "cache-read-path--single.local-stage-shared-remote.fill-on-read" {
			want = append(want, "cache.local_stage_remote_fill_false_cto_read")
		}
		if group.ID == "cache-read-path--single.local-stage-shared-remote.fill-on-write" {
			want = append(want, "cache.local_stage_remote_fill_true_cto_read")
		}
		if group.ID == "cache-read-path--single.local-stage-shared-remote.writeback-fill-off" {
			want = append(want, "cache.local_stage_remote_fill_false_writeback_read")
		}
		if group.ID == "cache-read-path--single.local-stage-shared-remote.writeback-fill-on" {
			want = append(want, "cache.local_stage_remote_fill_true_writeback_read")
		}
		if len(group.Clients) != 1 || group.ID != "cache-read-path--"+cfg.GroupSources[group.ID].EnvironmentProfile || !reflect.DeepEqual(group.Cases, want) || !reflect.DeepEqual(cfg.Required[group.ID], group.Cases) {
			t.Fatalf("wrong group lifecycle input: %+v", group)
		}
	}
}

func TestCacheCoverageUsesEffectiveProfileAndExplainsExclusions(t *testing.T) {
	path := "../../configs/suites/cache/read-path.yaml"
	cfg, err := loadFormalSuite(path, "cache-read-path")
	if err != nil {
		t.Fatal(err)
	}
	var candidates, exclusions int
	for _, g := range cfg.Groups {
		candidates += len(g.Cases)
		for _, item := range cfg.ProfileExclusions[g.ID] {
			exclusions++
			if item.CaseID == "" || item.Reason == "" || len(item.Sources) != 1 || item.Sources[0].EnvironmentProfile == "" {
				t.Fatalf("incomplete exclusion evidence for %s: %+v", g.ID, item)
			}
		}
	}
	if candidates != 33 || exclusions != 89 {
		t.Fatalf("selected %d, excluded %d", candidates, exclusions)
	}
}

func TestV4CacheCoverageRejectsMissingEverywhere(t *testing.T) {
	const src = `version: 4
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/test}}}}
environment_profiles: {first: {clients: {client1: {}}}, second: {clients: {client1: {}}}}
suites: {integration: {run_on_profiles: all, cases: [fs.smoke, cache.no_cache_read]}}
run: {output: /tmp/results}
`
	_, err := Load(strings.NewReader(src))
	if err == nil || !strings.Contains(err.Error(), "unmet minimum coverage") || !strings.Contains(err.Error(), "cache.no_cache_read") || !strings.Contains(err.Error(), "first:") || !strings.Contains(err.Error(), "second:") {
		t.Fatalf("unexpected minimum coverage diagnostic: %v", err)
	}
}
