package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

// InventoryScope is the set of suite/profile selections and controller
// allowlists needed to size or check an inventory before connecting to hosts.
type InventoryScope struct {
	Version int
	Suites  []InventorySuite
	Routes  []InventoryRoute
}

type InventorySuite struct{ Config, Suite, Profile, Controller string }
type InventoryRoute struct {
	Worker     string
	Controller string
	Resources  WorkerResources
}

// ReadSerialInventoryScope reads only the selections. Do not use connection
// information from the old v2 environment to generate a new one.
func ReadSerialInventoryScope(path string) (InventoryScope, error) {
	var scope InventoryScope
	data, err := os.ReadFile(path)
	if err != nil {
		return scope, err
	}
	var header struct {
		Version int `yaml:"version"`
	}
	if err = yaml.Unmarshal(data, &header); err != nil {
		return scope, err
	}
	scope.Version = header.Version
	dir := filepath.Dir(path)
	add := func(config, suite string) error {
		if config == "" || suite == "" {
			return fmt.Errorf("selection requires config and suite")
		}
		if !filepath.IsAbs(config) {
			config = filepath.Join(dir, config)
		}
		scope.Suites = append(scope.Suites, InventorySuite{Config: config, Suite: suite})
		return nil
	}
	switch scope.Version {
	case 1:
		var m runFileDocument
		if _, err = decodeDocument(bytes.NewReader(data), &m); err != nil {
			return scope, err
		}
		for _, s := range m.Selections {
			profiles := s.Profiles
			if profiles == nil {
				profiles = []string{""}
			}
			for _, profile := range profiles {
				if err = add(s.Config, s.Suite); err != nil {
					return scope, err
				}
				scope.Suites[len(scope.Suites)-1].Profile = profile
			}
		}
	case 2:
		var m runSequenceDocument
		if _, err = decodeDocument(bytes.NewReader(data), &m); err != nil {
			return scope, err
		}
		for _, s := range m.Selections {
			if (s.Environment == "") == (m.Environment == "" && m.DefaultEnvironment == "") || (m.Environment != "" && m.DefaultEnvironment != "") {
				return scope, fmt.Errorf("each v2 selection requires exactly one environment")
			}
			if err = add(s.Config, s.Suite); err != nil {
				return scope, err
			}
		}
	default:
		return scope, fmt.Errorf("run file requires version 1, 2 or 3")
	}
	if len(scope.Suites) == 0 {
		return scope, fmt.Errorf("run file requires selections")
	}
	return scope, nil
}
