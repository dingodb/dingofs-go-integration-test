package cli

import (
	"strings"
	"testing"
)

func TestDevIntegrationShortcuts(t *testing.T) {
	attachedWorkspace(t)
	const plan = "devtest plan --target 40-dingofs-DingoStore --summary "
	for _, tc := range []struct{ args, want string }{
		{"--case data.overwrite_visibility --profile dual.no-cache.stage-off", "1 个不同场景"},
		{"--case data.overwrite_visibility --all-profiles", "dual.local-read.stage-off"},
		{"--suite consistency/namespace#smoke", "套件 · smoke"},
		{"--suite filesystem/file", "套件 · integration"},
		{"--suite filesystem/attribute", "metadata-boundaries"},
		{"--run smoke", "data.fsync_visibility"},
		{"--run cluster40-diagnostics", "local-clients"},
	} {
		got := directQuery(t, plan+tc.args, 0)
		if !strings.Contains(got, tc.want) {
			t.Fatalf("%s: missing %s: %.380s", tc.args, tc.want, got)
		}
	}
	if !strings.Contains(directQuery(t, "devtest plan --run 16-tikv-regression --summary", 0), "16-tikv.yaml") {
		t.Fatal("missing bound environment")
	}
	for _, bad := range []string{
		"--run 16-tikv-regression",
		"--suite consistency/links-and-attributes", "--suite filesystem/file#bad",
		"--run ../outside", "--run smoke --run regular", "--run smoke --suite filesystem/file",
		"--run smoke --environment " + directEnv, "--case data.overwrite_visibility --profile p --all-profiles",
		"--case data.overwrite_visibility --profile p --attached", "--run smoke --run-file configs/runs/regular.yaml",
	} {
		directQuery(t, plan+bad, 2)
	}
}
