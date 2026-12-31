package cases

import (
	"embed"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Special designs use narrative steps and are never registered as ordinary cases.
//
//go:embed definitions/scale/metadata/*.yaml definitions/stability/metadata/*.yaml
var scaleDefinitions embed.FS

func MetadataScaleDefinition(id string) (CaseDefinition, error) {
	parts := strings.Split(id, ".")
	if len(parts) != 3 || !definitionID.MatchString(id) || parts[1] != "metadata" {
		return CaseDefinition{}, fmt.Errorf("invalid metadata scale ID %q", id)
	}
	data, err := scaleDefinitions.ReadFile("definitions/" + parts[0] + "/metadata/" + parts[2] + ".yaml")
	if err != nil {
		return CaseDefinition{}, err
	}
	var d CaseDefinition
	if err = yaml.Unmarshal(data, &d); err != nil {
		return d, err
	}
	if d.Version != 2 || d.ID != id || d.Isolation != "exclusive" || len(d.Steps) == 0 {
		return d, fmt.Errorf("invalid metadata scale design %s", id)
	}
	return d, nil
}
