package config

import (
	"reflect"
	"strings"
	"testing"
)

const unifiedAttached = `version: 3
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/test}}}}
case_sets:
  basic: [fs.smoke]
groups:
  baseline:
    clients:
      client1: {}
    case_sets: [basic]
    cases: [data.overwrite]
run: {output: /tmp/results}
`

func TestUnifiedExpandsOrderedRequiredCases(t *testing.T) {
	cfg, err := Load(strings.NewReader(unifiedAttached))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"fs.smoke", "data.overwrite"}
	if len(cfg.Groups) != 1 || cfg.Groups[0].ID != "baseline" || !reflect.DeepEqual(cfg.Groups[0].Cases, want) || !reflect.DeepEqual(cfg.Required["baseline"], want) {
		t.Fatalf("wrong expansion: %+v", cfg)
	}
}
func TestUnifiedRejectsInvalidInputs(t *testing.T) {
	for name, input := range map[string]string{
		"old version":           strings.Replace(unifiedAttached, "version: 3", "version: 1", 1),
		"old scenarios":         strings.Replace(unifiedAttached, "groups:", "scenarios:", 1),
		"old list":              strings.Replace(unifiedAttached, "  baseline:", "  - name: baseline", 1),
		"old role":              strings.Replace(unifiedAttached, "client1: {mount:", "primary: {mount:", 1),
		"duplicate case":        strings.Replace(unifiedAttached, "cases: [data.overwrite]", "cases: [fs.smoke]", 1),
		"unknown case set":      strings.Replace(unifiedAttached, "case_sets: [basic]", "case_sets: [missing]", 1),
		"unknown suite group":   unifiedAttached + "suites: {regular: {groups: [missing]}}\n",
		"duplicate suite group": unifiedAttached + "suites: {regular: {groups: [baseline, baseline]}}\n",
		"legacy coverage":       strings.Replace(unifiedAttached, "run: {", "run: {coverage: selected, ", 1),
		"duplicate group":       strings.Replace(unifiedAttached, "run:", "groups: {}\nrun:", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(strings.NewReader(input)); err == nil {
				t.Fatal("accepted invalid input")
			}
		})
	}
}

func TestUnifiedRejectsFractionalIntegerFields(t *testing.T) {
	for name, input := range map[string]string{
		"version":      strings.Replace(unifiedAttached, "version: 3", "version: 3.9", 1),
		"jobs":         strings.Replace(unifiedAttached, "run: {", "run: {jobs: 1.5, ", 1),
		"group jobs":   strings.Replace(unifiedAttached, "run: {", "run: {group_jobs: 1.5, ", 1),
		"seed":         strings.Replace(unifiedAttached, "run: {", "run: {seed: 1.5, ", 1),
		"managed port": strings.Replace(valid, "client1: {profile:", "client1: {dummy_server_port: 12000.5, profile:", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(strings.NewReader(input)); err == nil {
				t.Fatal("fractional integer accepted")
			}
		})
	}
}
