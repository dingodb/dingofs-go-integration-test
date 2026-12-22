package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/runner"
)

const draftExample = "../../docs/case-authoring/repeated_read.yaml"
const draftEnv = "../../configs/environments/40-dingofs-DingoStore.yaml"

// Keep the tests valid if the example is promoted to the embedded catalog.
func draftFile(t *testing.T, size string) string {
	t.Helper()

	b, err := os.ReadFile(draftExample)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "draft.yaml")
	raw := strings.NewReplacer("data.repeated_read", "test.draft_read", "32KiB", size).Replace(string(b))
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDraftPlanAndIsolation(t *testing.T) {
	// Concurrent commands may use the same ID for different drafts.
	for _, size := range []string{"32KiB", "48KiB"} {
		t.Run(size, func(t *testing.T) {
			t.Parallel()
			path := draftFile(t, size)
			code, text := runCLI("cases", "plan", "--file", path, "--profile", "single.no-cache.stage-off", "--environment", draftEnv, "--describe")
			var p runner.PlanReport
			if code != 0 || json.Unmarshal([]byte(text), &p) != nil || p.SelectionScope != "draft" || p.DryRun == nil || p.DryRun.SelectedTasks != 1 || len(p.Items) != 1 {
				t.Fatal(code, text)
			}
			item := p.Items[0]
			if item.CaseID != "test.draft_read" || item.Parameters["version_size"] != size || len(item.Steps) != 4 || item.Steps[2].ID != "read-v1-2" || item.EnvironmentProfile != "single.no-cache.stage-off" {
				t.Fatal(item)
			}
			if _, ok := cases.Lookup(item.CaseID); ok {
				t.Fatal("draft leaked into embedded catalog")
			}
		})
	}
}

func TestDraftPreflight(t *testing.T) {
	data, err := os.ReadFile("../cases/definitions/data/overwrite_visibility.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "dual.yaml")
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), "data.overwrite_visibility", "test.new_visibility", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		file, profile, want string
		code                int
	}{
		{path, "dual.no-cache.stage-on", "test.new_visibility", 0},
		{path, "single.no-cache.stage-off", "client2", 2},
		{draftFile(t, "32KiB"), "missing.profile", "unknown profile", 2},
		{"../cases/definitions/data/overwrite_visibility.yaml", "dual.no-cache.stage-on", "already registered", 2},
		{"../cases/definitions/data/fsync_visibility.yaml", "dual.no-cache.stage-on", "dedicated workflow", 2},
	} {
		code, text := runCLI("cases", "plan", "--file", tc.file, "--profile", tc.profile, "--environment", draftEnv, "--summary")
		if code != tc.code || !strings.Contains(text, tc.want) {
			t.Errorf("%+v: %d %s", tc, code, text)
		}
	}
	for _, flag := range []string{"--allow-process-fault", "--upgrade", "--allow-filesystem-control", "--allow-disk-fixture", "--run-file", "--profile"} {
		code, _ := runCLI("cases", "run", "--file", draftExample, "--profile", "single.no-cache.stage-off", "--environment", "missing.yaml", flag, "other")
		if code != 2 {
			t.Fatal(flag, code)
		}
	}
}

func TestCaseIntegrationCheck(t *testing.T) {
	code, text := runCLI("cases", "check", "--root", "../..", "data.fsync_visibility")
	if code != 0 || !strings.Contains(text, "consistency") || !strings.Contains(text, "[通过] release") {
		t.Fatal(code, text)
	}
	code, text = runCLI("cases", "check", "--root", "../..", "--file", draftFile(t, "32KiB"))
	if code != 2 {
		t.Fatal(code, text)
	}
	for _, name := range []string{"用例目录", "模块归属", "Suite", "full", "release"} {
		if !strings.Contains(text, "[待处理] "+name) {
			t.Fatal(text)
		}
	}
}
