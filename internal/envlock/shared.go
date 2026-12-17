package envlock

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"syscall"
	"time"
)

// The original .lock remains the authority, including for older controllers.
// A waiting writer holds admission while readers drain. Readers serialize only
// their roster updates, never waiting for admission in Close.
type Participant struct {
	Owner
	Slot   int    `json:"slot"`
	Reason string `json:"reason,omitempty"`
}

func sidecar(path string, mode int) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), mode); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrBusy
		}
		return nil, err
	}
	return f, nil
}

func slot(path string, n int) (*os.File, error) {
	return sidecar(fmt.Sprintf("%s.reader-%d", path, n), syscall.LOCK_EX|syscall.LOCK_NB)
}

// Slots are reused, not named by external RunIDs. A free slot still listed
// in the durable roster means its process died without confirming cleanup.
func (s *State) checkReaders(path string) error {
	for _, p := range s.Readers {
		f, err := slot(path, p.Slot)
		if errors.Is(err, ErrBusy) {
			continue
		}
		if err != nil {
			return err
		}
		f.Close()
		s.Status = "quarantined"
		s.Owner = p.Owner
		s.Reason = p.Reason
		if s.Reason == "" {
			s.Reason = "shared task exited without confirmed cleanup"
		}
		return nil
	}
	return nil
}

func join(ctx context.Context, f *os.File, path string, s Spec, owner Owner) (*Lease, error) {
	guard, err := sidecar(path+".roster", syscall.LOCK_EX)
	if err != nil {
		return nil, err
	}
	defer guard.Close()
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	state, err := read(path, s.ID)
	if err != nil {
		return nil, err
	}
	if err = state.checkReaders(path); err != nil {
		return nil, err
	}
	if state.Status != "ready" && (state.Status != "running" || len(state.Readers) == 0) {
		return nil, fmt.Errorf("%w: %s previous run=%s reason=%s", ErrRecovery, s.ID, state.Owner.RunID, state.Reason)
	}
	used := map[int]bool{}
	for _, p := range state.Readers {
		if p.RunID == owner.RunID {
			return nil, fmt.Errorf("duplicate shared RunID %s", owner.RunID)
		}
		used[p.Slot] = true
	}
	n := 0
	for used[n] {
		n++
	}
	token, err := slot(path, n)
	if err != nil {
		return nil, err
	}
	state = State{Version: 1, EnvironmentID: s.ID, Status: "running", Access: "shared", Readers: append(state.Readers, Participant{Owner: owner, Slot: n})}
	state.Owner = state.Readers[0].Owner
	if err = write(path, state); err != nil {
		token.Close()
		return nil, err
	}
	return &Lease{file: f, token: token, path: path, spec: s, State: State{Version: 1, EnvironmentID: s.ID, Status: "running", Access: "shared", Owner: owner, Held: true, Updated: time.Now().UTC()}}, nil
}

func (l *Lease) leave(safe bool, reason string) error {
	defer l.token.Close()
	guard, err := sidecar(l.path+".roster", syscall.LOCK_EX)
	if err != nil {
		return err
	}
	defer guard.Close()
	state, err := read(l.path, l.spec.ID)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(state.Readers, func(p Participant) bool { return p.Owner == l.State.Owner })
	if i < 0 {
		return errors.New("shared environment ownership changed")
	}
	if safe {
		state.Readers = slices.Delete(state.Readers, i, i+1)
	} else {
		state.Readers[i].Reason = reason
		state.Status = "quarantined"
		state.Owner = l.State.Owner
		state.Reason = reason
	}
	if len(state.Readers) == 0 {
		state.Status = "ready"
		state.Reason = ""
	} else if state.Status == "running" {
		state.Owner = state.Readers[0].Owner
	}
	if err = state.checkReaders(l.path); err != nil {
		return err
	}
	if err = write(l.path, state); err != nil {
		return err
	}
	// Per-run evidence records only this lease, not other active readers.
	l.State.Held = false
	l.State.Updated = time.Now().UTC()
	l.State.Status = "ready"
	if !safe {
		l.State.Status = "quarantined"
		l.State.Reason = reason
	}
	return nil
}

func (s State) Usage() string {
	if s.Status == "quarantined" || (!s.Held && s.Status == "running") {
		return "待恢复"
	}
	if !s.Held {
		return "空闲"
	}
	if len(s.Readers) > 0 {
		return "共享使用中"
	}
	return "独占使用中"
}
