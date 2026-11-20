package config

import (
	"strings"
	"testing"
)

func TestFilesystemLifecycleConfig(t *testing.T) {
	const existing = `  filesystem: {mode: existing, name: testfs}`
	for _, tc := range []struct {
		setting string
		bad     bool
	}{
		{`{mode: existing, name: testfs}`, false},
		{`{mode: create, name_prefix: test-prefix, s3: {endpoint: http://s3, bucket: test, access_key: inline-ak, secret_key: inline-sk}}`, false},
		{`{mode: create, dingo_binary: /opt/dingo, s3: {endpoint: http://s3, bucket: test, access_key_env: S3_AK, secret_key_env: S3_SK}}`, true},
		{`{mode: create, dingo_binary: /opt/dingo, s3: {endpoint: http://s3, bucket: test, access_key: inline-ak}}`, true},
		{`{mode: auto, dingo_binary: /opt/dingo}`, true},
		{`{mode: create, dingo_binary: /opt/dingo}`, true},
		{`{mode: existing, name: testfs, dingo_binary: /opt/dingo}`, true},
		{`{mode: existing, name: testfs, timeout: 0s}`, true},
	} {
		cfg, err := Load(strings.NewReader(strings.Replace(valid, existing, "  filesystem: "+tc.setting, 1)))
		if (err != nil) != tc.bad {
			t.Fatalf("%s: %v", tc.setting, err)
		}
		if !tc.bad && cfg.Groups[0].FilesystemLifecycle == nil {
			t.Fatal("policy lost")
		}
	}
}

func TestUnifiedFilesystemObject(t *testing.T) {
	cfg, err := Load(strings.NewReader(valid))
	if err != nil {
		t.Fatalf("unified filesystem object rejected: %v", err)
	}
	if got := cfg.Groups[0].FilesystemLifecycle.DingoBinary; got != "/opt/dingo" {
		t.Fatalf("environment dingo_binary not injected into runtime policy: %q", got)
	}
}

func TestLegacyFilesystemSchemasAreRejected(t *testing.T) {
	object := "  filesystem: {mode: existing, name: testfs}"
	for _, legacy := range []string{
		"  filesystem: testfs",
		"  filesystem_lifecycle: {mode: existing, dingo_binary: /opt/dingo}",
		object + "\n  filesystem_lifecycle: {mode: existing, dingo_binary: /opt/dingo}",
	} {
		input := strings.Replace(valid, object, legacy, 1)
		if _, err := Load(strings.NewReader(input)); err == nil {
			t.Fatalf("accepted legacy filesystem schema: %s", legacy)
		}
	}
}

func TestCreateFilesystemUsesExplicitLifecyclePrefix(t *testing.T) {
	input := strings.Replace(valid, "  filesystem: {mode: existing, name: testfs}", "  filesystem: {mode: create, name_prefix: test-prefix, s3: {endpoint: http://s3, bucket: test, access_key: inline-ak, secret_key: inline-sk}}", 1)
	cfg, err := Load(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Groups[0].Filesystem != "" || cfg.Groups[0].FilesystemLifecycle.NamePrefix != "test-prefix" {
		t.Fatalf("ambiguous create identity: %+v", cfg.Groups[0])
	}
}

func TestCreateFilesystemRejectsName(t *testing.T) {
	input := strings.Replace(valid, "  filesystem: {mode: existing, name: testfs}", "  filesystem: {mode: create, name: forbidden, name_prefix: test-prefix, s3: {endpoint: http://s3, bucket: test, access_key: inline-ak, secret_key: inline-sk}}", 1)
	if _, err := Load(strings.NewReader(input)); err == nil {
		t.Fatal("accepted both top-level filesystem and create name_prefix")
	}
}

func TestFilesystemPolicyDoesNotLeakIntoAttachedGroups(t *testing.T) {
	input := valid
	input = strings.Replace(input, "instances: {client1: {}", "instances: {client1: {mount: /tmp/mount}", 1)
	input = strings.Replace(input, "groups:\n", "groups:\n  attached:\n    mode: attached\n    clients:\n      client1: {mount: /tmp/mount}\n    cases: [fs.smoke]\n", 1)
	cfg, err := Load(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range cfg.Groups {
		if g.Mode == "attached" && g.FilesystemLifecycle != nil {
			t.Fatal("managed policy leaked into attached group")
		}
	}
}

func TestFilesystemPolicyRejectsAttachedOnlyExplicitMode(t *testing.T) {
	input := valid
	input = strings.Replace(input, "  local:\n    clients:", "  local:\n    mode: attached\n    clients:", 1)
	input = strings.Replace(input, `client1: {profile: "test:local-read-on"}`, `client1: {mount: /tmp/mount}`, 1)
	if _, err := Load(strings.NewReader(input)); err == nil {
		t.Fatal("accepted unused managed filesystem policy")
	}
}

func TestAttachedConfigNeedsOnlyMountNotFilesystem(t *testing.T) {
	cfg, err := Load(strings.NewReader(`version: 3
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /mnt/dingofs}}}}
groups:
  attached:
    clients:
      client1: {}
    cases: [fs.smoke]
run: {output: /tmp/attached-results}
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 1 || cfg.Groups[0].Filesystem != "" || cfg.Groups[0].FilesystemLifecycle != nil || cfg.Groups[0].AllowNonDingoFS {
		t.Fatalf("unexpected attached requirements: %+v", cfg.Groups)
	}
}
