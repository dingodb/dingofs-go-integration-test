package cases

import (
	_ "embed"
	"fmt"
	"maps"
	"strings"
	"sync"
)

//go:embed features.yaml
var featureData []byte

type Feature struct {
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description" json:"description"`
}

var featureDictionary = sync.OnceValues(func() (map[string]Feature, error) {
	var d struct {
		Version  int                `yaml:"version"`
		Features map[string]Feature `yaml:"features"`
	}
	if err := decodeStrictYAML("features.yaml", featureData, &d); err != nil {
		return nil, err
	}
	if d.Version != 1 || len(d.Features) == 0 {
		return nil, fmt.Errorf("invalid features.yaml version or empty dictionary")
	}
	for id, f := range d.Features {
		if !tokenID.MatchString(id) || strings.TrimSpace(f.Name) == "" || strings.TrimSpace(f.Description) == "" {
			return nil, fmt.Errorf("invalid feature %q", id)
		}
	}
	return d.Features, nil
})

func Features() (map[string]Feature, error) {
	d, err := featureDictionary()
	return maps.Clone(d), err
}

func validateFeatures(d CaseDefinition) error {
	dict, err := featureDictionary()
	if err != nil {
		return err
	}
	n := len(d.Features)
	if n > 4 || (n == 4) != (strings.TrimSpace(d.FeatureExceptionReason) != "") {
		return fmt.Errorf("%s: normally at most 3 features, exactly 4 require feature_exception_reason", d.ID)
	}
	seen := map[string]bool{}
	for _, id := range d.Features {
		if _, ok := dict[id]; !ok {
			return fmt.Errorf("%s: unknown feature %q", d.ID, id)
		}
		if seen[id] {
			return fmt.Errorf("%s: duplicate feature %q", d.ID, id)
		}
		seen[id] = true
	}
	return nil
}

// Only the complete embedded catalog must reference every dictionary entry.
// Draft definitions and isolated test catalogs may cover a subset.
func validateFeatureCoverage(catalog []Case) error {
	unused, err := Features()
	if err != nil {
		return err
	}
	for _, c := range catalog {
		for _, f := range c.Definition.Features {
			delete(unused, f)
		}
	}
	for id := range unused {
		return fmt.Errorf("feature %q has no registered cases", id)
	}
	return nil
}
