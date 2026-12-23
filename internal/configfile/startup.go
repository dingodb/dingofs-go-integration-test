package configfile

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

// Startup is resolved per instance. The zero value preserves legacy binary launches.
type Startup struct {
	Launcher  string `yaml:"launcher,omitempty" json:"launcher,omitempty"`
	CLI       string `yaml:"dingo_binary,omitempty" json:"dingo_binary,omitempty"`
	Mode      string `yaml:"mode,omitempty" json:"mode,omitempty"`
	Daemonize bool   `yaml:"daemonize,omitempty" json:"daemonize,omitempty"`
}

type StartupSelection struct {
	Members map[string]Startup `yaml:"members,omitempty" json:"members,omitempty"`
	Client  Startup            `yaml:"client,omitempty" json:"client,omitzero"`
	Cache   Startup            `yaml:"remote_cache,omitempty" json:"remote_cache,omitzero"`
}

func (s Startup) Resolve(o Startup) (Startup, error) {
	if o.CLI != "" {
		return s, fmt.Errorf("startup executable must come from inventory")
	}
	if o.Launcher != "" {
		s.Launcher = o.Launcher
	}
	if o.Mode != "" {
		s.Mode = o.Mode
	}
	if s.Daemonize || o.Daemonize {
		return s, fmt.Errorf("daemonize requires isolated lifecycle test")
	}
	if s.Launcher != "" && s.Launcher != "binary" && s.Launcher != "dingo" {
		return s, fmt.Errorf("invalid launcher %q", s.Launcher)
	}
	if s.Launcher == "dingo" && (!filepath.IsAbs(s.CLI) || filepath.Clean(s.CLI) != s.CLI || strings.ContainsAny(s.CLI, "\x00\r\n")) {
		return s, fmt.Errorf("dingo launcher requires absolute dingo_binary")
	}
	switch s.Mode {
	case "", "conf", "args", "mixed":
	default:
		return s, fmt.Errorf("invalid managed startup mode %q", s.Mode)
	}
	return s, nil
}

// Preserve historical v1 IDs for the standard conf path. Explicit binary
// controls and non-default modes have independent coverage.
func (s Startup) ScenarioKey() string {
	if s.Mode == "" {
		s.Mode = "conf"
	}
	if s.Launcher == "" {
		if s.Mode == "conf" {
			return ""
		}
		s.Launcher = "binary"
	}
	if s.Launcher == "dingo" && s.Mode == "conf" {
		return ""
	}
	return s.Launcher + "/" + s.Mode
}

func (s Startup) Binary(component string) string {
	if s.Launcher == "dingo" {
		return s.CLI
	}
	return component
}

// Command separates the input snapshot from argv. Never pass unreviewed
// config values via /proc. Mixed deliberately overrides a harmless log level.
func (s Startup) Command(client bool, path string, flags map[string]string, tail []string) ([]string, error) {
	if _, e := s.Resolve(Startup{}); e != nil {
		return nil, e
	}
	options := []string{"--conf", path, "--daemonize=false"}
	if s.Mode == "args" {
		options = nil
		for _, key := range slices.Sorted(maps.Keys(flags)) {
			v := flags[key]
			switch key {
			case "cache_size_mb", "free_space_ratio", "cache_expire_s", "buffer_pool_mb", "mds_addrs", "io_bandwidth_write_mb", "shards", "upload_stage_max_inflights":
			default:
				if !publicKeys[key] {
					return nil, fmt.Errorf("flag %q is not approved for argv", key)
				}
			}
			if strings.ContainsAny(v, "\r\n\x00") {
				return nil, fmt.Errorf("invalid argument %q", key)
			}
			options = append(options, "--"+key+"="+v)
		}
		if flags["daemonize"] != "false" {
			return nil, fmt.Errorf("managed argv requires foreground mode")
		}
	} else if s.Mode == "mixed" {
		options = append(options, "--log_v=2")
	}
	if s.Launcher != "dingo" {
		return append(options, tail...), nil
	}
	if client {
		return append(append([]string{"fs", "mount"}, tail...), options...), nil
	}
	return append([]string{"cache", "start"}, options...), nil
}
