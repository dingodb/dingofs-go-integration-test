package dingofs

import (
	"dingofs-test/internal/environment"
	"testing"
)

func TestRenderProfiles(t *testing.T) {
	g := environment.GroupSpec{Filesystem: "testfs", ClientBinary: "/opt/client with spaces", MDS: []string{"127.0.0.1:6700"}, Profiles: map[string]environment.ProfileSpec{
		"test:local-read-off": {CacheStore: "disk"},
		"test:local-read-on":  {CacheStore: "disk", EnableCache: true},
	}}
	p := RuntimePaths{Mount: "/tmp/work mount", CacheDir: "/tmp/cache", LogDir: "/tmp/log", ConfigPath: "/tmp/client.conf"}
	for _, profile := range []string{"test:local-read-off", "test:local-read-on"} {
		r, err := Render(g, environment.ClientSpec{Role: "client1", Profile: profile}, p, "fixture-1")
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Args) < 2 || r.Args[len(r.Args)-1] != p.Mount || r.Args[len(r.Args)-2] != "mds://127.0.0.1:6700/testfs" {
			t.Fatalf("argv=%v", r.Args)
		}
		want := "false"
		if profile == "test:local-read-on" {
			want = "true"
		}
		if r.Flags["enable_cache"] != want || r.Flags["enable_stage"] != "false" {
			t.Fatal(r.Flags)
		}
	}
	g.MDS = append(g.MDS, "other:6700")
	if _, err := Render(g, environment.ClientSpec{Profile: "test:local-read-on"}, p, "v"); err == nil {
		t.Fatal("multiple MDS accepted")
	}
}

func TestRenderStageQueueLimitsOnlyForConfiguredWriter(t *testing.T) {
	shards, inflights := uint32(1), uint32(2)
	g := environment.GroupSpec{Filesystem: "testfs", ClientBinary: "/opt/client", MDS: []string{"127.0.0.1:6700"}, Profiles: map[string]environment.ProfileSpec{
		"writer": {CacheStore: "disk", CacheShards: &shards, UploadStageInflights: &inflights},
		"reader": {CacheStore: "disk"},
	}}
	p := RuntimePaths{Mount: "/tmp/m", CacheDir: "/tmp/c", LogDir: "/tmp/l", ConfigPath: "/tmp/f"}
	for _, role := range []string{"writer", "reader"} {
		r, err := Render(g, environment.ClientSpec{Profile: role}, p, "fixture")
		if err != nil {
			t.Fatal(err)
		}
		for key, want := range map[string]string{"shards": "1", "upload_stage_max_inflights": "2"} {
			value, found := r.Flags[key]
			if role == "writer" && value != want || role == "reader" && found {
				t.Errorf("%s %s = %q (present %v)", role, key, value, found)
			}
		}
	}
}

func TestRenderRemoteCacheFillFlag(t *testing.T) {
	fill := true
	g := environment.GroupSpec{Filesystem: "testfs", ClientBinary: "/opt/client", MDS: []string{"127.0.0.1:6700"}, Profiles: map[string]environment.ProfileSpec{
		"remote": {CacheStore: "none", CacheGroup: "cache-group", EnableStage: true, FillGroupCache: &fill},
	}}
	r, err := Render(g, environment.ClientSpec{Profile: "remote"}, RuntimePaths{Mount: "/tmp/m", CacheDir: "/tmp/c", LogDir: "/tmp/l", ConfigPath: "/tmp/f"}, "fixture")
	if err != nil || r.Flags["fill_group_cache"] != "true" {
		t.Fatalf("remote fill flag missing: %+v %v", r.Flags, err)
	}
}

func TestRenderMetadataCacheOverridesPreservesZeroAndFalse(t *testing.T) {
	zero, off := 0, false
	g := environment.GroupSpec{Filesystem: "testfs", ClientBinary: "/opt/client", MDS: []string{"127.0.0.1:6700"}, Profiles: map[string]environment.ProfileSpec{
		"default":      {CacheStore: "disk"},
		"metadata-off": {CacheStore: "disk", AttrCacheTimeoutS: &zero, EntryCacheTimeoutS: &zero, ReaddirCache: &off, DentryCacheTTLS: &zero, InodeAttrTTLS: &zero},
	}}
	p := RuntimePaths{Mount: "/tmp/m", CacheDir: "/tmp/c", LogDir: "/tmp/l", ConfigPath: "/tmp/f"}
	defaultRendered, err := Render(g, environment.ClientSpec{Profile: "default"}, p, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"fuse_attr_cache_timeout_s", "fuse_entry_cache_timeout_s", "fuse_enable_readdir_cache", "vfs_meta_dentry_cache_ttl_s", "vfs_meta_inode_attr_ttl_s"} {
		if _, found := defaultRendered.Flags[key]; found {
			t.Fatalf("default profile unexpectedly overrides %s", key)
		}
	}
	r, err := Render(g, environment.ClientSpec{Profile: "metadata-off"}, p, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"fuse_attr_cache_timeout_s": "0", "fuse_entry_cache_timeout_s": "0", "fuse_enable_readdir_cache": "false", "vfs_meta_dentry_cache_ttl_s": "0", "vfs_meta_inode_attr_ttl_s": "0"} {
		if r.Flags[key] != want {
			t.Fatalf("%s = %q, want %q", key, r.Flags[key], want)
		}
	}
}

func TestRenderExplicitEmptyWritebackSuffix(t *testing.T) {
	empty := ""
	g := environment.GroupSpec{Filesystem: "testfs", ClientBinary: "/opt/client", MDS: []string{"127.0.0.1:6700"}, Profiles: map[string]environment.ProfileSpec{
		"writeback": {CacheStore: "disk", EnableStage: true, Writeback: true, WritebackSuffix: &empty},
		"default":   {CacheStore: "disk"},
	}}
	p := RuntimePaths{Mount: "/tmp/m", CacheDir: "/tmp/c", LogDir: "/tmp/l", ConfigPath: "/tmp/f"}
	r, err := Render(g, environment.ClientSpec{Profile: "writeback"}, p, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := r.Flags["vfs_data_writeback_suffix"]; !ok || got != "" {
		t.Fatalf("explicit empty suffix lost: %+v", r.Flags)
	}
	r, err = Render(g, environment.ClientSpec{Profile: "default"}, p, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r.Flags["vfs_data_writeback_suffix"]; ok {
		t.Fatalf("default unexpectedly sets suffix: %+v", r.Flags)
	}
}
