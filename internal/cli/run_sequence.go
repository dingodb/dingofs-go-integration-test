package cli

import (
	"context"
	"dingofs-test/internal/config"
	"dingofs-test/internal/runner"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
)

func runSequence(ctx context.Context, command string, options runner.Options, stdout, stderr io.Writer) int {
	selections, _, err := config.LoadRunSequence(options.RunFile)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	type batchResult struct {
		config.RunSequenceSelection
		ExitCode int                `json:"exit_code"`
		Report   string             `json:"report,omitempty"`
		Statuses map[string]int     `json:"statuses,omitempty"`
		Plan     *runner.PlanReport `json:"plan,omitempty"`
	}
	var results []batchResult
	code := 0
	for i, selection := range selections {
		if ctx.Err() != nil {
			code = 130
			break
		}
		o := options
		o.RunFile = ""
		o.ConfigPath, o.EnvironmentPath = selection.Config, selection.Environment
		o.GroupName, o.SuiteName = selection.Group, selection.Suite
		result := batchResult{RunSequenceSelection: selection}
		if command == "plan" {
			plan, planErr := runner.Plan(ctx, o)
			result.Plan, err = &plan, planErr
			if err != nil {
				result.ExitCode = 2
			}
		} else {
			label := o.TaskID
			if label == "" {
				label = filepath.Base(options.RunFile)
			}
			o.TaskID = fmt.Sprintf("%s/%d", label, i+1)
			fmt.Fprintf(stderr, "running selection %d/%d: %s\n", i+1, len(selections), selection.Config)
			report, runErr := runner.Run(ctx, o)
			err = runErr
			result.ExitCode = report.ExitCode()
			if err != nil && result.ExitCode == 0 {
				result.ExitCode = 2
			}
			if output := report.Environment["output"]; output != "" {
				result.Report = filepath.Join(output, "report.json")
			}
			result.Statuses = map[string]int{}
			for _, c := range report.Cases {
				result.Statuses[string(c.Status)]++
			}
		}
		results = append(results, result)
		if err != nil {
			fmt.Fprintf(stderr, "selection %d: %v\n", i+1, err)
		}
		code = max(code, result.ExitCode)
		if command == "run" && (result.ExitCode == 2 || result.ExitCode == 130) {
			break
		}
	}
	if err := json.NewEncoder(stdout).Encode(struct {
		Batches  []batchResult `json:"batches"`
		Selected int           `json:"selected_batches"`
	}{results, len(selections)}); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return code
}
