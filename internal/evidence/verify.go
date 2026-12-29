// Package evidence checks the runner's final observations against the compiled
// catalog. It never opens paths or executes commands from reports.
package evidence

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/report"
	"dingofs-test/internal/steptrace"
)

// Verdict checks completed conclusions. A failed assertion can stop its
// successors, so a failure needs a witnessed deviation, not a full pass ledger.
func Verdict(r report.Report, c report.CaseResult) error {
	return VerifyExecution(r, c, nil)
}

// VerifyExecution checks live results against the definition compiled before
// execution. Imported and release reports always use Verdict with no draft.
func VerifyExecution(r report.Report, c report.CaseResult, draft *cases.Draft) error {
	if c.Status != report.Pass && c.Status != report.Observed && c.Status != report.Fail {
		return nil
	}
	tc, ok := draft.Lookup(c.ID)
	if !ok || c.CaseDefinitionVersion != tc.Definition.Version || c.CaseDefinitionSHA256 != tc.DefinitionDigest || c.CaseContractSHA256 != tc.ContractDigest {
		return fmt.Errorf("case definition or execution contract differs from the compiled catalog")
	}
	if r.RunID == "" || c.GroupID == "" || c.InstanceID == "" || c.SessionID == "" || (c.Status != report.Fail && len(c.Errors) != 0) {
		return fmt.Errorf("missing execution identity or unexpected case errors")
	}
	var group *report.GroupResult
	for i := range r.Groups {
		if r.Groups[i].GroupID == c.GroupID {
			if group != nil {
				return fmt.Errorf("duplicate group %s", c.GroupID)
			}
			group = &r.Groups[i]
		}
	}
	if group == nil || group.SessionID == "" {
		return fmt.Errorf("missing group session")
	}
	if group.State != "Closed" && group.State != "Quarantined" && group.State != "Blocked" {
		return fmt.Errorf("group %s has no terminal state", group.GroupID)
	}
	if tc.Execution.Clients.Mode != cases.NoClients && c.EnvironmentMode == "managed" && group.ClientLifecycle == nil {
		return fmt.Errorf("missing managed client lifecycle")
	}
	// An isolated cache-only case uses its own session under the group lease.
	session := group.SessionID
	if tc.Execution.Clients.Mode == cases.NoClients && c.CacheSession != nil && c.CacheSession.SessionID != "" {
		session = c.CacheSession.SessionID
	}
	if c.SessionID != session {
		return fmt.Errorf("case belongs to a different session")
	}
	identity := steptrace.Identity{RunID: r.RunID, GroupID: c.GroupID, InstanceID: c.InstanceID, SessionID: c.SessionID, CaseID: c.ID}
	if c.Status == report.Fail {
		return verifyFailure(tc, c, identity)
	}
	if boundary := cases.CrashDiagnosticBoundary(c.ID); boundary != "" {
		if c.Status != report.Observed || c.Diagnostic == nil || !c.Diagnostic.Completed || c.Diagnostic.Boundary != boundary {
			return fmt.Errorf("expected completed observation for %s", boundary)
		}
	} else if c.Status != report.Pass || c.Diagnostic != nil {
		return fmt.Errorf("expected an assertion verdict")
	}
	if err := verifyIsolation(r, *group, c, tc, draft); err != nil {
		return &cases.InconclusiveError{Reason: err.Error()}
	}
	if err := verifySteps(tc, c, identity); err != nil {
		return err
	}
	if tc.ID == "data.generation_first_open" {
		if err := cases.VerifyGenerationSamples(tc, c); err != nil {
			return &cases.InconclusiveError{Reason: err.Error()}
		}
	}
	return recovery(c)
}

func verifyFailure(tc cases.Case, c report.CaseResult, identity steptrace.Identity) error {
	for _, step := range c.StepExecutions {
		if step.ParentID != "" || step.Status != "FAIL" {
			continue
		}
		if step.Identity != identity || step.StartedAt.IsZero() || step.At.Before(step.StartedAt) || step.Index < 1 || step.Index > len(tc.Definition.Steps) {
			return fmt.Errorf("invalid failed step %q", step.ID)
		}
		want := tc.Definition.StepInfo(step.Index - 1)
		if step.ID != want.ID || step.Operation != want.Operation || step.Actor != want.Actor {
			return fmt.Errorf("failed step %q differs from contract", step.ID)
		}
		if err := verifyRemoval(tc, c, identity, step.Index); err != nil {
			return err
		}
		if step.Detail != "" {
			return nil
		}
		for _, check := range step.Results {
			if !check.Passed && slices.Contains(want.Checks, check.Key) {
				return nil
			}
		}
	}
	return fmt.Errorf("no executed step records the claimed deviation")
}

func verifySteps(tc cases.Case, c report.CaseResult, identity steptrace.Identity) error {
	if len(tc.Spec.Required) == 0 || !slices.Equal(c.Required, tc.Spec.Required) || len(c.Checks) != len(c.Required) {
		return fmt.Errorf("required checks differ from contract")
	}
	ledger := make(map[string]steptrace.Check, len(c.Checks))
	for _, check := range c.Checks {
		if _, duplicate := ledger[check.Key]; duplicate || !check.Passed {
			return fmt.Errorf("duplicate or failed check %q", check.Key)
		}
		ledger[check.Key] = steptrace.Check{Key: check.Key, Passed: true, Expected: check.Expected, Actual: check.Actual, Detail: check.Detail}
	}
	steps := tc.Definition.Steps
	next := 0
	parents := map[string]bool{}
	verified := map[string]bool{}
	for _, step := range c.StepExecutions {
		if step.Identity != identity || step.Status != "PASS" || step.StartedAt.IsZero() || step.At.Before(step.StartedAt) || step.ID == "" {
			return fmt.Errorf("invalid identity, timing or status at step %q", step.ID)
		}
		if step.ParentID == "" {
			if next >= len(steps) {
				return fmt.Errorf("unexpected step %s", step.ID)
			}
			want := tc.Definition.StepInfo(next)
			if step.ID != want.ID || step.Index != want.Index || step.Total != want.Total || step.Operation != want.Operation || step.Actor != want.Actor || !slices.Equal(step.Checks, want.Checks) {
				return fmt.Errorf("expected step %d %s and its declared checks, got %s", next+1, want.ID, step.ID)
			}
			next++
			parents = map[string]bool{step.ID: true}
		} else {
			if !parents[step.ParentID] {
				return fmt.Errorf("orphan step %s", step.ID)
			}
			parents[step.ID] = true
		}
		for _, event := range step.HelperEvents {
			if event.Unknown {
				return fmt.Errorf("unknown helper outcome at %s", step.ID)
			}
		}
		if len(step.Checks) != len(step.Results) {
			return fmt.Errorf("missing results for step %s", step.ID)
		}
		for i, result := range step.Results {
			if result.Key != step.Checks[i] || !result.Passed || ledger[result.Key] != result {
				return fmt.Errorf("step %s conflicts with ledger for %q", step.ID, result.Key)
			}
			if step.ParentID == "" {
				verified[result.Key] = true
			}
		}
	}
	if next != len(steps) {
		return fmt.Errorf("missing step %s", steps[next].ID)
	}
	for _, k := range tc.Spec.Required {
		if !verified[k] {
			return fmt.Errorf("no step evidence for %s", k)
		}
	}
	return verifyRemoval(tc, c, identity, len(steps))
}

// The separate remove action contributes no ledger key. Even a subsequent
// ENOENT cannot establish that the writer actually removed the expected file.
// A failure before this action legitimately leaves it unexecuted.
func verifyRemoval(tc cases.Case, c report.CaseResult, identity steptrace.Identity, through int) error {
	for i, declared := range tc.Definition.Steps[:through] {
		if declared.ID != "remove" || declared.Operation != "删除文件" || len(declared.Checks) != 0 {
			continue
		}
		want := tc.Definition.StepInfo(i)
		status := "PASS"
		if c.Status == report.Fail && want.Index == through {
			status = "FAIL"
		}
		found := false
		for _, step := range c.StepExecutions {
			if step.ParentID != "" {
				continue
			}
			if step.Index > want.Index && !found {
				return fmt.Errorf("%s precedes the remove step", step.ID)
			}
			if step.ID != want.ID {
				continue
			}
			if found || step.Identity != identity || step.Index != want.Index || step.Total != want.Total ||
				step.Operation != want.Operation || step.Actor != want.Actor || step.Path != want.Path ||
				step.StartedAt.IsZero() || step.At.Before(step.StartedAt) || step.Status != status ||
				len(step.Checks) != 0 || len(step.Results) != 0 || len(step.HelperEvents) != 1 {
				return fmt.Errorf("invalid remove step or missing helper evidence")
			}
			event := step.HelperEvents[0]
			if event.Seq == 0 || event.Actor != want.Actor || event.Op != "remove" || event.Path != want.Path ||
				event.Unknown || event.Error != "" || event.Errno < 0 || (event.Errno == 0) != (status == "PASS") {
				return fmt.Errorf("remove helper outcome differs from step verdict")
			}
			found = true
		}
		if !found {
			return fmt.Errorf("missing remove step")
		}
	}
	return nil
}

// Resources checks the evidence available before releasing the environment.
// A borrowed mount has no owned process or mount to release.
func Resources(r report.Report) error {
	for _, g := range r.Groups {
		if g.State == "Quarantined" {
			return fmt.Errorf("group %s quarantined", g.GroupID)
		}
		if g.State == "Closed" && len(g.ClientBindings) > 0 && g.ClientLifecycle == nil {
			return fmt.Errorf("group %s missing client lifecycle", g.GroupID)
		}
		if n := g.ClientLifecycle; n != nil {
			// Rollback can release a mount that never reached Ready. A driver
			// can also release a client without a recorded process ID.
			if n.Started < 0 || n.ReadyMounts < 0 || n.Started > n.Released || n.ReadyMounts > n.ReleasedMounts {
				return fmt.Errorf("group %s: owned clients %d/%d released, mounts %d/%d released", g.GroupID, n.Released, n.Started, n.ReleasedMounts, n.ReadyMounts)
			}
		}
	}
	for _, c := range r.Cases {
		if cache := c.CacheSession; cache != nil && (cache.Quarantined || cache.CleanupError != "") {
			return fmt.Errorf("cache session %s cleanup unverified", cache.SessionID)
		}
	}
	for key, raw := range r.Environment {
		if !strings.HasSuffix(key, ".filesystem") {
			continue
		}
		var state struct{ Status string }
		if json.Unmarshal([]byte(raw), &state) != nil || (state.Status != "existing-verified" && state.Status != "deleted" && state.Status != "retained") {
			return fmt.Errorf("filesystem %s cleanup unverified", key)
		}
	}
	return nil
}

func Released(r report.Report, environment string) bool {
	l := r.EnvironmentLock
	return l != nil && l.EnvironmentID != "" && l.EnvironmentID == environment && l.Owner.RunID != "" && l.Owner.RunID == r.RunID && l.Status == "ready" && !l.Held && len(r.CleanupErrors) == 0 && Resources(r) == nil
}
