package cases

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"reflect"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

var definitionID = regexp.MustCompile(`^[a-z][a-z0-9_-]*(\.[a-z][a-z0-9_-]*)+$`)
var tokenID = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func ParseDefinition(name string, data []byte) (CaseDefinition, error) {
	return parseDefinition(definitionFiles, name, data)
}

func parseDefinition(fsys fs.FS, name string, data []byte) (CaseDefinition, error) {
	var d CaseDefinition
	if err := decodeStrictYAML(name, data, &d); err != nil {
		return CaseDefinition{}, err
	}
	if d.Isolation == "fresh" {
		d.FreshClientSession = true
	}
	if len(d.Steps) > 0 && d.Steps[0].ID == "" && d.Steps[0].Operation != "" {
		for i, s := range d.Steps {
			if s.ID != "" {
				return CaseDefinition{}, fmt.Errorf("%s: step %d: cannot mix compact and explicit steps", name, i+1)
			}
		}
		if err := expandCompact(&d); err != nil {
			return CaseDefinition{}, fmt.Errorf("%s: %w", name, err)
		}
	}
	if d.Version == 2 {
		var err error
		d.Steps, err = expandSteps(fsys, d.Steps, "", "", 0, nil)
		if err != nil {
			return CaseDefinition{}, fmt.Errorf("%s: %w", name, err)
		}
	}
	if err := ValidateDefinition(d); err != nil {
		return CaseDefinition{}, fmt.Errorf("%s: %w", name, err)
	}
	if d.Version == 1 {
		if _, err := validateParameters(d); err != nil {
			return CaseDefinition{}, fmt.Errorf("%s: %w", name, err)
		}
	}
	return d, nil
}

func decodeStrictYAML(name string, data []byte, out any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var node yaml.Node
	if err := decoder.Decode(&node); err != nil {
		return fmt.Errorf("%s: parse yaml: %w", name, err)
	}
	if err := validateYAMLTree(&node); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if len(node.Content) != 1 {
		return fmt.Errorf("%s: empty yaml document", name)
	}
	if err := validateYAMLType(node.Content[0], reflect.TypeOf(out).Elem(), "definition"); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if err := node.Decode(out); err != nil {
		return fmt.Errorf("%s: decode definition: %w", name, err)
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("%s: multiple yaml documents are not allowed", name)
		}
		return fmt.Errorf("%s: decode trailing document: %w", name, err)
	}
	return nil
}

// Check the schema before decoding: yaml.v3 otherwise coerces floats to
// integers and numbers/booleans to strings, weakening the static contract.
func validateYAMLType(node *yaml.Node, typ reflect.Type, path string) error {
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if typ == reflect.TypeFor[yamlCheck]() && node.Kind == yaml.ScalarNode {
		typ = reflect.TypeFor[string]()
	}
	kind, tag := yaml.ScalarNode, ""
	switch typ.Kind() {
	case reflect.Struct, reflect.Map:
		kind, tag = yaml.MappingNode, "!!map"
	case reflect.Slice:
		kind, tag = yaml.SequenceNode, "!!seq"
	case reflect.String:
		tag = "!!str"
	case reflect.Bool:
		tag = "!!bool"
	case reflect.Int, reflect.Int64:
		tag = "!!int"
	default:
		return fmt.Errorf("%s: unsupported schema type %s", path, typ)
	}
	if node.Kind != kind || node.ShortTag() != tag {
		return fmt.Errorf("%s (line %d): expected %s, got %s", path, node.Line, tag, node.ShortTag())
	}
	switch typ.Kind() {
	case reflect.Struct:
		fields := map[string]reflect.Type{}
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			name := strings.Split(field.Tag.Get("yaml"), ",")[0]
			if name != "-" {
				fields[name] = field.Type
			}
		}
		if typ == reflect.TypeFor[StepDefinition]() {
			fields["checks"] = reflect.TypeFor[[]yamlCheck]()
		}
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if err := validateYAMLType(key, reflect.TypeOf(""), path+" key"); err != nil {
				return err
			}
			field, ok := fields[key.Value]
			if !ok {
				return fmt.Errorf("%s: unknown field %q", path, key.Value)
			}
			if typ == reflect.TypeFor[CaseDefinition]() && key.Value == "version" {
				var v int
				if node.Content[i+1].Decode(&v) == nil && v == 0 {
					return fmt.Errorf("version must be 1 or 2")
				}
			}
			if err := validateYAMLType(node.Content[i+1], field, path+"."+key.Value); err != nil {
				return err
			}
		}
	case reflect.Map:
		for i := 0; i < len(node.Content); i += 2 {
			if err := validateYAMLType(node.Content[i], typ.Key(), path+" key"); err != nil {
				return err
			}
			if err := validateYAMLType(node.Content[i+1], typ.Elem(), path+"."+node.Content[i].Value); err != nil {
				return err
			}
		}
	case reflect.Slice:
		for i, child := range node.Content {
			if err := validateYAMLType(child, typ.Elem(), fmt.Sprintf("%s[%d]", path, i)); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateYAMLTree(node *yaml.Node) error {
	if node == nil {
		return fmt.Errorf("empty yaml document")
	}
	if node.Kind == yaml.AliasNode || node.Anchor != "" {
		return fmt.Errorf("yaml aliases and anchors are not allowed")
	}
	if node.Kind == yaml.MappingNode {
		seen := map[string]bool{}
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if key.Value == "<<" {
				return fmt.Errorf("yaml merge keys are not allowed")
			}
			if seen[key.Value] {
				return fmt.Errorf("duplicate yaml key %q", key.Value)
			}
			seen[key.Value] = true
		}
	}
	for _, child := range node.Content {
		if err := validateYAMLTree(child); err != nil {
			return err
		}
	}
	return nil
}

func ValidateDefinition(d CaseDefinition) error {
	switch d.Isolation {
	case "", "fresh":
	case "shared", "exclusive":
		if d.FreshClientSession {
			return fmt.Errorf("isolation %q conflicts with fresh_client_session", d.Isolation)
		}
	default:
		return fmt.Errorf("isolation must be shared, exclusive or fresh")
	}
	if d.Version != 1 && d.Version != 2 {
		return fmt.Errorf("version must be 1 or 2")
	}
	if d.Category == FaultCategory {
		if d.Version != 2 || !faultID.MatchString(d.ID) {
			return fmt.Errorf("fault requires version 2 and a supported fault ID")
		}
	} else if !definitionID.MatchString(d.ID) {
		return fmt.Errorf("invalid case id %q", d.ID)
	}
	if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.Description) == "" {
		return fmt.Errorf("name and description are required")
	}
	if !contains([]string{"filesystem-function", "data-consistency", "metadata-consistency", "cache", "cache-node", FaultCategory}, d.Category) {
		return fmt.Errorf("unsupported category %q", d.Category)
	}
	if !contains([]string{"smoke", "regression", "nightly"}, d.RunLevel) {
		return fmt.Errorf("unsupported run_level %q", d.RunLevel)
	}
	if err := validateFeatures(d); err != nil {
		return err
	}
	seenTags := map[string]bool{}
	for _, tag := range d.Tags {
		if !tokenID.MatchString(tag) || seenTags[tag] {
			return fmt.Errorf("invalid or duplicate tag %q", tag)
		}
		seenTags[tag] = true
	}
	seenLayers := map[string]bool{}
	for _, layer := range d.CacheLayers {
		if !contains([]string{"data-page", "inode-attr", "dentry-namespace", "readdir", "xattr", "open-fd"}, layer) || seenLayers[layer] {
			return fmt.Errorf("invalid or duplicate cache layer %q", layer)
		}
		seenLayers[layer] = true
	}
	if len(d.Steps) == 0 {
		return fmt.Errorf("at least one step is required")
	}
	stepIDs, checks := map[string]bool{}, map[string]bool{}
	for _, step := range d.Steps {
		if !tokenID.MatchString(step.ID) || stepIDs[step.ID] {
			return fmt.Errorf("invalid or duplicate step id %q", step.ID)
		}
		stepIDs[step.ID] = true
		if d.Version == 1 && (step.Operation != "" || step.Include != "" || step.Generation != 0) {
			return fmt.Errorf("step %q: executable steps require version 2", step.ID)
		}
		if step.Actor != "" && !tokenID.MatchString(step.Actor) {
			return fmt.Errorf("step %q references unknown actor %q", step.ID, step.Actor)
		}
		if step.After != "" {
			if !stepIDs[step.After] || step.After == step.ID {
				return fmt.Errorf("step %q must follow an earlier step %q", step.ID, step.After)
			}
		}
		// The remove syscall has its own helper evidence. The following
		// observation owns the two deletion checks in this exact plan.
		remove := d.Version == 2 && step.ID == "remove" && step.Operation == "删除文件" && step.Actor == "client1" && isOverwritePlan(d)
		if strings.TrimSpace(step.Description) == "" || (len(step.Checks) == 0 && !remove) {
			return fmt.Errorf("step %q requires description and checks", step.ID)
		}
		for _, check := range step.Checks {
			if strings.TrimSpace(check) == "" || checks[check] {
				return fmt.Errorf("empty or duplicate check %q", check)
			}
			checks[check] = true
		}
	}
	if d.Version == 2 {
		if err := validateExecutable(d); err != nil {
			return err
		}
	}
	for _, limitation := range d.Limitations {
		if strings.TrimSpace(limitation) == "" {
			return fmt.Errorf("empty limitation")
		}
	}
	return nil
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
