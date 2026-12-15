package regression

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
	"time"

	"dingofs-test/internal/report"
	"dingofs-test/internal/runner"
)

const root = "output/regressions"

var validID = regexp.MustCompile("^[0-9a-f]{32}$")

// Attempts form an append-only history. The last entry may be in flight.
// Task indices refer to the frozen batch in the plan, never to output order.
type Attempt struct {
	Cancelled     bool                       `json:"cancelled,omitempty"`
	EvidenceError bool                       `json:"evidence_error,omitempty"`
	LockOwner     string                     `json:"controller_lock_owner,omitempty"`
	Batch         int                        `json:"batch"`
	Kind          string                     `json:"kind"`
	Indices       []int                      `json:"task_indices"`
	Started       time.Time                  `json:"started_at"`
	Ended         time.Time                  `json:"finished_at,omitzero"`
	RunID         string                     `json:"run_id,omitempty"`
	Path          string                     `json:"report,omitempty"`
	Remote        string                     `json:"remote_directory,omitempty"`
	Cleanup       string                     `json:"cleanup"`
	Problem       string                     `json:"problem,omitempty"`
	PeakGroups    int                        `json:"peak_group_jobs"`
	PeakJobs      int                        `json:"peak_jobs"`
	Efficiency    report.ExecutionEfficiency `json:"efficiency"`
	Results       []Result                   `json:"results,omitempty"`
}
type Result struct {
	previousFailure bool
	Status          report.Status `json:"status"`
	Slot            string        `json:"slot,omitempty"`
	Reason          string        `json:"reason,omitempty"`
	Known           string        `json:"known_issue,omitempty"`
	Executed        bool          `json:"executed"`
	Retry           bool          `json:"retryable,omitempty"`
}
type State struct {
	Cancelled   bool      `json:"cancelled,omitempty"`
	Problem     string    `json:"problem,omitempty"`
	Version     int       `json:"version"`
	ID          string    `json:"run_id"`
	Binary      string    `json:"runner_sha256"`
	Fingerprint string    `json:"plan_sha256"`
	Directory   string    `json:"lock_directory"`
	Started     time.Time `json:"started_at"`
	Ended       time.Time `json:"finished_at,omitzero"`
	Plan        Plan      `json:"plan"`
	Attempts    []Attempt `json:"attempts"`
}
type store struct {
	dir  string
	lock *os.File
}

func open(id string) (*store, error) {
	fresh := id == ""
	if fresh {
		id = runner.ID()
	}
	if !validID.MatchString(id) {
		return nil, errors.New("expected a 32-character hexadecimal regression ID")
	}
	dir, err := filepath.Abs(filepath.Join(root, id))
	if err != nil {
		return nil, err
	}
	if fresh {
		if err = os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
			return nil, err
		}
		if err = os.Mkdir(dir, 0700); err != nil {
			return nil, err
		}
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("invalid regression directory")
	}
	f, err := os.OpenFile(filepath.Join(dir, ".lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("regression is active: %w", err)
	}
	return &store{dir: dir, lock: f}, nil
}
func (db *store) write(s *State) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	checkpoint, err := json.Marshal(struct {
		SHA  string          `json:"sha256"`
		Data json.RawMessage `json:"data"`
	}{digest(b), b})
	if err != nil {
		return err
	}
	if err = report.AtomicWrite(db.dir, "state.json", checkpoint); err != nil {
		return err
	}
	f, err := os.Open(db.dir)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}
func (db *store) load() (State, error) {
	var s State
	b, err := os.ReadFile(filepath.Join(db.dir, "state.json"))
	if err != nil {
		return s, err
	}
	var check struct {
		SHA  string          `json:"sha256"`
		Data json.RawMessage `json:"data"`
	}
	if json.Unmarshal(b, &check) != nil || digest(check.Data) != check.SHA || json.Unmarshal(check.Data, &s) != nil || s.Version != 1 || s.ID != filepath.Base(db.dir) || s.Plan.Fingerprint() != s.Fingerprint {
		return s, errors.New("invalid regression checkpoint")
	}
	for i, a := range s.Attempts {
		if a.Batch < 1 || a.Batch > len(s.Plan.Batches) || len(a.Indices) == 0 || a.Ended.IsZero() && i+1 != len(s.Attempts) || !a.Ended.IsZero() && len(a.Indices) != len(a.Results) {
			return s, errors.New("inconsistent attempt history")
		}
		for _, j := range a.Indices {
			if j < 0 || j >= len(s.Plan.Batches[a.Batch-1].Tasks) {
				return s, errors.New("invalid task index")
			}
		}
	}
	return s, nil
}

func (a *Attempt) finish(status report.Status, reason string) {
	a.Ended = time.Now().UTC()
	a.Results = make([]Result, len(a.Indices))
	for i := range a.Results {
		a.Results[i] = Result{Status: status, Reason: reason}
	}
}
func (s *State) latest(batch int) []Result {
	b := s.Plan.Batches[batch-1]
	last := make([]Result, len(b.Tasks))
	for j, t := range b.Tasks {
		if t.Unsupported != "" {
			last[j] = Result{Status: report.Blocked, Reason: t.Unsupported}
		}
	}
	for _, a := range s.Attempts {
		if a.Batch != batch {
			continue
		}
		for k, r := range a.Results {
			j := a.Indices[k]
			if r.Slot == "" {
				r.Slot = last[j].Slot
			}
			r.previousFailure = last[j].previousFailure || r.Status == report.Fail
			if last[j].Known != "" {
				r.Known = last[j].Known
			}
			last[j] = r
		}
	}
	return last
}
