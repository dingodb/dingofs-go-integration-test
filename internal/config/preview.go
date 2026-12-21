package config

import (
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/drivers/dingofs"
	"dingofs-test/internal/environment"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
)

type PreviewValue struct{ Value, Source string }
type PreviewOptions struct{ Component, Host, Profile, Pool, Node string }
type Preview map[string]PreviewValue

func (p Preview) layer(flags map[string]string, source string) {
	for k, v := range configfile.Redact(flags) {
		p[k] = PreviewValue{v, source}
	}
}
func (p Preview) overrides(o configfile.Overrides, source string) {
	flags := map[string]string{}
	for k, v := range o {
		if v.FromEnv != "" {
			p[k] = PreviewValue{"[REDACTED]", source + " (from_env)"}
		} else {
			flags[k] = v.Literal
		}
	}
	p.layer(flags, source)
}

func previewProfile(path, name string, f *environmentFileDocument) (environment.ProfileSpec, error) {
	var zero environment.ProfileSpec
	root, err := profileRoot(path)
	if err != nil {
		return zero, err
	}
	files, err := filepath.Glob(filepath.Join(root, "clients", "*.yaml"))
	if err != nil {
		return zero, err
	}
	for i, file := range files {
		files[i], err = filepath.Rel(filepath.Dir(path), file)
		if err != nil {
			return zero, err
		}
	}
	profiles, _, err := loadProfiles(path, files)
	if err != nil {
		return zero, err
	}
	p, ok := profiles[name]
	if !ok || p.EnableCache == nil || p.EnableStage == nil || p.VFSDataWriteback == nil {
		return zero, fmt.Errorf("unknown or incomplete profile %q", name)
	}
	group, err := resolveProfileCacheGroup(name, p, document{}, false)
	if err != nil {
		return zero, err
	}
	if p.CacheGroupRef != nil {
		ref := *p.CacheGroupRef
		group = f.CacheGroupBindings[ref]
		if group == "" {
			if ref != "subject" || len(f.CachePools) == 0 {
				return zero, fmt.Errorf("profile %q needs cache binding %q", name, ref)
			}
			group = "<session-group>"
		}
	}
	return p.spec(group), nil
}

// PreviewConfig is offline. It never reads a remote path or resolves secrets.
func PreviewConfig(path string, opt PreviewOptions) (Preview, error) {
	f, err := checkedInventory(path)
	if err != nil {
		return nil, err
	}
	e := f.Environment
	p := Preview{}
	var base, work, binary string
	var paths configfile.Paths
	var common, local configfile.Overrides
	kind := opt.Component
	runtime := map[string]string{"daemonize": "false"}
	suffix := "<session>/<role>"
	leaf := "data"
	switch kind {
	case "client":
		c := e.Clients
		if c == nil || len(c.ManagedHosts) == 0 || opt.Node != "" || opt.Pool != "" {
			return nil, fmt.Errorf("managed client required, --pool/--node only select remote-cache")
		}
		if opt.Host == "" {
			opt.Host = c.ManagedHosts[0]
		}
		if !slices.Contains(c.ManagedHosts, opt.Host) {
			return nil, fmt.Errorf("unknown managed client host %q", opt.Host)
		}
		h := e.Hosts[opt.Host]
		base, work, binary = c.Settings.BaseConfig, c.Settings.WorkRoot, c.Settings.Binary
		if h.BaseConfig != "" {
			base = h.BaseConfig
		}
		if h.WorkRoot != "" {
			work = h.WorkRoot
		}
		if h.ClientBinary != "" {
			binary = h.ClientBinary
		}
		paths, common, local = h.Paths, c.Settings.Overrides, h.Overrides
		suffix = "<session>-<role>"
		if c.Settings.Runtime != nil {
			runtime["vfs_dummy_server_port"] = fmt.Sprintf("<dynamic %v>", c.Settings.Runtime.Ports.Range)
			suffix = "runs/<timestamp>-<run>/sessions/<scenario>-<session>/<role>/start-01"
		}
		leaf = "cache"
		p["paths.mount"] = PreviewValue{filepath.Join(paths.Root(work, "mount"), suffix, "mount"), "runtime"}
	case "remote-cache":
		kind = "cache"
		if opt.Profile != "" {
			return nil, fmt.Errorf("--profile applies to clients only")
		}
		found := false
		for _, pool := range slices.Sorted(maps.Keys(f.CachePools)) {
			if opt.Pool != "" && opt.Pool != pool && opt.Pool != purposeOf(pool) {
				continue
			}
			for _, id := range f.CachePools[pool].Nodes {
				n := f.CacheNodes[id]
				if opt.Host != "" && n.HostName != opt.Host || opt.Node != "" && id != opt.Node {
					continue
				}
				p["pool"] = PreviewValue{pool, "inventory"}
				p["node"] = PreviewValue{id, "inventory"}
				base, work, binary, paths, common, opt.Host = n.BaseConfig, n.WorkRoot, n.Binary, n.Paths, n.Overrides, n.HostName
				runtime["listen_ip"], runtime["listen_port"] = inventoryCacheIP(n), fmt.Sprint(inventoryCachePort(n))
				runtime["id"], runtime["group_name"] = "<member-id>", "<session-group>"
				found = true
				break
			}
			if found {
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("no matching isolated remote-cache node")
		}
	default:
		return nil, fmt.Errorf("--component must be client or remote-cache")
	}
	if base != "" {
		if !configfile.Builtin(base) {
			return nil, fmt.Errorf("offline preview cannot read a host-local base_config")
		}
		data, err := configfile.BuiltinBase(kind, base)
		if err != nil {
			return nil, err
		}
		flags, err := configfile.Parse(data)
		if err != nil {
			return nil, err
		}
		p.layer(flags, base)
	}
	p.overrides(common, "conf")
	p.overrides(local, "overrides."+opt.Host+".conf")
	if opt.Profile != "" {
		profile, err := previewProfile(path, opt.Profile, f)
		if err != nil {
			return nil, err
		}
		p.layer(dingofs.ProfileFlags(profile), "profile."+opt.Profile)
	}
	runtime["cache_dir"] = filepath.Join(paths.Root(work, "cache"), suffix, leaf)
	runtime["log_dir"] = filepath.Join(paths.Root(work, "log"), suffix, "log")
	p.layer(runtime, "runtime")
	for k, v := range map[string]string{"host": opt.Host, "binary": binary, "paths.work_root": work, "base_config": base} {
		p[k] = PreviewValue{v, "inventory"}
	}
	return p, nil
}
