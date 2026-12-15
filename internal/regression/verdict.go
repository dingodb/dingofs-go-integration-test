package regression

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"dingofs-test/internal/evidence"
	"dingofs-test/internal/report"
)

func reusable(r report.Report, id string) bool {
	return evidence.Released(r, id)
}

// Retry known setup failures only. A timeout in a case, partial checks,
// cleanup failures and unknown transport outcomes always require review.
func startupFailure(c report.CaseResult) bool {
	if c.Executed() {
		return false
	}
	switch c.Status {
	case report.Error, report.Timeout, report.Blocked, report.Inconclusive:
	default:
		return false
	}
	if len(c.Checks) > 0 || len(c.Errors) != 1 {
		return false
	}
	m := strings.ToLower(c.Errors[0])
	cacheSetup := strings.HasPrefix(m, "cache preparation:") || strings.HasPrefix(m, "cache case failed: cache preparation:")
	if c.InstanceID != "" && !cacheSetup {
		return false
	}
	if !cacheSetup && !strings.HasPrefix(m, "client runtime allocation:") && !strings.HasPrefix(m, "group preparation ") && !strings.Contains(m, "ssh: connect to host") {
		return false
	}
	for _, deny := range []string{"permission denied", "quarantin", "cleanup", "uncertain", "host key", "mismatch", "no space", "residual", "authentication", "unsupported"} {
		if strings.Contains(m, deny) {
			return false
		}
	}
	for _, part := range []string{"connection refused", "connection reset", "connection timed out", "i/o timeout", "context deadline exceeded", "health timeout", "timed out waiting", "temporary failure", "broken pipe"} {
		if strings.Contains(m, part) {
			return true
		}
	}
	return false
}

func (s *State) record(a *Attempt, r report.Report, runErr error) {
	b := s.Plan.Batches[a.Batch-1]
	a.Ended = time.Now().UTC()
	a.Cancelled = r.Cancelled
	if r.Cancelled {
		s.Cancelled = true
	}
	mismatchedRun := a.RunID != "" && a.RunID != r.RunID
	if r.RunID != "" && !mismatchedRun {
		a.RunID = r.RunID
	}
	safe := reusable(r, s.Plan.EnvironmentID)
	switch {
	case safe:
		a.Cleanup = "ready"
	case r.EnvironmentLock == nil:
		a.Cleanup = "not-acquired"
	default:
		a.Cleanup = "unverified"
	}
	var problems []string
	if runErr != nil {
		problems = append(problems, runErr.Error())
	}
	problems = append(problems, r.Errors...)
	problems = append(problems, r.CleanupErrors...)
	if err := evidence.Resources(r); err != nil {
		problems = append(problems, err.Error())
	}
	if l := r.EnvironmentLock; l != nil && (l.Owner.RunID != r.RunID || l.EnvironmentID != s.Plan.EnvironmentID) {
		problems = append(problems, "child lease belongs to another run or environment")
	}
	a.PeakGroups = r.PeakGroupJobs
	a.Efficiency = r.ObservedEfficiency()
	slots := map[string]string{}
	for _, g := range r.Groups {
		a.PeakJobs = max(a.PeakJobs, g.PeakJobs)
		slots[g.GroupID] = g.SlotID
		problems = append(problems, g.Errors...)
	}
	a.Problem = strings.Join(problems, " | ")
	a.EvidenceError = (len(r.Errors) > 0 || runErr != nil) && slices.ContainsFunc(r.Cases, report.CaseResult.Executed)
	if mismatchedRun || r.RunID == "" || r.FinishedAt.IsZero() || r.RunnerSHA256 != s.Binary || r.SuiteName != b.Suite || r.ExecutionID != s.ID || r.Batch != a.Batch || (b.Controller == "" && r.SelectionDigest != b.Digest) {
		if a.Problem == "" {
			a.Problem = "missing or mismatched final child report"
		}
		a.finish(report.Error, a.Problem)
		return
	}
	r.Context = s.Plan.annotations
	index := map[[2]string]report.CaseResult{}
	instances := map[string]bool{}
	for _, c := range r.Cases {
		if c.Status == report.Skip {
			continue
		}
		key := [2]string{c.GroupID, c.ID}
		if _, dup := index[key]; dup || c.InstanceID != "" && instances[c.InstanceID] {
			a.finish(report.Error, "duplicate task in child report")
			return
		}
		instances[c.InstanceID] = true
		index[key] = c
	}
	a.Results = make([]Result, len(a.Indices))
	for k, j := range a.Indices {
		t := b.Tasks[j]
		key := [2]string{t.Group, t.Case}
		c, ok := index[key]
		if !ok || c.EnvironmentProfile != t.Profile {
			a.Results[k] = Result{Status: report.Error, Reason: fmt.Sprintf("missing or changed task %s/%s", t.Group, t.Case)}
			continue
		}
		delete(index, key)
		v := Result{Slot: slots[c.GroupID], Status: c.Status, Reason: strings.Join(c.Errors, " | "), Retry: safe && runErr == nil && !r.Cancelled && startupFailure(c)}
		v.Executed = c.Executed()
		if c.Status == report.Pass || c.Status == report.Observed || c.Status == report.Fail {
			switch {
			case t.ScenarioID != "" && (t.ScenarioID != c.ScenarioID || (t.Disposition == diagnosticTask) != c.Observation):
				v.Status, v.Reason = report.Error, "scenario differs from frozen plan"
				a.EvidenceError = true
			case t.Contract != "" && (t.Contract != c.CaseContractSHA256 || t.Definition != c.CaseDefinitionSHA256):
				v.Status, v.Reason = report.Error, "case contract differs from frozen plan"
				a.EvidenceError = true
			case !v.Executed || r.EnvironmentLock == nil:
				v.Status = report.Error
				v.Reason = "final status without execution or lock evidence"
				a.EvidenceError = true
			default:
				if err := evidence.Verdict(r, c); err != nil {
					v.Status, v.Reason = report.Error, err.Error()
					a.EvidenceError = true
				}
			}
		}
		if v.Status == report.Fail {
			if matches := r.Matches(c); len(matches) > 0 {
				v.Known = matches[0].Issue
			}
		}
		a.Results[k] = v
	}
	if len(index) > 0 {
		a.Problem = "child report contains unselected tasks"
		a.finish(report.Error, a.Problem)
	}
}
