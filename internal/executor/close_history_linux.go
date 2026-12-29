package executor

import (
	"context"
	"errors"
	"fmt"
	"time"

	"dingofs-test/internal/drivers/posix"
)

func (s *Supervisor) ReadFirstFile(ctx context.Context) ([]byte, OpResult, error) {
	return s.readFile(ctx, "payload", "read_first")
}

func (s *Supervisor) CommitHistory(ctx context.Context, m posix.HistoryMutation, data []byte) (posix.HistoryCommit, OpResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.exchange(ctx, frame{header: header{Op: "history_commit"}, History: &m, Path: "payload", Data: data})
	if r.Commit == nil {
		return posix.HistoryCommit{}, r.Result, errors.Join(err, errors.New("missing history commit evidence"))
	}
	return *r.Commit, r.Result, err
}

type HistoryRead struct {
	PID, ResidentPID int
	Data             []byte
	Result           OpResult
}

// A second helper joins the same mount and namespace read-only. Its PID
// comes from the remote handshake, never from the local SSH transport.
func (s *Supervisor) ReadHistoryOnEndpoint(ctx context.Context, helper string, endpoint RemoteEndpoint, timeout time.Duration) (v HistoryRead, events []Event, err, cleanupErr error) {
	spec := s.spec
	if spec.MetadataCase != posix.CloseHistory || s.helperPID <= 0 {
		return v, nil, fmt.Errorf("not a history helper"), nil
	}
	spec.JoinExisting = true
	spec.ExpectedIdentity = &s.identity
	child, err := StartOnEndpoint(ctx, helper, endpoint, spec)
	if err != nil {
		var residual *ResidualError
		if errors.As(err, &residual) {
			cleanupErr = residual
		}
		return v, nil, err, cleanupErr
	}
	v.PID, v.ResidentPID = child.helperPID, s.helperPID
	v.Data, v.Result, err = child.ReadFirstFile(ctx)
	clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	cleanupErr = child.Close(clean)
	return v, child.Events(), err, cleanupErr
}
