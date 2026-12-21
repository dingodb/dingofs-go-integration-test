package report

import (
	"encoding/json"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
)

type LogExcerpt struct {
	Role         string `json:"role,omitempty"`
	Host         string `json:"host,omitempty"`
	Directory    string `json:"directory,omitempty"`
	ConfigSHA256 string `json:"config_sha256,omitempty"`
	Text         string `json:"text,omitempty"`
	Note         string `json:"note"`
}

// MemberState is a point-in-time view of the controller's last observation.
// It does not probe the service or infer that the interrupted node recovered.
type MemberState struct {
	Session string    `json:"session"`
	Role    string    `json:"role"`
	Member  string    `json:"member"`
	Running bool      `json:"running"`
	At      time.Time `json:"captured_at"`
}

func (c *CaseResult) CaptureMembers(ev cachegroup.SessionEvidence) {
	now := time.Now().UTC()
	for _, node := range ev.Resources {
		c.Members = append(c.Members, MemberState{ev.SessionID, node.Role, node.MemberID, node.Running, now})
	}
}

func (c CaseResult) NeedsDiagnosis() bool {
	return c.Status != Pass && c.Status != Skip && c.Status != Observed
}

// Diagnostic bundles keep the salient measurements and relative links without
// copying whole environments, credentials, raw events or arbitrary attachments.
func (r Report) DiagnosticsJSON() ([]byte, error) {
	type evidence struct {
		Diagnosis    *Diagnosis                     `json:"diagnosis,omitempty"`
		Category     string                         `json:"category"`
		Contract     string                         `json:"contract_sha256,omitempty"`
		Definition   string                         `json:"definition_sha256,omitempty"`
		Timeline     []stepEvent                    `json:"timeline,omitempty"`
		Failure      Issue                          `json:"failure"`
		Files        []string                       `json:"journals,omitempty"`
		Observations []VisibilityObservation        `json:"recent_observations,omitempty"`
		Members      []MemberState                  `json:"members_before_cleanup,omitempty"`
		StageFiles   []StageFileEvidence            `json:"stage_files,omitempty"`
		Placement    *cachepath.LocalWriteEvidence  `json:"write_placement_path,omitempty"`
		Clear        *cachepath.CacheClearEvidence  `json:"cache_clear,omitempty"`
		NodeReads    []cachegroup.NodeReadEvidence  `json:"node_reads,omitempty"`
		ServerFlush  *cachegroup.FlushEvidence      `json:"server_flush,omitempty"`
		Remount      *RemountEvidence               `json:"remount,omitempty"`
		Cache        *cachepath.Evidence            `json:"cache_path,omitempty"`
		Local        *cachepath.LocalEvidence       `json:"local_path,omitempty"`
		Writeback    *cachepath.LocalWriteEvidence  `json:"local_write_path,omitempty"`
		ObjectRead   *cachepath.ObjectEvidence      `json:"object_read_path,omitempty"`
		ObjectWrite  *cachepath.ObjectEvidence      `json:"object_write_path,omitempty"`
		Joint        []cachepath.JointPhaseEvidence `json:"joint_phases,omitempty"`
	}
	s := r.Summary()
	out := struct {
		Replay    []string                `json:"replay_plan_args,omitempty"`
		Selection string                  `json:"selection_sha256,omitempty"`
		Summary   Summary                 `json:"summary"`
		Seed      uint64                  `json:"seed"`
		Runner    string                  `json:"runner_sha256"`
		Tasks     []evidence              `json:"tasks"`
		Logs      map[string][]LogExcerpt `json:"client_logs_by_group,omitempty"`
	}{Replay: r.ReplayPlan, Selection: r.SelectionDigest, Summary: s, Seed: r.Seed, Runner: r.RunnerSHA256, Logs: map[string][]LogExcerpt{}}
	groups := map[string]GroupResult{}
	for _, g := range r.Groups {
		groups[g.GroupID] = g
		if len(g.Logs) > 0 {
			out.Logs[g.GroupID] = g.Logs
		}
	}
	for _, c := range r.Cases {
		if !c.NeedsDiagnosis() {
			continue
		}
		row := evidence{Diagnosis: c.Diagnosis(),
			Category: failureCategory(c.Status), Timeline: timeline(c), Contract: c.CaseContractSHA256, Definition: c.CaseDefinitionSHA256,
			Failure: c.Issue(), Files: journals(c, groups[c.GroupID]),
			Observations: c.Observations[max(0, len(c.Observations)-8):],
			Members:      c.Members, Remount: c.Remount, StageFiles: c.StageFiles,
			Cache: c.CachePath, Local: c.LocalCachePath, Writeback: c.LocalWritePath,
			Placement: c.WritePlacementPath, ObjectRead: c.ObjectReadPath, ObjectWrite: c.ObjectWritePath,
			Joint: c.JointPhases, Clear: c.CacheClear, NodeReads: c.NodeReads, ServerFlush: c.ServerFlush,
		}
		out.Tasks = append(out.Tasks, row)
	}
	return json.MarshalIndent(out, "", "  ")
}

func (r Report) HasDiagnostics() bool {
	return !r.unfinished() && (r.ExitCode() != 0 || (r.fullSelection() && !r.SuiteComplete))
}

// Categories describe observed failures, without guessing product root causes.
func failureCategory(s Status) string {
	switch s {
	case Fail:
		return "assertion"
	case Inconclusive:
		return "insufficient-evidence"
	case Blocked:
		return "blocked"
	case Timeout:
		return "timeout"
	case CancelledStatus:
		return "cancelled"
	default:
		return "execution-error"
	}
}

type stepEvent struct {
	Step      string    `json:"step"`
	Parent    string    `json:"parent,omitempty"`
	Actor     string    `json:"actor,omitempty"`
	Operation string    `json:"operation,omitempty"`
	Started   time.Time `json:"started_at,omitzero"`
	End       time.Time `json:"finished_at,omitzero"`
	Status    string    `json:"status"`
	Unknown   int       `json:"unknown_events,omitempty"`
	Failed    []string  `json:"failed_checks,omitempty"`
}

func timeline(c CaseResult) []stepEvent {
	var out []stepEvent
	for _, s := range c.StepExecutions {
		v := stepEvent{Step: s.ID, Parent: s.ParentID, Actor: s.Actor, Operation: s.Operation, Started: s.StartedAt, End: s.At, Status: s.Status}
		for _, ev := range s.HelperEvents {
			if ev.Unknown {
				v.Unknown++
			}
		}
		for _, result := range s.Results {
			if !result.Passed {
				v.Failed = append(v.Failed, result.Key)
			}
		}
		out = append(out, v)
	}
	return out
}
