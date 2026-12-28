package config

import (
	"fmt"
	"path/filepath"

	"dingofs-test/internal/environment"
	"go.yaml.in/yaml/v3"
)

// Import only ordered IDs. Placement, permissions and client settings stay
// with the consuming suite. Expand before matrix validation and batch export.
func expandCaseFiles(suite *yaml.Node, source string) ([]environment.ProfileSource, error) {
	rows := mappingValue(suite, "matrix")
	if rows == nil || rows.Kind != yaml.SequenceNode {
		return nil, nil
	}
	var sources []environment.ProfileSource
	for _, row := range rows.Content {
		ref := mappingValue(row, "cases_file")
		if ref == nil {
			continue
		}
		if source == "" || ref.ShortTag() != "!!str" {
			return nil, fmt.Errorf("cases_file requires a suite file and a relative path")
		}
		for _, key := range []string{"cases", "categories", "tags"} {
			if mappingValue(row, key) != nil {
				return nil, fmt.Errorf("cases_file cannot be combined with %s", key)
			}
		}
		list, src, err := readCaseFile(source, ref.Value)
		if err != nil {
			return nil, err
		}
		sources = append(sources, src)
		for i := 0; i < len(row.Content); i += 2 {
			if row.Content[i].Value == "cases_file" {
				row.Content[i], row.Content[i+1] = stringNode("cases"), list
				break
			}
		}
	}
	return sources, nil
}

func readCaseFile(source, ref string) (*yaml.Node, environment.ProfileSource, error) {
	var src environment.ProfileSource
	abs, err := filepath.Abs(source)
	if err != nil {
		return nil, src, err
	}
	root, err := profileRoot(abs)
	if err != nil {
		return nil, src, err
	}
	path, err := resolveProfilePath(abs, root, ref)
	if err != nil {
		return nil, src, err
	}
	var list struct {
		Version int       `yaml:"version"`
		Cases   yaml.Node `yaml:"cases"`
	}
	src, err = readMatrixFile(path, &list)
	if err != nil {
		return nil, src, fmt.Errorf("cases_file %s: %w", ref, err)
	}
	if list.Version != 1 || list.Cases.Kind != yaml.SequenceNode || len(list.Cases.Content) == 0 {
		return nil, src, fmt.Errorf("cases_file %s requires version 1 and a nonempty cases list", ref)
	}
	src.Path = ref
	return &list.Cases, src, nil
}
