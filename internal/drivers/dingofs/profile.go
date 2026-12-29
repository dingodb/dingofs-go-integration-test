package dingofs

import (
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/environment"
	"fmt"
	"net"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
)

type RuntimePaths struct{ Mount, CacheDir, LogDir, ConfigPath string }
type Rendered struct {
	PortAllocationPending bool                 `json:"port_allocation_pending,omitempty"`
	BaseConfig            *configfile.Snapshot `json:",omitempty"`
	Overrides             []string             `json:",omitempty"`
	Binary                string
	Args                  []string
	ConfigPath            string
	Flags                 map[string]string
	Profile, Version      string
}

func Render(g environment.GroupSpec, c environment.ClientSpec, p RuntimePaths, version string) (Rendered, error) {
	if version == "" || len(g.MDS) != 1 {
		return Rendered{}, fmt.Errorf("version evidence and one MDS required")
	}
	if h, port, e := net.SplitHostPort(g.MDS[0]); e != nil || h == "" || port == "" {
		return Rendered{}, fmt.Errorf("invalid MDS")
	}
	if g.Filesystem == "" || strings.ContainsAny(g.Filesystem, "/\\\n\r\x00 ?#%:") {
		return Rendered{}, fmt.Errorf("invalid filesystem name")
	}
	for _, path := range []string{g.ClientBinary, p.Mount, p.CacheDir, p.LogDir, p.ConfigPath} {
		if !filepath.IsAbs(path) || strings.ContainsAny(path, "\r\n\x00") {
			return Rendered{}, fmt.Errorf("invalid runtime path")
		}
	}
	profile, ok := g.Profiles[c.Profile]
	if !ok {
		return Rendered{}, fmt.Errorf("unsupported profile %q", c.Profile)
	}
	flags := ProfileFlags(profile)
	flags["cache_dir"], flags["log_dir"], flags["daemonize"] = p.CacheDir, p.LogDir, "false"
	pendingPort := c.DummyServerPort == 0 && len(c.PortRange) == 2
	if pendingPort {
		flags["vfs_dummy_server_port"] = fmt.Sprint(c.PortRange[0])
	}
	if c.DummyServerPort > 0 {
		flags["vfs_dummy_server_port"] = fmt.Sprint(c.DummyServerPort)
	}
	args := []string{"--conf", p.ConfigPath, "--daemonize=false", "mds://" + g.MDS[0] + "/" + url.PathEscape(g.Filesystem), p.Mount}
	if c.SubdirSourceRole != "" || c.Subdir != "" {
		if !posix.SafeName(c.SubdirSourceRole) || !posix.SafeRelativePath(c.Subdir) {
			return Rendered{}, fmt.Errorf("invalid subdirectory mount")
		}
		args = append(args, "--fuse_subdir=/"+c.Subdir)
	}
	return Rendered{PortAllocationPending: pendingPort, Binary: g.ClientBinary, Args: args, ConfigPath: p.ConfigPath, Flags: flags, Profile: c.Profile, Version: version}, nil
}

// ProfileFlags are owned by the selected scenario and cannot be overridden
// by a one-off development flag.
func ProfileFlags(profile environment.ProfileSpec) map[string]string {
	flags := map[string]string{"cache_store": profile.CacheStore, "enable_cache": fmt.Sprint(profile.EnableCache), "enable_stage": fmt.Sprint(profile.EnableStage), "cache_group": profile.CacheGroup, "vfs_data_writeback": fmt.Sprint(profile.Writeback)}
	if profile.FillGroupCache != nil {
		// Cache group fill is independently configurable.
		flags["fill_group_cache"] = fmt.Sprint(*profile.FillGroupCache)
	}
	if profile.WriteBandwidthMB != nil {
		flags["io_bandwidth_write_mb"] = fmt.Sprint(*profile.WriteBandwidthMB)
	}
	if profile.CacheShards != nil {
		flags["shards"] = fmt.Sprint(*profile.CacheShards)
	}
	if profile.UploadStageInflights != nil {
		flags["upload_stage_max_inflights"] = fmt.Sprint(*profile.UploadStageInflights)
	}
	if profile.WritebackSuffix != nil {
		flags["vfs_data_writeback_suffix"] = *profile.WritebackSuffix
	}
	if profile.AttrCacheTimeoutS != nil {
		flags["fuse_attr_cache_timeout_s"] = fmt.Sprint(*profile.AttrCacheTimeoutS)
	}
	if profile.EntryCacheTimeoutS != nil {
		flags["fuse_entry_cache_timeout_s"] = fmt.Sprint(*profile.EntryCacheTimeoutS)
	}
	if profile.DirectIO != nil {
		flags["fuse_enable_direct_io"] = fmt.Sprint(*profile.DirectIO)
	}
	if profile.KeepCache != nil {
		flags["fuse_enable_keep_cache"] = fmt.Sprint(*profile.KeepCache)
	}
	if profile.WarmupSmallFile != nil {
		flags["vfs_meta_warmup_small_file_enable"] = fmt.Sprint(*profile.WarmupSmallFile)
	}
	if profile.PrefetchBlocks != nil {
		flags["vfs_prefetch_blocks"] = fmt.Sprint(*profile.PrefetchBlocks)
	}
	if profile.ReaddirCache != nil {
		flags["fuse_enable_readdir_cache"] = fmt.Sprint(*profile.ReaddirCache)
	}
	if profile.DentryCacheTTLS != nil {
		flags["vfs_meta_dentry_cache_ttl_s"] = fmt.Sprint(*profile.DentryCacheTTLS)
	}
	if profile.ChunkFreshTimeS != nil {
		flags["vfs_meta_chunk_fresh_time_s"] = fmt.Sprint(*profile.ChunkFreshTimeS)
	}
	if profile.InodeAttrTTLS != nil {
		flags["vfs_meta_inode_attr_ttl_s"] = fmt.Sprint(*profile.InodeAttrTTLS)
	}
	return flags
}

func (r Rendered) FlagFile() (string, error) {
	keys := make([]string, 0, len(r.Flags))
	for k := range r.Flags {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		v := r.Flags[k]
		if strings.ContainsAny(k+v, "\r\n\x00") || k == "flagfile" || k == "conf" {
			return "", fmt.Errorf("unsafe flagfile")
		}
		fmt.Fprintf(&b, "--%s=%s\n", k, v)
	}
	return b.String(), nil
}
func ValidateTemplate(template string, r Rendered) error {
	seen := map[string]bool{}
	for _, line := range strings.Split(template, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "--") {
			continue
		}
		if k, _, ok := strings.Cut(line[2:], "="); ok {
			seen[k] = true
		}
	}
	for k := range r.Flags {
		if !seen[k] {
			return fmt.Errorf("client template missing required flag %s", k)
		}
	}
	return nil
}
