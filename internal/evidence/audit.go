package evidence

import (
	"fmt"
	"slices"

	"dingofs-test/internal/report"
)

type Audit struct {
	RunID                string   `json:"run_id"`
	Environment          string   `json:"environment_id"`
	VerifiedFail         int      `json:"verified_fail"`
	VerifiedPass         int      `json:"verified_pass"`
	VerifiedObservations int      `json:"verified_observations"`
	CleanupConfirmed     bool     `json:"cleanup_confirmed"`
	Problems             []string `json:"evidence_problems,omitempty"`
	ExitCode             int      `json:"exit_code"`
}

// Inspect compares the file to this binary's catalog. It never dereferences a
// supplied path inside the report. Missing selected tasks require an external
// plan to detect when both the task and its required entry were removed.
func Inspect(r report.Report) Audit {
	x := Audit{RunID: r.RunID, Environment: r.RunEnvironment, ExitCode: r.ExitCode()}
	if r.SchemaVersion != 3 || r.StartedAt.IsZero() || r.FinishedAt.Before(r.StartedAt) || r.RunID == "" || r.RunnerSHA256 == "" || r.SelectionDigest == "" {
		x.Problems = append(x.Problems, "incomplete run identity, timing or input digests")
	}
	x.CleanupConfirmed = Released(r, x.Environment)
	if err := Resources(r); err != nil {
		x.Problems = append(x.Problems, err.Error())
	}
	seen := map[[2]string]bool{}
	instances := map[string]bool{}
	for _, c := range r.Cases {
		key := [2]string{c.GroupID, c.ID}
		if seen[key] || c.InstanceID != "" && instances[c.InstanceID] {
			x.Problems = append(x.Problems, fmt.Sprintf("repeated task or instance %s/%s", c.GroupID, c.ID))
		}
		seen[key], instances[c.InstanceID] = true, true
		if c.Status != report.Pass && c.Status != report.Observed && c.Status != report.Fail {
			continue
		}
		if err := Verdict(r, c); err != nil {
			x.Problems = append(x.Problems, fmt.Sprintf("%s/%s: %v", c.GroupID, c.ID, err))
		} else if c.Status == report.Fail {
			x.VerifiedFail++
		} else if c.Status == report.Pass {
			x.VerifiedPass++
		} else {
			x.VerifiedObservations++
		}
	}
	for group, ids := range r.Required {
		for _, id := range ids {
			if !seen[[2]string{group, id}] {
				x.Problems = append(x.Problems, fmt.Sprintf("missing required task %s/%s", group, id))
			}
		}
	}
	if !x.CleanupConfirmed && (x.VerifiedPass+x.VerifiedFail+x.VerifiedObservations > 0 || r.EnvironmentLock != nil) {
		x.Problems = append(x.Problems, "environment owner or release not verified")
	}
	slices.Sort(x.Problems)
	if len(x.Problems) > 0 && x.ExitCode != 130 {
		x.ExitCode = 2
	}
	return x
}
