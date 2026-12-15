// Package dingofstest runs explicit DingoFS test targets through an isolated helper.
package dingofstest

import (
	"context"
	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

type Options = runner.Options
type Report = report.Report

func Run(ctx context.Context, options Options) (Report, error) {
	options.RequireSuite = true
	return runner.Run(ctx, options)
}

type PlanReport = runner.PlanReport
type PlanItem = runner.PlanItem

func Plan(ctx context.Context, options Options) (PlanReport, error) {
	options.RequireSuite = true
	return runner.Plan(ctx, options)
}
