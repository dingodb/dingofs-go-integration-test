package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"dingofs-test/internal/runner"
)

func TestSuiteFiltersCombineAndPreserveBatchIdentity(t *testing.T) {
	args := []string{"plan", "--dry-run", "--config", "../../configs/suites/consistency/close-to-open.yaml", "--suite", "close-to-open", "--environment", "../../configs/environments/40-dingofs-DingoStore.yaml", "--tag", "shrink", "--case", "data.close_to_open_shrink_visibility", "--environment-profile", "dual.local-read.stage-off", "--client-profile", "client1=local-read-cache-stage-off", "--client-profile", "client2=local-read-cache-stage-off"}
	var out, stderr bytes.Buffer
	if code := Main(context.Background(), args, &out, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	var p runner.PlanReport
	if err := json.Unmarshal(out.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Items) != 1 || p.Items[0].GroupID != "close-to-open--dual.local-read.stage-off" || p.Items[0].CaseID != "data.close_to_open_shrink_visibility" || p.Items[0].EnvironmentProfile != "dual.local-read.stage-off" || p.DryRun.SelectedTasks != 1 || p.SelectionScope != "suite-filter" || p.SuiteFilters == nil || p.SuiteFilters.ClientProfiles["client2"] != "local-read-cache-stage-off" {
		t.Fatalf("unexpected filtered plan: %+v", p)
	}
	for _, replace := range [][2]string{{"shrink", "absent-tag"}, {"dual.local-read.stage-off", "dual.no-cache.stage-on"}, {"client2=local-read-cache-stage-off", "client2=no-cache"}} {
		bad := slices.Clone(args)
		bad[slices.Index(bad, replace[0])] = replace[1]
		out.Reset()
		stderr.Reset()
		if code := Main(context.Background(), bad, &out, &stderr); code != 2 || !bytes.Contains(stderr.Bytes(), []byte("no tasks matching")) {
			t.Fatalf("filters did not intersect: %v: %d %s", replace, code, &stderr)
		}
	}
}

func TestSuiteFiltersRejectEmptyInvalidAndAmbiguousTargets(t *testing.T) {
	for _, command := range []string{"plan", "run"} {
		for _, filters := range [][]string{
			{"--tag="}, {"--environment-profile="}, {"--client-profile="}, {"--client-profile", "client1"},
			{"--client-profile", "=preset"}, {"--client-profile", "client1="}, {"--client-profile", "client1=x=y"},
			{"--client-profile", "client1=p", "--client-profile", "client1=q"}, {"--tag", "x", "--tag", "y"},
		} {
			var out bytes.Buffer
			args := append([]string{command, "--config", "/not-read", "--suite", "integration"}, filters...)
			if code := Main(context.Background(), args, &out, &out); code != 2 || bytes.Contains(out.Bytes(), []byte("no such file")) {
				t.Fatalf("%v: exit=%d output=%s", args, code, &out)
			}
		}
		for _, target := range [][]string{{"--mount", "/missing"}, {"--run-file", "/missing"}} {
			var out bytes.Buffer
			args := append([]string{command, "--tag", "data"}, target...)
			if code := Main(context.Background(), args, &out, &out); code != 2 || !bytes.Contains(out.Bytes(), []byte("require one --config and --suite")) {
				t.Fatalf("%v: exit=%d output=%s", args, code, &out)
			}
		}
	}
}

func TestProfileOnlySelectsCompatibleTasksAndExplainsExclusions(t *testing.T) {
	base := []string{"plan", "--dry-run", "--config", "../../configs/suites/cache/read-path.yaml", "--suite", "cache-read-path", "--environment", "../../configs/environments/40-dingofs-DingoStore.yaml", "--environment-profile", "single.no-cache.stage-on"}
	for _, tc := range []struct {
		caseID         string
		code, selected int
	}{{"", 0, 3}, {"cache.local_disk_read", 2, 0}} {
		args := slices.Clone(base)
		if tc.caseID != "" {
			args = append(args, "--case", tc.caseID)
		}
		var out, stderr bytes.Buffer
		if code := Main(context.Background(), args, &out, &stderr); code != tc.code {
			t.Fatalf("%+v: code=%d stderr=%s", tc, code, &stderr)
		}
		var p runner.PlanReport
		if err := json.Unmarshal(out.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
		if p.DryRun == nil || p.DryRun.SelectedTasks != tc.selected || p.DryRun.InapplicableTasks == 0 || (p.DryRun.UnmetRequiredSelections > 0) != (tc.selected == 0) {
			t.Fatalf("incorrect profile applicability: %+v", p.DryRun)
		}
	}
}

func TestSuiteYAMLAndCLIShareCatalogTags(t *testing.T) {
	path := filepath.Join(t.TempDir(), "by-tag.yaml")
	src := `version: 4
environment: {mode: attached, driver: dingofs, clients: {instances: {client1: {mount: /not-mounted}}}}
environment_profiles: {base: {clients: {client1: {}}}}
suites: {integration: {run_on_profiles: all, tags: [read-write]}}
`
	if err := os.WriteFile(path, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Main(context.Background(), []string{"plan", "--dry-run", "--config", path, "--suite", "integration", "--tag", "read-write", "--case", "fs.smoke"}, &stdout, &stderr)
	if code != 0 || !bytes.Contains(stdout.Bytes(), []byte(`"CaseID":"fs.smoke"`)) {
		t.Fatalf("catalog tag did not select fs.smoke: %d %s", code, &stderr)
	}
}
