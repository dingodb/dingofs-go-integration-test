package config

import (
	"fmt"

	"dingofs-test/internal/drivers/posix"
	"go.yaml.in/yaml/v3"
)

// ExpandSuiteRuns converts inline profile runs to ordinary groups in declaration
// order. Batch exporters use the same expansion before selecting groups.
func ExpandSuiteRuns(root *yaml.Node, source ...string) (bool, error) {
	var path string
	if len(source) > 0 {
		path = source[0]
		if _, err := expandClientConfigFile(root, source[0]); err != nil {
			return false, err
		}
	}
	setups, err := expandSetupSuites(root, path)
	if err != nil {
		return false, err
	}
	changed, err := expandInlineRuns(root)
	return setups != nil || changed, err
}

func expandInlineRuns(root *yaml.Node) (bool, error) {
	suites := mappingValue(root, "suites")
	if suites == nil || suites.Kind != yaml.MappingNode {
		return false, nil
	}
	groups := mappingValue(root, "groups")
	changed := false
	for i := 0; i < len(suites.Content); i += 2 {
		name, suite := suites.Content[i].Value, suites.Content[i+1]
		runs, common := mappingValue(suite, "runs"), mappingValue(suite, "common_cases")
		if runs == nil && common == nil {
			continue
		}
		if mappingValue(suite, "groups") != nil {
			return false, fmt.Errorf("suite %q: groups cannot be combined with runs or common_cases", name)
		}
		if runs == nil || runs.Kind != yaml.SequenceNode || len(runs.Content) == 0 {
			return false, fmt.Errorf("suite %q: common_cases and profile runs require a nonempty runs list", name)
		}
		if common != nil && common.Kind != yaml.SequenceNode {
			return false, fmt.Errorf("suite %q: common_cases requires a list", name)
		}
		if groups == nil {
			groups = &yaml.Node{Kind: yaml.MappingNode}
			root.Content = append(root.Content, stringNode("groups"), groups)
		} else if groups.Kind != yaml.MappingNode {
			return false, fmt.Errorf("groups requires a mapping")
		}
		selected := &yaml.Node{Kind: yaml.SequenceNode}
		for j, run := range runs.Content {
			id, group, err := expandProfileRun(name, j+1, run, common)
			if err != nil {
				return false, fmt.Errorf("suite %q run %d: %w", name, j+1, err)
			}
			if mappingValue(groups, id) != nil {
				return false, fmt.Errorf("suite %q run %d: duplicate group name %q", name, j+1, id)
			}
			groups.Content = append(groups.Content, stringNode(id), group)
			selected.Content = append(selected.Content, stringNode(id))
		}
		fields := suite.Content[:0]
		for j := 0; j < len(suite.Content); j += 2 {
			if k := suite.Content[j].Value; k != "runs" && k != "common_cases" {
				fields = append(fields, suite.Content[j], suite.Content[j+1])
			}
		}
		suite.Content = append(fields, stringNode("groups"), selected)
		changed = true
	}
	return changed, nil
}

func expandProfileRun(suite string, index int, run, common *yaml.Node) (string, *yaml.Node, error) {
	if run.Kind != yaml.MappingNode {
		return "", nil, fmt.Errorf("expected a mapping with profile or clients")
	}
	id := fmt.Sprintf("%s-run-%d", suite, index)
	if name := mappingValue(run, "name"); name != nil {
		if name.ShortTag() != "!!str" || !posix.SafeName(name.Value) {
			return "", nil, fmt.Errorf("invalid run name %q", name.Value)
		}
		id = name.Value
	}
	clients, profile := mappingValue(run, "clients"), mappingValue(run, "profile")
	if (clients == nil) == (profile == nil) {
		return "", nil, fmt.Errorf("specify exactly one of profile or clients")
	}
	if profile != nil {
		client := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{stringNode("profile"), profile}}
		clients = &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{stringNode("client1"), client}}
	}
	if clients.Kind != yaml.MappingNode || len(clients.Content) == 0 {
		return "", nil, fmt.Errorf("clients requires at least one role with a profile")
	}
	for i := 0; i < len(clients.Content); i += 2 {
		p := mappingValue(clients.Content[i+1], "profile")
		if p == nil || p.ShortTag() != "!!str" || p.Value == "" {
			return "", nil, fmt.Errorf("client %q requires a profile", clients.Content[i].Value)
		}
	}
	cases := &yaml.Node{Kind: yaml.SequenceNode}
	if common != nil {
		cases.Content = append(cases.Content, common.Content...)
	}
	for i := 0; i < len(run.Content); i += 2 {
		key, val := run.Content[i].Value, run.Content[i+1]
		switch key {
		case "profile", "clients", "name":
		case "cases":
			if val.Kind != yaml.SequenceNode {
				return "", nil, fmt.Errorf("cases requires a list")
			}
			cases.Content = append(cases.Content, val.Content...)
		default:
			return "", nil, fmt.Errorf("unknown run field %q", key)
		}
	}
	return id, &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{stringNode("clients"), clients, stringNode("cases"), cases}}, nil
}

func stringNode(s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s}
}
