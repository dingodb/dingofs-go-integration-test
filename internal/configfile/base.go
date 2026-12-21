package configfile

import (
	"dingofs-test/configs/environments/templates"
	"fmt"
	"maps"
	"slices"
	"strings"
)

func Builtin(source string) bool {
	return strings.HasPrefix(source, "templates/") || strings.HasPrefix(source, "builtin:")
}

// BuiltinBase checks public defaults against the same ownership rules as CLI flags.
func BuiltinBase(component, source string) ([]byte, error) {
	data, err := templates.Read(component, source)
	if err != nil {
		return nil, err
	}
	flags, err := Parse(data)
	if err != nil {
		return nil, err
	}
	var check Overrides
	for k, v := range flags {
		if err := check.AddLiteral(component, k+"="+v); err != nil {
			return nil, fmt.Errorf("%s: %w", source, err)
		}
	}
	return data, nil
}

// MergeFlags applies environment layers to a freshly parsed base, then applies
// profile and runtime flags. The returned keys identify collisions with the latter.
func MergeFlags(base, owned map[string]string, layers ...map[string]string) (map[string]string, []string) {
	if base == nil {
		base = make(map[string]string)
	}
	for _, layer := range layers {
		maps.Copy(base, layer)
	}
	var replaced []string
	for k, v := range owned {
		if _, ok := base[k]; ok {
			replaced = append(replaced, k)
		}
		base[k] = v
	}
	slices.Sort(replaced)
	return base, replaced
}
