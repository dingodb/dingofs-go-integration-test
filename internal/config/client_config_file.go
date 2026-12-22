package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
	"go.yaml.in/yaml/v3"
)

const topologyFile = "environment_profiles_file"
const topologyFiles = "environment_profiles_files"

func topologyRefs(root *yaml.Node) ([]string, error) {
	one, many := mappingValue(root, topologyFile), mappingValue(root, topologyFiles)
	if one == nil && many == nil {
		return nil, nil
	}
	if one != nil && many != nil {
		return nil, fmt.Errorf("choose %s or %s, not both", topologyFile, topologyFiles)
	}
	nodes := []*yaml.Node{one}
	if many != nil {
		if many.Kind != yaml.SequenceNode || len(many.Content) == 0 {
			return nil, fmt.Errorf("%s requires a nonempty list of paths", topologyFiles)
		}
		nodes = many.Content
	}
	refs := make([]string, 0, len(nodes))
	for _, node := range nodes {
		if node.ShortTag() != "!!str" || strings.TrimSpace(node.Value) == "" {
			return nil, fmt.Errorf("environment_profiles_file requires a path")
		}
		refs = append(refs, node.Value)
	}
	return refs, nil
}

type topologyLibrary struct {
	Version        int       `yaml:"version"`
	DefaultProfile yaml.Node `yaml:"default_profile"`
	LegacyBaseline yaml.Node `yaml:"baseline"`
	Configs        yaml.Node `yaml:"environment_profiles"`
	Aliases        yaml.Node `yaml:"aliases"`
}

func readTopology(path, ref string) (topologyLibrary, environment.ProfileSource, error) {
	var lib topologyLibrary
	var src environment.ProfileSource
	file, err := os.Open(path)
	if err != nil {
		return lib, src, err
	}
	defer file.Close()
	raw, err := decodeDocument(file, &lib)
	if err != nil {
		return lib, src, fmt.Errorf("environment_profiles_file %s: %w", ref, err)
	}
	if lib.Version != 1 || lib.Configs.Kind != yaml.MappingNode || len(lib.Configs.Content) == 0 {
		return lib, src, fmt.Errorf("invalid client configuration matrix %s", ref)
	}
	// Historical report keys retain their original session names. Resolve them
	// only against real definitions in this file; no chains or implicit imports.
	if lib.Aliases.Kind != 0 {
		if lib.Aliases.Kind != yaml.MappingNode {
			return lib, src, fmt.Errorf("%s: aliases must be a mapping", ref)
		}
		defs := lib.Configs
		for i := 0; i < len(lib.Aliases.Content); i += 2 {
			key, target := lib.Aliases.Content[i], lib.Aliases.Content[i+1]
			spec := mappingValue(&defs, target.Value)
			if target.ShortTag() != "!!str" || spec == nil {
				return lib, src, fmt.Errorf("%s: invalid alias %q -> %q", ref, key.Value, target.Value)
			}
			lib.Configs.Content = append(lib.Configs.Content, key, spec)
		}
	}
	return lib, report.NewSource(ref, raw), nil
}

func loadTopologies(refs []string, source string) (*yaml.Node, *yaml.Node, []environment.ProfileSource, error) {
	abs, err := filepath.Abs(source)
	if err != nil {
		return nil, nil, nil, err
	}
	dir, err := profileRoot(abs)
	if err != nil {
		return nil, nil, nil, err
	}
	merged := &yaml.Node{Kind: yaml.MappingNode}
	owners := map[string]string{}
	seen := map[string]bool{}
	var sources []environment.ProfileSource
	var fallback *yaml.Node
	for _, ref := range refs {
		path, err := resolveProfilePath(abs, dir, ref)
		if err != nil {
			return nil, nil, nil, err
		}
		if seen[path] {
			return nil, nil, nil, fmt.Errorf("duplicate topology file %q", ref)
		}
		seen[path] = true
		lib, src, err := readTopology(path, ref)
		if err != nil {
			return nil, nil, nil, err
		}
		sources = append(sources, src)
		for i := 0; i < len(lib.Configs.Content); i += 2 {
			name := lib.Configs.Content[i].Value
			if prior, ok := owners[name]; ok {
				return nil, nil, nil, fmt.Errorf("duplicate environment profile %q in %s and %s", name, prior, ref)
			}
			owners[name] = ref
		}
		merged.Content = append(merged.Content, lib.Configs.Content...)
		if lib.LegacyBaseline.Kind != 0 {
			if lib.DefaultProfile.Kind != 0 {
				return nil, nil, nil, fmt.Errorf("default_profile and baseline cannot both be set")
			}
			lib.DefaultProfile = lib.LegacyBaseline
		}
		if lib.DefaultProfile.Kind != 0 {
			if fallback != nil {
				return nil, nil, nil, fmt.Errorf("multiple default_profile declarations in topology files")
			}
			if lib.DefaultProfile.ShortTag() != "!!str" || mappingValue(&lib.Configs, lib.DefaultProfile.Value) == nil {
				return nil, nil, nil, fmt.Errorf("%s: default_profile must name a declared environment profile", ref)
			}
			fallback = &lib.DefaultProfile
		}
	}
	return merged, fallback, sources, nil
}

// Expand before suite selection so file order also defines profiles: all order.
func expandClientConfigFile(root *yaml.Node, source string) ([]environment.ProfileSource, error) {
	refs, err := topologyRefs(root)
	if err != nil || len(refs) == 0 {
		return nil, err
	}
	version := mappingValue(root, "version")
	if version == nil || version.Value != "4" || source == "" {
		return nil, fmt.Errorf("environment_profiles_file requires a version 4 suite file")
	}
	for _, key := range []string{"environment_profiles", "default_profile", "baseline"} {
		if mappingValue(root, key) != nil {
			return nil, fmt.Errorf("declare environment_profiles and default_profile in environment_profiles_file only")
		}
	}
	merged, fallback, sources, err := loadTopologies(refs, source)
	if err != nil {
		return nil, err
	}
	for i := 0; i < len(root.Content); i += 2 {
		if k := root.Content[i].Value; k == topologyFile || k == topologyFiles {
			root.Content[i], root.Content[i+1] = stringNode("environment_profiles"), merged
			break
		}
	}
	if fallback != nil {
		root.Content = append(root.Content, stringNode("default_profile"), fallback)
	}
	return sources, nil
}
