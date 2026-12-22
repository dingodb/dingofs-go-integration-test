package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

const directEnv = "configs/environments/40-dingofs-DingoStore.yaml"
const directCTO = "data.close_to_open_visibility"

func directQuery(t *testing.T, cmd string, want int) string {
	t.Helper()
	var out, log bytes.Buffer
	got := Main(t.Context(), strings.Fields(cmd), &out, &log)
	if got != want {
		t.Fatalf("%s: exit %d: %s", cmd, got, log.String())
	}
	if want != 0 {
		return log.String()
	}
	return out.String()
}

func TestDirectCaseSelection(t *testing.T) {
	attachedWorkspace(t)
	var profiles []caseProfile
	raw := directQuery(t, "cases profiles "+directCTO+" --format json", 0)
	if err := json.Unmarshal([]byte(raw), &profiles); err != nil {
		t.Fatal(err)
	}
	const local = "dual.local-read.stage-off"
	found := false
	for _, row := range profiles {
		if row.Profile == local && len(row.Sources) > 1 {
			if row.Sources[0].Suite != "cache-consistency" {
				t.Fatalf("source priority changed after file move: %v", row.Sources)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("missing references to shared local-read profile")
	}
	base := "plan --dry-run --environment " + directEnv + " --case "
	plan := func(args string) []requestItem {
		t.Helper()
		var p struct {
			Request requestCoverage `json:"request_coverage"`
		}
		if err := json.Unmarshal([]byte(directQuery(t, base+args, 0)), &p); err != nil {
			t.Fatal(err)
		}
		return p.Request.Required
	}
	if items := plan("cache.layered_path_isolation"); len(items) != 1 || items[0].Scenario == "" {
		t.Fatalf("single: %+v", items)
	}
	single := plan(directCTO + " --profile " + local)
	if len(single) != 1 || single[0].Profile != local || single[0].Case != directCTO {
		t.Fatalf("explicit: %+v", single)
	}
	seen := map[string]bool{}
	for _, item := range plan(directCTO + " --all-profiles") {
		if item.Case != directCTO || item.Scenario == "" || seen[item.Scenario] {
			t.Fatalf("invalid or repeated %+v", item)
		}
		seen[item.Scenario] = true
	}
	if len(seen) < 2 || !seen[single[0].Scenario] {
		t.Fatal("missing selected profile")
	}
	for _, cmd := range []string{base + directCTO, "run --environment " + directEnv + " --case " + directCTO} {
		if msg := directQuery(t, cmd, 2); !strings.Contains(msg, local) || !strings.Contains(msg, "--all-profiles") {
			t.Fatal(msg)
		}
	}
	for _, suffix := range []string{"--profile missing", "--profile a --all-profiles", "--profile a --environment-profile a", "--profile a --profile a", "--case data.overwrite", "--suite quick", "--upgrade", "--tag foo"} {
		if msg := directQuery(t, base+directCTO+" "+suffix, 2); msg == "" {
			t.Fatal(suffix)
		}
	}
	directQuery(t, "cases profiles unknown", 2)
}

func TestDirectCaseDuplicates(t *testing.T) {
	makeCandidate := func(profile, id string) caseCandidate {
		var c caseCandidate
		c.step.profile = profile
		c.step.Config = profile + ".yaml"
		c.scenario = id
		return c
	}
	a, b := makeCandidate("a", "one"), makeCandidate("b", "one")
	if steps, err := uniqueCaseSteps([]caseCandidate{a, a, b}, false); err != nil || len(steps) != 1 {
		t.Fatalf("aliases %v %v", steps, err)
	}
	if _, err := uniqueCaseSteps([]caseCandidate{a, makeCandidate("a", "different")}, true); err == nil {
		t.Fatal("same profile with different IDs")
	}
	b.worker = true
	if _, err := uniqueCaseSteps([]caseCandidate{a, b}, true); err == nil {
		t.Fatal("incompatible resource requirements")
	}
}

func TestDirectCaseExecutionPreflight(t *testing.T) {
	attachedWorkspace(t)
	opts := runner.Options{EnvironmentPath: directEnv, RequireSuite: true, FsyncExecution: "operations"}
	for _, id := range []string{"cache.layered_path_isolation", "cache.joint_remote_writeback_pending_restart"} {
		rows, err := indexedProfiles(id)
		if err != nil {
			t.Fatal(err)
		}
		steps, err := resolveCase(t.Context(), opts, id, rows, false)
		if err != nil {
			t.Fatal(err)
		}
		called := 0
		var out, log bytes.Buffer
		code := executeSequence(t.Context(), "run", opts, steps, &out, &log, false, func(_ context.Context, o runner.Options) (report.Report, error) {
			called++
			if o.ExpectedDigest == "" || len(o.BusinessCases) != 1 || o.BusinessCases[0] != id || o.EnvironmentProfile == "" || o.DryRun {
				t.Fatalf("unbound selection for %s", id)
			}
			return report.Report{SuiteComplete: true, Cases: []report.CaseResult{{ID: id, EnvironmentProfile: o.EnvironmentProfile, ScenarioID: steps[0].scenario, Status: report.Pass}}}, nil
		})
		if id == "cache.layered_path_isolation" {
			if called != 1 || !strings.Contains(out.String(), `"passed":1`) {
				t.Fatalf("execution count %d: %s", called, log.String())
			}
		} else if called != 0 || code != 2 || !strings.Contains(log.String(), "--allow-process-fault") {
			t.Fatalf("permission preflight: %d %d %s", called, code, log.String())
		}
	}
}
