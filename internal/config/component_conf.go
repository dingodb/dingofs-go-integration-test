package config

import (
	"dingofs-test/internal/configfile"
	"fmt"
	"slices"
)

type nodeOverride struct {
	Paths configfile.Paths     `yaml:"paths"`
	Conf  configfile.Overrides `yaml:"conf"`
}

func normalizeComponent(kind string, paths *configfile.Paths, work *string, conf configfile.Overrides, legacy *configfile.Overrides) error {
	if paths.WorkRoot != "" {
		if *work != "" {
			return fmt.Errorf("paths.work_root conflicts with work_root")
		}
		*work, paths.WorkRoot = paths.WorkRoot, ""
	}
	if conf != nil {
		if *legacy != nil {
			return fmt.Errorf("conf conflicts with base_config_overrides")
		}
		if err := conf.ValidateOwned(kind); err != nil {
			return err
		}
		if kind == "cache" {
			for _, k := range []string{"listen_ip", "listen_port"} {
				if _, ok := conf[k]; ok {
					return fmt.Errorf("conf.%s is controlled by topology", k)
				}
			}
		}
		*legacy = conf
	}
	return paths.Validate(*work, kind == "cache")
}

func (m *managedInventory) normalizeHosts(hosts map[string]hostDocument) error {
	if err := normalizeComponent("client", &m.Paths, &m.WorkRoot, m.Conf, &m.Overrides); err != nil {
		return err
	}
	for h := range m.NodeOverrides {
		if !slices.Contains(m.Hosts, h) {
			return fmt.Errorf("overrides.%s is not a managed client host", h)
		}
	}
	for _, name := range m.Hosts {
		h, ok := hosts[name]
		if !ok {
			continue
		}
		o := m.NodeOverrides[name]
		if err := o.Conf.ValidateOwned("client"); err != nil {
			return fmt.Errorf("overrides.%s: %w", name, err)
		}
		h.Overrides = configfile.MergeOverrides(h.Overrides, o.Conf)
		h.Paths = m.Paths.Overlay(o.Paths)
		if h.Paths.WorkRoot != "" {
			h.WorkRoot, h.Paths.WorkRoot = h.Paths.WorkRoot, ""
		}
		workerRoot := h.WorkRoot
		if workerRoot == "" {
			workerRoot = m.WorkRoot
		}
		if err := h.Paths.Validate(workerRoot, false); err != nil {
			return fmt.Errorf("overrides.%s: %w", name, err)
		}
		hosts[name] = h
	}
	return nil
}
