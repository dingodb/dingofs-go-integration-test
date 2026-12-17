package envlock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const CoordinatorFlag = "--internal-environment"

// The peer can only select an environment ID, never a path on the SSH host.
func localSpec(id, wait string) (Spec, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Spec{}, err
	}
	s := Spec{ID: id, WaitTimeout: wait, Directory: filepath.Join(home, ".local", "state", "dingofs-test", "locks")}
	return s, s.Validate()
}

type message struct {
	Op                         string
	ID, Wait, Reason, Expected string
	Shared, Safe, Auto         bool
	Owner                      Owner
	State                      State
	Data                       json.RawMessage
	Error, Kind                string
}

func response(state State, err error) message {
	m := message{Op: "result", State: state}
	if err != nil {
		m.Error = err.Error()
		switch {
		case errors.Is(err, ErrBusy):
			m.Kind = "busy"
		case errors.Is(err, ErrRecovery):
			m.Kind = "recovery"
		}
	}
	return m
}

// An EOF while waiting cancels the request. After admission only an explicit
// close can confirm cleanup. A broken pipe, timeout or signal quarantines it.
func ServeCoordinator(parent context.Context, in io.Reader, out io.Writer) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	commands := make(chan message)
	go func() {
		defer cancel()
		dec := json.NewDecoder(in)
		for {
			var m message
			if dec.Decode(&m) != nil {
				return
			}
			select {
			case commands <- m:
			case <-ctx.Done():
				return
			}
		}
	}()
	receive := func(timeout time.Duration) (message, error) {
		t := time.NewTimer(timeout)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return message{}, ctx.Err()
		case <-t.C:
			return message{}, errors.New("coordinator lost controller heartbeat")
		case m := <-commands:
			return m, nil
		}
	}
	enc := json.NewEncoder(out)
	reply := func(s State, err error) error { return enc.Encode(response(s, err)) }
	req, err := receive(30 * time.Second)
	if err != nil {
		return err
	}
	s, err := localSpec(req.ID, req.Wait)
	if err != nil {
		return reply(State{}, err)
	}
	if err = os.MkdirAll(s.Directory, 0700); err != nil {
		return reply(State{}, err)
	}
	info, err := os.Lstat(s.Directory)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return reply(State{}, errors.New("expected a private coordinator directory"))
	}
	if req.Op == "probe" {
		_, err := Status(s)
		return reply(State{}, err)
	}
	if req.Op == "activate" {
		return reply(State{}, activate(s, req))
	}
	if req.Expected != "" {
		if err = checkActivation(s, req.Expected); err != nil {
			return reply(State{}, err)
		}
	}
	switch req.Op {
	case "status":
		state, e := Status(s)
		return reply(state, e)
	case "recover":
		return reply(State{}, Recover(s, req.Owner.RunID, req.Reason))
	case "acquire":
	default:
		return errors.New("unknown coordinator request")
	}
	notify := func(state State) {
		if enc.Encode(message{Op: "waiting", State: state}) != nil {
			cancel()
		}
	}
	var verify Verify
	if req.Auto {
		verify = func(ctx context.Context, owner Owner, raw json.RawMessage) error {
			if err := enc.Encode(message{Op: "verify", Owner: owner, Data: raw}); err != nil {
				return err
			}
			select {
			case m := <-commands:
				if m.Op != "verified" || !m.Safe {
					return errors.New("controller did not verify previous resources")
				}
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	var l *Lease
	if req.Shared {
		l, err = AcquireShared(ctx, s, req.Owner, notify)
	} else {
		l, err = AcquireWithRecovery(ctx, s, req.Owner, notify, verify)
	}
	if err != nil {
		return reply(State{}, err)
	}
	defer l.Close(false, "coordinator lost contact with controller; verify resources")
	if err = reply(l.State, nil); err != nil {
		return err
	}
	for {
		m, e := receive(60 * time.Second)
		if e != nil {
			return e
		}
		switch m.Op {
		case "ping":
			err = reply(State{}, nil)
		case "checkpoint":
			err = reply(State{}, l.SetInventory(m.Data))
		case "close":
			e = l.Close(m.Safe, m.Reason)
			return reply(l.State, e)
		default:
			return errors.New("invalid lease request")
		}
		if err != nil {
			return err
		}
	}
}

func (m message) result() error {
	if m.Error == "" {
		return nil
	}
	switch m.Kind {
	case "busy":
		return fmt.Errorf("%w: %s", ErrBusy, strings.TrimPrefix(m.Error, ErrBusy.Error()+": "))
	case "recovery":
		return fmt.Errorf("%w: %s", ErrRecovery, strings.TrimPrefix(m.Error, ErrRecovery.Error()+": "))
	}
	return errors.New(m.Error)
}
