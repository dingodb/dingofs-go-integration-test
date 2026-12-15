package configfile

import (
	"go.yaml.in/yaml/v3"
	"strings"
	"testing"
)

func TestBaseOverridesPreserveScalars(t *testing.T) {
	var overrides Overrides
	if err := yaml.Unmarshal([]byte("empty: ''\nzero: 0\noff_flag: false\nrate: 0.25\nlog_v: {from_env: NONEXISTENT_OVERRIDE_TEST_VAR}\n"), &overrides); err != nil {
		t.Fatal(err)
	}
	if _, err := overrides.Resolve("client2"); err == nil || !strings.Contains(err.Error(), "client2 override log_v") {
		t.Fatal(err)
	}
	t.Setenv("NONEXISTENT_OVERRIDE_TEST_VAR", "3")
	flags, err := overrides.Resolve("client2")
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"empty": "", "zero": "0", "off_flag": "false", "rate": "0.25", "log_v": "3"} {
		if value, ok := flags[key]; !ok || value != want {
			t.Errorf("%s = %q, present=%v", key, value, ok)
		}
	}
}
