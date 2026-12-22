package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A developer with a single mount can select the local part of integration.
// Running the whole suite must still fail if the second client is absent.
func TestAttachedIntegrationBindsOnlyMatchingClients(t *testing.T) {
	env := filepath.Join(t.TempDir(), "one.yaml")
	if err := os.WriteFile(env, []byte(`environment:
  mode: attached
  driver: dingofs
  clients:
    instances: {client1: {mount: /mnt/test}}
`), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"plan", "--dry-run", "--config", "../../configs/suites/filesystem/existing-mounts.yaml", "--suite", "integration", "--environment", env}
	for _, tc := range []struct {
		filter []string
		count  int
	}{
		{[]string{"--environment-profile", "single-client"}, 6},
		{[]string{"--case", "fs.smoke"}, 1},
		{[]string{"--environment-profile", "single-client", "--tag", "xattr"}, 4},
	} {
		p, _ := testSelection(t, 0, append(args, tc.filter...)...)
		if p.DryRun.SelectedTasks != tc.count || p.DryRun.EstimatedInitialMounts != 0 || p.DryRun.Batches != 1 {
			t.Fatalf("%v: %+v", tc.filter, p.DryRun)
		}
		for _, item := range p.Items {
			if item.GroupID != "integration--single-client" || item.EnvironmentProfile != "single-client" {
				t.Fatalf("unexpected source for %s: %s", item.CaseID, item.GroupID)
			}
		}
	}
	for _, filters := range [][]string{nil, {"--environment-profile", "cross-client"}, {"--tag", "xattr"}} {
		_, msg := testSelection(t, 2, append(args, filters...)...)
		if !strings.Contains(msg, "client2") {
			t.Fatalf("missing resource for %v: %s", filters, msg)
		}
	}
}

func TestPlansBindResourcesByMode(t *testing.T) {
	const binding = "testdata/binding/"
	const legacy = "../config/testdata/legacy/"
	for _, tc := range []struct {
		config, env, suite, profile string
		tasks, mounts               int
	}{
		{"../../configs/suites/filesystem/existing-mounts", "../../configs/environments/16-TiKV", "smoke", "", 2, 0},
		{legacy + "local-managed", "", "smoke", "", 2, 1},
		{legacy + "local-managed", "", "integration", "", 4, 2},
		{binding + "ci-managed-filesystem", "", "smoke", "", 2, 1},
		{binding + "ci-managed-filesystem", "", "integration", "", 5, 3},
		{binding + "ci-managed-filesystem", "", "integration", "no-cache", 1, 1},
		{legacy + "writer-reader-attached", "", "integration", "", 2, 0},
		{binding + "dynamic-client-ports/suite", binding + "dynamic-client-ports/environment", "integration", "", 2, 4},
		{binding + "environment-suite", binding + "existing-environment", "attached", "", 2, 0},
		{binding + "environment-suite", binding + "existing-environment", "managed", "", 2, 1},
		{binding + "topology/suite", binding + "topology/environment", "integration", "", 5, 5},
		{binding + "topology/suite", binding + "topology/environment", "integration", "attached-multi", 2, 0},
		{binding + "topology/suite", binding + "topology/environment", "integration", "managed-remount", 1, 2},
	} {
		args := []string{"plan", "--dry-run", "--config", tc.config + ".yaml", "--suite", tc.suite}
		if tc.env != "" {
			args = append(args, "--environment", tc.env+".yaml")
		}
		if tc.profile != "" {
			args = append(args, "--environment-profile", tc.profile)
		}
		p, _ := testSelection(t, 0, args...)
		if p.DryRun.SelectedTasks != tc.tasks || p.DryRun.EstimatedInitialMounts != tc.mounts || p.DryRun.EstimatedFinalUnmounts != tc.mounts ||
			p.DryRun.InapplicableTasks != 0 || p.DryRun.UnmetRequiredSelections != 0 {
			t.Fatalf("%+v: %+v", tc, p.DryRun)
		}
		if tc.profile == "no-cache" && (p.Items[0].CaseID != "fs.smoke" || p.Items[0].EnvironmentProfile != "no-cache") {
			t.Fatalf("unexpected no-cache task: %+v", p.Items[0])
		}
	}
}

// The environment supplies the default mode. Pruning the managed batch
// must not lose its preset validation or impose its resources on the mount.
func TestInheritedAttachedModeStillChecksManagedReferences(t *testing.T) {
	src, err := os.ReadFile("testdata/binding/environment-suite.yaml")
	if err != nil {
		t.Fatal(err)
	}
	suite := strings.Replace(string(src), "    mode: attached\n", "", 1)
	if suite == string(src) {
		t.Fatal("missing explicit mode in example")
	}
	path := filepath.Join(t.TempDir(), "inherited.yaml")
	args := []string{"plan", "--dry-run", "--config", path, "--environment", "testdata/binding/existing-environment.yaml", "--suite", "attached"}
	if err := os.WriteFile(path, []byte(suite), 0600); err != nil {
		t.Fatal(err)
	}
	p, _ := testSelection(t, 0, args...)
	if p.DryRun.SelectedTasks != 2 || p.DryRun.EstimatedInitialMounts != 0 {
		t.Fatalf("unexpected inherited mode: %+v", p.DryRun)
	}
	bad := strings.Replace(suite, "profile: local", "profile: nonexistent", 1)
	if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
		t.Fatal(err)
	}
	_, msg := testSelection(t, 2, args...)
	if !strings.Contains(msg, "unknown client profile") {
		t.Fatalf("unchecked sibling reference: %s", msg)
	}
}
