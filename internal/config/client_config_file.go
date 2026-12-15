package config

import (
	"dingofs-test/internal/report"
	"fmt"
	"os"
	"path/filepath"

	"dingofs-test/internal/environment"
	"go.yaml.in/yaml/v3"
)

// Load a named environment matrix in the same trusted profiles directory as
// the client presets. Expand it before any suite selects its environment profiles.
func expandClientConfigFile(root *yaml.Node, source string) (environment.ProfileSource, error) {
	var origin environment.ProfileSource
	ref := mappingValue(root, "environment_profiles_file")
	if ref == nil {
		return origin, nil
	}
	version := mappingValue(root, "version")
	if version == nil || version.Value != "4" || ref.ShortTag() != "!!str" || source == "" {
		return origin, fmt.Errorf("environment_profiles_file requires a version 4 suite file")
	}
	if mappingValue(root, "environment_profiles") != nil || mappingValue(root, "default_profile") != nil || mappingValue(root, "baseline") != nil {
		return origin, fmt.Errorf("declare environment_profiles and default_profile in environment_profiles_file only")
	}
	abs, err := filepath.Abs(source)
	if err != nil {
		return origin, err
	}
	dir, err := profileRoot(abs)
	if err != nil {
		return origin, err
	}
	path, err := resolveProfilePath(abs, dir, ref.Value)
	if err != nil {
		return origin, err
	}
	file, err := os.Open(path)
	if err != nil {
		return origin, err
	}
	defer file.Close()
	var matrix struct {
		Version        int       `yaml:"version"`
		DefaultProfile yaml.Node `yaml:"default_profile"`
		LegacyBaseline yaml.Node `yaml:"baseline"`
		Configs        yaml.Node `yaml:"environment_profiles"`
	}
	raw, err := decodeDocument(file, &matrix)
	if err != nil {
		return origin, fmt.Errorf("environment_profiles_file %s: %w", ref.Value, err)
	}
	if matrix.Version != 1 || matrix.Configs.Kind != yaml.MappingNode {
		return origin, fmt.Errorf("invalid client configuration matrix %s", ref.Value)
	}
	origin = report.NewSource(ref.Value, raw)
	for i := 0; i < len(root.Content); i += 2 {
		if root.Content[i].Value == "environment_profiles_file" {
			root.Content[i] = stringNode("environment_profiles")
			root.Content[i+1] = &matrix.Configs
			break
		}
	}
	// Preserve the YAML type and validate both forms with the inline rules.
	if matrix.DefaultProfile.Kind != 0 {
		root.Content = append(root.Content, stringNode("default_profile"), &matrix.DefaultProfile)
	}
	if matrix.LegacyBaseline.Kind != 0 {
		root.Content = append(root.Content, stringNode("baseline"), &matrix.LegacyBaseline)
	}
	return origin, nil
}
