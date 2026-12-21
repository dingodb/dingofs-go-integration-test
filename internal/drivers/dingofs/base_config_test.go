package dingofs

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBaseConfigMergeAndRedactedEvidence(t *testing.T) {
	g := environment.GroupSpec{Filesystem: "fs", ClientBinary: "/opt/client", MDS: []string{"127.0.0.1:6700"}, Profiles: map[string]environment.ProfileSpec{"p": {CacheStore: "disk"}}}
	r, e := Render(g, environment.ClientSpec{Profile: "p", DummyServerPort: 12345}, RuntimePaths{Mount: "/tmp/m", CacheDir: "/tmp/c", LogDir: "/tmp/l", ConfigPath: "/tmp/conf"}, "v")
	if e != nil {
		t.Fatal(e)
	}
	data := []byte("--enable_cache=true\n--cache_dir=/old/cache\n--cache_size_mb=102400\n--daemonize=true\n--vfs_dummy_server_port=54321\n--custom_timeout=42\n--secret_key=super-secret\n--vfs_data_writeback_suffix=\n")
	r, e = MergeBaseConfig(r, "/etc/client.conf", data, map[string]string{"cache_size_mb": "20480", "custom_timeout": "43"})
	if e != nil {
		t.Fatal(e)
	}
	if r.Flags["enable_cache"] != "false" || r.Flags["cache_dir"] != "/tmp/c" || r.Flags["daemonize"] != "false" || r.Flags["vfs_dummy_server_port"] != "12345" || r.Flags["custom_timeout"] != "43" || r.Flags["cache_size_mb"] != "20480" || r.Flags["secret_key"] != "super-secret" {
		t.Fatal("merge precedence wrong")
	}
	if r.BaseConfig == nil || len(r.BaseConfig.SHA256) != 64 || len(r.Overrides) != 4 {
		t.Fatalf("missing evidence: %+v", r)
	}
	raw, e := r.FlagFile()
	if e != nil || !strings.Contains(raw, "--secret_key=super-secret") {
		t.Fatal("generated file lost real setting", e)
	}
	report, e := json.Marshal(r)
	if e != nil || strings.Contains(string(report), "super-secret") {
		t.Fatal("secret leaked in report", e)
	}
	if string(data) != "--enable_cache=true\n--cache_dir=/old/cache\n--cache_size_mb=102400\n--daemonize=true\n--vfs_dummy_server_port=54321\n--custom_timeout=42\n--secret_key=super-secret\n--vfs_data_writeback_suffix=\n" {
		t.Fatal("base changed")
	}
	for _, flag := range []string{"--mds_addrs=other:6700", "--fsname=other", "--mountpoint=/other", "--vfs_dummy_server_port=12345"} {
		r0, _ := Render(g, environment.ClientSpec{Profile: "p"}, RuntimePaths{Mount: "/tmp/m", CacheDir: "/tmp/c", LogDir: "/tmp/l", ConfigPath: "/tmp/conf"}, "v")
		if _, e := MergeBaseConfig(r0, "/etc/base", []byte(flag)); e == nil {
			t.Fatalf("unsafe base accepted: %s", flag)
		}
	}
}

func TestManagedStartGeneratesPrivateConfigWithoutChangingBase(t *testing.T) {
	bin, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	base := filepath.Join(t.TempDir(), "base.conf")
	original := []byte("--enable_cache=true\n--cache_dir=/old\n--secret_key=private-value\n")
	if e = os.WriteFile(base, original, 0600); e != nil {
		t.Fatal(e)
	}
	g := environment.GroupSpec{ID: "g", Mode: "managed", RunID: "run", SessionID: "base-config", Filesystem: "fs", ClientBinary: bin, ClientBaseConfig: base, WorkRoot: t.TempDir(), OutputDir: t.TempDir(), MDS: []string{"127.0.0.1:6700"}, Profiles: map[string]environment.ProfileSpec{"p": {CacheStore: "disk"}}}
	d := &Driver{Helper: bin}
	r, e := d.Start(context.Background(), g, environment.ClientSpec{Role: "client1", Profile: "p"})
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if e := d.Stop(ctx, r); e != nil {
			t.Error(e)
		}
	}()
	if r.BaseConfig == nil || r.ConfigFile == nil || r.ConfigFile.Kind != "generated_config" || r.BaseConfig.Path != base || r.ConfigFile.Path == base {
		t.Fatal("missing generated configuration evidence", r)
	}
	raw, e := os.ReadFile(r.ConfigFile.Path)
	if e != nil || !strings.Contains(string(raw), "--enable_cache=false") || !strings.Contains(string(raw), "--secret_key=private-value") {
		t.Fatal("generated content incorrect", e)
	}
	st, e := os.Stat(r.ConfigFile.Path)
	if e != nil || st.Mode().Perm() != 0600 {
		t.Fatal("config is not private")
	}
	unchanged, e := os.ReadFile(base)
	if e != nil || string(unchanged) != string(original) {
		t.Fatal("base file changed")
	}
	evidence, e := os.ReadFile(filepath.Join(g.OutputDir, g.SessionID+"-client1-rendered.json"))
	if e != nil || strings.Contains(string(evidence), "private-value") {
		t.Fatal("rendered evidence leaks secret", e)
	}
	result, _ := json.Marshal(r)
	if strings.Contains(string(result), "private-value") {
		t.Fatal("resource evidence leaks secret")
	}
}

func TestDynamicPortPlanOverridesBaseWithoutAllocating(t *testing.T) {
	g := environment.GroupSpec{Filesystem: "fs", MDS: []string{"127.0.0.1:6700"}, ClientBinary: "/opt/client", Profiles: map[string]environment.ProfileSpec{"p": {CacheStore: "none"}}}
	c := environment.ClientSpec{Role: "client1", Profile: "p", PortRange: []int{12000, 12010}}
	r, e := Render(g, c, RuntimePaths{Mount: "/tmp/m", CacheDir: "/tmp/c", LogDir: "/tmp/l", ConfigPath: "/tmp/conf"}, "v")
	if e != nil {
		t.Fatal(e)
	}
	r, e = MergeBaseConfig(r, "/tmp/base", []byte("--vfs_dummy_server_port=12345\n"))
	if e != nil || !r.PortAllocationPending || r.Flags["vfs_dummy_server_port"] != "12000" {
		t.Fatalf("planned config: %+v %v", r, e)
	}
	if _, e = (&Driver{}).Start(context.Background(), g, c); e == nil || !strings.Contains(e.Error(), "unallocated") {
		t.Fatalf("unresolved runtime port accepted: %v", e)
	}
}

func TestMissingClientBaseConfigNamesRoleAndPath(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "missing.conf")
	g := environment.GroupSpec{Filesystem: "fs", ClientBinary: "/client", ClientBaseConfig: base, MDS: []string{"localhost:6700"}, Profiles: map[string]environment.ProfileSpec{"p": {CacheStore: "none"}}}
	c := environment.ClientSpec{Role: "client1", Profile: "p"}
	_, err := RenderWithBase(context.Background(), "", executor.RemoteEndpoint{}, g, c, RuntimePaths{Mount: "/mount", CacheDir: "/cache", LogDir: "/log", ConfigPath: "/client.conf"}, "fixture")
	if err == nil || !strings.Contains(err.Error(), base) || !strings.Contains(err.Error(), c.Role) {
		t.Fatalf("missing base_config error should identify the file and client: %v", err)
	}
}

func TestBuiltinClientLayers(t *testing.T) {
	g := environment.GroupSpec{ClientBaseConfig: "templates/client.conf", Filesystem: "fs", ClientBinary: "/opt/client", MDS: []string{"127.0.0.1:6700"}, Profiles: map[string]environment.ProfileSpec{"p": {CacheStore: "none"}}}
	c := environment.ClientSpec{Profile: "p", OverrideFlags: map[string]string{"cache_size_mb": "51200", "enable_cache": "true"}}
	r, err := RenderWithBase(context.Background(), "", executor.RemoteEndpoint{}, g, c, RuntimePaths{Mount: "/tmp/m", CacheDir: "/tmp/c", LogDir: "/tmp/l", ConfigPath: "/tmp/conf"}, "v")
	if err != nil {
		t.Fatal(err)
	}
	if r.BaseConfig == nil || r.BaseConfig.Path != "templates/client.conf" || len(r.BaseConfig.SHA256) != 64 || r.Flags["cache_size_mb"] != "51200" || r.Flags["fill_group_cache"] != "true" || r.Flags["enable_cache"] != "false" || r.Flags["cache_dir"] != "/tmp/c" || r.Flags["log_v"] != "1" {
		t.Fatal("unexpected builtin merge")
	}
}

func TestStartupRatioExactDouble(t *testing.T) {
	if !sameStartupFlag("free_space_ratio", "0.1", "0.10000000000000001") {
		t.Fatal("equivalent round-trip value rejected")
	}
	for _, v := range []string{"0.10000000000000002", "0.2", "", "invalid", "NaN"} {
		if sameStartupFlag("free_space_ratio", "0.1", v) {
			t.Fatal("different ratio accepted", v)
		}
	}
	if sameStartupFlag("another_flag", "0.1", "0.10000000000000001") {
		t.Fatal("unrelated flag relaxed")
	}
}
