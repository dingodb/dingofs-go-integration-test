package config

import (
	"strings"
	"testing"
)

func jointConfigYAML() string {
	s := strings.Replace(isolatedCacheYAML, "  driver: dingofs", "  mode: managed\n  filesystem: {mode: existing, name: fixture}\n  dingo_binary: /opt/dingo\n  clients: {settings: {binary: /opt/client, work_root: /tmp/joint-client}, instances: {client1: {}, client2: {}, client3: {}}}\n  driver: dingofs", 1)
	s = strings.Replace(s, "groups:", "profiles:\n  remote: {cache_store: none, enable_cache: false, enable_stage: true, cache_group_ref: subject, vfs_data_writeback: false, fill_group_cache: true}\ngroups:", 1)
	s = strings.Replace(s, "  delete:\n", "  delete:\n    clients:\n      client1: {profile: remote, dummy_server_port: 52001}\n", 1)
	s = strings.ReplaceAll(s, "scope: case", "scope: group")
	s = strings.ReplaceAll(s, "initial_online: []", "initial_online: [member1, member2]")
	return strings.Replace(s, "cache_node.member_delete", "fs.smoke", 1)
}
func TestJointCacheGroupConfig(t *testing.T) {
	cfg, err := Load(strings.NewReader(jointConfigYAML()))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Groups[0].CacheResources["subject"].Request.Scope != "group" {
		t.Fatal("scope lost")
	}
}
func TestJointCacheGroupRejectsInvalidContract(t *testing.T) {
	for _, replacement := range [][2]string{
		{"scope: group", "scope: case"},
		{"    - fs.smoke", "    - fs.smoke\n    - fs.smoke"},
		{"cache_group_ref: subject", "cache_group_ref: missing"},
		{"initial_online: [member1, member2]", "initial_online: []"},
		{"mode: managed", "mode: attached"},
	} {
		if _, err := Load(strings.NewReader(strings.Replace(jointConfigYAML(), replacement[0], replacement[1], 1))); err == nil {
			t.Fatalf("accepted %v", replacement)
		}
	}
}

func TestJointCacheProfileCannotEscapeItsGroup(t *testing.T) {
	input := strings.Replace(jointConfigYAML(), "run:\n", `  unrelated:
    clients:
      client1: {profile: remote, dummy_server_port: 52002}
    cases: [fs.smoke]
run:
`, 1)
	if _, err := Load(strings.NewReader(input)); err == nil {
		t.Fatal("dynamic profile accepted without its isolated resource")
	}
}

func TestJointDualCacheRequiresFinalWriteThrough(t *testing.T) {
	input := strings.Replace(jointConfigYAML(), "      client1: {profile: remote, dummy_server_port: 52001}", "      client1: {profile: remote, dummy_server_port: 52001}\n      client2: {profile: remote, dummy_server_port: 52002}", 1)
	input = strings.Replace(input, "    resources:", "    consistency_contract: final-consistency\n    resources:", 1)
	input = strings.Replace(input, "    - fs.smoke", "    - cache.member_outage_overwrite_visibility", 1)
	if _, err := Load(strings.NewReader(input)); err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{{"final-consistency", "close-to-open"}, {"vfs_data_writeback: false", "vfs_data_writeback: true"}, {"fill_group_cache: true", "fill_group_cache: false"}} {
		if _, err := Load(strings.NewReader(strings.Replace(input, change[0], change[1], 1))); err == nil {
			t.Fatalf("accepted invalid writer-reader fault config %v", change)
		}
	}
}
