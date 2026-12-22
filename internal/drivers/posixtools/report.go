package posixtools

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
)

func writeReports(dir string, start time.Time, results []result, p *pool, canceled, runErr error) error {
	return publish(dir, filepath.Base(dir), start, time.Now().UTC(), results, p, canceled != nil, runErr)
}

func publish(dir, runID string, start, end time.Time, results []result, p *pool, cancelled bool, runErr error) error {
	r := report.Report{RunID: runID, SchemaVersion: 3, SuiteName: "posix-" + results[0].Profile, StartedAt: start, FinishedAt: end, SuiteComplete: true, Cancelled: cancelled, Environment: map[string]string{"target": p.cfg.Environment}}
	r.RunEnvironment = p.cfg.Environment
	r.RunType = "integration"
	if results[0].Profile == "smoke" {
		r.RunType = "smoke"
	}
	for _, v := range results {
		id := v.Tool + "/" + v.ID
		instance := fmt.Sprintf("%s/%d", id, v.Round)
		duration, _ := time.ParseDuration(v.Duration)
		item := report.CaseResult{ID: id, InstanceID: instance, ScenarioID: v.Environment + "/" + v.Profile + "/" + id, CaseName: v.ID, GroupID: v.Tool, Suite: r.SuiteName, EnvironmentProfile: v.Environment, RunDuration: duration, Status: report.Status(v.Status)}
		switch v.Status {
		case "NOT_RUN", "RUNNING", "BLOCKED":
			item.Status = report.Blocked
			r.SuiteComplete = false
		case "XPASS":
			item.Status = report.Fail
		case "SKIP":
			item.SkipReason = v.Detail
		}
		if !v.StartedAt.IsZero() {
			step := steptrace.Record{
				Identity:  steptrace.Identity{RunID: r.RunID, CaseID: id, InstanceID: instance, GroupID: v.Tool},
				Info:      steptrace.Info{Index: 1, Total: 1, ID: "run", Description: v.Replay, Actor: v.Tool, Operation: v.ID, Path: v.Directory, Attempt: v.Round},
				StartedAt: v.StartedAt, At: v.StartedAt.Add(v.ToolDuration), Duration: v.ToolDuration, Status: v.Status, Detail: v.Detail,
			}
			if v.ArchivedLease {
				step.Info.ID = "mount-lease"
				step.Info.Description = "专用挂载占用时间，含执行与清理"
			}
			item.StepExecutions = []steptrace.Record{step}
		}
		if v.Detail != "" {
			item.Errors = []string{v.Detail}
		}
		item.Checks = []report.CheckResult{
			{Key: "execution", Expected: "PASS", Actual: v.Status, Passed: v.Status == "PASS", Detail: v.Replay},
			{Key: "cleanup", Expected: "PASS", Actual: v.Cleanup, Passed: v.Cleanup == "PASS", Detail: fmt.Sprintf("TEST=%s SCRATCH=%s %s", v.Test, v.Scratch, v.Directory)},
		}
		if v.Cleanup != "" && v.Cleanup != "PASS" {
			r.CleanupErrors = append(r.CleanupErrors, instance+": "+v.Cleanup)
			item.Status = report.Error
		}
		r.Cases = append(r.Cases, item)
		r.ReplayPlan = append(r.ReplayPlan, v.Replay)
	}
	if !r.SuiteComplete && runErr != nil {
		r.Errors = []string{runErr.Error()}
	}
	err := writePool(dir, p)
	if err != nil {
		return err
	}
	if results[0].Profile == "qualification" {
		verdict := "not eligible"
		if runErr == nil && r.Passed() && completeQualification(results, p.cfg.List.Xfstests.Runs) {
			verdict = "awaiting manual review"
		}
		err = report.AtomicWrite(dir, "qualification.txt", []byte(verdict+"\n"))
	}
	return errors.Join(err, report.WriteFinal(dir, &r))
}

func completeQualification(results []result, rounds int) bool {
	if rounds < 3 || len(results) == 0 {
		return false
	}
	counts := map[string]int{}
	for _, v := range results {
		counts[v.ID]++
		if v.Profile != "qualification" || v.Status != "PASS" || v.Cleanup != "PASS" || v.Round != counts[v.ID] {
			return false
		}
	}
	for _, n := range counts {
		if n != rounds {
			return false
		}
	}
	return true
}

// Rebuild reports from a completed archive, without touching mounts or changing source evidence.
func rebuild(args []string, out, errOut io.Writer) int {
	f := flag.NewFlagSet("report", flag.ContinueOnError)
	f.SetOutput(errOut)
	from := f.String("from", "", "archived run directory")
	dest := f.String("output", "", "new report directory")
	if f.Parse(args) != nil || f.NArg() != 0 || *from == "" || *dest == "" {
		fmt.Fprint(errOut, Usage)
		return 2
	}
	if err := rebuildArchive(*from, *dest); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	fmt.Fprintln(out, filepath.Join(*dest, "report.html"))
	return 0
}

func rebuildArchive(from, dest string) error {
	read := func(name string, to any) error {
		b, err := os.ReadFile(filepath.Join(from, name))
		if err != nil {
			return err
		}
		return json.Unmarshal(b, to)
	}
	var results []result
	var original report.Report
	var cfg config
	if err := read("config.json", &cfg); err != nil {
		return err
	}
	p := newPool(cfg)
	for file, target := range map[string]any{"results.json": &results, "report.json": &original, "pool.json": p} {
		if err := read(file, target); err != nil {
			return err
		}
	}
	if len(results) == 0 || original.RunID == "" || original.FinishedAt.IsZero() {
		return fmt.Errorf("incomplete archive")
	}
	// Early pool logs recorded the case polling the worker, not the one
	// that submitted cleanup. Each member has at most one outstanding request.
	owners := map[string]string{}
	for i, event := range p.Events {
		if event.State == "CLEANING" {
			owners[event.Name] = event.Case
		} else if owner, ok := owners[event.Name]; ok {
			if event.State == "READY" || event.State == "QUARANTINED" {
				p.Events[i].Case = owner
			}
			delete(owners, event.Name)
		}
	}
	var errRun error
	for _, msg := range original.Errors {
		errRun = errors.Join(errRun, errors.New(msg))
	}
	// Earlier xfstests records include timestamps for mount acquisition and release
	// but no timestamp for exec. Preserve the measured lease as a separate step.
	next := 0
	for i := range results {
		v := &results[i]
		if v.Environment != cfg.Environment || v.Status == "RUNNING" {
			return fmt.Errorf("inconsistent archive at %s", v.ID)
		}
		if v.Tool != "xfstests" || !v.StartedAt.IsZero() || v.ProcessGroup == 0 {
			continue
		}
		for next < len(p.Events) {
			e := p.Events[next]
			next++
			if e.Name == v.Test && e.State == "IN_USE" {
				v.StartedAt = e.At
				v.ArchivedLease = true
				for next < len(p.Events) {
					stop := p.Events[next]
					next++
					if stop.Name == v.Test && stop.State != "IN_USE" {
						v.ToolDuration = stop.At.Sub(e.At)
						break
					}
				}
				break
			}
		}
	}
	if err := os.Mkdir(dest, 0700); err != nil {
		return err
	}
	return publish(dest, original.RunID, original.StartedAt, original.FinishedAt, results, p, original.Cancelled, errRun)
}

func writePool(dir string, p *pool) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return report.AtomicWrite(dir, "pool.json", data)
}
