package runner

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sync"
	"time"

	"dingofs-test/internal/report"
)

// progress.json describes observations, never a release verdict. One small
// index is rewritten per transition. Large results are written only once.
type progressTask struct {
	Group    string        `json:"group_id"`
	Case     string        `json:"case_id"`
	Profile  string        `json:"environment_profile,omitempty"`
	Session  string        `json:"session_id,omitempty"`
	Instance string        `json:"instance_id,omitempty"`
	State    string        `json:"state"`
	Started  *time.Time    `json:"started_at,omitempty"`
	Recorded *time.Time    `json:"recorded_at,omitempty"`
	Observed report.Status `json:"observed_status,omitempty"`
	Result   string        `json:"result,omitempty"`
	SHA      string        `json:"sha256,omitempty"`
	Step     string        `json:"failure_step,omitempty"`
}
type progressIndex struct {
	Version   int            `json:"version"`
	Run       string         `json:"run_id"`
	Selection string         `json:"selection_digest"`
	Updated   time.Time      `json:"updated_at"`
	Final     bool           `json:"report_written"`
	Tasks     []progressTask `json:"tasks"`
}

var validInstanceID = regexp.MustCompile(`^[a-f0-9]{32}$`).MatchString

type progressKey struct{}
type runProgress struct {
	mu        sync.Mutex
	output    string
	index     progressIndex
	positions map[[2]string]int
	cancel    context.CancelFunc
	err       error
}

func newProgress(dir string, r report.Report, cancel context.CancelFunc) (*runProgress, error) {
	p := &runProgress{output: dir, cancel: cancel, positions: map[[2]string]int{},
		index: progressIndex{Version: 1, Run: r.RunID, Selection: r.SelectionDigest}}
	for _, c := range r.Cases {
		key := [2]string{c.GroupID, c.ID}
		if _, ok := p.positions[key]; ok {
			return nil, fmt.Errorf("duplicate progress task %s/%s", key[0], key[1])
		}
		t := progressTask{Group: c.GroupID, Case: c.ID, Profile: c.EnvironmentProfile, State: "pending"}
		if c.Status == report.Skip {
			t.State = "skipped"
		}
		p.positions[key] = len(p.index.Tasks)
		p.index.Tasks = append(p.index.Tasks, t)
	}
	if err := p.save(); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *runProgress) save() error {
	p.index.Updated = time.Now().UTC()
	b, err := json.MarshalIndent(p.index, "", "  ")
	if err == nil {
		err = report.AtomicWrite(p.output, "progress.json", append(b, '\n'))
	}
	if err == nil {
		var dir *os.File
		dir, err = os.Open(p.output)
		if err == nil {
			err = errors.Join(dir.Sync(), dir.Close())
		}
	}
	return err
}

func (p *runProgress) record(c report.CaseResult, finished bool) error {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err != nil {
		return p.err
	}
	if err := p.transition(c, finished); err != nil {
		p.err = fmt.Errorf("persist case progress: %w", err)
		p.cancel()
		return p.err
	}
	return nil
}

func (p *runProgress) transition(c report.CaseResult, finished bool) error {
	pos, ok := p.positions[[2]string{c.GroupID, c.ID}]
	if !ok || !validInstanceID(c.InstanceID) || c.SessionID == "" {
		return fmt.Errorf("invalid progress identity %q/%q", c.GroupID, c.ID)
	}
	t := &p.index.Tasks[pos]
	now := time.Now().UTC()
	if !finished {
		if t.State != "pending" {
			return fmt.Errorf("duplicate dispatch %s", c.ID)
		}
		t.State, t.Started, t.Instance, t.Session = "running", &now, c.InstanceID, c.SessionID
		return p.save()
	}
	if t.State != "running" || t.Instance != c.InstanceID || t.Session != c.SessionID {
		return fmt.Errorf("unmatched completion %s", c.ID)
	}
	b, err := json.Marshal(struct {
		Run       string            `json:"run_id"`
		Selection string            `json:"selection_digest"`
		Case      report.CaseResult `json:"case"`
	}{p.index.Run, p.index.Selection, c})
	if err != nil {
		return err
	}
	name := c.InstanceID + "-result.json"
	if err = report.AtomicWrite(p.output, name, b); err != nil {
		return err
	}
	t.State, t.Recorded, t.Observed = "recorded", &now, c.Status
	t.Result, t.SHA = name, fmt.Sprintf("%x", sha256.Sum256(b))
	if c.NeedsDiagnosis() {
		t.Step = c.Issue().Step
	}
	return p.save()
}

func (p *runProgress) finalize(r report.Report) error {
	if p.err != nil {
		return p.err
	}
	for _, c := range r.Cases {
		position, ok := p.positions[[2]string{c.GroupID, c.ID}]
		if !ok {
			return fmt.Errorf("unexpected final task %s/%s", c.GroupID, c.ID)
		}
		t := &p.index.Tasks[position]
		if t.State == "running" {
			return fmt.Errorf("task %s/%s has no durable outcome", t.Group, t.Case)
		}
		if t.State == "pending" {
			t.State = "not_dispatched"
		}
	}
	p.index.Final = true
	return p.save()
}

func writeRunFinal(dir string, r *report.Report, p *runProgress) error {
	if err := report.WriteFinal(dir, r); err != nil || p == nil {
		return err
	}
	if p.err != nil {
		return p.err
	} // already included in r.Errors before finalization
	if err := p.finalize(*r); err != nil {
		err = fmt.Errorf("finalize case progress: %w", err)
		r.Errors = append(r.Errors, err.Error())
		r.SuiteComplete = false
		return errors.Join(err, report.WriteFinal(dir, r))
	}
	return nil
}

func progressFrom(ctx context.Context) *runProgress {
	p, _ := ctx.Value(progressKey{}).(*runProgress)
	return p
}
