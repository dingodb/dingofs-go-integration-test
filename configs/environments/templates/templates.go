// Package templates bundles public component settings with the runner and workers.
package templates

import (
	"embed"
	"fmt"
	"regexp"
	"strings"
)

//go:embed *.conf
var files embed.FS

var variantName = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)

func Read(component, source string) ([]byte, error) {
	if component != "client" && component != "cache" {
		return nil, fmt.Errorf("unknown component %q", component)
	}
	// The component identifier remains cache for the existing runner API.
	if component == "cache" {
		component = "remote-cache"
		if strings.HasPrefix(source, "templates/cache-") || source == "templates/cache.conf" {
			source = "templates/remote-cache" + strings.TrimPrefix(source, "templates/cache")
		}
	}
	name := component + ".conf"
	if variant, legacy := strings.CutPrefix(source, "builtin:"); legacy {
		if variant != "main" {
			name = component + "-" + variant + ".conf"
		}
	} else {
		name = strings.TrimPrefix(source, "templates/")
		if source != "templates/"+name {
			return nil, fmt.Errorf("invalid template reference %q", source)
		}
	}
	if name != component+".conf" {
		variant, ok := strings.CutPrefix(name, component+"-")
		variant, conf := strings.CutSuffix(variant, ".conf")
		if !ok || !conf || !variantName.MatchString(variant) {
			return nil, fmt.Errorf("invalid %s template %q", component, source)
		}
	}
	return files.ReadFile(name)
}
