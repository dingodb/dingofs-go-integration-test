package config

import (
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/executor"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

type configFileDocument struct {
	ConfigFile        string `yaml:"config_file"`
	Host              string `yaml:"host"`
	RemoteHelper      string `yaml:"remote_helper"`
	SSHPort           *int   `yaml:"ssh_port"`
	SSHConnectTimeout string `yaml:"ssh_connect_timeout"`
	SSHPasswordFile   string `yaml:"ssh_password_file"`
	SSHPassword       string `yaml:"ssh_password"`
}

func cleanConfigPath(path string) bool {
	return filepath.IsAbs(path) && filepath.Clean(path) == path && path != "/" && !strings.ContainsAny(path, "\r\n\x00")
}
func validBase(component, path string) bool {
	if configfile.Builtin(path) {
		_, err := configfile.BuiltinBase(component, path)
		return err == nil
	}
	return cleanConfigPath(path)
}
func validateClientConfigPaths(env *environmentDocument, c clientDocument) error {
	for _, path := range []string{env.ClientBaseConfig, c.BaseConfig} {
		if path != "" && !validBase("client", path) {
			return fmt.Errorf("base_config requires templates/client.conf or a clean absolute node-local path")
		}
	}
	if c.ConfigFile != "" && !cleanConfigPath(c.ConfigFile) {
		return fmt.Errorf("config_file requires a clean absolute path")
	}
	if env.Mode == "attached" && (env.ClientBaseConfig != "" || c.BaseConfig != "" || len(c.Overrides) > 0) {
		return fmt.Errorf("Attached cannot apply base_config or base_config_overrides")
	}
	if env.Mode == "managed" && c.ConfigFile != "" {
		return fmt.Errorf("Managed uses base_config, not borrowed config_file")
	}
	return nil
}
func validateMemberConfigs(docs map[string]configFileDocument, expected map[string]bool) (map[string]cachegroup.MemberConfig, error) {
	if len(docs) == 0 {
		return nil, nil
	}
	out := map[string]cachegroup.MemberConfig{}
	for member, s := range docs {
		if !expected[member] || !cleanConfigPath(s.ConfigFile) {
			return nil, fmt.Errorf("member_configs requires a declared expected endpoint and clean absolute config_file: %s", member)
		}
		endpoint := executor.RemoteEndpoint{Host: s.Host, Helper: s.RemoteHelper, Port: 22, ConnectTimeout: 8 * time.Second, PasswordFile: s.SSHPasswordFile, Password: s.SSHPassword}
		if s.SSHPort != nil {
			endpoint.Port = *s.SSHPort
		}
		if s.SSHConnectTimeout != "" {
			var e error
			endpoint.ConnectTimeout, e = time.ParseDuration(s.SSHConnectTimeout)
			if e != nil {
				return nil, fmt.Errorf("invalid member config SSH timeout")
			}
		}
		if s.Host != "" {
			if e := executor.ValidateSSHCommand(endpoint, "--internal-config-file"); e != nil {
				return nil, e
			}
		} else if s.RemoteHelper != "" || s.SSHPort != nil || s.SSHConnectTimeout != "" || s.SSHPasswordFile != "" || s.SSHPassword != "" {
			return nil, fmt.Errorf("member config SSH settings require host")
		}
		out[member] = cachegroup.MemberConfig{ConfigFile: s.ConfigFile, Endpoint: endpoint}
	}
	return out, nil
}
func resolveMemberConfigHosts(env *environmentFileDocument) error {
	if len(env.Hosts) == 0 {
		return nil
	}
	for name, g := range env.CacheGroups {
		for endpoint, c := range g.MemberConfigs {
			if c.Host == "" {
				continue
			}
			h, ok := env.Hosts[c.Host]
			if !ok {
				return fmt.Errorf("cache group %s member %s references unknown host %s", name, endpoint, c.Host)
			}
			c.Host = h.Address
			if c.RemoteHelper == "" {
				c.RemoteHelper = h.RemoteHelper
			}
			if c.SSHPort == nil {
				c.SSHPort = h.SSHPort
			}
			if c.SSHConnectTimeout == "" {
				c.SSHConnectTimeout = h.SSHConnectTimeout
			}
			if c.SSHPasswordFile == "" && c.SSHPassword == "" {
				c.SSHPasswordFile = h.SSHPasswordFile
				c.SSHPassword = h.SSHPassword
			}
			g.MemberConfigs[endpoint] = c
		}
		env.CacheGroups[name] = g
	}
	return nil
}
