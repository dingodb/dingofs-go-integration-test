package config

import (
	"strings"
	"testing"
)

func TestMutableControlConfiguration(t *testing.T) {
	good := strings.Replace(valid, "  dingo_binary: /opt/dingo", "  mutable_test_filesystem: true\n  dingo_binary: /opt/dingofs/control", 1)
	cfg, err := Load(strings.NewReader(good))
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Groups[0].MutableTestFilesystem || cfg.Groups[0].DingoBinary != "/opt/dingofs/control" {
		t.Fatalf("control config lost: %+v", cfg.Groups[0])
	}
	for name, input := range map[string]string{
		"mutable without tool": strings.Replace(valid, "  dingo_binary: /opt/dingo", "  mutable_test_filesystem: true", 1),
		"relative tool":        strings.Replace(valid, "  dingo_binary: /opt/dingo", "  mutable_test_filesystem: true\n  dingo_binary: control", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(strings.NewReader(input)); err == nil {
				t.Fatal("invalid control configuration accepted")
			}
		})
	}
}

func TestDingoBinaryInventoryDoesNotGrantPermission(t *testing.T) {
	input := strings.Replace(valid, "  dingo_binary: /opt/dingo", "  dingo_binary: /opt/control", 1)
	cfg, err := Load(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Groups[0].MutableTestFilesystem || cfg.Groups[0].DingoBinary != "/opt/control" {
		t.Fatal("tool inventory became permission")
	}
}

func TestControlToolMigrationError(t *testing.T) {
	input := strings.Replace(valid, "  mds:", "  control_tool: /old/control\n  mds:", 1)
	if _, err := Load(strings.NewReader(input)); err == nil || !strings.Contains(err.Error(), "environment.dingo_binary") {
		t.Fatalf("expected migration error, got %v", err)
	}
}
