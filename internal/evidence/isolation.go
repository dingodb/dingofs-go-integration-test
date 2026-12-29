package evidence

import (
	"fmt"
	"slices"

	"dingofs-test/internal/cases"
	"dingofs-test/internal/payload"
	"dingofs-test/internal/report"
)

// Verify the effective intervals again at acceptance, independently of dispatch.
// A shared mount may overlap only for two approved private-namespace workloads.
// Group offsets come from the same controller's monotonic clock.
func verifyIsolation(r report.Report, g report.GroupResult, c report.CaseResult, tc cases.Case, draft *cases.Draft) error {
	if err := verifyCacheFill(c); err != nil {
		return err
	}
	if tc.Execution.Clients.Mode != cases.NoClients {
		if c.WorkloadSeed != payload.WorkloadSeed(r.Seed, c.GroupID, c.ID) {
			return fmt.Errorf("missing or mismatched workload seed for %s/%s", c.GroupID, c.ID)
		}
		if c.ClientWindowStart.IsZero() || !c.ClientWindowEnd.After(c.ClientWindowStart) {
			return fmt.Errorf("missing client execution window")
		}
		for _, step := range c.StepExecutions {
			if err := verifyCacheRead(tc, c, step); err != nil {
				return err
			}
			if step.StartedAt.Before(c.ClientWindowStart) || step.At.After(c.ClientWindowEnd) {
				return fmt.Errorf("step %s outside client execution window", step.ID)
			}
		}
		seenSelf := false
		for _, peer := range r.Cases {
			if peer.InstanceID == c.InstanceID {
				if seenSelf || peer.GroupID != c.GroupID || peer.ID != c.ID {
					return fmt.Errorf("duplicate client instance %s", c.InstanceID)
				}
				seenSelf = true
				continue
			}
			if peer.GroupID != c.GroupID {
				continue
			}
			if peer.ClientWindowStart.IsZero() {
				// A blocked or never dispatched case has no client interval.
				if peer.WorkloadSeed != 0 || !peer.ClientWindowEnd.IsZero() || peer.Status == report.Pass || peer.Status == report.Observed || peer.Status == report.Fail {
					if other, ok := draft.Lookup(peer.ID); !ok || other.Execution.Clients.Mode != cases.NoClients {
						return fmt.Errorf("missing client window for %s", peer.ID)
					}
				}
				continue
			}
			if !peer.ClientWindowEnd.After(peer.ClientWindowStart) {
				return fmt.Errorf("invalid client window for %s", peer.ID)
			}
			if !c.ClientWindowStart.Before(peer.ClientWindowEnd) || !peer.ClientWindowStart.Before(c.ClientWindowEnd) {
				continue
			}
			other, ok := draft.Lookup(peer.ID)
			if !ok || !cases.AllowsParallel(tc) || !cases.AllowsParallel(other) ||
				c.ConcurrencyMode != "Parallel" || peer.ConcurrencyMode != "Parallel" || peer.WorkloadSeed == c.WorkloadSeed ||
				peer.WorkloadSeed != payload.WorkloadSeed(r.Seed, peer.GroupID, peer.ID) {
				return fmt.Errorf("overlap without independent client evidence: %s and %s", c.ID, peer.ID)
			}
		}
	}
	if r.PeakGroupJobs >= 2 && (g.Scheduling == nil || g.ExecutionEndOffset <= g.ExecutionStartOffset) {
		return fmt.Errorf("missing parallel group scheduling evidence")
	}
	for _, other := range r.Groups {
		if other.GroupID == g.GroupID {
			continue
		}
		if r.PeakGroupJobs >= 2 && other.SessionID != "" && other.ExecutionEndOffset <= other.ExecutionStartOffset {
			return fmt.Errorf("missing execution interval for peer group %s", other.GroupID)
		}
		if other.ExecutionEndOffset <= g.ExecutionStartOffset || g.ExecutionEndOffset <= other.ExecutionStartOffset {
			continue
		}
		a, b := g.Scheduling, other.Scheduling
		if a == nil || b == nil || len(a.ExclusiveReasons) > 0 || len(b.ExclusiveReasons) > 0 || claimsConflict(a, b) || claimsConflict(b, a) {
			return fmt.Errorf("overlap of incompatible group leases: %s and %s", g.GroupID, other.GroupID)
		}
	}
	return nil
}

func claimsConflict(a, b *report.SchedulingEvidence) bool {
	for _, key := range a.ResourceClaims {
		if slices.Contains(b.ResourceClaims, key) || slices.Contains(b.SharedResourceClaims, key) {
			return true
		}
	}
	return false
}
