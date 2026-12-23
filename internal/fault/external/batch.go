package external

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
)

func Run(ctx context.Context, plans []Plan, out string, allow, highRisk bool) (string, error) {
	for _, p := range plans {
		if err := p.checkReference(); err != nil {
			return "", err
		}
		if p.root == "" || p.root != plans[0].root || p.Environment != plans[0].Environment || !allow || p.HighRisk && !highRisk {
			return "", fmt.Errorf("external fault authorization required for %s", p.ID)
		}
	}
	return runBatch(ctx, plans, out, false)
}

func runBatch(ctx context.Context, plans []Plan, out string, baseline bool) (string, error) {
	if len(plans) == 0 || out == "" {
		return "", fmt.Errorf("missing fault plans or output directory")
	}
	first := plans[0]
	client := first.client("")
	lock, err := client.lock()
	if err != nil {
		return "", err
	}
	defer lock.Close()
	stop, err := openControl(ctx, plans, false)
	if err != nil {
		return "", err
	}
	defer stop()
	batch := rand.Text()
	dir, err := filepath.Abs(filepath.Join(out, batch))
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	var filesystems []string
	seen := make(map[string]bool)
	for _, p := range plans {
		if !seen[p.Filesystem] {
			filesystems = append(filesystems, p.Filesystem)
			seen[p.Filesystem] = true
		}
	}
	r := report.Report{SchemaVersion: 3, RunID: batch, SuiteName: first.Suite, SelectionScope: "fault", StartedAt: time.Now().UTC(), GroupJobs: 1, Environment: map[string]string{"id": first.Environment, "filesystem": strings.Join(filesystems, ", ")}}
	for _, p := range plans {
		run, sub := batch, dir
		if len(plans) > 1 {
			run = rand.Text()
			sub = filepath.Join(dir, run)
		}
		if err != nil {
			r.Cases = append(r.Cases, report.CaseResult{ID: p.ID, CaseName: p.Name, Suite: p.Suite, Status: report.Blocked, Errors: []string{"前序用例失败，已停止执行"}})
			continue
		}
		j, e := p.newJournal(run, sub)
		if e != nil {
			return dir, e
		}
		if err = os.MkdirAll(sub, 0700); err == nil {
			err = j.save()
		}
		if err == nil {
			c := p.client(run)
			if len(r.Cases) == 0 {
				var inspection Inspection
				if baseline {
					if err = c.idle(ctx); err == nil {
						inspection, err = c.env.inspect(ctx, true)
					}
				} else {
					inspection, err = c.inspectPlans(ctx, plans)
					c.scenario = p.Case
				}
				j.Inspection = &inspection
			}
			if err == nil {
				err = ctx.Err()
			}
			if err == nil {
				if baseline {
					err = j.clients(ctx, c, "")
				} else {
					err = j.execute(ctx, c)
				}
			}
			err = j.finish(err)
		} else {
			j.Error = err.Error()
		}
		j.appendReport(&r, sub == dir)
	}
	r.FinishedAt = time.Now().UTC()
	r.Cancelled = ctx.Err() != nil
	r.SuiteComplete = err == nil
	return dir, errors.Join(err, report.WriteFinal(dir, &r))
}

func (j *journal) appendReport(r *report.Report, single bool) {
	p := j.Plan
	group := j.Group
	group.GroupID, group.SessionID = "fault79-"+j.OwnerRunID, j.OwnerRunID
	if !single {
		group.ResourceJournal = ""
	}
	if p.Reference == nil {
		group.ClientHosts = map[string]string{"client1": p.Writer, "client2": p.Reader}
	}
	group.WallDuration = j.FinishedAt.Sub(j.StartedAt)
	for _, cfg := range j.clientsEvidence {
		cfg.GroupID = group.GroupID
		r.ClientConfigs = append(r.ClientConfigs, cfg)
	}
	r.Groups = append(r.Groups, group)
	c := report.CaseResult{ID: p.ID, CaseName: p.Name, Suite: p.Suite, EnvironmentProfile: p.Environment, EnvironmentMode: "managed", GroupID: group.GroupID, SessionID: j.OwnerRunID, InstanceID: j.OwnerRunID, CaseContractSHA256: p.ContractDigest, Status: report.Pass, Checks: j.Checks, RunDuration: group.WallDuration, ScenarioID: p.Scene}
	journalPath := "fault.json"
	if !single {
		journalPath = j.OwnerRunID + "/fault.json"
	}
	c.EventJournals = []string{journalPath}
	if j.Status != "passed" {
		c.Status = report.Fail
		c.Errors = []string{j.Error}
	}
	for _, read := range j.Reads {
		if read.Size == read.ExpectedSize && read.SHA256 == read.ExpectedSHA256 {
			c.VerifiedBytes += read.Size
		}
	}
	for i, s := range p.Steps {
		c.Required = append(c.Required, s.Checks...)
		step := steptrace.Record{Identity: steptrace.Identity{GroupID: c.GroupID, RunID: r.RunID, SessionID: c.SessionID, InstanceID: c.InstanceID, CaseID: p.ID}, Info: steptrace.Info{Index: i + 1, Total: len(p.Steps), ID: s.ID, Description: s.Description, Operation: s.Operation, Checks: s.Checks}, Status: "NOT_RUN"}
		for _, e := range j.Events {
			if e.StepID != s.ID {
				continue
			}
			step.At = e.At
			if e.Action == "intent" {
				step.StartedAt = e.At
				step.Status = "UNKNOWN"
				continue
			}
			step.Status = "PASS"
			if !step.StartedAt.IsZero() {
				step.Duration = e.At.Sub(step.StartedAt)
			}
			if e.Error != "" {
				step.Status = "FAIL"
				step.Detail = e.Error
			}
			actual := step.Status
			if p.s3Integrity() && e.Check == "active-after" {
				actual = fmt.Sprintf("%s · 代理命中 %d 次 · 重试 %d 次", actual, j.ProxyHits, j.ProxyRetries)
			}
			if e.CacheSample > 0 && e.CacheSample <= len(j.Cache) {
				snap := j.Cache[e.CacheSample-1]
				var online []string
				for _, m := range snap.Members {
					if m.State == 1 && m.Weight > 0 {
						online = append(online, m.Endpoint)
					}
				}
				actual = fmt.Sprintf("%s 在线 %d 台 · %s", snap.GroupName, len(online), strings.Join(online, "、"))
			}
			step.Results = []steptrace.Check{{Key: e.Check, Expected: s.Expectations[e.Check], Actual: actual, Passed: e.Error == ""}}
			if e.Check == "baseline" {
				step.Path = p.Filesystem + " · " + p.Writer + " → " + p.Reader
			}
			if e.Check == "injected" || e.Check == "recovered" {
				step.Path = p.Scene + " · " + p.Target
				if j.ExecutionID != "" {
					step.Path += " · " + j.ExecutionID
				}
			}
		}
		c.StepExecutions = append(c.StepExecutions, step)
	}
	r.Cases = append(r.Cases, c)
}
