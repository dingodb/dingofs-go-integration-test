package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
)

// One controller serially advances the barriers for an fsync case instance.
type phaseJournal struct {
	file   *os.File
	spec   executor.StartSpec
	caseID string
	err    error
}

func newPhaseJournal(spec executor.StartSpec, caseID string) (*phaseJournal, error) {
	if !posix.SafeName(spec.InstanceID) {
		return nil, fmt.Errorf("invalid phase journal instance %q", spec.InstanceID)
	}
	name := filepath.Join(spec.OutputDir, spec.InstanceID+"-phases.jsonl")
	file, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return nil, fmt.Errorf("create phase journal: %w", err)
	}
	return &phaseJournal{file: file, spec: spec, caseID: caseID}, nil
}

func (j *phaseJournal) record(rec report.PhaseRecord) error {
	if j.err != nil {
		return j.err // A failed write may have left an incomplete trailing line.
	}
	rec.At = time.Now().UTC()
	rec.RunID, rec.SessionID, rec.InstanceID, rec.CaseID = j.spec.RunID, j.spec.SessionID, j.spec.InstanceID, j.caseID
	err := json.NewEncoder(j.file).Encode(rec)
	if err == nil {
		err = j.file.Sync()
	}
	if err != nil {
		j.err = fmt.Errorf("record phase %s %s for %s: %w", rec.Phase, rec.State, rec.ActorID, err)
	}
	return j.err
}

func (j *phaseJournal) outcome(rec report.PhaseRecord, err error) error {
	rec.State = "succeeded"
	if err != nil {
		rec.State = "failed"
		var residual *executor.ResidualError
		var errno syscall.Errno
		if errors.Is(err, executor.ErrMutationUnknown) || errors.As(err, &residual) {
			rec.State = "unknown"
		} else if errors.As(err, &errno) {
			rec.Errno = int(errno)
		}
		rec.Error = err.Error()
	}
	return j.record(rec)
}

func (j *phaseJournal) startActor(ctx context.Context, helper string, endpoint executor.RemoteEndpoint, spec executor.StartSpec) (*executor.Supervisor, error) {
	if j == nil {
		return executor.StartOnEndpoint(ctx, helper, endpoint, spec)
	}
	rec := report.PhaseRecord{Phase: "startup", State: "intent", ActorID: spec.ActorID, TaskID: "hello"}
	if err := j.record(rec); err != nil {
		return nil, err
	}
	actor, err := executor.StartOnEndpoint(ctx, helper, endpoint, spec)
	// A started actor still needs cleanup if the outcome could not be saved.
	return actor, errors.Join(err, j.outcome(rec, err))
}

func (j *phaseJournal) closeActor(actorID string, timeout time.Duration, close func(context.Context) error) error {
	rec := report.PhaseRecord{Phase: "cleanup", State: "intent", ActorID: actorID, TaskID: "close"}
	if j != nil {
		_ = j.record(rec) // Always attempt cleanup; finish reports journal errors.
	}
	clean, cancel := context.WithTimeout(context.Background(), timeout)
	err := close(clean)
	cancel()
	if j != nil {
		_ = j.outcome(rec, err)
	}
	return err
}

func (j *phaseJournal) finish(r *report.CaseResult, caseErr error) {
	r.PhaseJournal = filepath.Base(j.file.Name())
	closeErr := j.file.Close()
	for _, err := range []error{j.err, closeErr} {
		if err != nil {
			r.Status = report.Error
			if !errors.Is(caseErr, err) {
				r.Errors = append(r.Errors, err.Error())
			}
		}
	}
}
