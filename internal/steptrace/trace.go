// Package steptrace records business steps independently of the helper protocol.
package steptrace

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

type Info struct {
	Index       int      `json:"index,omitempty"`
	Total       int      `json:"total,omitempty"`
	ID          string   `json:"id"`
	Description string   `json:"description,omitempty"`
	Actor       string   `json:"actor,omitempty"`
	Operation   string   `json:"operation,omitempty"`
	Path        string   `json:"path,omitempty"`
	Generation  int      `json:"generation,omitempty"`
	Checks      []string `json:"checks,omitempty"`
	Attempt     int      `json:"attempt,omitempty"`
}
type Check struct {
	Key      string `json:"key"`
	Passed   bool   `json:"passed"`
	Detail   string `json:"detail"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
}

// FileCall describes an observed Go API call inside a helper request.
// A nil error is reported as success, not a synthetic shell exit status.
type FileCall struct {
	EOF      bool   `json:"eof,omitempty"`
	Value    string `json:"value,omitempty"`
	Key      string `json:"key,omitempty"`
	API      string `json:"api"`
	FD       int    `json:"fd"`
	Flags    *int   `json:"flags,omitempty"`
	Count    *int   `json:"count,omitempty"`
	Returned *int64 `json:"returned,omitempty"`
	Errno    int    `json:"errno,omitempty"`
	Error    string `json:"error,omitempty"`
}
type HelperEvent struct {
	ReadEpoch     string        `json:"read_epoch,omitempty"`
	ReadFinal     bool          `json:"read_final,omitempty"`
	Calls         []FileCall    `json:"calls,omitempty"`
	Started       time.Time     `json:"started,omitzero"`
	Duration      time.Duration `json:"duration_ns,omitempty"`
	Offset        int64         `json:"offset"`
	Size          int64         `json:"size"`
	InputBytes    int           `json:"input_bytes"`
	OutputBytes   int           `json:"output_bytes"`
	Permissions   uint32        `json:"permissions,omitempty"`
	XattrFlags    int           `json:"xattr_flags,omitempty"`
	ResponseKnown bool          `json:"response_known,omitempty"`
	Path          string        `json:"path,omitempty"`
	NewPath       string        `json:"new_path,omitempty"`
	Actor         string        `json:"actor"`
	Seq           uint64        `json:"seq"`
	Op            string        `json:"op"`
	Bytes         int64         `json:"bytes"`
	Errno         int           `json:"errno"`
	Error         string        `json:"error,omitempty"`
	Unknown       bool          `json:"unknown,omitempty"`
}
type Identity struct {
	GroupID    string `json:"group_id,omitempty"`
	RunID      string `json:"run_id"`
	SessionID  string `json:"session_id"`
	InstanceID string `json:"instance_id"`
	CaseID     string `json:"case_id"`
}
type Record struct {
	Identity
	Info
	ParentID     string        `json:"parent_id,omitempty"`
	Status       string        `json:"status"`
	Detail       string        `json:"detail,omitempty"`
	At           time.Time     `json:"at"`
	StartedAt    time.Time     `json:"started_at,omitzero"`
	Duration     time.Duration `json:"duration_ns,omitempty"`
	Results      []Check       `json:"results,omitempty"`
	HelperEvents []HelperEvent `json:"helper_events,omitempty"`
}
type Recorder struct {
	Identity
	Emit     func(Record) error
	Checks   func() []Check
	Classify func(error) string

	mu      sync.Mutex
	records []Record
	err     error
}
type recorderKey struct{}
type activeKey struct{}
type active struct {
	index   int
	started time.Time
	id      string
}

func WithRecorder(ctx context.Context, r *Recorder) context.Context {
	return context.WithValue(ctx, recorderKey{}, r)
}
func StepID(ctx context.Context) string {
	a, _ := ctx.Value(activeKey{}).(active)
	return a.id
}
func AttachEvent(ctx context.Context, e HelperEvent) {
	a, ok := ctx.Value(activeKey{}).(active)
	if !ok {
		return
	}
	r := ctx.Value(recorderKey{}).(*Recorder)
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := &r.records[a.index]
	rec.HelperEvents = append(rec.HelperEvents, e)
}

var ErrMissingEvidence = errors.New("missing step evidence")

// CompletedChecks records failed comparisons from a finished operation whose
// independent successors can still collect evidence. Execution errors must be
// returned directly, including errors that prevent any required comparison.
func CompletedChecks(err error) error {
	if err == nil {
		return nil
	}
	return completedChecks{err}
}

type completedChecks struct{ error }

func (e completedChecks) Unwrap() error { return e.error }

// CanContinue requires the exact completion marker. Any additional error,
// such as a failed journal write, makes the step unsafe to continue.
func CanContinue(err error) bool { _, ok := err.(completedChecks); return ok }

func (r *Recorder) emit(rec Record) error {
	if r.err == nil && r.Emit != nil {
		r.err = r.Emit(rec)
	}
	return r.err
}
func (r *Recorder) begin(ctx context.Context, info Info, status, detail string) (context.Context, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	started := time.Now()
	rec := Record{Identity: r.Identity, Info: info, ParentID: StepID(ctx), Status: status, Detail: detail, At: started.UTC()}
	if rec.ParentID != "" {
		rec.ID = rec.ParentID + "/" + info.ID
	}
	if status == "START" {
		rec.StartedAt = rec.At
	}
	index := len(r.records)
	err := r.emit(rec)
	if err != nil && status == "START" {
		// Work has not been dispatched. A failed completion write, by contrast,
		// leaves the previously recorded START without an outcome.
		rec.Status = "NOT_RUN"
		rec.StartedAt = time.Time{}
		rec.Detail = err.Error()
	}
	r.records = append(r.records, rec)
	return context.WithValue(ctx, activeKey{}, active{index: index, id: rec.ID, started: started}), err
}
func NotRun(ctx context.Context, info Info, reason string) error {
	r, _ := ctx.Value(recorderKey{}).(*Recorder)
	if r == nil {
		return nil
	}
	_, err := r.begin(ctx, info, "NOT_RUN", reason)
	return err
}
func Run(ctx context.Context, info Info, work func(context.Context) error) error {
	r, _ := ctx.Value(recorderKey{}).(*Recorder)
	if r == nil {
		return work(ctx)
	}
	if err := ctx.Err(); err != nil {
		return errors.Join(err, NotRun(ctx, info, err.Error()))
	}
	ctx, err := r.begin(ctx, info, "START", "")
	if err != nil {
		return err
	}
	// The ledger appends checks once. An earlier step cannot supply evidence
	// for a check omitted by this operation.
	var before int
	if len(info.Checks) > 0 && r.Checks != nil {
		before = len(r.Checks())
	}
	err = work(ctx)
	var checks []Check
	if len(info.Checks) > 0 && r.Checks != nil {
		all := r.Checks()
		if len(all) >= before {
			checks = all[before:]
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	activeStep := ctx.Value(activeKey{}).(active)
	i := activeStep.index
	rec := r.records[i]
	rec.Status = "PASS"
	if err != nil {
		rec.Status = "ERROR"
		if r.Classify != nil {
			rec.Status = r.Classify(err)
		}
	}
	byKey := make(map[string]Check, len(checks))
	for _, check := range checks {
		byKey[check.Key] = check
	}
	for _, key := range info.Checks {
		check, ok := byKey[key]
		if !ok {
			continue
		}
		rec.Results = append(rec.Results, check)
		if !check.Passed {
			rec.Status = "FAIL"
			if err == nil {
				err = fmt.Errorf("check %s failed: %s", key, check.Detail)
			}
		}
	}
	if (err == nil || CanContinue(err)) && len(rec.Results) != len(info.Checks) {
		rec.Status = "INCONCLUSIVE"
		err = errors.Join(err, fmt.Errorf("%w for %s", ErrMissingEvidence, rec.ID))
	}
	completed := time.Now()
	rec.At = completed.UTC()
	rec.Duration = completed.Sub(activeStep.started)
	if err != nil {
		rec.Detail = err.Error()
	}
	if writeErr := r.emit(rec); writeErr != nil {
		return errors.Join(err, writeErr)
	}
	r.records[i] = rec
	return err
}

// Snapshot returns the latest evidence in start order. An unpaired start has an unknown outcome.
func (r *Recorder) Snapshot() []Record {
	r.mu.Lock()
	defer r.mu.Unlock()
	records := slices.Clone(r.records)
	for i := range records {
		rec := &records[i]
		rec.HelperEvents = slices.Clone(rec.HelperEvents)
		if rec.Status == "START" {
			rec.Status = "UNKNOWN"
			rec.Detail = "completion evidence missing"
		}
	}
	return records
}

// Missing records a planned step whose dispatch and outcome cannot be established.
func Missing(ctx context.Context, info Info) error {
	r, _ := ctx.Value(recorderKey{}).(*Recorder)
	if r == nil {
		return nil
	}
	_, err := r.begin(ctx, info, "UNKNOWN", "no execution evidence")
	return err
}
func (r *Recorder) Err() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.err
}
