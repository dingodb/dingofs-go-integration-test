package config

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"dingofs-test/internal/drivers/posix"
)

const devSingle = "../../configs/suites/filesystem/existing-mounts.yaml"
const devDual = "../../configs/suites/filesystem/existing-mounts.yaml"

func TestDevMountProjection(t *testing.T) {
	p := filepath.Join(t.TempDir(), "inventory.yaml")
	input := devInventoryFixture + "  lock: {directory: /srv/shared-locks}\n  cleanup_timeout: 70s\n"
	if err := os.WriteFile(p, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	mounts := []DevMount{{"first", "/mnt/test"}, {"second", "/mnt/test"}}
	target, err := NewDevMountTarget(p, mounts)
	if err != nil {
		t.Fatal(err)
	}
	mounts[0].Path = "/changed"
	if !target.Attached() || target.ID != "test" || target.Binary != "" || target.SHA256 != "" {
		t.Fatal("expected only borrowed mounts")
	}
	for _, v := range []string{"fixture-", "mds:6900", "s3:9000", "/stable", "/data/work", "test@outsider"} {
		if bytes.Contains(target.snapshot, []byte(v)) {
			t.Errorf("projected unrelated inventory setting %q", v)
		}
	}
	if got, err := os.ReadFile(p); err != nil || string(got) != input {
		t.Fatal("mutated inventory")
	}
	if err := os.WriteFile(p, []byte("changed: true"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := target.Load(devDual, "quick", p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Groups) != 1 || cfg.EnvironmentLock.ID != "test" || cfg.EnvironmentLock.Directory != "/srv/shared-locks" {
		t.Fatal("lost group or environment lock")
	}
	for _, g := range append(cfg.Groups, cfg.GroupCandidates[cfg.Groups[0].ID]...) {
		if g.Mode != "attached" || g.Lifecycle.CleanupTimeout != 70*time.Second || g.FilesystemLifecycle != nil || len(g.CacheResources) != 0 || g.ClientBinary != "" || len(g.MDS) != 0 || g.MutableTestFilesystem {
			t.Fatal("unexpected resource management")
		}
		if len(g.Clients) != 2 || g.Clients[0].Mount != "/mnt/test" || g.Clients[0].Host != "test@first" || g.Clients[1].Host != "test@second" || g.Clients[1].SSHPort != 2022 || g.Clients[1].ClientBinary != "" {
			t.Fatal("changed mount or SSH binding")
		}
		if g.ValidateAttachedMount(posix.Identity{FSType: "ext4", Source: "/dev/sda1", Root: "/"}) == nil {
			t.Fatal("accepted unrelated filesystem")
		}
	}
	if _, err := target.Load(devSingle, "smoke", p, nil); err == nil {
		t.Fatal("accepted one role for two mounts")
	}
}

func TestDevMountValidation(t *testing.T) {
	p := "testdata/legacy/dev-selftest-attached.yaml"
	for _, mounts := range [][]DevMount{
		nil, {{Path: "relative"}}, {{Path: "/"}}, {{Path: "/a/../b"}}, {{Path: "/x\ny"}},
		{{Path: "/x"}, {Path: "/x"}}, {{Path: "/a"}, {Path: "/b"}, {Path: "/c"}},
		{{Worker: "tester@node16.example.org", Path: "/mnt/test"}},
	} {
		if _, err := NewDevMountTarget(p, mounts); err == nil {
			t.Errorf("accepted %q", mounts)
		}
	}
	p = "../../configs/environments/16-tikv.yaml"
	target, err := NewDevMountTarget(p, []DevMount{{Path: "/mnt/new"}})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := target.Load(devSingle, "smoke", p, nil)
	if err != nil {
		t.Fatal(err)
	}
	g := cfg.Groups[0]
	valid := posix.Identity{FSType: "fuse.dingofs", Source: g.ExpectedMountSource, Root: g.ExpectedMountRoot}
	if !strings.HasPrefix(valid.Source, "DingoFS:") || g.ValidateAttachedMount(valid) != nil || g.Clients[0].Host != "" || g.Clients[0].Mount != "/mnt/new" {
		t.Fatal("missing local mount or source constraint")
	}
	valid.Source += "-other"
	if g.ValidateAttachedMount(valid) == nil {
		t.Fatal("accepted unexpected source")
	}
	valid.Source, valid.Root = g.ExpectedMountSource, "/other-root"
	if g.ValidateAttachedMount(valid) == nil {
		t.Fatal("accepted unexpected root")
	}
}

func TestDevMountCoverageMatchesPublishedSuites(t *testing.T) {
	full, err := LoadSelectionEnvironmentFile("../../configs/suites/filesystem/existing-mounts.yaml", "", "integration", "../../configs/environments/16-tikv.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(full.Groups) != 2 || full.Groups[1].TestSubdir != "dingofs-test-qa" || !full.Groups[1].CrossHostPermissionsExplicit {
		t.Fatal("formal integration lost cross-host controls")
	}
	inventory := "testdata/legacy/dev-selftest.yaml"
	binary, err := NewDevTarget(inventory, "", strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path, fast string
		mounts     []DevMount
	}{
		{devSingle, "smoke", []DevMount{{Path: "/mnt/x"}}},
		{devDual, "quick", []DevMount{{Path: "/mnt/x"}, {Path: "/mnt/y"}}},
	} {
		target, err := NewDevMountTarget(inventory, tc.mounts)
		if err != nil {
			t.Fatal(err)
		}
		short, err := binary.Load("../../configs/runs/selftest/"+tc.fast+".yaml", tc.fast, inventory, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string][]string{tc.fast: short.Groups[0].Cases}
		for _, g := range full.Groups {
			if len(g.Clients) == len(tc.mounts) {
				want["integration"] = append(want["integration"], g.Cases...)
			}
		}
		for _, suite := range []string{tc.fast, "integration"} {
			got, err := target.Load(tc.path, suite, inventory, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Groups) == 1 && (got.Groups[0].TestSubdir != "" || got.Groups[0].CrossHostPermissionsExplicit) {
				t.Fatal("borrowed mounts inherited formal cross-host grants")
			}
			if len(got.Groups) != 1 || len(want[suite]) == 0 || !slices.Equal(got.Groups[0].Cases, want[suite]) {
				t.Errorf("%s %s has drifted from published coverage", tc.path, suite)
			}
		}
	}
}

func TestAttachedDefaultRoles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "env.yaml")
	const base = devInventoryFixture + `  attached:
    expected_mount: {source: "DingoFS:demo", root: /}
    clients:
      client1: {host: first, mount: /mnt/a, cache_metrics_port: 10861}
      client2: {host: second, mount: /mnt/b, cache_metrics_port: 10862}
devtest:
  attached:
    writer: {host: second, mount: /mnt/b}
    reader: {host: first, mount: /mnt/a}
`
	for _, q := range []struct{ from, to, want string }{
		{"", "", ""},
		{"reader: {host: first, mount: /mnt/a}", "", "reader"},
		{"writer: {host: second", "writer: {host: unknown", "writer"},
		{"reader: {host: first, mount: /mnt/a}", "reader: {host: second, mount: /mnt/b}", "distinct"},
		{"reader: {host: first, mount: /mnt/a}", "reader: {host: first, mount: /data}", "work root"},
	} {
		if err := os.WriteFile(path, []byte(strings.Replace(base, q.from, q.to, 1)), 0600); err != nil {
			t.Fatal(err)
		}
		target, err := NewAttachedPair(path)
		if q.want != "" {
			if err == nil || !strings.Contains(err.Error(), q.want) {
				t.Errorf("want %s, got %v", q.want, err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := target.Load(devDual, "integration", path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if clients := cfg.Groups[0].Clients; clients[1].CacheMetricsPort != 10861 || clients[0].CacheMetricsPort != 10862 {
			t.Errorf("unexpected writer/reader ports %d/%d", clients[0].CacheMetricsPort, clients[1].CacheMetricsPort)
		}
		pair := target.MountPair()
		if pair == nil || pair.Writer.Host != "second" || pair.Reader.Host != "first" || pair.ExpectedSource != "DingoFS:demo" {
			t.Fatal(pair)
		}
	}
}

func TestStandaloneDevPairInventory(t *testing.T) {
	if err := ValidateInventory("testdata/legacy/dev-selftest-attached.yaml"); err != nil {
		t.Fatal(err)
	}
}

func TestSameHostRegressionReusesBorrowedCases(t *testing.T) {
	const inventory = "testdata/legacy/dev-selftest.yaml"
	const runs = "../../configs/runs/selftest/"
	dev, err := NewDevTarget(inventory, "", strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	pair, err := NewDevMountTarget(inventory, []DevMount{{Path: "/mnt/a"}, {Path: "/mnt/b"}})
	if err != nil {
		t.Fatal(err)
	}
	load := func(name string) []string {
		t.Helper()
		cfg, err := dev.Load(runs+name+".yaml", name, inventory, nil)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, g := range cfg.Groups {
			for _, id := range g.Cases {
				if slices.Contains(ids, id) {
					t.Fatalf("%s repeats %s", name, id)
				}
				ids = append(ids, id)
			}
		}
		return ids
	}
	for name, attached := range map[string]string{"quick": "quick", "regression": "integration"} {
		got, err := dev.Load(runs+name+".yaml", name, inventory, nil)
		if err != nil {
			t.Fatal(err)
		}
		want, err := pair.Load(devDual, attached, inventory, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Groups) != 1 || len(want.Groups) != 1 {
			t.Fatal("expected one batch per topology")
		}
		a, b := got.Groups[0], want.Groups[0]
		if !slices.Equal(a.Cases, b.Cases) || len(a.Cases) == 0 || a.ConsistencyContract != b.ConsistencyContract || a.ConsistencyWindow != b.ConsistencyWindow {
			t.Fatalf("%s coverage or contract diverged: %v vs %v", name, a.Cases, b.Cases)
		}
		if len(a.Clients) != 2 || a.Clients[0].Host != a.Clients[1].Host || a.Mode != "managed" || a.FilesystemLifecycle == nil || b.Mode != "attached" || b.FilesystemLifecycle != nil || b.CrossHostPermissionsExplicit {
			t.Fatal("resource lifecycle changed during case reuse")
		}
	}
	extended := load("extended")
	for _, id := range append(load("full"), load("regression")...) {
		if !slices.Contains(extended, id) {
			t.Errorf("missing %s in extended", id)
		}
	}
}
