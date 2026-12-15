package runner

import (
	"maps"
	"path/filepath"
	"slices"
	"strconv"

	"dingofs-test/internal/report"
)

// Construct an offline preview from parsed options. Never copy raw argv,
// upgrades, grants or untrusted commands from an imported report.
func replayPlan(o Options, r report.Report) []string {
	if o.GroupName != "" || o.ResumeTasks != nil || !slices.ContainsFunc(r.Cases, report.CaseResult.NeedsDiagnosis) {
		return nil
	}
	args := []string{"plan", "--dry-run", "--failed-from", filepath.Join(r.Environment["output"], "report.json")}
	add := func(flag, value string) {
		if value != "" {
			args = append(args, flag, value)
		}
	}
	switch {
	case o.RunFile != "":
		add("--run-file", o.RunFile)
	case o.ConfigPath != "" && o.SuiteName != "":
		add("--config", o.ConfigPath)
		add("--suite", o.SuiteName)
		add("--tag", o.Tag)
		add("--environment-profile", o.EnvironmentProfile)
		for _, role := range slices.Sorted(maps.Keys(o.ClientProfiles)) {
			add("--client-profile", role+"="+o.ClientProfiles[role])
		}
	case o.Mount != "":
		add("--mount", o.Mount)
		add("--suite", o.SuiteName)
		add("--output", o.OutputDir)
		add("--seed", strconv.FormatUint(r.Seed, 10))
	default:
		return nil
	}
	add("--environment", o.EnvironmentPath)
	add("--case", o.CaseName)
	if o.FsyncExecution == "stages" {
		add("--fsync-execution", o.FsyncExecution)
	}
	if o.Timeout > 0 {
		add("--timeout", o.Timeout.String())
	}
	return args
}
