package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"dingofs-test/internal/drivers/posix"
	"go.yaml.in/yaml/v3"
)

// lowerSingleSuite keeps file defaults, profile imports and run settings at
// file scope. Reuse the original nodes so matrix errors retain line numbers.
func lowerSingleSuite(root *yaml.Node) (string, error) {
	name := mappingValue(root, "name")
	if name == nil {
		for _, key := range []string{"description", "cases", "matrix"} {
			if mappingValue(root, key) != nil {
				return "", fmt.Errorf("top-level %s requires a single suite with name, without suites", key)
			}
		}
		return "", nil
	}
	if mappingValue(root, "suites") != nil {
		return "", fmt.Errorf("choose a single suite (name) or a suites mapping, not both")
	}
	if name.ShortTag() != "!!str" || !posix.SafeName(name.Value) || strings.TrimSpace(name.Value) != name.Value {
		return "", fmt.Errorf("name must be a nonempty, safe suite name")
	}
	var description string
	if desc := mappingValue(root, "description"); desc != nil {
		if desc.ShortTag() != "!!str" || strings.TrimSpace(desc.Value) == "" {
			return "", fmt.Errorf("suite %q: description must be a nonempty string", name.Value)
		}
		description = strings.TrimSpace(desc.Value)
	}
	if mappingValue(root, "matrix") == nil {
		return "", fmt.Errorf("suite %q: single-suite files require matrix", name.Value)
	}
	suite := &yaml.Node{Kind: yaml.MappingNode}
	var fields []*yaml.Node
	for i := 0; i < len(root.Content); i += 2 {
		pair := root.Content[i : i+2]
		switch pair[0].Value {
		case "name", "description":
		case "subset", "cases", "matrix", "profile_scope", "profile_order":
			suite.Content = append(suite.Content, pair...)
		default:
			fields = append(fields, pair...)
		}
	}
	root.Content = append(fields, stringNode("suites"), &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{name, suite}})
	return description, nil
}

// Only infer an unambiguous v4 selection. A multi-suite file must never
// silently run its first entry.
func SoleSuite(path string) (string, error) {
	listing, err := ListFile(path)
	if err != nil {
		return "", err
	}
	names := slices.Sorted(maps.Keys(listing.Suites))
	if listing.ConfigVersion != 4 || len(names) != 1 {
		return "", fmt.Errorf("%s: specify --suite NAME (available: %s)", path, strings.Join(names, ", "))
	}
	return names[0], nil
}
