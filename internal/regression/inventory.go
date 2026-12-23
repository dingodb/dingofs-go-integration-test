package regression

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"dingofs-test/internal/config"
)

// InventoryForRun uses the same v3 manifest and release source as Build.
// Release planning compiles the full matrix before removing observations.
func InventoryForRun(path string) (config.InventoryScope, error) {
	if !IsManifest(path) {
		return config.ReadSerialInventoryScope(path)
	}
	var scope config.InventoryScope
	scope.Version = 3
	data, err := os.ReadFile(path)
	if err != nil {
		return scope, err
	}
	m, err := decodeManifest(data, false)
	if err != nil {
		return scope, err
	}
	dir := filepath.Dir(path)
	if m.Release != nil {
		if !filepath.IsLocal(m.Release.Source) {
			return scope, fmt.Errorf("release requires a relative regression source")
		}
		source := filepath.Join(dir, m.Release.Source)
		data, err = os.ReadFile(source)
		if err != nil {
			return scope, err
		}
		if m, err = decodeManifest(data, true); err != nil {
			return scope, err
		}
		dir = filepath.Dir(source)
	}
	for _, name := range slices.Sorted(maps.Keys(m.Routes)) {
		r := m.Routes[name]
		if name == "" || name == "main" {
			return scope, fmt.Errorf("invalid route %q", name)
		}
		if r.Environment != "" {
			return scope, fmt.Errorf("route %s uses a separate inventory, use shared inventory routes for template generation", name)
		}
		if r.Worker != "" && (r.Controller != "" || r.UseMain || !workerName.MatchString(r.Worker)) {
			return scope, fmt.Errorf("invalid worker route %q", name)
		}
		if r.UseMain && r.Controller == "" && r.Resources == nil && r.Root == "" {
			continue
		}
		if r.UseMain || r.Root != "" || r.Controller == "" && r.Worker == "" || r.Resources == nil {
			return scope, fmt.Errorf("invalid route %q", name)
		}
		scope.Routes = append(scope.Routes, config.InventoryRoute{Worker: r.Worker, Controller: r.Controller, Resources: *r.Resources})
	}
	for _, entry := range m.Selections {
		r, ok := m.Routes[entry.Route]
		if (!ok && entry.Route != "" && entry.Route != "main") || entry.Config == "" || filepath.IsAbs(entry.Config) || len(entry.Suites) == 0 {
			return scope, fmt.Errorf("invalid selection %q route %q", entry.Config, entry.Route)
		}
		if len(entry.Profiles) == 0 {
			entry.Profiles = []string{""}
		}
		if r.Worker != "" {
			r.Controller = r.Worker
		}
		for _, suite := range entry.Suites {
			for _, profile := range entry.Profiles {
				scope.Suites = append(scope.Suites, config.InventorySuite{Config: filepath.Join(dir, entry.Config), Suite: suite, Profile: profile, Controller: r.Controller})
			}
		}
	}
	return scope, nil
}
