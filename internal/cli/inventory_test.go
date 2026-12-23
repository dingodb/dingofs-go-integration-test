package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func runInventoryCLI(t *testing.T, success bool, args ...string) string {
	t.Helper()
	var out, stderr bytes.Buffer
	rc := Main(t.Context(), args, &out, &stderr)
	if (rc == 0) != success {
		t.Fatalf("%v: status %d, %s", args, rc, stderr.String())
	}
	return out.String() + stderr.String()
}

func TestInventoryCommands(t *testing.T) {
	dir := t.TempDir()
	for _, mode := range []string{"attached", "managed", "both", "cache"} {
		path := filepath.Join(dir, mode+".yaml")
		args := []string{"environment", "init", "--mode", mode, "--id", "demo", "--output", path}
		runInventoryCLI(t, true, args...)
		stat, err := os.Stat(path)
		if err != nil || stat.Mode().Perm() != 0600 {
			t.Fatal(stat, err)
		}
		before, _ := os.ReadFile(path)
		runInventoryCLI(t, false, args...)
		after, _ := os.ReadFile(path)
		if !bytes.Equal(before, after) {
			t.Fatal("existing file replaced")
		}
		runInventoryCLI(t, true, "validate", "--environment", path)
		summary := runInventoryCLI(t, true, "environment", "inspect", "--environment", path)
		if !strings.Contains(summary, `"id": "demo"`) || strings.Contains(summary, "tester@") {
			t.Fatal(summary)
		}
	}
	for _, id := range []string{"bad id", "a\nb"} {
		path := filepath.Join(dir, "invalid.yaml")
		runInventoryCLI(t, false, "environment", "init", "--id", id, "--mode", "both", "--output", path)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("invalid template written")
		}
	}
}

func TestInventoryDiffAndPlanExposeChangesWithoutCredentials(t *testing.T) {
	const input = "../../configs/environments/40-dingofs.yaml"
	dir := t.TempDir()
	secret := filepath.Join(dir, "controller-credential-reference")
	if err := os.WriteFile(filepath.Join(dir, "sshpass"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	b, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err = yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	env := doc["environment"].(map[string]any)
	env["hosts"].(map[string]any)["node40"].(map[string]any)["ssh_password_file"] = secret
	hosts := env["integration"].(map[string]any)["client"].(map[string]any)["hosts"].([]any)
	hosts[0], hosts[1] = hosts[1], hosts[0]
	b, err = yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "private.yaml")
	copyStorageCatalog(t, input, path)
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	failure := runInventoryCLI(t, false, "environment", "inspect", "--environment", path)
	if strings.Contains(failure, secret) || !strings.Contains(failure, "ssh_password_file") {
		t.Fatal("unsafe authentication diagnostic")
	}
	if err := os.WriteFile(secret, []byte("fixture-only\n"), 0600); err != nil {
		t.Fatal(err)
	}
	diff := runInventoryCLI(t, true, "environment", "diff", "--environment", input, "--other", path)
	if !strings.Contains(diff, "integration.client.hosts[0]") || !strings.Contains(diff, "ssh_password_file") {
		t.Fatal(diff)
	}
	base := []string{"plan", "--config", "../../configs/suites/consistency/namespace.yaml", "--suite", "smoke", "--environment", path}
	summary := runInventoryCLI(t, true, append(base, "--summary")...)
	if !strings.Contains(summary, "client1 → node41") || !strings.Contains(summary, "client2 → node40") || !strings.Contains(summary, "扣除预留后") {
		t.Fatal(summary)
	}
	raw := runInventoryCLI(t, true, append(base, "--dry-run")...)
	var parsed map[string]any
	if err = json.Unmarshal([]byte(raw), &parsed); err != nil || parsed["resource_preview"] == nil {
		t.Fatal("missing JSON preview", err)
	}
	info := runInventoryCLI(t, true, "environment", "inspect", "--environment", path)
	if strings.Contains(diff+summary+raw+info, secret) {
		t.Fatal("private path leaked")
	}
}

func TestInventoryInitCacheDefaultsAndPreview(t *testing.T) {
	const suite = "../../configs/suites/cache/member.yaml"
	path := filepath.Join(t.TempDir(), "cache.yaml")
	runInventoryCLI(t, true, "environment", "init", "--id", "lab", "--mode", "cache", "--output", path)
	b, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(b, []byte("    isolated:")) || bytes.Contains(b, []byte("    managed:")) || bytes.Contains(b, []byte("slot1")) || !bytes.Contains(b, []byte("members: [51381, 51382, 51383]")) {
		t.Fatal("unexpected cache template", err)
	}
	runInventoryCLI(t, true, "validate", "--config", suite, "--environment", path)
	base := []string{"plan", "--config", suite, "--suite", "integration", "--environment", path}
	out := runInventoryCLI(t, true, append(base, "--summary")...)
	for _, part := range []string{"选中 8 项", "member1 → node1", "192.0.2.10:51382", "/var/tmp/dingofs-test/cache/members/03"} {
		if !strings.Contains(out, part) {
			t.Errorf("missing %q in preview", part)
		}
	}
	raw := runInventoryCLI(t, true, append(base, "--dry-run")...)
	if !strings.Contains(raw, `"cache_members"`) || !strings.Contains(raw, "members-03") {
		t.Fatal("missing cache member bindings")
	}
}

func TestInventoryInitDerivesSuiteRequirements(t *testing.T) {
	const root = "../../configs/suites/"
	for _, tt := range []struct{ config, suite, required string }{
		{"cache/fill-policy", "smoke", "joint:"},
		{"cache/capacity", "privileged-integration", "workers:"},
		{"cache/member-lifecycle", "integration", "joint:"},
		{"consistency/namespace", "smoke", "node2"},
	} {
		out := filepath.Join(t.TempDir(), "env.yaml")
		runInventoryCLI(t, true, "environment", "init", "--id", "demo", "--config", root+tt.config+".yaml", "--suite", tt.suite, "--output", out)
		b, err := os.ReadFile(out)
		if err != nil || !strings.Contains(string(b), tt.required) {
			t.Error(tt.config, err)
		}
	}
	out := filepath.Join(t.TempDir(), "lab.yaml")
	args := []string{"environment", "init", "--id", "lab", "--config", root + "cache/member.yaml", "--suite", "integration", "--output", out}
	for _, extra := range [][]string{{"--cache-ports", "51001"}, {"--cache-ports", "51001,51001,51002"}, {"--cache-ip", "node1"}, {"--cache-work-root", "../unsafe"}, {"--cache-ports", "51001,51002,x"}} {
		runInventoryCLI(t, false, append(args, extra...)...)
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatal("file created for invalid resource request")
		}
	}
	runInventoryCLI(t, true, append(args, "--cache-host", "node50", "--cache-ip", "192.0.2.50", "--cache-ports", "52001,52002,52003", "--cache-work-root", "/mnt/disk1/cache")...)
	info := runInventoryCLI(t, true, "environment", "inspect", "--environment", out)
	for _, part := range []string{"node50", "192.0.2.50", "52002", "/mnt/disk1/cache/members/02"} {
		if !strings.Contains(info, part) {
			t.Error("missing", part)
		}
	}
}

func TestInventoryRunTemplates(t *testing.T) {
	const runs = "../../configs/runs/"
	for _, tc := range []struct {
		run      string
		expected []string
	}{
		{"smoke", []string{"borrowed:", "members: [\"192.0.2.20:50020\"", "node2"}},
		{"client/integration", []string{"attached:", "\n    client:", "\n      isolated:", "members: [51381, 51382, 51383]", "joint: [51384]"}},
		{"cache/capacity", []string{"capacity: [51381]", "workers:", "disk-control"}},
		{"full", []string{"members: [51381, 51382, 51383]", "joint: [51384]", "capacity: [51385]", "workers:", "borrowed:"}},
		{"release", []string{"capacity: [51385]", "borrowed:", "workers:"}},
	} {
		t.Run(tc.run, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "lab.yaml")
			run := runs + tc.run + ".yaml"
			runInventoryCLI(t, true, "environment", "init", "--id", "lab", "--run-file", run, "--output", out)
			b, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			for _, field := range tc.expected {
				if !strings.Contains(string(b), field) {
					t.Errorf("missing %s", field)
				}
			}
			for _, field := range []string{"\n    managed:", "isolated_pools", "group_prefix", "isolated_defaults", "node_ids", "slot1", "ssh_password", "10.220.32."} {
				if strings.Contains(string(b), field) {
					t.Errorf("unexpected %s", field)
				}
			}
			summary := runInventoryCLI(t, true, "environment", "inspect", "--summary", "--environment", out, "--run-file", run)
			if !strings.Contains(summary, "数量与归属检查通过") || strings.Contains(summary, "tester@") {
				t.Error(summary)
			}
		})
	}
}

func TestInventoryRunMissingResources(t *testing.T) {
	const runs = "../../configs/runs/"
	out := filepath.Join(t.TempDir(), "demo.yaml")
	runInventoryCLI(t, true, "environment", "init", "--mode", "cache", "--id", "lab", "--output", out)
	args := []string{"environment", "inspect", "--environment", out, "--run-file", runs + "full.yaml"}
	summary := runInventoryCLI(t, true, append(args, "--summary")...)
	for _, msg := range []string{"integration.remote_cache.isolated.ports.capacity", "integration.remote_cache.isolated.ports.joint", "worker_bindings.client-control", "worker_bindings.disk-control", "shared", "动态客户端需要 3 台主机"} {
		if !strings.Contains(summary, msg) {
			t.Error(msg, summary)
		}
	}
	raw := runInventoryCLI(t, true, args...)
	if !strings.Contains(raw, `"missing": [`) || !strings.Contains(raw, `"cache_capabilities"`) {
		t.Fatal(raw)
	}
	for _, tc := range []struct {
		run    string
		expect bool
	}{{"fault/process-fault", true}, {"fault/worker-process-fault", false}} {
		info := runInventoryCLI(t, true, "environment", "inspect", "--summary", "--environment", "../../configs/environments/40-dingofs.yaml", "--run-file", runs+tc.run+".yaml")
		if strings.Contains(info, "client.crash") != tc.expect {
			t.Fatal(info)
		}
	}
}

func TestInventoryRunRejectsConflicts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-written.yaml")
	args := []string{"environment", "init", "--id", "demo", "--run-file", "../../configs/runs/full.yaml", "--output", path}
	for _, extra := range [][]string{{"--config", "other", "--suite", "smoke"}, {"--cache-host", "invalid/host"}, {"--cache-ports", "51381,51382"}, {"--mode", "attached"}} {
		runInventoryCLI(t, false, append(args, extra...)...)
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("invalid template published")
		}
	}
	runInventoryCLI(t, false, "environment", "inspect", "--environment", "../../configs/environments/40-dingofs.yaml", "--config", "missing-suite")
}

func copyStorageCatalog(t *testing.T, src, dst string) {
	presets, err := filepath.Abs(filepath.Join(filepath.Dir(src), "..", "deployments"))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(presets, filepath.Join(filepath.Dir(dst), "..", "deployments")); err != nil {
		t.Fatal(err)
	}
	t.Helper()
	data, err := os.ReadFile(filepath.Join(filepath.Dir(src), "storage.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(dst), "storage.yaml"), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestInventoryLogicalWorkerTemplate(t *testing.T) {
	env := filepath.Join(t.TempDir(), "new.yaml")
	run := "../../configs/runs/full.yaml"
	runInventoryCLI(t, true, "environment", "init", "--id", "demo", "--run-file", run, "--output", env, "--cache-host", "newhost")
	raw, err := os.ReadFile(env)
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"client-control", "disk-control"} {
		if !strings.Contains(string(raw), `"`+role+`": "newhost"`) {
			t.Fatalf("missing %s alias", role)
		}
	}
	summary := runInventoryCLI(t, true, "environment", "inspect", "--environment", env, "--run-file", run, "--summary")
	if !strings.Contains(summary, "数量与归属检查通过") {
		t.Fatal(summary)
	}
}
