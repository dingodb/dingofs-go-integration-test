package report

import "time"

// PhaseRecord is one controller-side observation in an instance's JSONL journal.
// An intent without a subsequent outcome leaves that operation unconfirmed.
type PhaseRecord struct {
	At         time.Time `json:"at"`
	RunID      string    `json:"run_id"`
	SessionID  string    `json:"session_id"`
	InstanceID string    `json:"instance_id"`
	CaseID     string    `json:"case_id"`
	ActorID    string    `json:"actor_id"`
	TaskID     string    `json:"task_id"`
	Phase      string    `json:"phase"`
	State      string    `json:"state"`
	Path       string    `json:"path,omitempty"`
	Bytes      int64     `json:"bytes,omitempty"`
	Digest     string    `json:"sha256,omitempty"`
	Errno      int       `json:"errno,omitempty"`
	Error      string    `json:"error,omitempty"`
}
