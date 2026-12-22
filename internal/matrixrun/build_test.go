package matrixrun

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"dingofs-test/internal/config"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

func TestMatrixSparseSelection(t *testing.T) {
	a, b := Pair{"a", "p"}, Pair{"b", "q"}
	source := config.MatrixSource{Suite: "s"}
	src := map[config.MatrixSource][]Pair{source: {a, b}}
	all := config.MatrixNames{}
	names := func(ids ...string) config.MatrixNames { return config.MatrixNames{Names: ids} }
	rule := func(cases, profiles config.MatrixNames) config.MatrixSelection {
		return config.MatrixSelection{MatrixSource: source, Cases: cases, Profiles: profiles}
	}
	selectRules := func(rules ...config.MatrixSelection) (pairSet, error) {
		return selectPairs(src, rules)
	}
	got, err := selectRules(rule(all, all))
	if err != nil || len(got) != 2 || !got[a] || !got[b] {
		t.Fatalf("sparse selection %v %v", got, err)
	}
	got, err = selectRules(rule(all, names("q")))
	if err != nil || len(got) != 1 || !got[b] {
		t.Fatalf("profile selection %v %v", got, err)
	}
	for _, rules := range [][]config.MatrixSelection{
		{rule(names("a", "b"), names("p", "q"))},
		{rule(names("a", "typo"), all)},
		{rule(all, names("p", "typo"))},
		{rule(all, all), rule(names("b"), all)},
		{{MatrixSource: config.MatrixSource{Suite: "missing"}, Cases: all, Profiles: all}},
	} {
		if _, err := selectRules(rules...); err == nil {
			t.Errorf("accepted invalid selection %+v", rules)
		}
	}
	src[config.MatrixSource{Suite: "duplicate"}] = []Pair{a}
	if _, err = selectPairs(src, []config.MatrixSelection{rule(all, all)}); err == nil {
		t.Fatal("duplicate source accepted")
	}
}

func TestMatrixOnlyRequiredCounts(t *testing.T) {
	a, b := Pair{"a", "p"}, Pair{"a", "q"}
	ref := map[Pair]string{a: "1", b: "2"}
	subtract := func(ids map[string]bool) ([]Pair, error) {
		return new(Coverage).subtract([]Pair{a, b}, pairSet{a: true, b: true}, ref, baseline{required: ids})
	}
	if extra, err := subtract(map[string]bool{"1": true}); err != nil || !slices.Equal(extra, []Pair{b}) {
		t.Fatalf("extra %v %v", extra, err)
	}
	if _, err := subtract(map[string]bool{"1": false}); err == nil {
		t.Fatal("observation counted or duplicated")
	}
	if _, err := compile(&config.MatrixManifest{}, nil); err == nil {
		t.Fatal("empty supplement accepted")
	}
	item := runner.PlanItem{CaseID: "a", EnvironmentProfile: "p", ScenarioID: "1", Applicability: "PENDING_PROBE"}
	plan := runner.PlanReport{Items: []runner.PlanItem{item}, DryRun: &runner.DryRunSummary{SelectedTasks: 1}}
	if _, err := verify(plan, []Pair{a}, ref); err != nil {
		t.Fatal(err)
	}
	if _, err := verify(plan, []Pair{b}, ref); err == nil {
		t.Fatal("wrong pair accepted")
	}
	if _, err := verify(plan, []Pair{a}, map[Pair]string{a: "changed"}); err == nil {
		t.Fatal("ID drift accepted")
	}
	for _, status := range []string{"SKIP", "BLOCKED"} {
		plan.Items[0].Applicability = status
		if _, _, err := scenarios(plan); err == nil {
			t.Fatalf("%s accepted", status)
		}
	}
	plan.Items = []runner.PlanItem{item, item}
	plan.DryRun.SelectedTasks = 2
	if _, _, err := scenarios(plan); err == nil {
		t.Fatal("duplicate item accepted")
	}
}

// Exercise the real run path up to the last hook before environment access.
func TestMatrixRunPreAcquire(t *testing.T) {
	root, err := filepath.Abs("../../configs")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	ctx := context.Background()
	stop := errors.New("stop before lease")
	o := runner.Options{RunFile: filepath.Join(root, "runs/cache/pr.yaml"),
		EnvironmentPath: filepath.Join(root, "environments/40-dingofs-DingoStore.yaml"),
		BeforeAcquire:   func(string, string) error { return stop }}
	coverage, err := Resolve(ctx, &o)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := o.MatrixRun.Load(o.RunFile, o.EnvironmentPath)
	if err != nil {
		t.Fatal(err)
	}
	archived := map[string]bool{}
	for _, src := range cfg.SuiteSources {
		archived[filepath.Base(src.Path)] = true
	}
	for _, name := range []string{"resolved-suite.yaml", "smoke.yaml", "visibility.yaml", "close-to-open.yaml"} {
		if !archived[name] {
			t.Fatalf("missing input %s", name)
		}
	}
	if archived["read-write.yaml"] {
		t.Fatal("two-client PR resolved the unused three-client source")
	}
	result, err := runner.Run(ctx, o)
	if !errors.Is(err, stop) || result.SelectionDigest != o.ExpectedDigest || result.SelectionScope != "run-file" || len(result.Cases) != len(coverage.Targets)-coverage.Covered {
		t.Fatalf("selection changed on run: %v, %d cases", err, len(result.Cases))
	}
	o.ExpectedDigest = "mismatched"
	if _, err = runner.Run(ctx, o); err == nil || errors.Is(err, stop) {
		t.Fatal("changed plan reached acquisition")
	}
}

func TestInlineRunImports(t *testing.T) {
	root := t.TempDir()
	m := &config.MatrixManifest{}
	m.Source.Path = filepath.Join(root, "runs", "cache", "example.yaml")
	src := config.MatrixSource{Config: filepath.Join(root, "suites", "data", "io.yaml"), Suite: "read"}
	add := func(y string) error { return addImports(m, src, report.NewSource(src.Config, []byte(y))) }
	if err := add(`profile_files: [../../profiles/base.yaml]
environment_profiles_file: ../../profiles/unused.yaml
suites:
  read:
    environment_profiles_file: ../../profiles/shared.yaml
`); err != nil {
		t.Fatal(err)
	}
	src.Config = filepath.Join(root, "suites", "second.yaml")
	if err := add(`profile_files: [../profiles/base.yaml, ../profiles/extra.yaml]
environment_profiles_file: ../profiles/shared.yaml
`); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.EnvironmentProfiles, []string{"../../profiles/shared.yaml"}) || !slices.Equal(m.ProfileFiles, []string{"../../profiles/base.yaml", "../../profiles/extra.yaml"}) {
		t.Fatalf("unexpected imports %s %v", m.EnvironmentProfiles, m.ProfileFiles)
	}
	if err := add("environment_profiles_files: [../profiles/shared.yaml, ../profiles/other.yaml]"); err != nil || !slices.Equal(m.EnvironmentProfiles, []string{"../../profiles/shared.yaml", "../../profiles/other.yaml"}) {
		t.Fatal(err, m.EnvironmentProfiles)
	}
	if err := add("environment_profiles_file: other.yaml\nenvironment_profiles_files: [other.yaml]"); err == nil {
		t.Fatal("mixed import syntax")
	}
}
