package cli

import (
	"fmt"
	"slices"
	"strings"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

// Requests are frozen before a resource check can remove a task. Non-sampled
// module cases are listed separately and never inflate the pass denominator.
type requestCoverage struct {
	Required []requestItem `json:"required"`
	Outside  []scopeGap    `json:"outside,omitempty"`
	Passed   int           `json:"passed"`
	State    string        `json:"state"`
}
type scopeGap struct {
	Module string `json:"module"`
	Case   string `json:"case"`
	Reason string `json:"reason"`
}
type requestItem struct {
	Batch    int      `json:"batch"`
	Case     string   `json:"case"`
	Profile  string   `json:"profile"`
	Reasons  []string `json:"reasons"`
	Scenario string   `json:"scenario,omitempty"`
	Status   string   `json:"status"`
}

func freezeRequest(ss []sequenceStep) *requestCoverage {
	if len(ss) == 0 || len(ss[0].ids) == 0 {
		return nil
	}
	q := &requestCoverage{State: "PLANNED", Outside: ss[0].outside}
	for i, s := range ss {
		for _, id := range s.ids {
			q.Required = append(q.Required, requestItem{Batch: i + 1, Case: id, Profile: s.profile, Reasons: s.reasons[id], Status: "NOT_RUN"})
		}
	}
	return q
}
func (q *requestCoverage) bind(batch int, plan runner.PlanReport) error {
	if q == nil {
		return nil
	}
	byCase := map[string]string{}
	for _, p := range plan.Items {
		if p.Applicability != "SKIP" {
			byCase[p.CaseID] = p.ScenarioID
		}
	}
	for i := range q.Required {
		item := &q.Required[i]
		if item.Batch != batch {
			continue
		}
		id := byCase[item.Case]
		if id == "" || item.Scenario != "" && id != item.Scenario {
			return fmt.Errorf("scenario changed or missing for %s/%s", item.Case, item.Profile)
		}
		item.Scenario = id
	}
	return nil
}
func (q *requestCoverage) reconcile(batch int, results []report.CaseResult) error {
	if q == nil {
		return nil
	}
	expected := map[string]*requestItem{}
	for i := range q.Required {
		p := &q.Required[i]
		if p.Batch == batch {
			expected[p.Case] = p
		}
	}
	for _, c := range results {
		item := expected[c.ID]
		if item == nil || item.Profile != c.EnvironmentProfile || item.Scenario == "" || item.Scenario != c.ScenarioID {
			return fmt.Errorf("unexpected or repeated result in batch %d: %s/%s %s", batch, c.ID, c.EnvironmentProfile, c.ScenarioID)
		}
		delete(expected, c.ID)
		item.Status = string(c.Status)
		if c.Status == report.Pass {
			q.Passed++
		}
	}
	if len(expected) != 0 {
		var ids []string
		for id := range expected {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		return fmt.Errorf("missing results in batch %d: %s", batch, strings.Join(ids, ", "))
	}
	return nil
}

// Joint cases have a stronger contract than membership tests. A running
// process alone cannot establish that a client used the intended cache group.
func checkJointUsage(c report.CaseResult) error {
	if c.CacheSession == nil || c.CacheSession.GroupName == "" || len(c.CacheBindings) == 0 || len(c.JointPhases) == 0 {
		return fmt.Errorf("%s: missing cache session, binding or path evidence", c.ID)
	}
	if len(c.CacheSession.Resources) != 1 || c.CacheSession.Resources[0].GroupName != c.CacheSession.GroupName || len(c.CacheSession.Resources[0].Launches) == 0 {
		return fmt.Errorf("%s: no unique owned cache member for the selected group", c.ID)
	}
	for _, b := range c.CacheBindings {
		if b.ExpectedGroup != c.CacheSession.GroupName || b.RenderedGroup != b.ExpectedGroup || b.MountID == 0 || b.HostID == "" {
			return fmt.Errorf("%s: cache group or client mount mismatch", c.ID)
		}
	}
	phases := map[string]bool{}
	for _, p := range c.JointPhases {
		phases[p.StepID] = true
		if p.Status != "PASS" {
			return fmt.Errorf("%s: unverified cache path %s", c.ID, p.StepID)
		}
	}
	checks := map[string]bool{}
	for _, check := range c.Checks {
		checks[check.Key] = check.Passed
	}
	read := phases["read"] && checks["read-path"]
	nodeRead := phases["cold"] && phases["warm"] && checks["cold-path"] && checks["warm-path"]
	if !checks["initial-online"] || !checks["group-binding"] || !checks["write-path"] || !phases["write"] || !(read || nodeRead) {
		return fmt.Errorf("%s: cache membership, binding or path assertions missing", c.ID)
	}
	return nil
}
