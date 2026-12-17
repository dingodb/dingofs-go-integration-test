package configfile

import (
	"fmt"
	"go.yaml.in/yaml/v3"
	"maps"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Override struct{ Literal, FromEnv string }
type Overrides map[string]Override

var environmentName = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]*$")

func validOverrideValue(value string) bool {
	return len(value) <= MaxSize && utf8.ValidString(value) && strings.IndexFunc(value, func(r rune) bool { return unicode.IsControl(r) && r != '\t' }) < 0
}

func (o *Overrides) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("base_config_overrides requires a mapping")
	}
	values := Overrides{}
	for i := 0; i < len(n.Content); i += 2 {
		key, v := n.Content[i].Value, n.Content[i+1]
		if !keyPattern.MatchString(key) || forbidden[strings.ToLower(key)] {
			return fmt.Errorf("invalid override key %q", key)
		}
		value := Override{}
		switch v.Kind {
		case yaml.ScalarNode:
			switch v.ShortTag() {
			case "!!str", "!!int", "!!float", "!!bool":
			default:
				return fmt.Errorf("invalid scalar for override %s", key)
			}
			value.Literal = v.Value
			if v.ShortTag() == "!!bool" {
				value.Literal = strings.ToLower(v.Value)
			}
			if !validOverrideValue(value.Literal) {
				return fmt.Errorf("invalid override value for %s", key)
			}
		case yaml.MappingNode:
			if len(v.Content) != 2 || v.Content[0].Value != "from_env" || v.Content[1].ShortTag() != "!!str" || !environmentName.MatchString(v.Content[1].Value) {
				return fmt.Errorf("override %s requires {from_env: NAME}", key)
			}
			value.FromEnv = v.Content[1].Value
		default:
			return fmt.Errorf("invalid override %s", key)
		}
		values[key] = value
	}
	*o = values
	return nil
}

func MergeOverrides(layers ...Overrides) Overrides {
	var out Overrides
	for _, layer := range layers {
		if len(layer) > 0 {
			if out == nil {
				out = Overrides{}
			}
			maps.Copy(out, layer)
		}
	}
	return out
}
func (o Overrides) Resolve(owner string) (map[string]string, error) {
	if len(o) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(o))
	for k, v := range o {
		value := v.Literal
		if v.FromEnv != "" {
			var ok bool
			value, ok = os.LookupEnv(v.FromEnv)
			if !ok || !validOverrideValue(value) {
				return nil, fmt.Errorf("%s override %s: missing or invalid environment variable %s", owner, k, v.FromEnv)
			}
		}
		out[k] = value
	}
	return out, nil
}
func (o Overrides) ValidateOwned(component string) error {
	for k := range o {
		switch k {
		case "cache_dir", "log_dir", "daemonize", "mds_addrs", "mds.addr", "mdsv2_rpc_addr", "remote_cache.mds_rpc_addrs", "meta_url", "fsname", "fs_name", "filesystem", "mountpoint", "mount_point", "fuse_subdir":
			return fmt.Errorf("%s override %s is controlled by environment topology or work_root", component, k)
		case "id", "group_name":
			if component == "cache" {
				return fmt.Errorf("cache override %s is controlled by the cache session", k)
			}
		case "vfs_dummy_server_port":
			if component == "client" {
				return fmt.Errorf("use dummy_server_port or runtime.ports instead of override %s", k)
			}
		}
	}
	return nil
}

// AddLiteral accepts a single CLI assignment without YAML type coercion.
func (o *Overrides) AddLiteral(component, assignment string) error {
	key, value, ok := strings.Cut(assignment, "=")
	if !ok || !keyPattern.MatchString(key) || forbidden[strings.ToLower(key)] || !validOverrideValue(value) {
		return fmt.Errorf("expected a valid %s flag KEY=VALUE", component)
	}
	if _, exists := (*o)[key]; exists {
		return fmt.Errorf("duplicate %s flag %s", component, key)
	}
	if component == "cache" && (key == "listen_ip" || key == "listen_port") {
		return fmt.Errorf("cache flag %s is controlled by the inventory", key)
	}
	if *o == nil {
		*o = Overrides{}
	}
	(*o)[key] = Override{Literal: value}
	return o.ValidateOwned(component)
}
