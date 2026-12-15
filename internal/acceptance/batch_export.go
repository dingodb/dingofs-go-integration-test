package acceptance

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"

	"dingofs-test/internal/config"
	"dingofs-test/internal/environment"
	"go.yaml.in/yaml/v3"
)

func renderBatch(root, source string, selected []string) ([]byte, error) {
	path := filepath.Join(root, filepath.FromSlash(source))
	env := filepath.Join(root, config.FormalSuiteEnvironment(source))
	doc, err := readSuiteTree(path, env)
	if err != nil {
		return nil, err
	}
	if err := inlineSharedProfiles(path, doc); err != nil {
		return nil, err
	}
	output := &yaml.Node{Kind: yaml.MappingNode}
	profiles := &yaml.Node{Kind: yaml.MappingNode}
	var groups *yaml.Node
	for i := 0; i < len(doc.Content); i += 2 {
		k, v := doc.Content[i], doc.Content[i+1]
		switch k.Value {
		case "version":
			output.Content = append(output.Content, k, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: "4"})
		case "groups":
			groups = v
		case "suites", "case_sets":
		default:
			output.Content = append(output.Content, k, v)
		}
	}
	if groups == nil || len(selected) == 0 {
		return nil, fmt.Errorf("cannot export an empty batch")
	}
	byID := map[string]*yaml.Node{}
	for i := 0; i < len(groups.Content); i += 2 {
		byID[groups.Content[i].Value] = groups.Content[i+1]
	}
	var rules batchRules
	for _, id := range selected {
		g, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("unknown or duplicate source batch %q", id)
		}
		delete(byID, id)
		profile := &yaml.Node{Kind: yaml.MappingNode}
		var ids []string
		for i := 0; i < len(g.Content); i += 2 {
			k, v := g.Content[i], g.Content[i+1]
			switch k.Value {
			case "cases":
				if err := v.Decode(&ids); err != nil {
					return nil, err
				}
			case "case_sets":
				return nil, fmt.Errorf("source batch %q must contain resolved case IDs", id)
			default:
				profile.Content = append(profile.Content, k, v)
			}
		}
		if len(ids) == 0 {
			return nil, fmt.Errorf("source batch %q has no applicable cases", id)
		}
		profiles.Content = append(profiles.Content, yamlText(id), profile)
		rules.add(id, ids)
	}
	suites := map[string]any{"batch-01": map[string]any{"coverage_rules": rules}}
	var suiteNode yaml.Node
	if err := suiteNode.Encode(suites); err != nil {
		return nil, err
	}
	output.Content = append(output.Content, yamlText("environment_profiles"), profiles, yamlText("suites"), &suiteNode)
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(output); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	if err := verifyExport(path, env, selected, buf.Bytes()); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func yamlText(s string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s} }

type batchRule struct {
	Profiles []string `yaml:"profiles"`
	Cases    []string `yaml:"cases"`
}

type batchRules []batchRule

// Only adjacent batches with identical case order can share a rule without
// changing the order of profiles or requiring a global order of cases.
func (rules *batchRules) add(profile string, ids []string) {
	if n := len(*rules); n != 0 {
		last := &(*rules)[n-1]
		if slices.Equal(last.Cases, ids) {
			last.Profiles = append(last.Profiles, profile)
			return
		}
	}
	*rules = append(*rules, batchRule{Profiles: []string{profile}, Cases: ids})
}

func verifyExport(path, env string, selected []string, data []byte) error {
	staged, err := os.CreateTemp("", "dingofs-acceptance-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(staged.Name())
	_, err = staged.Write(data)
	closeErr := staged.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	actual, err := config.LoadSelectionEnvironmentFile(staged.Name(), "", "batch-01", env)
	if err != nil {
		return fmt.Errorf("validate exported batch: %w", err)
	}
	if actual.ConfigVersion != 4 || len(actual.Groups) != len(selected) {
		return fmt.Errorf("export produced %d batches, expected %d", len(actual.Groups), len(selected))
	}
	src, err := config.ValidateFile(path, env)
	if err != nil {
		return err
	}
	expected := map[string]environment.GroupSpec{}
	for _, group := range src.Groups {
		expected[group.ID] = group
	}
	for i, id := range selected {
		g, before := actual.Groups[i], expected[id]
		if actual.GroupSources[g.ID].EnvironmentProfile != id {
			return fmt.Errorf("export reordered source batch %q", id)
		}
		g.ID = id
		g.Profiles = usedProfiles(g)
		before.Profiles = usedProfiles(before)
		if !reflect.DeepEqual(g, before) {
			return fmt.Errorf("export changed cases or resources of batch %q", id)
		}
	}
	return nil
}

func usedProfiles(g environment.GroupSpec) map[string]environment.ProfileSpec {
	used := map[string]environment.ProfileSpec{}
	for _, c := range g.Clients {
		if c.Profile != "" {
			used[c.Profile] = g.Profiles[c.Profile]
		}
	}
	return used
}
