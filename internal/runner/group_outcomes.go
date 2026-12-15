package runner

import (
	"context"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

func pendingCaseReason(ctx context.Context, outcomes []caseOutcome) string {
	if err := ctx.Err(); err != nil {
		return "run cancelled: " + err.Error()
	}
	// Results are in configuration order. A sibling cancelled by a fatal
	// worker may precede the actual cleanup or session error in that order.
	fallback := "group quarantined or run cancelled"
	for _, outcome := range outcomes {
		if !outcome.Started || !fatalCase(outcome) {
			continue
		}
		id := outcome.Result.ID
		if id == "" {
			id = "unknown case"
		}
		if outcome.SafetyErr != nil {
			return fmt.Sprintf("group quarantined after %s: unsafe session: %v", id, outcome.SafetyErr)
		}
		if outcome.CleanupErr != nil {
			return fmt.Sprintf("group quarantined after %s: cleanup: %v", id, outcome.CleanupErr)
		}
		if outcome.Result.Status == report.CancelledStatus {
			continue
		}
		detail := "case error"
		if len(outcome.Result.Errors) > 0 {
			detail = outcome.Result.Errors[0]
		}
		fallback = fmt.Sprintf("group quarantined after %s: %s", id, detail)
	}
	return fallback
}

// applyCaseOutcomes is the sole owner of report and Session mutations after scheduling.
func applyCaseOutcomes(r *report.Report, base int, groupID, sessionID, output string, outcomes []caseOutcome, session *environment.Session, pendingReason string) bool {
	quarantined := false
	for i, outcome := range outcomes {
		result := &r.Cases[base+i]
		if result.Status == report.Skip {
			continue
		}
		if !outcome.Started {
			result.SessionID = sessionID
			result.Status = unstartedStatus(outcome.NotStartedCause)
			if pendingReason != "" {
				result.Errors = []string{pendingReason}
			}
			continue
		}
		mode := result.EnvironmentMode
		selectedID := result.ID
		*result = outcome.Result
		result.EnvironmentMode = mode
		if result.ID == "" {
			result.ID = selectedID
		}
		result.GroupID, result.SessionID, result.InstanceID = groupID, sessionID, outcome.InstanceID
		result.QueueDuration, result.RunDuration = outcome.QueueDuration, outcome.RunDuration
		result.ConcurrencyMode = string(outcome.Policy.Mode)
		result.IsolationReason = string(outcome.Policy.Reason)
		if outcome.CleanupErr != nil {
			r.CleanupErrors = append(r.CleanupErrors, outcome.CleanupErr.Error())
			var residual *executor.ResidualError
			if errors.As(outcome.CleanupErr, &residual) && session != nil {
				session.HoldCleanup(outcome.CleanupErr)
			}
		}
		if err := errors.Join(outcome.ArtifactErr, saveCaseEvents(output, result, outcome.Events)); err != nil {
			r.Errors = append(r.Errors, err.Error())
		}
		if fatalCase(outcome) {
			quarantined = true
		}
	}
	if quarantined && session != nil {
		session.Quarantine()
	}
	return quarantined
}

func saveCaseEvents(output string, result *report.CaseResult, eventsByRole map[string][]executor.Event) error {
	var errs []error
	for role, events := range eventsByRole {
		b, err := json.MarshalIndent(events, "", "  ")
		if err == nil {
			suffix := ""
			if role != "" {
				suffix = "-" + role
			}
			name := result.InstanceID + suffix + "-events.json"
			err = report.AtomicWrite(output, name, b)
			if err == nil {
				result.EventJournals = append(result.EventJournals, name)
			}
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	sort.Strings(result.EventJournals)

	return errors.Join(errs...)
}
