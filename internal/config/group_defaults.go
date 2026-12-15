package config

import (
	"fmt"
	"go.yaml.in/yaml/v3"
)

// expandGroupResourceDefaults only fills omitted whole resources blocks.
// Parsing and strict field validation have already completed. Decode each copy
// independently so later binding cannot modify another group's resources.
func expandGroupResourceDefaults(raw []byte, doc *document, source ...string) error {
	var tree yaml.Node
	if err := yaml.Unmarshal(raw, &tree); err != nil {
		return err
	}
	root := tree.Content[0]
	defaults := mappingValue(root, "group_defaults")
	if defaults == nil {
		return nil
	}
	resource := mappingValue(defaults, "resources")
	if defaults.Kind != yaml.MappingNode || resource == nil || resource.Kind != yaml.MappingNode {
		return fmt.Errorf("group_defaults requires a resources mapping")
	}
	if _, err := ExpandSuiteRuns(root, source...); err != nil {
		return err
	}
	groups := mappingValue(root, "groups")
	for name, g := range doc.Groups {
		node := mappingValue(groups, name)
		explicit := mappingValue(node, "resources")
		if explicit != nil {
			if explicit.Kind != yaml.MappingNode {
				return fmt.Errorf("group %s resources must be a mapping; use {} to disable defaults", name)
			}
			continue
		}
		if err := resource.Decode(&g.Resources); err != nil {
			return err
		}
		doc.Groups[name] = g
	}
	return nil
}

func mappingValue(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}
