// Package configs embeds the reviewed tool lock into the runner.
package configs

import (
	_ "embed"
	"regexp"

	"go.yaml.in/yaml/v3"
)

//go:embed dependencies.yaml
var lock []byte

// ChaosRevision rejects a malformed or unsupported lock before any injection.
func ChaosRevision() string {
	var data struct {
		Schema int `yaml:"schema_version"`
		Tool   struct {
			Revision string
			Protocol int `yaml:"protocol_version"`
		} `yaml:"chaos_tool"`
	}
	if yaml.Unmarshal(lock, &data) != nil || data.Schema != 1 || data.Tool.Protocol != 2 ||
		!regexp.MustCompile("^[0-9a-f]{40}$").MatchString(data.Tool.Revision) {
		panic("invalid embedded configs/dependencies.yaml")
	}
	return data.Tool.Revision
}
