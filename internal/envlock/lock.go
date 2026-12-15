// Package envlock coordinates cooperating controllers through a shared lock directory.
package envlock

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

var ErrBusy = errors.New("environment is occupied")
var ErrRecovery = errors.New("environment requires recovery")
var idPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)

type Spec struct {
	ID          string `json:"id" yaml:"-"`
	Directory   string `json:"directory" yaml:"directory"`
	WaitTimeout string `json:"wait_timeout,omitempty" yaml:"wait_timeout"`
}

func (s Spec) Validate() error {
	if !idPattern.MatchString(s.ID) {
		return fmt.Errorf("environment.id is required (letters, digits, dot, underscore or hyphen; at most 128 characters)")
	}
	if !filepath.IsAbs(s.Directory) || filepath.Clean(s.Directory) != s.Directory || s.Directory == "/" {
		return fmt.Errorf("environment lock requires a clean absolute directory shared by all controllers")
	}
	if s.WaitTimeout != "" {
		d, e := time.ParseDuration(s.WaitTimeout)
		if e != nil || d < 0 || d > 24*time.Hour {
			return fmt.Errorf("lock wait_timeout must be between 0s and 24h")
		}
	}
	return nil
}

type Owner struct {
	RunID   string    `json:"run_id"`
	Task    string    `json:"task,omitempty"`
	Action  string    `json:"action,omitempty"`
	Host    string    `json:"host"`
	PID     int       `json:"pid"`
	Started time.Time `json:"started"`
	Output  string    `json:"output,omitempty"`
}
type State struct {
	Version       int         `json:"version"`
	EnvironmentID string      `json:"environment_id"`
	Status        string      `json:"status"`
	Owner         Owner       `json:"owner"`
	Updated       time.Time   `json:"updated"`
	Reason        string      `json:"reason,omitempty"`
	Held          bool        `json:"held"`
	Recovery      *Checkpoint `json:"recovery,omitempty"`
	RecoveredRun  string      `json:"recovered_run,omitempty"`
}
type Lease struct {
	file   *os.File
	spec   Spec
	path   string
	State  State
	closed bool
}

func paths(s Spec) (string, string) {
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(s.ID)))
	return filepath.Join(s.Directory, key+".lock"), filepath.Join(s.Directory, key+".json")
}
func open(s Spec) (*os.File, string, error) {
	if e := s.Validate(); e != nil {
		return nil, "", e
	}
	if e := os.MkdirAll(s.Directory, 0700); e != nil {
		return nil, "", e
	}
	lock, state := paths(s)
	f, e := os.OpenFile(lock, os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW, 0600)
	return f, state, e
}
func try(f *os.File) error {
	e := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(e, syscall.EWOULDBLOCK) || errors.Is(e, syscall.EAGAIN) {
		return ErrBusy
	}
	return e
}
func read(path, id string) (State, error) {
	b, e := os.ReadFile(path)
	if errors.Is(e, os.ErrNotExist) {
		return State{Version: 1, EnvironmentID: id, Status: "ready"}, nil
	}
	if e != nil {
		return State{}, e
	}
	var s State
	if e = json.Unmarshal(b, &s); e != nil {
		return s, fmt.Errorf("invalid lock state: %w", e)
	}
	if s.Version != 1 || s.EnvironmentID != id || (s.Status != "ready" && s.Status != "running" && s.Status != "quarantined") {
		return s, fmt.Errorf("invalid lock state identity/status")
	}
	return s, nil
}
func write(path string, s State) error {
	s.Held = false
	s.Updated = time.Now().UTC()
	b, e := json.MarshalIndent(s, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".environment-state-")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, e = f.Write(b)
	e = errors.Join(e, f.Sync(), f.Close())
	if e != nil {
		return e
	}
	if e = os.Rename(tmp, path); e != nil {
		return e
	}
	d, e := os.Open(filepath.Dir(path))
	if e != nil {
		return e
	}
	return errors.Join(d.Sync(), d.Close())
}
func Acquire(ctx context.Context, s Spec, owner Owner, notify func(State)) (*Lease, error) {
	return AcquireWithRecovery(ctx, s, owner, notify, nil)
}

// AcquireWithRecovery keeps the same exclusive flock throughout inspection,
// reclamation, audit and handover. There is no intervening ready window.
func AcquireWithRecovery(ctx context.Context, s Spec, owner Owner, notify func(State), verify Verify) (*Lease, error) {
	if owner.RunID == "" {
		return nil, fmt.Errorf("lock owner RunID required")
	}
	f, path, e := open(s)
	if e != nil {
		return nil, e
	}
	keep := false
	defer func() {
		if !keep {
			f.Close()
		}
	}()
	wait, _ := time.ParseDuration(s.WaitTimeout)
	deadline := time.Now().Add(wait)
	announced := "\x00"
	for {
		if e = ctx.Err(); e != nil {
			return nil, e
		}
		e = try(f)
		if e == nil {
			break
		}
		if !errors.Is(e, ErrBusy) {
			return nil, e
		}
		state, re := read(path, s.ID)
		if re != nil {
			return nil, re
		}
		state.Held = true
		if notify != nil && announced != state.Owner.RunID {
			notify(state)
			announced = state.Owner.RunID
		}
		if wait == 0 || !time.Now().Before(deadline) {
			return nil, fmt.Errorf("%w: %s task=%q run=%s host=%s pid=%d started=%s", ErrBusy, s.ID, state.Owner.Task, state.Owner.RunID, state.Owner.Host, state.Owner.PID, state.Owner.Started.Format(time.RFC3339))
		}
		delay := min(100*time.Millisecond, time.Until(deadline))
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
	old, e := read(path, s.ID)
	if e != nil {
		return nil, e
	}
	recovered := ""
	if old.Status != "ready" {
		if verify == nil {
			return nil, fmt.Errorf("%w: %s previous run=%s status=%s reason=%s", ErrRecovery, s.ID, old.Owner.RunID, old.Status, old.Reason)
		}
		if e := recoverUnderLock(ctx, path, old, owner, verify); e != nil {
			return nil, fmt.Errorf("%w: %s previous run=%s: %w", ErrRecovery, s.ID, old.Owner.RunID, e)
		}
		recovered = old.Owner.RunID
	}
	if e = ctx.Err(); e != nil {
		return nil, e
	}
	owner.Host, _ = os.Hostname()
	owner.PID = os.Getpid()
	owner.Started = time.Now().UTC()
	state := State{Version: 1, EnvironmentID: s.ID, Status: "running", Owner: owner, Updated: time.Now().UTC(), RecoveredRun: recovered}
	if e = write(path, state); e != nil {
		return nil, e
	}
	state.Held = true
	keep = true
	return &Lease{file: f, spec: s, path: path, State: state}, nil
}
func (l *Lease) Close(safe bool, reason string) error {
	if l.closed {
		return nil
	}
	l.closed = true
	defer l.file.Close()
	state, e := read(l.path, l.spec.ID)
	if e != nil {
		return e
	}
	if state.Owner.RunID != l.State.Owner.RunID || state.Status != "running" {
		return fmt.Errorf("environment lock ownership changed")
	}
	state.Status = "quarantined"
	state.Reason = reason
	if safe {
		state.Status = "ready"
		state.Reason = ""
		state.Recovery = nil
	}
	state.Updated = time.Now().UTC()
	if err := write(l.path, state); err != nil {
		l.State.Held = false
		l.State.Reason = "final state persistence failed: " + err.Error()
		return err
	}
	l.State = state
	return nil
}
func Status(s Spec) (State, error) {
	f, path, e := open(s)
	if e != nil {
		return State{}, e
	}
	defer f.Close()
	e = try(f)
	if e != nil && !errors.Is(e, ErrBusy) {
		return State{}, e
	}
	state, re := read(path, s.ID)
	state.Held = errors.Is(e, ErrBusy)
	return state, re
}

// Recover requires external resource verification by an operator. It cannot take
// the lock from a live cooperating task and records the operator's justification.
func Recover(s Spec, expectedRun, reason string) error {
	if strings.TrimSpace(expectedRun) == "" || strings.TrimSpace(reason) == "" {
		return fmt.Errorf("recovery requires expected RunID and verification reason")
	}
	f, path, e := open(s)
	if e != nil {
		return e
	}
	defer f.Close()
	if e = try(f); e != nil {
		return e
	}
	state, e := read(path, s.ID)
	if e != nil {
		return e
	}
	if state.Status == "ready" || state.Owner.RunID != expectedRun {
		return fmt.Errorf("recovery owner/state mismatch")
	}
	if e = logRecovery(path, state, "manual", "", reason); e != nil {
		return e
	}
	state.Status = "ready"
	state.Recovery = nil
	state.Reason = "operator verified: " + reason
	return write(path, state)
}

func logRecovery(path string, state State, action, next, reason string) error {
	history, e := os.OpenFile(path+".recovery.jsonl", os.O_WRONLY|os.O_APPEND|os.O_CREATE|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return e
	}
	record := struct {
		Before State     `json:"before"`
		Reason string    `json:"reason"`
		At     time.Time `json:"at"`
		Action string    `json:"action"`
		Next   string    `json:"next_run,omitempty"`
	}{state, reason, time.Now().UTC(), action, next}
	e = json.NewEncoder(history).Encode(record)
	return errors.Join(e, history.Sync(), history.Close())
}
