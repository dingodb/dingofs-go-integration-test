package report

import "testing"

func TestOnlyPublicComponentConfIsPortable(t *testing.T) {
	for _, raw := range []string{"conf: {arbitrary: private}", "conf: {log_v: invalid}", "conf: {log_v: {from_env: VAR}}", "base_config_overrides: {arbitrary: private}"} {
		if _, err := NewSource("worker.yaml", []byte(raw)).PortableYAML(); err == nil {
			t.Fatal("unsafe tuning in archive")
		}
	}
	if _, err := NewSource("worker.yaml", []byte("conf: {log_v: 2}")).PortableYAML(); err != nil {
		t.Fatal(err)
	}
}
