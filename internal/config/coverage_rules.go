package config

import (
	"fmt"

	"go.yaml.in/yaml/v3"
)

// A rule contributes (case, environment profile) pairs. Repeated profiles
// accumulate cases in source order and never force a session boundary.
type suiteCoverage struct {
	order    []string
	cases    map[string]*yaml.Node
	required map[string][]string
	seen     map[[2]string]bool
}

func selectCasesByProfile(suite, configs, defaultProfile *yaml.Node) (*suiteCoverage, error) {
	if suite.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("expected a suite mapping")
	}
	rules := mappingValue(suite, "coverage_rules")
	byCase := mappingValue(suite, "case_profiles")
	if byCase != nil && rules != nil {
		return nil, fmt.Errorf("case_profiles cannot be combined with coverage_rules")
	}
	for i := 0; i < len(suite.Content); i += 2 {
		switch key := suite.Content[i].Value; key {
		case "case_profiles", "coverage_rules", "environment_profiles_file", "run", "profile_order":
		case "cases", "run_on_profiles", "coverage", "categories", "tags":
			if rules != nil || byCase != nil {
				return nil, fmt.Errorf("coverage_rules or case_profiles cannot be combined with suite field %q", key)
			}
		default:
			return nil, fmt.Errorf("unknown suite field %q; use coverage_rules for profile and case selections", key)
		}
	}
	plan := &suiteCoverage{
		cases:    map[string]*yaml.Node{},
		required: map[string][]string{},
		seen:     map[[2]string]bool{},
	}
	if byCase != nil {
		// Walk the YAML nodes in declaration order, just like explicit rules.
		if byCase.Kind != yaml.MappingNode || len(byCase.Content) == 0 {
			return nil, fmt.Errorf("case_profiles must be a nonempty mapping")
		}
		seen := map[string]bool{}
		for i := 0; i < len(byCase.Content); i += 2 {
			id := byCase.Content[i]
			if seen[id.Value] {
				return nil, fmt.Errorf("duplicate case_profiles key %q", id.Value)
			}
			seen[id.Value] = true
			names, err := profileNames(byCase.Content[i+1], configs)
			if err != nil {
				return nil, fmt.Errorf("case_profiles[%s] (line %d): %w", id.Value, id.Line, err)
			}
			if err := plan.addCases([]*yaml.Node{id}, profileSelection{names: names}, nil, configs); err != nil {
				return nil, fmt.Errorf("case_profiles (line %d): %w", id.Line, err)
			}
		}
	} else if rules == nil {
		if err := plan.legacyCases(suite, configs, defaultProfile); err != nil {
			return nil, err
		}
	} else {
		if rules.Kind != yaml.SequenceNode || len(rules.Content) == 0 {
			return nil, fmt.Errorf("coverage_rules must be a nonempty list")
		}
		for i, rule := range rules.Content {
			if err := plan.addRule(rule, configs); err != nil {
				return nil, fmt.Errorf("coverage_rules[%d] (line %d): %w", i, rule.Line, err)
			}
		}
	}
	// An explicit order must be a permutation, never a filter.
	if explicit := mappingValue(suite, "profile_order"); explicit != nil {
		names, err := profileNames(explicit, configs)
		if err != nil {
			return nil, fmt.Errorf("profile_order: %w", err)
		}
		if len(names) != len(plan.cases) {
			return nil, fmt.Errorf("profile_order must list every selected profile exactly once")
		}
		for _, name := range names {
			if plan.cases[name] == nil {
				return nil, fmt.Errorf("profile_order contains unselected profile %q", name)
			}
		}
		plan.order = names
	}
	return plan, nil
}

func (p *suiteCoverage) addRule(rule, configs *yaml.Node) error {
	if rule.Kind != yaml.MappingNode {
		return fmt.Errorf("expected a mapping of profiles and cases")
	}
	for i := 0; i < len(rule.Content); i += 2 {
		switch key := rule.Content[i].Value; key {
		case "profiles", "cases", "required_profiles", "categories", "tags":
		default:
			return fmt.Errorf("unknown rule field %q", key)
		}
	}
	var profiles profileSelection
	switch node := mappingValue(rule, "profiles"); {
	case node != nil && node.ShortTag() == "!!str" && node.Value == "all":
		profiles = allProfiles(configs)
	case node != nil && node.Kind == yaml.SequenceNode:
		names, err := profileNames(node, configs)
		if err != nil {
			return fmt.Errorf("profiles: %w", err)
		}
		profiles.names = names
	default:
		return fmt.Errorf("profiles must be all or a nonempty list of environment profile names")
	}
	list, err := suiteCaseList(rule)
	if err != nil {
		return err
	}
	if list == nil || list.Kind != yaml.SequenceNode || len(list.Content) == 0 {
		return fmt.Errorf("cases must be a nonempty list of case IDs or use matching catalog filters")
	}
	return p.addCases(list.Content, profiles, mappingValue(rule, "required_profiles"), configs)
}

func allProfiles(configs *yaml.Node) profileSelection {
	profiles := profileSelection{all: true}
	for i := 0; i < len(configs.Content); i += 2 {
		profiles.names = append(profiles.names, configs.Content[i].Value)
	}
	return profiles
}

func (p *suiteCoverage) addCases(ids []*yaml.Node, profiles profileSelection, minimum, configs *yaml.Node) error {
	var required []string
	if minimum != nil {
		if !profiles.all {
			return fmt.Errorf("required_profiles is only valid when selecting all profiles")
		}
		names, err := profileNames(minimum, configs)
		if err != nil {
			return fmt.Errorf("required_profiles: %w", err)
		}
		required = names
	} else if !profiles.all {
		required = profiles.names
	}
	for _, id := range ids {
		if id.Kind == yaml.MappingNode {
			return fmt.Errorf("expected a case ID at line %d; put profile overrides in a separate coverage rule", id.Line)
		}
		if id.ShortTag() != "!!str" || id.Value == "" {
			return fmt.Errorf("expected a nonempty case ID at line %d", id.Line)
		}
		if len(required) > 0 {
			p.required[id.Value] = append(p.required[id.Value], required...)
		}
		for _, name := range profiles.names {
			key := [2]string{id.Value, name}
			if p.seen[key] {
				return fmt.Errorf("duplicate case %q for profile %q", id.Value, name)
			}
			p.seen[key] = true
			if p.cases[name] == nil {
				p.cases[name] = &yaml.Node{Kind: yaml.SequenceNode}
				p.order = append(p.order, name)
			}
			p.cases[name].Content = append(p.cases[name].Content, id)
		}
	}
	return nil
}
