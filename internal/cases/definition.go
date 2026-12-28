package cases

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// PublicationDefinition lists only checkpoints that replace a warmed version.
// A new file and the initial warm read always have zero delay.
type PublicationDefinition struct {
	CacheLayers []string `yaml:"cache_layers" json:"cache_layers"`
	Updates     []string `yaml:"updates" json:"updates"`
}

type CaseDefinition struct {
	Isolation              string                 `yaml:"isolation,omitempty" json:"isolation,omitempty"`
	Publication            *PublicationDefinition `yaml:"publication,omitempty" json:"publication,omitempty"`
	ConsistencyWindow      string                 `yaml:"consistency_window,omitempty" json:"consistency_window,omitempty"`
	FreshClientSession     bool                   `yaml:"fresh_client_session,omitempty" json:"fresh_client_session,omitempty"`
	SourcePath             string                 `yaml:"-" json:"-"`
	Version                int                    `yaml:"version" json:"version"`
	ID                     string                 `yaml:"id" json:"id"`
	Name                   string                 `yaml:"name" json:"name"`
	Description            string                 `yaml:"description" json:"description"`
	Category               string                 `yaml:"category" json:"category"`
	RunLevel               string                 `yaml:"run_level" json:"run_level"`
	CacheLayers            []string               `yaml:"cache_layers,omitempty" json:"cache_layers,omitempty"`
	Features               []string               `yaml:"features,omitempty" json:"features,omitempty"`
	FeatureExceptionReason string                 `yaml:"feature_exception_reason,omitempty" json:"feature_exception_reason,omitempty"`
	Tags                   []string               `yaml:"tags,omitempty" json:"tags,omitempty"`
	Design                 map[string]string      `yaml:"design,omitempty" json:"design,omitempty"`
	Parameters             map[string]string      `yaml:"parameters,omitempty" json:"parameters,omitempty"`
	Steps                  []StepDefinition       `yaml:"steps" json:"steps"`
	Limitations            []string               `yaml:"limitations,omitempty" json:"limitations,omitempty"`
}

type StepDefinition struct {
	ID          string `yaml:"id" json:"id"`
	Actor       string `yaml:"actor,omitempty" json:"actor,omitempty"`
	Operation   string `yaml:"operation,omitempty" json:"operation,omitempty"`
	Generation  int    `yaml:"generation,omitempty" json:"generation,omitempty"`
	Include     string `yaml:"include,omitempty" json:"include,omitempty"`
	Source      string `yaml:"-" json:"source,omitempty"`
	Boundary    string `yaml:"boundary,omitempty" json:"boundary,omitempty"`
	After       string `yaml:"after,omitempty" json:"after,omitempty"`
	Description string `yaml:"description" json:"description"`
	// Checks lists required ledger check IDs. The handler performs the comparisons.
	Checks       []string          `yaml:"-" json:"checks"`
	Expectations map[string]string `yaml:"-" json:"expectations,omitempty"`
}

// The YAML check list mixes bare ledger IDs and IDs with a display expectation.
// Keep the existing ordered ID list in memory and in JSON exports.
type stepFields StepDefinition
type yamlStep struct {
	stepFields `yaml:",inline"`
	Checks     []yamlCheck `yaml:"checks"`
}

type yamlCheck struct {
	Expect string `yaml:"expect"`
	ID     string `yaml:"id"`
}

func (c *yamlCheck) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode && node.ShortTag() == "!!str" {
		*c = yamlCheck{ID: node.Value}
		return nil
	}
	type fields yamlCheck
	var v fields
	if err := node.Decode(&v); err != nil {
		return err
	}
	if strings.TrimSpace(v.Expect) == "" || strings.TrimSpace(v.ID) == "" {
		return fmt.Errorf("check at line %d requires a nonempty id and expect", node.Line)
	}
	*c = yamlCheck(v)
	return nil
}

func (c yamlCheck) MarshalYAML() (any, error) {
	if c.Expect == "" {
		return c.ID, nil
	}
	type fields yamlCheck
	return fields(c), nil
}

func (s *StepDefinition) UnmarshalYAML(node *yaml.Node) error {
	var raw yamlStep
	if err := node.Decode(&raw); err != nil {
		return err
	}
	*s = StepDefinition(raw.stepFields)
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i].Value
		if s.ID == "" && s.Operation != "" && key != "actor" && key != "operation" && key != "generation" && key != "checks" {
			return fmt.Errorf("compact step %q: unexpected field %q", s.Operation, key)
		}
		if key == "generation" && s.Generation <= 0 {
			return fmt.Errorf("step %q: generation must be positive", s.ID)
		}
		if key == "include" && s.Include == "" || key == "operation" && s.Operation == "" {
			return fmt.Errorf("step %q: %s must be nonempty", s.ID, key)
		}
		if s.Include != "" && key != "id" && key != "include" && key != "generation" && key != "after" {
			return fmt.Errorf("step %q: unexpected %q on fragment include", s.ID, key)
		}
	}
	// Keep checks an array when a step is witnessed solely by a helper call.
	if s.Operation != "" {
		s.Checks = make([]string, 0, len(raw.Checks))
	}
	for _, c := range raw.Checks {
		s.Checks = append(s.Checks, c.ID)
		if c.Expect != "" {
			if s.Expectations == nil {
				s.Expectations = make(map[string]string)
			}
			s.Expectations[c.ID] = c.Expect
		}
	}
	return nil
}

func (s StepDefinition) MarshalYAML() (any, error) {
	raw := yamlStep{stepFields: stepFields(s)}
	for _, id := range s.Checks {
		raw.Checks = append(raw.Checks, yamlCheck{Expect: s.Expectations[id], ID: id})
	}
	return raw, nil
}

func (d CaseDefinition) RequiredChecks() []string {
	var checks []string
	for _, step := range d.Steps {
		checks = append(checks, step.Checks...)
	}
	return checks
}
