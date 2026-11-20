package cases

type CaseDefinition struct {
	SourcePath  string            `yaml:"-" json:"-"`
	Version     int               `yaml:"version" json:"version"`
	ID          string            `yaml:"id" json:"id"`
	Name        string            `yaml:"name" json:"name"`
	Description string            `yaml:"description" json:"description"`
	Category    string            `yaml:"category" json:"category"`
	RunLevel    string            `yaml:"run_level" json:"run_level"`
	CacheLayers []string          `yaml:"cache_layers,omitempty" json:"cache_layers,omitempty"`
	Tags        []string          `yaml:"tags" json:"tags"`
	Design      map[string]string `yaml:"design,omitempty" json:"design,omitempty"`
	Parameters  map[string]string `yaml:"parameters,omitempty" json:"parameters,omitempty"`
	Steps       []StepDefinition  `yaml:"steps" json:"steps"`
	Limitations []string          `yaml:"limitations" json:"limitations"`
}

type StepDefinition struct {
	ID          string `yaml:"id" json:"id"`
	Actor       string `yaml:"actor,omitempty" json:"actor,omitempty"`
	Boundary    string `yaml:"boundary,omitempty" json:"boundary,omitempty"`
	After       string `yaml:"after,omitempty" json:"after,omitempty"`
	Description string `yaml:"description" json:"description"`
	// Checks lists required ledger check IDs. The handler performs the comparisons.
	Checks []string `yaml:"checks" json:"checks"`
}

func (d CaseDefinition) RequiredChecks() []string {
	var checks []string
	for _, step := range d.Steps {
		checks = append(checks, step.Checks...)
	}
	return checks
}
