package runner

import (
	"fmt"
	"path/filepath"
	"strings"

	"dingofs-test/internal/environment"
	"dingofs-test/internal/report"
)

func executionInfo(o Options, cfg environment.Config, id string) report.RunInfo {
	lock, _ := lockSpec(cfg, o)
	info := report.RunInfo{
		RunLabel: o.RunName, RunType: o.RunType, ExecutionID: o.ExecutionID, TaskID: o.TaskID,
		Batch: o.Batch, Batches: o.Batches, AttemptKind: o.AttemptKind, RunEnvironment: lock.ID,
	}
	info.KeepReport = o.KeepReport || cfg.KeepReport
	if info.ExecutionID == "" {
		info.ExecutionID = id
	}
	if info.RunEnvironment == "" && cfg.EnvironmentSource.Path != "" {
		info.RunEnvironment = stem(cfg.EnvironmentSource.Path)
	}
	if info.RunEnvironment == "" && o.Mount != "" {
		info.RunEnvironment = "local-dev"
	}
	if p := cfg.PriorReport; p != nil {
		prior := p.RunInfo
		prior.NormalizeLegacyType()
		info.KeepReport = info.KeepReport || prior.KeepReport
		info.Retry = p.Retry + 1
		info.RootRun = p.RootRun
		if info.RootRun == "" {
			info.RootRun = p.RunID
		}
		if info.RunLabel == "" {
			info.RunLabel = p.RunLabel
		}
		if info.RunType == "" {
			info.RunType = prior.RunType
		}
	}
	if info.RunLabel == "" {
		switch {
		case o.SequenceSource.Path != "" && o.Batch > 0:
			info.RunLabel = fmt.Sprintf("%s-b%02d", stem(o.SequenceSource.Path), o.Batch)
		case o.RunFile != "":
			info.RunLabel = stem(o.RunFile)
		case o.CaseName != "":
			info.RunLabel = o.CaseName
		case o.SuiteName != "":
			info.RunLabel = o.SuiteName
		case o.GroupName != "":
			info.RunLabel = o.GroupName
		default:
			info.RunLabel = "fs.smoke"
		}
	}
	if info.RunType == "" {
		switch {
		case cfg.RunType != "":
			info.RunType = cfg.RunType
		case o.Mount != "":
			info.RunType = "dev"
		case report.ValidRunType(cfg.SuiteName):
			info.RunType = cfg.SuiteName
		default:
			info.RunType = "integration"
		}
	}
	return info
}

func stem(path string) string { return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)) }

func archiveInputs(dir string, o Options, cfg environment.Config, r *report.Report) error {
	sources := map[string][]report.ProfileSource{
		"environment": {cfg.EnvironmentSource},
		"profiles":    append([]report.ProfileSource(nil), cfg.ProfileSources...),
	}
	if o.RunFile != "" {
		sources["run"] = []report.ProfileSource{cfg.SuiteSource}
		sources["suites"] = append([]report.ProfileSource(nil), cfg.SuiteSources...)
	} else {
		sources["suites"] = []report.ProfileSource{cfg.SuiteSource}
		sources["run"] = []report.ProfileSource{o.SequenceSource}
	}
	if o.ReportContext != nil {
		sources["context"] = []report.ProfileSource{o.ReportContext.Source}
	}
	var command string
	if len(o.CommandArgs) > 0 {
		command = report.CommandLine(o.CommandArgs)
	}
	return r.ArchiveInputs(dir, command, sources)
}
