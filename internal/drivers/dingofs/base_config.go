package dingofs

import (
	"context"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"encoding/json"
	"fmt"
)

// MergeBaseConfig keeps disk defaults below explicit profile and owned runtime
// settings. Resource identity comes exclusively from the environment/argv.
func MergeBaseConfig(r Rendered, path string, data []byte, overrides ...map[string]string) (Rendered, error) {
	base, err := configfile.Parse(data)
	if err != nil {
		return r, err
	}
	for _, key := range []string{"mds_addrs", "mds.addr", "mdsv2_rpc_addr", "remote_cache.mds_rpc_addrs", "meta_url", "meta-url", "fsname", "fs_name", "filesystem", "mountpoint", "mount_point"} {
		if _, ok := base[key]; ok {
			return r, fmt.Errorf("base config cannot override resource identity flag %s", key)
		}
	}
	if _, ok := base["vfs_dummy_server_port"]; ok && r.Flags["vfs_dummy_server_port"] == "" {
		return r, fmt.Errorf("base config vfs_dummy_server_port requires an explicit environment dummy_server_port")
	}
	snapshot, err := configfile.SnapshotBytes(path, data)
	if err != nil {
		return r, err
	}
	r.BaseConfig = &snapshot
	r.Flags, r.Overrides = configfile.MergeFlags(base, r.Flags, overrides...)
	return r, nil
}

// Raw values belong only in the private generated flag file, never JSON evidence.
func (r Rendered) MarshalJSON() ([]byte, error) {
	type plain Rendered
	copy := plain(r)
	copy.Flags = configfile.Redact(r.Flags)
	return json.Marshal(copy)
}

// RenderWithBase resolves embedded defaults locally and absolute paths on the client.
func RenderWithBase(ctx context.Context, helper string, endpoint executor.RemoteEndpoint, g environment.GroupSpec, c environment.ClientSpec, paths RuntimePaths, version string) (Rendered, error) {
	r, err := Render(g, c, paths, version)
	if err != nil {
		return r, err
	}
	path := g.ClientBaseConfig
	if c.BaseConfig != "" {
		path = c.BaseConfig
	}
	if path == "" {
		r.Flags, _ = configfile.MergeFlags(nil, r.Flags, c.OverrideFlags)
		return finalizeStartup(r, c)
	}
	var data []byte
	if configfile.Builtin(path) {
		data, err = configfile.BuiltinBase("client", path)
	} else {
		data, err = executor.ReadConfigFile(ctx, helper, endpoint, path)
	}
	if err == nil {
		r, err = MergeBaseConfig(r, path, data, c.OverrideFlags)
	}
	if err != nil {
		return r, fmt.Errorf("client %s base_config %q: %w", c.Role, path, err)
	}
	return finalizeStartup(r, c)
}
func finalizeStartup(r Rendered, c environment.ClientSpec) (Rendered, error) {
	var err error
	if c.Startup.Mode == "mixed" {
		r.Flags["log_v"] = "1"
	}
	r.Args, err = c.Startup.Command(true, r.ConfigPath, r.Flags, r.Args[3:])
	r.Binary = c.Startup.Binary(r.Binary)
	return r, err
}
