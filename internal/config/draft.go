package config

import (
	"bytes"
	"fmt"
	"path/filepath"
	"reflect"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"go.yaml.in/yaml/v3"
)

// LoadDraft uses the same v4 lowering, environment binding and coverage checks
// as a formal suite. The virtual filename anchors relative profile imports.
func LoadDraft(d *cases.Draft, profile, external string) (environment.Config, error) {
	var zero environment.Config
	if d == nil || profile == "" || external == "" {
		return zero, fmt.Errorf("draft requires a case, profile and environment")
	}
	abs, err := filepath.Abs(external)
	if err != nil {
		return zero, err
	}
	root, err := profileRoot(abs)
	if err != nil {
		return zero, err
	}
	base := filepath.Dir(root)
	source := filepath.Join(base, "draft.yaml")
	files := func(dir string) ([]string, error) {
		paths, err := filepath.Glob(filepath.Join(root, dir, "*.yaml"))
		if err != nil || len(paths) == 0 {
			return nil, fmt.Errorf("missing profile library %s under %s", dir, root)
		}
		for i, p := range paths {
			paths[i] = filepath.Join("profiles", dir, filepath.Base(p))
		}
		return paths, nil
	}
	clients, err := files("clients")
	if err != nil {
		return zero, err
	}
	topologies, err := files("topologies")
	if err != nil {
		return zero, err
	}
	var selected string
	var prior any
	for _, ref := range topologies {
		node := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{stringNode("version"), stringNode("4"), stringNode("environment_profiles_file"), stringNode(ref)}}
		if _, err := expandClientConfigFile(node, source); err != nil {
			return zero, err
		}
		entry := mappingValue(mappingValue(node, "environment_profiles"), profile)
		if entry == nil {
			continue
		}
		var value any
		if err := entry.Decode(&value); err != nil {
			return zero, err
		}
		if selected != "" && !reflect.DeepEqual(prior, value) {
			return zero, fmt.Errorf("ambiguous profile %q in %s and %s", profile, selected, ref)
		}
		selected, prior = ref, value
	}
	if selected == "" {
		return zero, fmt.Errorf("unknown profile %q in %s/topologies", profile, root)
	}
	raw, err := yaml.Marshal(map[string]any{
		"version": 4, "name": "draft", "profile_files": clients, "environment_profiles_file": selected,
		"cases": []string{d.ID()}, "matrix": []any{map[string]any{"profiles": []string{profile}, "cases": "all"}},
	})
	if err != nil {
		return zero, err
	}
	cfg, err := loadScopedReader(bytes.NewReader(raw), source, "", "draft", external, nil, nil, nil, false, d)
	if err != nil {
		return zero, err
	}
	if len(cfg.Groups) != 1 || cfg.Groups[0].Mode != "managed" || len(cfg.Groups[0].Cases) != 1 || cfg.Groups[0].Cases[0] != d.ID() {
		return zero, fmt.Errorf("expected exactly one compatible draft case and managed profile")
	}
	return cfg, nil
}
