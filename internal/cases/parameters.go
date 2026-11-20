package cases

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Parameter accessors are used only after catalog validation. Fallbacks preserve
// direct handler calls in unit tests; catalog-bound calls always use YAML values.
func (c *CaseContext) paramString(key, fallback string) string {
	if c != nil {
		if v, ok := c.parameters[key]; ok {
			return v
		}
	}
	return fallback
}
func (c *CaseContext) paramSize(key string, fallback int) int {
	if c != nil {
		if v, ok := c.parameters[key]; ok {
			n, err := parseParameterSize(v)
			if err != nil {
				panic(err)
			}
			return n
		}
	}
	return fallback
}
func (c *CaseContext) paramInt(key string, fallback int) int {
	if c != nil {
		if v, ok := c.parameters[key]; ok {
			n, err := strconv.Atoi(v)
			if err != nil {
				panic(err)
			}
			return n
		}
	}
	return fallback
}
func (c *CaseContext) paramDuration(key string, fallback time.Duration) time.Duration {
	if c != nil {
		if v, ok := c.parameters[key]; ok {
			n, err := time.ParseDuration(v)
			if err != nil {
				panic(err)
			}
			return n
		}
	}
	return fallback
}

var parameterSizeTerm = regexp.MustCompile(`^([0-9]+)(B|KiB|MiB|GiB)?$`)

// Sizes allow integer bytes, binary units, and simple boundary offsets such as
// 64MiB+1. Limit allocations to 1 GiB per value; families impose tighter budgets.
func parseParameterSize(value string) (int, error) {
	rest := value
	total := int64(0)
	sign := int64(1)
	for rest != "" {
		end := strings.IndexAny(rest, "+-")
		term := rest
		if end >= 0 {
			term = rest[:end]
		}
		m := parameterSizeTerm.FindStringSubmatch(term)
		if m == nil {
			return 0, fmt.Errorf("invalid size %q", value)
		}
		n, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid size %q", value)
		}
		multiplier := int64(1)
		switch m[2] {
		case "KiB":
			multiplier = 1 << 10
		case "MiB":
			multiplier = 1 << 20
		case "GiB":
			multiplier = 1 << 30
		}
		if n > (1<<30)/multiplier {
			return 0, fmt.Errorf("size %q exceeds 1 GiB", value)
		}
		total += sign * n * multiplier
		if total < 0 || total > 1<<30 {
			return 0, fmt.Errorf("size %q outside supported range", value)
		}
		if end < 0 {
			break
		}
		sign = 1
		if rest[end] == '-' {
			sign = -1
		}
		rest = rest[end+1:]
		if rest == "" {
			return 0, fmt.Errorf("invalid size %q", value)
		}
	}
	if total <= 0 {
		return 0, fmt.Errorf("size %q must be positive", value)
	}
	return int(total), nil
}

func validateParameterName(name string) error {
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, ".") || len(name) > 255 || strings.ContainsAny(name, "/\\") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return fmt.Errorf("invalid isolated filename %q", name)
	}
	return nil
}

func validateParameterKeys(d CaseDefinition, allowed ...string) error {
	keys := map[string]bool{}
	for _, k := range allowed {
		keys[k] = true
	}
	for k := range d.Parameters {
		if !keys[k] {
			return fmt.Errorf("case %s: unknown parameter %q", d.ID, k)
		}
	}
	for _, k := range allowed {
		if strings.TrimSpace(d.Parameters[k]) == "" {
			return fmt.Errorf("case %s: missing parameter %q", d.ID, k)
		}
	}
	return nil
}

// validateParameters reports whether a case has a known parameter schema and
// validates it. Custom registered handlers may define their own parameter schema.
func validateParameters(d CaseDefinition) (bool, error) {
	for _, validate := range []func(CaseDefinition) (bool, error){validateFilesystemSemanticsParameters, validateDataParameters, validateCacheParameters, validateMetadataParameters} {
		if handled, err := validate(d); handled || err != nil {
			return handled, err
		}
	}
	if strings.HasPrefix(d.ID, "cache_node.") {
		return true, validateParameterKeys(d)
	}
	return false, nil
}
